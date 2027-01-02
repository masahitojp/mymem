package mymem

import (
	"context"
	"errors"
	"net"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/masahitojp/mymem/internal/diagnostic"
	"github.com/masahitojp/mymem/internal/disposal"
	"github.com/masahitojp/mymem/internal/host"
	endpoint "github.com/masahitojp/mymem/internal/live"
)

// Live owns a stable localhost endpoint over replaceable private Forks.
// Stop application work and close all physical SQL connections before Reset.
// Keep its parent Snapshot open until no further resets are needed. Do not copy.
type Live struct {
	sourceUUID string
	endpoint   *endpoint.Endpoint
	info       ConnectionInfo
}

// LiveIdentity pairs the generation with its serving UUID (empty unless ready).
type LiveIdentity = endpoint.Identity

// Identity samples the current state, generation and UUID together without SQL.
func (l *Live) Identity() LiveIdentity { return l.endpoint.Identity() }

// LiveStatus describes the endpoint; Generation changes only on a committed reset.
type LiveStatus = endpoint.Status

// ResetOptions bounds physical-connection draining independently of ctx.
type ResetOptions struct{ DrainTimeout time.Duration }

type liveChild struct{ *Database }

func (c liveChild) Address() string {
	i := c.ConnectionInfo()
	return net.JoinHostPort(i.Host, strconv.Itoa(i.Port))
}
func (c liveChild) Capacity() int  { return c.server.Capacity() + host.MySQLTransportHeadroom }
func (c liveChild) Failure() error { return c.Err() }

// Disposal retries are private to Live; Database.Close keeps its stored result.
func (c liveChild) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closing != nil {
		select {
		case <-c.closing.done:
		default:
			return c.closeLocked()
		}
	}
	if !c.closed {
		return c.closeLocked()
	}
	var err error
	ctx, retryCancel := context.WithTimeout(context.Background(), c.opts.ShutdownTimeout)
	err = disposal.Retry(ctx, c.closeErr)
	retryCancel()
	if err != nil {
		return hostError(err, "close", true)
	}
	if c.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), c.opts.ShutdownTimeout)
		err = c.server.Close(ctx)
		cancel()
	}
	err = hostError(errors.Join(err, c.captureDebt), "close", true)
	c.settleFork(err, c.disposalComplete())
	return err
}
func (c liveChild) WaitDisconnected(ctx context.Context) error {
	c.mu.Lock()
	closed := c.closed
	c.mu.Unlock()
	// A previous Close stopped admission. Close must still confirm disposal.
	if closed {
		return nil
	}
	return c.Database.WaitDisconnected(ctx)
}

// Live starts one child and a stable endpoint, borrowing this Snapshot.
// If creation cleanup fails, the non-nil returned Live is a closed cleanup-only
// owner; retain it and report its Close error. Its ctx governs creation only; use Close to end the endpoint lifetime.
func (s *Snapshot) Live(ctx context.Context) (*Live, error) {
	o := beginLifecycle(ctx, "live", s.sourceUUID)
	result, err := s.live(ctx)
	if o != nil {
		var id LiveIdentity
		if err == nil {
			id = result.Identity()
		}
		o.end(err, nil, id)
	}
	return result, err
}

func (s *Snapshot) live(ctx context.Context) (*Live, error) {
	s.mu.RLock()
	closed := s.closed || s.backing == nil
	s.mu.RUnlock()
	if closed {
		return nil, liveError(diagnostic.Wrap("closed", "live_precondition", ErrClosed), false)
	}
	if s.MaxForks() < 2 {
		return nil, liveError(diagnostic.Wrap("invalid_options", "live_precondition", errors.New("Live requires MaxForks >= 2; capture with an explicit limit of at least 2")), false)
	}
	factory := endpoint.Factory{
		AdmissionWait: host.MySQLAdmissionWait,
		Prewarm:       s.prewarm == nil && s.MaxForks() >= 3,
		Check: func() error {
			s.mu.RLock()
			defer s.mu.RUnlock()
			if s.closed || s.backing == nil {
				return ErrClosed
			}
			return nil
		},
		Reserve: func(ctx context.Context, recover bool) (*endpoint.Reservation, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			if db := s.prewarm.take(); db != nil {
				var claimed atomic.Bool
				return &endpoint.Reservation{
					Cancel: func() {
						if claimed.CompareAndSwap(false, true) {
							s.prewarm.putBack(db)
						}
					},
					Start: func(ctx context.Context) (endpoint.Child, error) {
						claimed.Store(true)
						if err := ctx.Err(); err != nil {
							s.prewarm.putBack(db)
							return nil, err
						}
						if err := db.Err(); err != nil {
							_ = db.Close()
							return nil, err
						}
						return liveChild{db}, nil
					},
				}, nil
			}
			lease, err := s.forkLimit().TryAcquire(recover)
			if err != nil {
				err = s.forkLimit().Describe(err)
				return nil, liveError(diagnostic.Wrap(forkAdmissionError(err).(*HostError).Code, "live_capacity", err), false)
			}
			return &endpoint.Reservation{Cancel: lease.Cancel, Start: func(ctx context.Context) (endpoint.Child, error) {
				db, err := s.forkReserved(ctx, lease)
				if err != nil {
					return endpoint.RetainStartup(err, lease, s.opts.ShutdownTimeout), err
				}
				return liveChild{db}, nil
			}}, nil
		},
	}
	e, err := endpoint.New(ctx, factory, s.opts.ShutdownTimeout)
	if err != nil {
		if e != nil {
			return &Live{endpoint: e}, liveError(err, true)
		}
		return nil, liveError(err, false)
	}
	return &Live{endpoint: e, sourceUUID: s.sourceUUID, info: s.opts.connectionInfo(e.Port())}, nil
}
func (l *Live) ConnectionInfo() ConnectionInfo { return l.info }
func (l *Live) DSN() string                    { return (&Database{info: l.info}).DSN() }
func (l *Live) Status() LiveStatus             { return l.endpoint.Status() }

// Reset installs a fresh baseline child only after all physical sessions drain.
// Idle pooled connections also block it. A busy error preserves the old data;
// a replacement failure blocks SQL until explicit successful Reset or Close.
// Cancellation after commit returns success. Cleanup can outlast ctx's deadline.
func (l *Live) Reset(ctx context.Context, opts ResetOptions) error {
	o := beginLifecycle(ctx, "reset", l.sourceUUID)
	id, err := l.reset(ctx, opts)
	o.end(err, nil, id)
	return err
}

func (l *Live) reset(ctx context.Context, opts ResetOptions) (LiveIdentity, error) {
	if opts.DrainTimeout < 0 {
		return LiveIdentity{}, liveError(diagnostic.Wrap("invalid_options", "live_precondition", errors.New("drain timeout must not be negative")), false)
	}
	drain := opts.DrainTimeout
	if drain == 0 {
		drain = 5 * time.Second
	}
	id, err := l.endpoint.ResetWithIdentity(ctx, drain)
	return id, liveError(err, l.Status().State == "closed")
}

// Close stops connections and disposes all children; repeated calls retain its result.
func (l *Live) Close() error { return liveError(l.endpoint.Close(), true) }
func liveError(err error, closed bool) error {
	if err == nil {
		return nil
	}
	code, stage := "unusable", "live_control"
	var detail *diagnostic.Error
	if errors.As(err, &detail) {
		code, stage = detail.Code, detail.Stage
	}
	return &HostError{Code: diagnostic.ControlCode(err, code), Stage: stage, Closed: closed, Err: err}
}
