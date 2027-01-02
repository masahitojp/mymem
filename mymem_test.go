package mymem

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/masahitojp/mymem/internal/host"
	"github.com/masahitojp/mymem/internal/prepared"
	stored "github.com/masahitojp/mymem/internal/snapshot"
)

type fakeService struct {
	mu       sync.Mutex
	ln       net.Listener
	port     int
	closed   bool
	disposed bool
	done     chan struct{}
	failed   chan struct{}
	changed  chan struct{}
}

func newFakeService(t *testing.T) *fakeService {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()
	return &fakeService{
		ln:      ln,
		port:    ln.Addr().(*net.TCPAddr).Port,
		done:    make(chan struct{}),
		failed:  make(chan struct{}),
		changed: make(chan struct{}),
	}
}

func (f *fakeService) Port() int { return f.port }
func (f *fakeService) DialContext(ctx context.Context) (net.Conn, error) {
	var d net.Dialer
	return d.DialContext(ctx, "tcp4", f.ln.Addr().String())
}
func (f *fakeService) Close(ctx context.Context) error {
	return f.CloseWithStopped(ctx, nil)
}
func (f *fakeService) CloseWithStopped(_ context.Context, onStopped func(error)) error {
	f.mu.Lock()
	if !f.closed {
		f.closed = true
		f.disposed = true
		_ = f.ln.Close()
		close(f.done)
	}
	f.mu.Unlock()
	if onStopped != nil {
		onStopped(nil)
	}
	return nil
}
func (f *fakeService) DisconnectState() (int, <-chan struct{}, <-chan struct{}, <-chan struct{}) {
	return 0, f.changed, f.failed, f.done
}
func (f *fakeService) SnapshotHeap(ctx context.Context, _ bool) (*stored.Owned, bool, error) {
	_ = f.Close(ctx)
	src := prepared.NewRootSource(false)
	cap := &prepared.Capture{}
	if err := cap.BindRootSource(src, "fake-build"); err != nil {
		return nil, true, err
	}
	cap.Request()
	if err := cap.CompleteRoot(src, "fake-build", []string{"."}, map[string]*prepared.FrozenFile{}); err != nil {
		return nil, true, err
	}
	r, err := cap.TakeRoot("fake-build")
	if err != nil {
		return nil, true, err
	}
	owned, err := stored.OwnRoot(r, "fake-build")
	return owned, true, err
}
func (f *fakeService) SnapshotKeep(context.Context) (*stored.Owned, error) {
	return nil, &host.Rejected{Code: "unsupported", Message: "unsupported"}
}
func (f *fakeService) Snapshot(context.Context, string, bool) (bool, error) {
	return false, &host.Rejected{Code: "unsupported", Message: "unsupported"}
}
func (f *fakeService) Active() int            { return 0 }
func (f *fakeService) ServerUUID() string     { return "test" }
func (f *fakeService) Capacity() int          { return 16 }
func (f *fakeService) Busy() bool             { return false }
func (f *fakeService) Failure() error         { return nil }
func (f *fakeService) Done() <-chan struct{}  { return f.done }
func (f *fakeService) RuntimePID() int        { return 1 }
func (f *fakeService) SnapshotCapable() bool  { return true }
func (f *fakeService) DisposalComplete() bool { f.mu.Lock(); defer f.mu.Unlock(); return f.disposed }
func (f *fakeService) CaptureDebt() error     { return nil }

func TestStartSnapshotForkLiveLifecycle(t *testing.T) {
	orig := startGeneratedHost
	t.Cleanup(func() { startGeneratedHost = orig })
	startGeneratedHost = func(context.Context, *stored.Owned, time.Duration, io.Writer, host.StartOptions) (host.Service, error) {
		return newFakeService(t), nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	db, err := Start(ctx, Options{SQLMode: SQLMode("STRICT_TRANS_TABLES")})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if !strings.Contains(db.DSN(), "127.0.0.1:") {
		t.Fatalf("unexpected DSN: %s", db.DSN())
	}

	snap, err := db.Snapshot(ctx, SnapshotOptions{MaxForks: 4})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	defer snap.Close()
	if !db.Closed() {
		t.Fatal("expected consumed DB to be closed after Snapshot")
	}

	fork, err := snap.Fork(ctx)
	if err != nil {
		t.Fatalf("Fork: %v", err)
	}
	if err := fork.Close(); err != nil {
		t.Fatalf("fork.Close: %v", err)
	}

	live, err := snap.Live(ctx)
	if err != nil {
		t.Fatalf("Live: %v", err)
	}
	port := live.ConnectionInfo().Port
	if err := live.Reset(ctx, ResetOptions{DrainTimeout: time.Second}); err != nil {
		t.Fatalf("Live.Reset: %v", err)
	}
	if live.ConnectionInfo().Port != port || live.Status().Generation != 1 {
		t.Fatalf("unexpected Live state after reset: port=%d gen=%d", live.ConnectionInfo().Port, live.Status().Generation)
	}
	if err := live.Close(); err != nil {
		t.Fatalf("live.Close: %v", err)
	}
	if err := snap.Close(); err != nil {
		t.Fatalf("snap.Close: %v", err)
	}
	if _, err := snap.Fork(ctx); !errors.Is(err, ErrClosed) {
		t.Fatalf("expected ErrClosed after snap.Close, got %v", err)
	}
}

func TestInvalidSQLModeRejected(t *testing.T) {
	_, err := Start(context.Background(), Options{SQLMode: SQLMode("BAD MODE; DROP TABLE x")})
	if err == nil {
		t.Fatal("expected invalid sql_mode error")
	}
}

// A full transport gate may need Close to wake a waiting dial.
type blockedDialService struct {
	*fakeService
	entered chan struct{}
}

func (s *blockedDialService) DialContext(ctx context.Context) (net.Conn, error) {
	close(s.entered)
	select {
	case <-s.done:
		return nil, &host.Rejected{Code: "closed", Message: "closed"}
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func TestCloseWakesWaitingDial(t *testing.T) {
	svc := &blockedDialService{fakeService: newFakeService(t), entered: make(chan struct{})}
	info := Options{}.connectionInfo(svc.Port())
	db := &Database{server: svc, info: info, opts: Options{ShutdownTimeout: time.Second}}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	result := make(chan error, 1)
	go func() {
		_, err := db.DialContext(ctx, "tcp", net.JoinHostPort(info.Host, fmt.Sprint(info.Port)))
		result <- err
	}()
	<-svc.entered
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-result; !errors.Is(err, ErrClosed) {
		t.Fatalf("waiting dial: %v", err)
	}
}
