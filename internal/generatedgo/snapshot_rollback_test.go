package generatedgo

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/masahitojp/mymem/internal/host"
)

func startServiceForSnapshotTest(t *testing.T) *mysql84Service {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	raw, err := StartMySQL84(ctx, nil, 0, io.Discard, host.StartOptions{})
	if err != nil {
		t.Fatal(err)
	}
	svc := raw.(*mysql84Service)
	t.Cleanup(func() {
		closeCtx, closeCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer closeCancel()
		_ = svc.Close(closeCtx)
	})
	return svc
}

func TestSnapshotRejectsRegistrationInProgress(t *testing.T) {
	if testing.Short() {
		t.Skip("requires live MySQL 8.4 guest")
	}
	svc := startServiceForSnapshotTest(t)
	entered := make(chan struct{})
	release := make(chan struct{})
	svc.mu.Lock()
	svc.snapshotHooks = &snapshotTestHooks{
		onAdmitBeforeEnqueue: func() {
			close(entered)
			<-release
		},
	}
	svc.mu.Unlock()

	dialDone := make(chan error, 1)
	go func() {
		conn, err := svc.DialContext(t.Context())
		if err == nil {
			_ = conn.Close()
		}
		dialDone <- err
	}()
	<-entered

	for _, rollback := range []bool{false, true} {
		_, consumed, err := svc.SnapshotHeap(t.Context(), rollback)
		var rej *host.Rejected
		if consumed || !errors.As(err, &rej) || rej.Code != "busy" {
			t.Fatalf("rollback=%v: consumed=%v err=%v", rollback, consumed, err)
		}
	}

	close(release)
	if err := <-dialDone; err != nil {
		t.Fatalf("resumed dial failed: %v", err)
	}
}

func TestSnapshotCancelBeforeAndAfterCommit(t *testing.T) {
	if testing.Short() {
		t.Skip("requires live MySQL 8.4 guest")
	}

	t.Run("CancelBeforeCommitRetainsSource", func(t *testing.T) {
		svc := startServiceForSnapshotTest(t)
		ctx, cancel := context.WithCancel(t.Context())
		svc.mu.Lock()
		svc.snapshotHooks = &snapshotTestHooks{
			beforeCommit: func(context.Context, *sql.Conn) error {
				cancel()
				return nil
			},
		}
		svc.mu.Unlock()

		_, consumed, err := svc.SnapshotHeap(ctx, true)
		if consumed || !errors.Is(err, context.Canceled) {
			t.Fatalf("want retained context.Canceled, got consumed=%v err=%v", consumed, err)
		}
		if svc.DisposalComplete() || svc.Failure() != nil {
			t.Fatalf("source unexpectedly closed/failed: disposed=%v failure=%v", svc.DisposalComplete(), svc.Failure())
		}
		// Admission must be reopened.
		conn, err := svc.DialContext(t.Context())
		if err != nil {
			t.Fatalf("dial after preflight cancel failed: %v", err)
		}
		_ = conn.Close()
	})

	t.Run("CancelAfterKillConsumesAndDisposes", func(t *testing.T) {
		svc := startServiceForSnapshotTest(t)
		clientDB, err := svc.openInternalDB(5*time.Second, 5*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		defer clientDB.Close()
		// Open an external tracked session via DialContext.
		rawConn, err := svc.DialContext(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		defer rawConn.Close()
		// Read greeting bytes so mysqld has accepted and created the thread.
		buf := make([]byte, 64)
		_ = rawConn.SetReadDeadline(time.Now().Add(5 * time.Second))
		if _, err := rawConn.Read(buf); err != nil {
			t.Fatal(err)
		}

		ctx, cancel := context.WithCancel(t.Context())
		svc.mu.Lock()
		svc.snapshotHooks = &snapshotTestHooks{
			afterKill: func(context.Context, *sql.Conn, int64) error {
				cancel()
				return nil
			},
		}
		svc.mu.Unlock()

		_, consumed, err := svc.SnapshotHeap(ctx, true)
		if !consumed || err == nil {
			t.Fatalf("want consumed error after kill cancel, got consumed=%v err=%v", consumed, err)
		}
		if !svc.DisposalComplete() {
			t.Fatal("expected forced bounded shutdown to dispose guest")
		}
	})
}

func TestSnapshotUncertainPreflightCleanupDisposes(t *testing.T) {
	if testing.Short() {
		t.Skip("requires live MySQL 8.4 guest")
	}
	svc := startServiceForSnapshotTest(t)
	// Create a detached prepared XA so preflight refuses after acquiring FTWRL.
	db, err := svc.openInternalDB(5*time.Second, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		"CREATE TABLE t_uncertain(id INT PRIMARY KEY) ENGINE=InnoDB",
		"XA START 'x_uncertain'",
		"INSERT INTO t_uncertain VALUES (1)",
		"XA END 'x_uncertain'",
		"XA PREPARE 'x_uncertain'",
	} {
		if _, err := db.ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
	}
	_ = db.Close()

	svc.mu.Lock()
	svc.snapshotHooks = &snapshotTestHooks{
		onPreflightUnlock: func(*sql.Conn) error { return errors.New("injected unlock failure") },
		onPreflightClose:  func(*sql.Conn) error { return errors.New("injected close failure") },
	}
	svc.mu.Unlock()

	_, consumed, err := svc.SnapshotHeap(t.Context(), false)
	if !consumed || err == nil {
		t.Fatalf("expected invalidation & disposal when both unlock and close fail: consumed=%v err=%v", consumed, err)
	}
	if !svc.DisposalComplete() {
		t.Fatal("expected guest to be disposed after uncertain preflight cleanup")
	}
}
