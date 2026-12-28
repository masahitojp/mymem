package generatedgo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/masahitojp/mymem/internal/host"
	"github.com/masahitojp/mymem/internal/snapshot"
)

// SnapshotKeep closes admission before reserving the control session. The
// guest gate then covers commands on connections already handed to mysqld.
func (s *mysql84Service) SnapshotKeep(ctx context.Context) (*snapshot.Owned, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	if err := s.failure; err != nil {
		s.mu.Unlock()
		return nil, err
	}
	if s.closed || s.capturing {
		s.mu.Unlock()
		return nil, &host.Rejected{Code: "busy", Message: "mysql84 service unavailable for capture"}
	}
	s.capturing = true
	s.keepDone = make(chan struct{})
	hooks := s.snapshotHooks
	s.signalActiveLocked()
	defer func() {
		s.mu.Lock()
		close(s.keepDone)
		s.keepDone = nil
		s.capturing = false
		s.signalActiveLocked()
		s.mu.Unlock()
	}()
	for s.registering > 0 {
		changed := s.disconnectChange
		s.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-s.failed:
			return nil, s.Failure()
		case <-changed:
		}
		s.mu.Lock()
	}
	s.mu.Unlock()

	pool, err := s.openInternalDB(5*time.Second, 10*time.Second)
	if err != nil {
		return nil, err
	}
	defer pool.Close()
	pool.SetMaxIdleConns(0)
	admin, err := keepControlConn(ctx, pool)
	if err != nil {
		return nil, err
	}
	defer admin.Close()
	var id uint32
	if err := admin.QueryRowContext(ctx, "SELECT CONNECTION_ID()").Scan(&id); err != nil {
		return nil, err
	}
	if err := s.pauseForKeep(ctx, int32(id)); err != nil {
		return nil, err
	}
	// Resume is synchronous and requires no working SQL connection.
	defer s.bridge.Commands.Resume()

	var scheduler string
	if err := admin.QueryRowContext(ctx, "SELECT @@GLOBAL.event_scheduler").Scan(&scheduler); err != nil {
		return nil, err
	}
	if !strings.EqualFold(scheduler, "OFF") {
		return nil, &host.Rejected{Code: "busy", Message: "event_scheduler must be OFF during snapshot"}
	}
	if err := checkNoPreparedXA(ctx, admin); err != nil {
		return nil, err
	}
	if err := flushMyISAMIndexes(ctx, admin); err != nil {
		return nil, fmt.Errorf("prepare MyISAM indexes for snapshot: %w", err)
	}
	// FTWRL would interfere with READ locks and open HANDLER cursors.
	if _, err := admin.ExecContext(ctx, "FLUSH ENGINE LOGS"); err != nil {
		return nil, fmt.Errorf("flush engine logs: %w", err)
	}
	if hooks != nil && hooks.beforeKeepCut != nil {
		if err := hooks.beforeKeepCut(admin); err != nil {
			return nil, err
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := s.Failure(); err != nil {
		return nil, err
	}
	return s.captureRoot(true)
}

// A just-closed client may still occupy the last slot during teardown.
func keepControlConn(ctx context.Context, pool *sql.DB) (*sql.Conn, error) {
	deadline := time.Now().Add(host.MySQLAdmissionWait)
	for {
		c, err := pool.Conn(ctx)
		var me *mysql.MySQLError
		if !errors.As(err, &me) || me.Number != 1040 {
			return c, err
		}
		if !time.Now().Before(deadline) {
			return nil, &host.Rejected{Code: "capacity", Message: "snapshot requires a free connection slot"}
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(5 * time.Millisecond):
		}
	}
}

func (s *mysql84Service) pauseForKeep(ctx context.Context, id int32) error {
	g := &s.bridge.Commands
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		state, err := g.Pause(ctx, id)
		if err != nil {
			return err
		}
		// A registered socket may still be queued before the login hook.
		// Let it enter the guest and retry with the same pinned admin.
		if state.Count != s.Active()+1 {
			g.Resume()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Millisecond):
			}
			continue
		}
		if state.EventWorker {
			g.Resume()
			return &host.Rejected{Code: "busy", Message: "scheduled event is still running"}
		}
		if state.WriteLock {
			g.Resume()
			return &host.Rejected{Code: "busy", Message: "session holds a WRITE table lock"}
		}
		if state.Transaction {
			g.Resume()
			return &host.Rejected{Code: "transaction_active", Message: "session has an open transaction"}
		}
		return nil
	}
}
