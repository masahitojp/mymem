package base

import (
	"context"
	"errors"
	"net"
	"runtime"
	"testing"
	"time"
)

func readySession(g *CommandGate, id int32) {
	g.event(id, loginStart, 0)
	g.event(id, loginReady, 0)
}

func waitForDrain(t *testing.T, g *CommandGate) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		g.mu.Lock()
		waiting := g.barrier != nil && g.barrier.drained != nil
		g.mu.Unlock()
		if waiting {
			return
		}
		runtime.Gosched()
	}
	t.Fatal("gate did not start draining")
}

func TestCommandGateDrain(t *testing.T) {
	var g CommandGate
	readySession(&g, 1)
	readySession(&g, 2)
	readySession(&g, 3)
	g.event(2, commandEnter, 0)
	g.event(3, cleanupStart, 0)
	g.event(4, loginStart, 0)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	defer g.Resume()
	done := make(chan error, 1)
	go func() {
		state, err := g.Pause(ctx, 1)
		if err == nil && (state.Count != 2 || !state.Transaction || !state.WriteLock) {
			err = errors.New("wrong post-command state")
		}
		done <- err
	}()
	waitForDrain(t, &g)
	g.event(2, commandLeave, inTransaction|writeLocked)
	g.event(4, cleanupDone, 0) // failed login
	g.event(3, cleanupDone, 0)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	g.event(1, commandEnter, 0)
	g.event(1, commandLeave, 0)
	waiting := make(chan struct{})
	g.NotifyCommandWait(waiting)
	entered := make(chan struct{})
	go func() { g.event(2, commandEnter, 0); close(entered); g.event(2, commandLeave, 0) }()
	select {
	case <-entered:
		t.Fatal("command escaped barrier")
	case <-waiting:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	g.Resume()
	select {
	case <-entered:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}

func TestCommandGateInterrupted(t *testing.T) {
	for _, mode := range []string{"cancel", "stop", "reusedID"} {
		t.Run(mode, func(t *testing.T) {
			var g CommandGate
			readySession(&g, 1)
			readySession(&g, 2)
			g.event(2, commandEnter, 0)
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			done := make(chan error, 1)
			go func() { _, err := g.Pause(ctx, 1); done <- err }()
			waitForDrain(t, &g)
			switch mode {
			case "cancel":
				cancel()
			case "stop":
				g.stop()
			case "reusedID":
				g.event(1, cleanupStart, 0)
				g.event(1, cleanupDone, 0)
				readySession(&g, 1)
				g.event(2, commandLeave, 0)
			}
			err := <-done
			if err == nil || mode == "stop" && !errors.Is(err, net.ErrClosed) || mode == "cancel" && !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
			if g.barrier != nil {
				t.Fatal("barrier leaked")
			}
		})
	}
}

func TestCommandGateDispatchAllocations(t *testing.T) {
	var g CommandGate
	readySession(&g, 1)
	if n := testing.AllocsPerRun(100, func() { g.event(1, commandEnter, 0); g.event(1, commandLeave, 0) }); n != 0 {
		t.Fatalf("%v allocations per dispatch", n)
	}
}

func TestCommandGateEventWorkers(t *testing.T) {
	var g CommandGate
	readySession(&g, 1)
	g.event(0, eventStart, 0)
	g.event(0, eventStart, 0)
	g.event(0, eventDone, 0) // failed spawn still leaves the first job outstanding
	for _, want := range []bool{true, false} {
		state, err := g.Pause(t.Context(), 1)
		if err != nil {
			t.Fatal(err)
		}
		g.Resume()
		if state.EventWorker != want || state.Count != 1 {
			t.Fatalf("worker=%t: %+v", want, state)
		}
		if want {
			g.event(0, eventDone, 0)
		}
	}
}
