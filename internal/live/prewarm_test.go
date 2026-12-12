package live

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/masahitojp/mymem/internal/forklimit"
)

func TestPrewarmStandbySwapsFastAndReplenishes(t *testing.T) {
	p, err := forklimit.New(3)
	if err != nil {
		t.Fatal(err)
	}
	var starts atomic.Int32
	var mu sync.Mutex
	var created []*limitedEcho
	factory := Factory{
		Prewarm: true,
		Check:   func() error { return nil },
		Reserve: func(ctx context.Context, recover bool) (*Reservation, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			l, err := p.TryAcquire(recover)
			if err != nil {
				return nil, err
			}
			return &Reservation{
				Cancel: l.Cancel,
				Start: func(ctx context.Context) (Child, error) {
					if err := l.Activate(); err != nil {
						return nil, err
					}
					n := starts.Add(1)
					if n >= 2 {
						// Simulate slow startup for standby children to verify Reset doesn't pay it.
						select {
						case <-time.After(40 * time.Millisecond):
						case <-ctx.Done():
							l.Settle(nil)
							return nil, ctx.Err()
						}
					}
					c := &limitedEcho{echoChild: echo(t), lease: l}
					mu.Lock()
					created = append(created, c)
					mu.Unlock()
					return c, nil
				},
			}, nil
		},
	}

	e, err := New(context.Background(), factory, time.Second)
	if err != nil {
		t.Fatal(err)
	}

	// Wait for the background standby to finish warming.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		e.warmMu.Lock()
		ready := e.standby != nil
		e.warmMu.Unlock()
		if ready {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	e.warmMu.Lock()
	if e.standby == nil {
		e.warmMu.Unlock()
		t.Fatal("standby did not pre-warm")
	}
	e.warmMu.Unlock()

	// Failed drain preserves the warm standby without wasting it.
	conn := connected(t, e)
	exchange(t, conn, []byte("active"))
	if err := e.Reset(context.Background(), 5*time.Millisecond); err == nil {
		t.Fatal("expected busy error during active connection")
	}
	e.warmMu.Lock()
	preserved := e.standby != nil
	e.warmMu.Unlock()
	if !preserved {
		t.Fatal("failed drain discarded warm standby")
	}
	conn.Close()
	waitActive(t, e, 0)

	// Healthy Reset must swap immediately (< 25ms, avoiding the 40ms Start delay).
	t0 := time.Now()
	if err := e.Reset(context.Background(), time.Second); err != nil {
		t.Fatal(err)
	}
	elapsed := time.Since(t0)
	if elapsed >= 35*time.Millisecond {
		t.Fatalf("Reset with warm standby took %v, expected < 35ms", elapsed)
	}
	if e.Status().Generation != 1 {
		t.Fatalf("unexpected generation %d", e.Status().Generation)
	}

	// Closing while next standby may still be warming must release every slot cleanly.
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	// All 3 forklimit slots must be free after Close().
	var leases []*forklimit.Lease
	for i := 0; i < 3; i++ {
		l, err := p.TryAcquire(false)
		if err != nil {
			t.Fatalf("slot %d leaked after Close: %v", i, err)
		}
		leases = append(leases, l)
	}
	for _, l := range leases {
		l.Cancel()
	}
}
