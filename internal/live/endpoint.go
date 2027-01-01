// Package live owns a stable TCP endpoint over private replaceable children.
// It transports bytes without interpreting SQL or retaining SQL sessions on reset.
package live

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"github.com/masahitojp/mymem/internal/diagnostic"
)

type Child interface {
	ServerUUID() string
	Address() string
	Capacity() int
	WaitDisconnected(context.Context) error
	Close() error
	Failure() error
}
type Factory struct {
	// AdmissionWait bounds the single accept loop's wait at capacity.
	// Zero preserves immediate rejection.
	AdmissionWait time.Duration
	dial          func(context.Context, string) (net.Conn, error)
	Check         func() error
	Start         func(context.Context) (Child, error)
	// Reserve is nonblocking. Healthy Reset reserves before draining; failed
	// Reset retries owned cleanup before requesting explicit parent recovery.
	Reserve func(context.Context, bool) (*Reservation, error)
	// Prewarm optionally keeps one standby replacement child warm in the
	// background so healthy Reset swaps in-place without waiting for startup.
	Prewarm bool
}

type Reservation struct {
	Start  func(context.Context) (Child, error)
	Cancel func()
}

func (f Factory) reserve(ctx context.Context, recover bool) (*Reservation, error) {
	if f.Reserve != nil {
		return f.Reserve(ctx, recover)
	}
	return &Reservation{Start: f.Start, Cancel: func() {}}, nil
}

// Identity describes one observation of the endpoint. ServerUUID is empty
// unless the observed state is ready.
type Identity struct {
	State      string `json:"state"`
	Generation uint64 `json:"generation"`
	ServerUUID string `json:"server_uuid"`
}

type Status struct {
	State             string `json:"state"`
	Generation        uint64 `json:"generation"`
	ActiveConnections int    `json:"active_connections"`
	CleanupError      string `json:"cleanup_error,omitempty"`
}
type connection struct {
	client, upstream net.Conn
	cancel           context.CancelFunc
}
type Endpoint struct {
	mu       sync.Mutex
	gate     chan struct{}
	factory  Factory
	listener net.Listener
	accepted chan struct{}
	workers  sync.WaitGroup
	changed  chan struct{}
	clients  map[*connection]struct{}
	child    Child
	retired  bool
	pending  []Child
	status   Status
	shutdown time.Duration
	closeErr error
	warmMu   sync.Mutex
	warmCxl  context.CancelFunc
	warmDone chan struct{}
	warming  bool
	warmWG   sync.WaitGroup
	standby  Child
	// Commit barriers are private deterministic test seams; nil in production.
	beforeCommit, afterCommit func()
}

func failure(code, stage string, err error) error { return diagnostic.Wrap(code, stage, err) }
func New(ctx context.Context, factory Factory, shutdown time.Duration) (*Endpoint, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if shutdown <= 0 {
		return nil, errors.New("shutdown timeout must be positive")
	}
	if err := factory.Check(); err != nil {
		return nil, failure("closed", "live_precondition", err)
	}
	reservation, err := factory.reserve(ctx, false)
	if err != nil {
		return nil, err
	}
	defer reservation.Cancel()
	child, err := reservation.Start(ctx)
	if err != nil {
		if child != nil {
			return aborted(child, err)
		}
		return nil, err
	}
	if child.Capacity() <= 0 {
		return aborted(child, errors.New("invalid child capacity"))
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return aborted(child, err)
	}
	if err = ctx.Err(); err != nil {
		listener.Close()
		return aborted(child, err)
	}
	e := &Endpoint{gate: make(chan struct{}, 1), factory: factory, listener: listener, accepted: make(chan struct{}), changed: make(chan struct{}), clients: map[*connection]struct{}{}, child: child, status: Status{State: "ready"}, shutdown: shutdown}
	go e.accept()
	e.startPrewarm()
	return e, nil
}

func (e *Endpoint) startPrewarm() {
	if !e.factory.Prewarm {
		return
	}
	e.warmMu.Lock()
	if e.standby != nil || e.warming {
		e.warmMu.Unlock()
		return
	}
	e.mu.Lock()
	ready := e.status.State == "ready"
	e.mu.Unlock()
	if !ready {
		e.warmMu.Unlock()
		return
	}
	warmCtx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	e.warmCxl = cancel
	e.warmDone = done
	e.warming = true
	e.warmWG.Add(1)
	e.warmMu.Unlock()

	go func() {
		defer func() {
			e.warmMu.Lock()
			e.warming = false
			e.warmCxl = nil
			if e.warmDone == done {
				e.warmDone = nil
			}
			e.warmMu.Unlock()
			close(done)
			cancel()
			e.warmWG.Done()
		}()
		if err := e.factory.Check(); err != nil {
			return
		}
		res, err := e.factory.reserve(warmCtx, false)
		if err != nil {
			return
		}
		defer res.Cancel()
		child, err := res.Start(warmCtx)
		if err != nil || child == nil || child.Capacity() <= 0 || warmCtx.Err() != nil {
			if child != nil {
				_ = child.Close()
			}
			return
		}
		e.warmMu.Lock()
		e.mu.Lock()
		keep := e.status.State == "ready" && warmCtx.Err() == nil && e.standby == nil && child.Failure() == nil
		e.mu.Unlock()
		if keep {
			e.standby = child
			e.warmMu.Unlock()
			return
		}
		e.warmMu.Unlock()
		_ = child.Close()
	}()
}

func (e *Endpoint) takeStandby() Child {
	e.warmMu.Lock()
	s := e.standby
	e.standby = nil
	e.warmMu.Unlock()
	if s != nil && s.Failure() != nil {
		_ = s.Close()
		return nil
	}
	return s
}

func (e *Endpoint) waitInFlightStandby(ctx context.Context) Child {
	if s := e.takeStandby(); s != nil {
		return s
	}
	e.warmMu.Lock()
	done := e.warmDone
	e.warmMu.Unlock()
	if done == nil {
		return nil
	}
	select {
	case <-done:
		return e.takeStandby()
	case <-ctx.Done():
		return nil
	}
}

func (e *Endpoint) returnStandby(c Child) {
	if c == nil {
		return
	}
	e.warmMu.Lock()
	e.mu.Lock()
	keep := e.status.State == "ready" && e.standby == nil && c.Failure() == nil
	e.mu.Unlock()
	if keep {
		e.standby = c
		e.warmMu.Unlock()
		return
	}
	e.warmMu.Unlock()
	_ = c.Close()
}

func (e *Endpoint) stopPrewarm() Child {
	e.warmMu.Lock()
	cancel := e.warmCxl
	s := e.standby
	e.standby = nil
	e.warmMu.Unlock()
	if cancel != nil {
		cancel()
	}
	e.warmWG.Wait()
	e.warmMu.Lock()
	s2 := e.standby
	e.standby = nil
	e.warmMu.Unlock()
	if s == nil {
		return s2
	}
	if s2 != nil {
		_ = s2.Close()
	}
	return s
}

// aborted returns a cleanup-only closed handle when child cleanup fails.
// Owners must retain this tombstone through final cleanup rather than lose it.
func aborted(child Child, cause error) (*Endpoint, error) {
	cleanup := child.Close()
	err := errors.Join(cause, cleanup)
	if cleanup == nil {
		return nil, err
	}
	e := &Endpoint{gate: make(chan struct{}, 1), pending: []Child{child}, status: Status{State: "closed", CleanupError: cleanup.Error()}, closeErr: err}
	return e, err
}
func (e *Endpoint) Port() int { return e.listener.Addr().(*net.TCPAddr).Port }
func (e *Endpoint) Status() Status {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.statusLocked()
}

func (e *Endpoint) Identity() Identity {
	e.mu.Lock()
	defer e.mu.Unlock()
	s := e.statusLocked()
	id := Identity{State: s.State, Generation: s.Generation}
	if s.State == "ready" {
		id.ServerUUID = e.child.ServerUUID()
	}
	return id
}

func (e *Endpoint) statusLocked() Status {
	s := e.status
	s.ActiveConnections = len(e.clients)
	if s.State == "ready" && e.child.Failure() != nil {
		s.State = "failed"
	}
	return s
}
func (e *Endpoint) signal() { close(e.changed); e.changed = make(chan struct{}) }

// Called with e.mu held. Only the accept loop adds clients, so once a
// client leaves no other admission can claim the slot while we wake up.
func (e *Endpoint) canAdmitLocked() bool {
	if e.status.State != "ready" || e.child.Failure() != nil {
		return false
	}
	if len(e.clients) < e.child.Capacity() {
		return true
	}
	if e.factory.AdmissionWait <= 0 {
		return false
	}
	generation, changed := e.status.Generation, e.changed
	e.mu.Unlock()
	select {
	case <-changed:
	case <-time.After(e.factory.AdmissionWait):
		e.mu.Lock()
		return false
	}
	e.mu.Lock()
	return e.status.Generation == generation && e.status.State == "ready" && e.child.Failure() == nil && len(e.clients) < e.child.Capacity()
}

func (e *Endpoint) accept() {
	defer close(e.accepted)
	for {
		client, err := e.listener.Accept()
		if err != nil {
			return
		}
		e.mu.Lock()
		if !e.canAdmitLocked() {
			e.mu.Unlock()
			client.Close()
			continue
		}
		ctx, cancel := context.WithCancel(context.Background())
		c := &connection{client: client, cancel: cancel}
		e.clients[c] = struct{}{}
		address := e.child.Address()
		e.workers.Add(1)
		e.mu.Unlock()
		go e.forward(ctx, c, address)
	}
}
func (e *Endpoint) forward(ctx context.Context, c *connection, address string) {
	defer e.workers.Done()
	defer func() {
		c.cancel()
		e.mu.Lock()
		if c.upstream != nil {
			c.upstream.Close()
		}
		c.client.Close()
		delete(e.clients, c)
		e.signal()
		e.mu.Unlock()
	}()
	dial := e.factory.dial
	if dial == nil {
		dial = func(ctx context.Context, address string) (net.Conn, error) {
			return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "tcp4", address)
		}
	}
	upstream, err := dial(ctx, address)
	if err != nil {
		return
	}
	e.mu.Lock()
	c.upstream = upstream
	closed := e.status.State == "closed"
	e.mu.Unlock()
	if closed {
		return
	}
	var copies sync.WaitGroup
	copies.Add(2)
	copyStream := func(dst, src net.Conn) {
		defer copies.Done()
		_, err := io.Copy(dst, src)
		if err != nil {
			dst.Close()
			src.Close()
			return
		}
		if tcp, ok := dst.(*net.TCPConn); ok {
			_ = tcp.CloseWrite()
		} else {
			_ = dst.Close()
		}
	}
	go copyStream(upstream, c.client)
	go copyStream(c.client, upstream)
	copies.Wait()
}
func (e *Endpoint) lock(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case e.gate <- struct{}{}:
		if err := ctx.Err(); err != nil {
			<-e.gate
			return err
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func (e *Endpoint) cleanup(children []Child) error {
	var err error
	for _, child := range children {
		if child != nil {
			if cause := child.Close(); cause != nil {
				e.pending = append(e.pending, child)
				err = errors.Join(err, cause)
			}
		}
	}
	if err != nil {
		e.mu.Lock()
		e.status.CleanupError = err.Error()
		e.mu.Unlock()
	}
	return err
}
func (e *Endpoint) Reset(ctx context.Context, drain time.Duration) error {
	_, err := e.ResetWithIdentity(ctx, drain)
	return err
}

// ResetWithIdentity returns the generation committed by this call, even if
// another reset completes before the caller consumes the result.
func (e *Endpoint) ResetWithIdentity(ctx context.Context, drain time.Duration) (Identity, error) {
	var committed Identity
	err := e.reset(ctx, drain, &committed)
	return committed, err
}

func (e *Endpoint) reset(ctx context.Context, drain time.Duration, committed *Identity) error {
	if drain <= 0 {
		return failure("invalid_options", "live_precondition", errors.New("drain timeout must be positive"))
	}
	if err := e.lock(ctx); err != nil {
		return err
	}
	defer func() { <-e.gate }()
	e.mu.Lock()
	previous := e.status.State
	e.mu.Unlock()
	if previous == "closed" {
		return failure("closed", "live_precondition", errors.New("live is closed"))
	}
	if err := e.factory.Check(); err != nil {
		return failure("closed", "live_precondition", err)
	}
	if previous == "failed" {
		pending := e.pending
		e.pending = nil
		if err := e.cleanup(pending); err != nil {
			return e.failed(err, nil)
		}
		if err := e.retire(); err != nil {
			return e.failed(err, nil)
		}
	}
	// Reset is an explicit recovery request, including when another owner has
	// since confirmed its cleanup. The parent still rejects all unresolved debt.
	var standby Child
	if previous == "ready" {
		standby = e.waitInFlightStandby(ctx)
		if standby == nil && ctx.Err() != nil {
			return ctx.Err()
		}
	}
	var reservation *Reservation
	if standby == nil {
		var err error
		reservation, err = e.factory.reserve(ctx, true)
		if err != nil {
			return err
		}
		defer reservation.Cancel()
	}
	e.mu.Lock()
	e.status.State = "draining"
	e.signal()
	timer := time.NewTimer(drain)
	defer timer.Stop()
	for len(e.clients) > 0 {
		changed := e.changed
		e.mu.Unlock()
		var err error
		select {
		case <-changed:
		case <-ctx.Done():
			err = failure("timeout", "live_drain", ctx.Err())
		case <-timer.C:
			err = failure("busy", "live_drain", errors.New("close all physical SQL connections before reset"))
		}
		e.mu.Lock()
		if err != nil {
			e.status.State = previous
			e.signal()
			e.mu.Unlock()
			e.returnStandby(standby)
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		e.status.State = previous
		e.mu.Unlock()
		e.returnStandby(standby)
		return err
	}
	e.status.State = "switching"
	e.mu.Unlock()
	pending := e.pending
	e.pending = nil
	if err := e.cleanup(pending); err != nil {
		return e.failed(err, standby)
	}
	var candidate Child
	if standby != nil {
		candidate = standby
	} else {
		var err error
		candidate, err = reservation.Start(ctx)
		if err != nil {
			return e.failed(err, candidate)
		}
	}
	if candidate.Capacity() <= 0 {
		return e.failed(errors.New("invalid child capacity"), candidate)
	}
	// Drivers may have closed the relay while the backend still acknowledges
	// session cleanup. This wait is bounded even without a caller deadline.
	err := e.retire()
	if err != nil {
		return e.failed(err, candidate)
	}
	if e.beforeCommit != nil {
		e.beforeCommit()
	}
	e.mu.Lock()
	err = ctx.Err()
	if err == nil {
		e.child = candidate
		e.retired = false
		e.status.State = "ready"
		e.status.Generation++
		*committed = Identity{State: "ready", Generation: e.status.Generation, ServerUUID: candidate.ServerUUID()}
		e.status.CleanupError = ""
		e.signal()
	}
	e.mu.Unlock()
	if err != nil {
		return e.failed(err, candidate)
	}
	if e.afterCommit != nil {
		e.afterCommit()
	}
	e.startPrewarm()
	return nil
}

func (e *Endpoint) retire() error {
	if e.retired {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), e.shutdown)
	defer cancel()
	if err := e.child.WaitDisconnected(ctx); err != nil {
		return err
	}
	if err := e.child.Close(); err != nil {
		return err
	}
	e.retired = true
	return nil
}
func (e *Endpoint) failed(err error, candidate Child) error {
	cleanup := e.cleanup([]Child{candidate})
	e.mu.Lock()
	e.status.State = "failed"
	e.signal()
	e.mu.Unlock()
	return failure("unusable", "live_replace", errors.Join(err, cleanup))
}
func (e *Endpoint) Close() error {
	_ = e.lock(context.Background())
	defer func() { <-e.gate }()
	e.mu.Lock()
	if e.status.State == "closed" {
		e.mu.Unlock()
		pending := e.pending
		e.pending = nil
		_ = e.cleanup(pending)
		return e.closeErr
	}
	e.status.State = "closed"
	e.signal()
	e.listener.Close()
	for c := range e.clients {
		c.cancel()
		c.client.Close()
		if c.upstream != nil {
			c.upstream.Close()
		}
	}
	e.mu.Unlock()
	standby := e.stopPrewarm()
	<-e.accepted
	done := make(chan struct{})
	go func() { e.workers.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(e.shutdown):
		e.closeErr = fmt.Errorf("live relay cleanup timed out")
	}
	pending := e.pending
	e.pending = nil
	e.closeErr = errors.Join(e.closeErr, e.cleanup(append(pending, e.child, standby)))
	return e.closeErr
}

// FinalCleanup retains and retries unresolved owned children at host shutdown.
// The public Close result remains stable even if later cleanup succeeds.
func (e *Endpoint) FinalCleanup() error {
	first := e.Close()
	_ = e.lock(context.Background())
	defer func() { <-e.gate }()
	pending := e.pending
	e.pending = nil
	return errors.Join(first, e.cleanup(pending))
}
