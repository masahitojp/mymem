package mymem

import (
	"context"
	"errors"
	"github.com/masahitojp/mymem/internal/disposal"
	"sync"

	"github.com/masahitojp/mymem/internal/forklimit"
	"github.com/masahitojp/mymem/internal/host"
	"github.com/masahitojp/mymem/internal/serveropt"
	stored "github.com/masahitojp/mymem/internal/snapshot"
	"github.com/masahitojp/mymem/internal/timing"
)

// SnapshotOptions configures cold snapshot creation.
type SnapshotOptions struct {
	// Rollback lets a consuming Snapshot retire open client sessions and roll
	// back pending ordinary transactions, preserving only committed rows.
	// It cannot be combined with KeepDatabase.
	// Both default and Rollback consuming snapshots require one free
	// administrator connection slot (MySQL 1040 maps to ErrCapacity) and reject
	// prepared XA transactions with ErrTransactionActive without consuming the
	// source. Default Snapshot retains ErrBusy precedence while clients are
	// connected; Rollback implicitly terminates active client sessions once
	// preflight succeeds.
	Rollback bool
	// KeepDatabase keeps the source Database open after a successful Snapshot.
	// Idle connections stay connected to the same sessions, including their
	// CONNECTION_ID() and session variables. The Snapshot holds only committed
	// state; later source changes are not visible to Forks, and Fork changes are
	// not visible to the source. In-flight handshakes, commands and connection
	// cleanup are waited for (bounded by ctx). An open transaction, including a
	// prepared XA transaction left by a disconnected client, is rejected with
	// ErrTransactionActive, and a session holding LOCK TABLES ... WRITE with
	// ErrBusy; LOCK TABLES READ and HANDLER are allowed and kept.
	// KeepDatabase returns ErrBusy if the event scheduler is enabled or a
	// previously scheduled job is still running. Retry after all jobs finish.
	// New commands wait during capture. Once the filesystem cut starts, it
	// runs to completion. The host resumes commands locally on success or
	// failure, even if the control connection is lost.
	// Forks from either snapshot mode start with empty MEMORY tables and without
	// temporary tables. The source keeps its own tables.
	// The internal administrator needs unrestricted global SELECT to enumerate
	// persistent MyISAM tables. Loading their indexes flushes delayed writes
	// and can increase capture time for large indexes.
	// The capture needs one free connection slot and the default database.
	// A failed capture reports ErrUnusable if the guest itself has failed.
	KeepDatabase bool
	// MaxForks limits reserved, starting, live and cleaning-up children.
	// Zero resolves a finite memory-based default once at capture. Positive
	// values through 2147483647 override it; there is no unlimited sentinel.
	MaxForks int
	// Prewarm optionally keeps up to N pre-started standby forks warm in the
	// background so Fork() and Live.Reset() return immediately when a standby
	// is ready. Zero disables snapshot-level pre-warming. Must be in [0, MaxForks].
	Prewarm int
}

// Snapshot owns a fixed baseline with private backing. Child writes never update it.
// Do not copy.
type Snapshot struct {
	sourceUUID string
	mu         sync.RWMutex
	backing    *stored.Owned
	opts       Options
	closed     bool
	closeErr   error
	limitOnce  sync.Once
	limit      *forklimit.Pool
	prewarm    *prewarmPool
}

// Snapshot consumes the DB on success, or on failure after host acceptance,
// unless KeepDatabase is set.
// It forwards ctx unchanged: no default snapshot timeout is imposed. The existing
// sealing phase is not context-interruptible; borrowed mappings also require
// copying and validation. Precondition rejection leaves DB alive.
func (db *Database) Snapshot(ctx context.Context, opts SnapshotOptions) (*Snapshot, error) {
	o := beginLifecycle(ctx, "snapshot", db.serverUUID)
	result, err := db.snapshot(ctx, opts)
	o.end(err, nil, LiveIdentity{})
	return result, err
}

func (db *Database) snapshot(ctx context.Context, opts SnapshotOptions) (*Snapshot, error) {
	ctx, finishTiming := timing.Begin(ctx, "public_snapshot")
	defer finishTiming()
	capacity, err := forklimit.Resolve(opts.MaxForks)
	if err != nil {
		return nil, &HostError{Code: "invalid_options", Stage: "snapshot_options", Err: err}
	}
	if opts.Prewarm < 0 || opts.Prewarm > capacity {
		return nil, &HostError{Code: "invalid_options", Stage: "snapshot_options", Err: errors.New("Prewarm must be between 0 and MaxForks")}
	}
	limit, err := forklimit.New(capacity)
	if err != nil {
		return nil, err
	}
	db.mu.Lock()
	for {
		if err := db.invalidLocked(); err != nil {
			db.mu.Unlock()
			return nil, err
		}
		if db.closed || db.closing != nil || db.server == nil {
			db.mu.Unlock()
			return nil, hostError(ErrClosed, "closed", true)
		}
		if err := ctx.Err(); err != nil {
			db.mu.Unlock()
			return nil, err
		}
		if db.snapDone == nil {
			break
		}
		wait := db.snapDone
		db.mu.Unlock()
		select {
		case <-wait:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		db.mu.Lock()
	}
	if opts.KeepDatabase {
		if opts.Rollback {
			db.mu.Unlock()
			return nil, &HostError{Code: "invalid_options", Stage: "snapshot_options", Err: errors.New("Rollback cannot be combined with KeepDatabase")}
		}
		keeper, ok := db.server.(interface {
			SnapshotKeep(context.Context) (*stored.Owned, error)
		})
		if !ok {
			db.mu.Unlock()
			return nil, hostError(&host.Rejected{Code: "unsupported", Message: "database does not support KeepDatabase"}, "unsupported", false)
		}
		snapDone := make(chan struct{})
		db.snapDone = snapDone
		server := db.server
		optsCopy := db.opts
		optsCopy.ServerOptions = serveropt.Clone(optsCopy.ServerOptions)
		db.mu.Unlock()

		backing, e := keeper.SnapshotKeep(ctx)

		db.mu.Lock()
		defer func() {
			db.snapDone = nil
			close(snapDone)
			db.mu.Unlock()
		}()
		return db.finishSnapshotKeepLocked(server, optsCopy, limit, backing, opts.Prewarm, e)
	}

	snapDone := make(chan struct{})
	db.snapDone = snapDone
	server := db.server
	optsCopy := db.opts
	optsCopy.ServerOptions = serveropt.Clone(optsCopy.ServerOptions)
	db.mu.Unlock()

	backing, consumed, e := server.SnapshotHeap(ctx, opts.Rollback)
	pendingDisposal := disposal.PendingOwner(e)
	if backend, ok := server.(interface{ CaptureDebt() error }); pendingDisposal != nil && ok && backend.CaptureDebt() != nil {
		pendingDisposal = nil
	}

	db.mu.Lock()
	defer func() {
		db.snapDone = nil
		close(snapDone)
		db.mu.Unlock()
	}()
	if consumed {
		db.closed = true
		// Keep cleanup dependencies separate from the capture operation error.
		db.closeErr = hostError(disposal.CleanupAfter(e, func() error { return nil }), "close", true)
		e = errors.Join(e, db.closeErr)
	}
	if e == nil && backing == nil {
		e = errors.New("missing verified snapshot backing")
	}
	if e != nil {
		cleanup := backing.Close()
		e = errors.Join(e, cleanup)
		if cleanup != nil {
			db.captureDebt = errors.Join(db.captureDebt, cleanup)
			if db.lease != nil {
				db.lease.Settle(cleanup)
			}
			if consumed {
				db.closeErr = hostError(errors.Join(db.closeErr, cleanup), "close", true)
			}
		}
		if consumed {
			if db.lease != nil && pendingDisposal != nil && db.captureDebt == nil {
				db.lease.TrackPendingDisposal(e, pendingDisposal)
			} else {
				db.settleFork(e, cleanup == nil && db.disposalComplete())
			}
		}
		// Rollback can overlap a still-running external command. Preserve
		// its timeout even when abort has already consumed the source.
		if cause := server.Failure(); errors.Is(cause, ErrQueryTimeout) {
			db.failure = &HostError{Code: "unusable", Closed: true, Err: errors.Join(ErrUnusable, cause)}
			return nil, &HostError{Code: "unusable", Closed: true, Err: errors.Join(db.failure, e)}
		}
		var rejected *host.Rejected
		if !consumed && cleanup == nil && errors.As(e, &rejected) && rejected.Code == "busy" {
			e = snapshotBusyError{cause: e}
		}
		return nil, hostError(e, "snapshot_failed", consumed)
	}
	if consumed {
		db.settleFork(db.closeErr, db.disposalComplete())
	}
	snap := &Snapshot{sourceUUID: db.serverUUID, opts: optsCopy, backing: backing, limit: limit}
	if opts.Prewarm > 0 {
		snap.prewarm = newPrewarmPool(snap, opts.Prewarm)
	}
	return snap, nil
}

// snapshotBusyError gives recovery guidance while preserving the host rejection.
type snapshotBusyError struct{ cause error }

func (e snapshotBusyError) Error() string {
	return "Snapshot was not created. The source database is still usable. " +
		"Wait for active SQL to finish or pending connections to open. " +
		"If results are unread, read them to completion or close the rows before retrying."
}

func (e snapshotBusyError) Unwrap() error { return e.cause }

// finishSnapshotKeepLocked requires db.mu. An unusable guest is reported on the
// failing capture itself.
func (db *Database) finishSnapshotKeepLocked(server backend, opts Options, limit *forklimit.Pool, backing *stored.Owned, prewarm int, e error) (*Snapshot, error) {
	if e == nil && backing == nil {
		e = errors.New("missing verified snapshot backing")
	}
	if e != nil {
		cleanup := backing.Close()
		if cleanup != nil {
			e = errors.Join(e, cleanup)
			db.captureDebt = errors.Join(db.captureDebt, cleanup)
		}
		if cause := server.Failure(); cause != nil {
			return nil, &HostError{Code: "unusable", Closed: true, Err: errors.Join(ErrUnusable, e, cause)}
		}
		return nil, hostError(e, "snapshot_failed", false)
	}
	snap := &Snapshot{sourceUUID: db.serverUUID, opts: opts, backing: backing, limit: limit}
	if prewarm > 0 {
		snap.prewarm = newPrewarmPool(snap, prewarm)
	}
	return snap, nil
}

// MaxForks returns this baseline's immutable resolved limit. The automatic
// default is a memory heuristic, not a CPU/latency optimum or OOM guarantee.
func (s *Snapshot) MaxForks() int { return s.forkLimit().MaxForks() }

func (s *Snapshot) forkLimit() *forklimit.Pool {
	s.limitOnce.Do(func() {
		// Private controlled test owners can construct a baseline directly.
		if s.limit == nil {
			n, _ := forklimit.Resolve(0)
			s.limit, _ = forklimit.New(n)
		}
	})
	return s.limit
}

// Fork inherits the original DB options. Multiple startups can run concurrently.
// The read lock pins owned files through startup; a waiting Close blocks new
// readers and removes those files only after all admitted startups finish.
func (s *Snapshot) Fork(ctx context.Context) (*Database, error) {
	o := beginLifecycle(ctx, "fork", s.sourceUUID)
	result, err := s.fork(ctx)
	o.end(err, result, LiveIdentity{})
	return result, err
}

func (s *Snapshot) fork(ctx context.Context) (*Database, error) {
	ctx, finishTiming := timing.Begin(ctx, "fork")
	defer finishTiming()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if db := s.prewarm.take(); db != nil {
		s.mu.RLock()
		closed := s.closed || s.backing == nil
		s.mu.RUnlock()
		if closed {
			_ = db.Close()
			return nil, hostError(ErrClosed, "closed", true)
		}
		return db, nil
	}
	lease, err := s.forkLimit().Acquire(ctx)
	if err != nil {
		return nil, forkAdmissionError(s.forkLimit().Describe(err))
	}
	return s.forkReserved(ctx, lease)
}

func (s *Snapshot) forkReserved(ctx context.Context, lease *forklimit.Lease) (*Database, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.backing == nil {
		lease.Cancel()
		return nil, hostError(ErrClosed, "closed", true)
	}
	if err := lease.Activate(); err != nil {
		lease.Cancel()
		return nil, forkAdmissionError(s.forkLimit().Describe(err))
	}
	timing.Mark(ctx, "snapshot_handle_ready")
	db, err := startLeased(ctx, s.opts, s.backing, lease)
	timing.Mark(ctx, "startup_returned")
	return db, err
}

// Close releases owned backing after admitted startups.
// Successfully started children remain usable after Close.
func (s *Snapshot) Close() error {
	s.prewarm.close()
	s.forkLimit().Close()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return s.closeErr
	}
	s.closed = true
	s.closeErr = s.backing.Close()
	return s.closeErr
}

func forkAdmissionError(err error) error {
	code, stage, closed := "pool_timeout", "fork_wait", false
	switch {
	case errors.Is(err, forklimit.ErrCleanup):
		code, stage = "unusable", "fork_admission"
	case errors.Is(err, forklimit.ErrClosed):
		code, closed = "closed", true
	case errors.Is(err, forklimit.ErrFull):
		code = "busy"
	case errors.Is(err, forklimit.ErrLease):
		code, stage = "invalid_options", "fork_options"
	}
	return &HostError{Code: code, Stage: stage, Closed: closed, Err: err}
}
