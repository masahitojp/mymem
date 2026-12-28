package generatedgo

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"testing"
	"time"

	"github.com/masahitojp/mymem/internal/host"
)

func TestControlGreeting(t *testing.T) {
	greeting := []byte{9, 0, 0, 0, 10, '8', '.', '4', 0, 0x78, 0x56, 0x34, 0x12}
	for split := 0; split <= len(greeting); split++ {
		calls := 0
		c := controlConn{mark: func(id int32) bool { calls++; return id == 0x12345678 }}
		for _, p := range [][]byte{greeting[:split], greeting[split:]} {
			if c.mark != nil {
				if e := c.greeting(p); e != nil {
					t.Fatalf("split %d: %v", split, e)
				}
			}
		}
		if calls != 1 || c.mark != nil || c.prefix != nil {
			t.Fatal("missing or retained greeting", split)
		}
	}
	for _, p := range [][]byte{{0, 0, 0, 0, 10}, {1, 0, 0, 1, 10}, {1, 0, 0, 0, 9}, {1, 0, 0, 0, 10}, append([]byte{255, 0, 0, 0, 10}, bytes.Repeat([]byte{'x'}, 128)...), greeting} {
		c := controlConn{mark: func(int32) bool { return false }}
		if !errors.Is(c.greeting(p), errControlGreeting) {
			t.Fatal("accepted invalid or unbound greeting")
		}
	}
	c := controlConn{mark: func(int32) bool { t.Fatal("tagged an initial ERR"); return false }}
	if err := c.greeting([]byte{3, 0, 0, 0, 0xff, 16, 4}); err != nil || c.mark != nil {
		t.Fatal("initial ERR must reach driver")
	}
}

func TestQueryTimeoutControlAndGateWait(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	raw, err := StartMySQL84(ctx, nil, 250*time.Millisecond, io.Discard, host.StartOptions{TLS: true})
	if err != nil {
		t.Fatal(err)
	}
	s := raw.(*mysql84Service)
	defer s.Close(ctx)
	p, err := sql.Open("mysql", fmt.Sprintf("root@tcp(127.0.0.1:%d)/test?tls=skip-verify&readTimeout=5s", s.port))
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	c, err := p.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	cut, wait := make(chan struct{}), make(chan struct{})
	s.mu.Lock()
	s.snapshotHooks = &snapshotTestHooks{beforeKeepCut: func(a *sql.Conn) error {
		s.bridge.Commands.NotifyCommandWait(wait)
		close(cut)
		select {
		case <-wait:
		case <-ctx.Done():
			return ctx.Err()
		}
		// Same SQL user as the parked client. Only the trusted pipe is exempt.
		_, e := a.ExecContext(ctx, "SELECT SLEEP(0.5)")
		return e
	}}
	s.mu.Unlock()
	result := make(chan error, 1)
	go func() {
		snap, e := s.SnapshotKeep(ctx)
		if snap != nil {
			snap.Close()
		}
		result <- e
	}()
	select {
	case <-cut:
	case e := <-result:
		t.Fatalf("capture ended before cut: %v", e)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	var n int
	if e := c.QueryRowContext(ctx, "SELECT 42").Scan(&n); e != nil || n != 42 {
		t.Fatalf("queued command: %d %v", n, e)
	}
	if e := <-result; e != nil {
		t.Fatal(e)
	}
	if _, e := c.ExecContext(ctx, "SELECT SLEEP(4)"); e == nil || !errors.Is(s.Failure(), host.ErrQueryTimeout) {
		t.Fatalf("external root: %v, failure=%v", e, s.Failure())
	}
}
