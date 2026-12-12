package mymem

import (
	"context"
	"sync"
)

// prewarmPool maintains up to target ready standby forks in the background
// for a Snapshot so Fork() and Live.Reset() can pop an already-booted child.
type prewarmPool struct {
	snap   *Snapshot
	target int
	ctx    context.Context
	cancel context.CancelFunc

	mu       sync.Mutex
	closed   bool
	ready    []*Database
	starting int
	wg       sync.WaitGroup
}

func newPrewarmPool(s *Snapshot, target int) *prewarmPool {
	ctx, cancel := context.WithCancel(context.Background())
	p := &prewarmPool{
		snap:   s,
		target: target,
		ctx:    ctx,
		cancel: cancel,
	}
	p.replenish()
	return p
}

func (p *prewarmPool) replenish() {
	if p == nil {
		return
	}
	for {
		p.mu.Lock()
		if p.closed || len(p.ready)+p.starting >= p.target {
			p.mu.Unlock()
			return
		}
		lease, err := p.snap.forkLimit().TryAcquire(false)
		if err != nil {
			p.mu.Unlock()
			return
		}
		p.starting++
		p.wg.Add(1)
		p.mu.Unlock()

		go func() {
			defer p.wg.Done()
			db, err := p.snap.forkReserved(p.ctx, lease)
			if err != nil || db == nil {
				if db != nil {
					_ = db.Close()
				}
				p.mu.Lock()
				p.starting--
				p.mu.Unlock()
				return
			}
			db.setOnSettle(p.replenish)
			p.mu.Lock()
			p.starting--
			keep := !p.closed && p.ctx.Err() == nil && db.Err() == nil && len(p.ready) < p.target
			if keep {
				p.ready = append(p.ready, db)
				p.mu.Unlock()
				return
			}
			p.mu.Unlock()
			_ = db.Close()
		}()
	}
}

func (p *prewarmPool) take() *Database {
	if p == nil {
		return nil
	}
	for {
		p.mu.Lock()
		if len(p.ready) == 0 {
			p.mu.Unlock()
			return nil
		}
		db := p.ready[0]
		p.ready = p.ready[1:]
		p.mu.Unlock()
		if db.Err() != nil {
			_ = db.Close()
			continue
		}
		p.replenish()
		return db
	}
}

func (p *prewarmPool) putBack(db *Database) {
	if db == nil {
		return
	}
	if p == nil {
		_ = db.Close()
		return
	}
	p.mu.Lock()
	keep := !p.closed && p.ctx.Err() == nil && db.Err() == nil && len(p.ready) < p.target
	if keep {
		p.ready = append(p.ready, db)
		p.mu.Unlock()
		return
	}
	p.mu.Unlock()
	_ = db.Close()
}

func (p *prewarmPool) close() {
	if p == nil {
		return
	}
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		p.wg.Wait()
		return
	}
	p.closed = true
	ready := p.ready
	p.ready = nil
	p.mu.Unlock()

	p.cancel()
	for _, db := range ready {
		_ = db.Close()
	}
	p.wg.Wait()

	// Drain anything that raced before p.closed was observed.
	p.mu.Lock()
	leftover := p.ready
	p.ready = nil
	p.mu.Unlock()
	for _, db := range leftover {
		_ = db.Close()
	}
}
