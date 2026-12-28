package base

import (
	"context"
	"errors"
	"net"
	"sync"
)

// ABI shared with wasix-command-gate.patch. The last argument is the
// session's post-command state on leave/ready, not a parsed SQL string.
const (
	commandLeave int32 = iota
	commandEnter
	loginStart
	loginReady
	cleanupStart
	cleanupDone
	eventStart
	eventDone
)
const (
	inTransaction = 1
	writeLocked   = 2
)

type commandSession struct{ flags int32 }

// CommandGate belongs to one guest. No mutex is held across guest execution.
// A session is active during authentication, dispatch or cleanup. Reading
// the next packet on an idle connection does not hold up a snapshot.
type CommandGate struct {
	mu       sync.Mutex
	sessions map[int32]*commandSession
	active   int
	workers  int // includes reservations made before event thread creation
	stopped  bool
	barrier  *commandBarrier
}

type commandBarrier struct {
	admin         *commandSession
	drained       chan struct{}
	resume        chan struct{}
	sealed        bool
	onCommandWait chan<- struct{}
}

// SessionState describes stable sessions while the gate is sealed.
type SessionState struct {
	Count                  int
	Transaction, WriteLock bool
	EventWorker            bool
}

func (g *CommandGate) releaseLocked() {
	if b := g.barrier; b != nil {
		g.barrier = nil
		close(b.resume)
	}
}

func (g *CommandGate) stop() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.stopped = true
	g.releaseLocked()
}

// Pause prevents new dispatches, waits for current activity, then also
// freezes login and teardown. The private control connection stays pinned
// until Resume. Compare session identity, not just a reusable numeric ID.
func (g *CommandGate) Pause(ctx context.Context, id int32) (SessionState, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	var state SessionState
	if g.stopped {
		return state, net.ErrClosed
	}
	if g.barrier != nil {
		return state, errors.New("command gate already paused")
	}
	admin := g.sessions[id]
	if admin == nil {
		return state, errors.New("snapshot control session missing")
	}
	b := &commandBarrier{admin: admin, resume: make(chan struct{})}
	g.barrier = b
	for g.active != 0 {
		b.drained = make(chan struct{})
		drained := b.drained
		g.mu.Unlock()
		select {
		case <-ctx.Done():
		case <-drained:
		case <-b.resume:
		}
		g.mu.Lock()
		if g.barrier != b {
			return state, net.ErrClosed
		}
		if err := ctx.Err(); err != nil {
			g.releaseLocked()
			return state, err
		}
	}
	if g.sessions[id] != admin {
		g.releaseLocked()
		return state, errors.New("snapshot control session disconnected")
	}
	b.sealed = true
	state.Count = len(g.sessions)
	state.EventWorker = g.workers != 0
	for _, s := range g.sessions {
		if s == admin {
			continue
		}
		state.Transaction = state.Transaction || s.flags&inTransaction != 0
		state.WriteLock = state.WriteLock || s.flags&writeLocked != 0
	}
	return state, nil
}

// NotifyCommandWait closes ch on the next blocked dispatch of this pause.
// Install the one-shot observer before submitting the command under test.
func (g *CommandGate) NotifyCommandWait(ch chan<- struct{}) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.barrier.onCommandWait = ch
}

// Resume is local and independent of SQL, including after a failed admin query.
func (g *CommandGate) Resume() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.releaseLocked()
}

func (w *WasiStubs) Mysql_command_gate(_ *Module, id, event, value int32) int32 {
	if b := w.inMemBridge(); b != nil {
		b.Commands.event(id, event, value)
	}
	return 0
}

func (g *CommandGate) event(id, event, value int32) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for g.barrier != nil {
		b := g.barrier
		blocked := event == commandEnter && g.sessions[id] != b.admin ||
			b.sealed && (event == loginStart || event == cleanupStart || event == eventStart)
		if !blocked {
			break
		}
		if event == commandEnter && b.onCommandWait != nil {
			close(b.onCommandWait)
			b.onCommandWait = nil
		}
		g.mu.Unlock()
		<-b.resume
		g.mu.Lock()
	}
	switch event {
	case eventStart:
		// The scheduler can be OFF while an earlier job still owns locks.
		// Report busy instead of draining a job that may need a parked client.
		g.workers++
	case eventDone:
		g.workers--
	case loginStart:
		if g.sessions == nil {
			g.sessions = make(map[int32]*commandSession)
		}
		g.sessions[id] = &commandSession{}
		g.active++
	case commandEnter, cleanupStart:
		g.active++
	case loginReady, commandLeave:
		g.sessions[id].flags = value
		g.active--
	case cleanupDone:
		// Failed authentication skips loginReady and cleanupStart.
		delete(g.sessions, id)
		g.active--
	}
	if b := g.barrier; b != nil && b.drained != nil && g.active == 0 {
		close(b.drained)
		b.drained = nil
	}
}
