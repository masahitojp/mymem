package mymem

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestLifecycleObserver(t *testing.T) {
	if testing.Short() {
		t.Skip("MySQL E2E")
	}
	type key struct{}
	base, cancel := context.WithTimeout(context.WithValue(t.Context(), key{}, 42), time.Minute)
	defer cancel()
	var events []LifecycleEvent
	var current *Live
	ctx := WithLifecycleObserver(base, func(callback context.Context, e LifecycleEvent) {
		if callback.Value(key{}) != 42 || beginLifecycle(callback, "nested", "") != nil {
			t.Error("unexpected callback context")
		}
		if current != nil {
			current.Status()
		}
		events = append(events, e)
		panic("observer failure")
	})
	db, err := Start(ctx, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s, err := db.Snapshot(ctx, SnapshotOptions{MaxForks: 4, Prewarm: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	fork, err := s.Fork(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := fork.Close(); err != nil {
		t.Fatal(err)
	}
	current, err = s.Live(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer current.Close()
	initial := current.Identity()
	if err := current.Reset(ctx, ResetOptions{}); err != nil {
		t.Fatal(err)
	}
	next := current.Identity()
	cancelled, stop := context.WithCancel(ctx)
	stop()
	if _, err := s.Fork(cancelled); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := Start(ctx, Options{Password: "sentinel-secret"}); err == nil {
		t.Fatal("expected invalid account")
	}
	if strings.Contains(fmt.Sprint(events), "sentinel-secret") {
		t.Fatal("credential leak")
	}
	ops := []string{"start", "snapshot", "fork", "live", "reset", "fork", "start"}
	if len(events) != 2*len(ops) {
		t.Fatal(events)
	}
	seen := map[uint64]bool{}
	for i, op := range ops {
		a, b := events[i*2], events[i*2+1]
		if a.Operation != op || b.Operation != op || a.ID != b.ID || seen[a.ID] || a.Phase != "begin" || b.Phase != "end" || b.Duration != b.EndedAt.Sub(a.StartedAt) {
			t.Fatal(a, b)
		}
		seen[a.ID] = true
		if op != "start" && (a.SourceUUID != db.ServerUUID() || b.SourceUUID != a.SourceUUID) {
			t.Fatal(a, b)
		}
		if (i < 5) != (b.Outcome == "ok") {
			t.Fatal(b)
		}
	}
	if events[1].ServerUUID != db.ServerUUID() || events[5].ServerUUID != fork.ServerUUID() || events[11].ErrorCode != "cancelled" {
		t.Fatal(events)
	}
	for i, id := range []LiveIdentity{initial, next} {
		e := events[7+i*2]
		if !e.HasGeneration || e.Generation != uint64(i) || e.ServerUUID != id.ServerUUID {
			t.Fatal(e, id)
		}
	}
}

func awaitLifecycle[T any](t *testing.T, ch <-chan T, what string) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
		var zero T
		return zero
	}
}

func TestLifecycleBeginBeforeForkLock(t *testing.T) {
	var s Snapshot
	events := make(chan LifecycleEvent, 2)
	ctx := WithLifecycleObserver(t.Context(), func(_ context.Context, e LifecycleEvent) { events <- e })
	done := make(chan error, 1)
	func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		go func() { _, err := s.Fork(ctx); done <- err }()
		if begin := awaitLifecycle(t, events, "fork begin before admission"); begin.Phase != "begin" {
			t.Fatal(begin)
		}
	}()
	if err := awaitLifecycle(t, done, "fork return"); !errors.Is(err, ErrClosed) {
		t.Fatal(err)
	}
	if end := awaitLifecycle(t, events, "fork end"); end.Phase != "end" || end.ErrorCode != "closed" {
		t.Fatal(end)
	}
}

func TestLifecycleDisabled(t *testing.T) {
	ctx := WithLifecycleObserver(WithLifecycleObserver(t.Context(), func(context.Context, LifecycleEvent) { t.Error("masked observer invoked") }), nil)
	if n := testing.AllocsPerRun(100, func() { beginLifecycle(ctx, "start", "").end(nil, nil, LiveIdentity{}) }); n != 0 {
		t.Fatalf("disabled allocations: %v", n)
	}
}

func BenchmarkLifecycleNotifications(b *testing.B) {
	for _, name := range []string{"baseline", "disabled", "noop"} {
		b.Run(name, func(b *testing.B) {
			ctx := b.Context()
			if name == "noop" {
				ctx = WithLifecycleObserver(ctx, func(context.Context, LifecycleEvent) {})
			}
			b.ReportAllocs()
			for b.Loop() {
				if name != "baseline" {
					beginLifecycle(ctx, "start", "").end(nil, nil, LiveIdentity{})
				}
			}
		})
	}
}

func TestLifecycleConcurrentResets(t *testing.T) {
	if testing.Short() {
		t.Skip("MySQL E2E")
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	db, err := Start(ctx, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s, err := db.Snapshot(ctx, SnapshotOptions{KeepDatabase: true, MaxForks: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	l, err := s.Live(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	// Hold the first end notification while the second reset runs. The endpoint
	// gate must already be free and each event must keep its own result.
	first := make(chan LifecycleEvent, 2)
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		c := WithLifecycleObserver(ctx, func(_ context.Context, e LifecycleEvent) {
			first <- e
			if e.Phase == "end" {
				select {
				case <-release:
				case <-ctx.Done():
				}
			}
		})
		done <- l.Reset(c, ResetOptions{})
	}()
	defer func() {
		close(release)
		if err := awaitLifecycle(t, done, "first reset return after release"); err != nil {
			t.Error(err)
		}
	}()
	a := awaitLifecycle(t, first, "first reset begin")
	b := awaitLifecycle(t, first, "first reset end")
	if a.Phase != "begin" || b.Phase != "end" || a.ID != b.ID || b.Generation != 1 || b.ServerUUID != l.Identity().ServerUUID {
		t.Fatal(a, b)
	}
	var second []LifecycleEvent
	c := WithLifecycleObserver(ctx, func(_ context.Context, e LifecycleEvent) { second = append(second, e) })
	if err := l.Reset(c, ResetOptions{}); err != nil {
		t.Fatal(err)
	}
	if len(second) != 2 || second[0].ID == a.ID || second[1].Generation != 2 || second[1].ServerUUID != l.Identity().ServerUUID || second[1].ServerUUID == b.ServerUUID {
		t.Fatal(second)
	}
}
