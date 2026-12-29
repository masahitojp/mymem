package mymem_test

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/masahitojp/mymem"
)

func TestQueryTimeoutIsolation(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := mymem.Start(ctx, mymem.Options{QueryTimeout: 400 * time.Millisecond})
	must(e)
	defer src.Close()
	snap, e := src.Snapshot(ctx, mymem.SnapshotOptions{KeepDatabase: true, MaxForks: 2})
	must(e)
	defer snap.Close()
	healthy := openSnapshotTestPool(t, src, false)
	defer healthy.Close()
	for _, mode := range []string{"tcp", "mem-prepared", "cancel", "batch", "slow-reader"} {
		t.Run(mode, func(t *testing.T) {
			db, err := snap.Fork(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			pool := openSnapshotTestPool(t, db, mode == "mem-prepared" || mode == "slow-reader")
			defer pool.Close()
			observer, err := pool.Conn(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer observer.Close()
			// A short client deadline is not a host timeout. Allow the server
			// to finish and wait past the deadline of the previous command.
			if mode == "tcp" {
				short, stop := context.WithTimeout(ctx, 50*time.Millisecond)
				_, err = pool.ExecContext(short, "SELECT SLEEP(0.15)")
				stop()
				if !errors.Is(err, context.DeadlineExceeded) {
					t.Fatalf("cancel: %v", err)
				}
				time.Sleep(500 * time.Millisecond)
				if err = observer.PingContext(ctx); err != nil {
					t.Fatal(err)
				}
			}
			switch mode {
			case "batch":
				cfg, e := mysql.ParseDSN(db.DSN())
				if e != nil {
					t.Fatal(e)
				}
				cfg.MultiStatements = true
				batch, e := sql.Open("mysql", cfg.FormatDSN())
				if e != nil {
					t.Fatal(e)
				}
				defer batch.Close()
				// Each statement fits in isolation, but the packet does not.
				_, err = batch.ExecContext(ctx, "SELECT SLEEP(0.3); SELECT SLEEP(0.3)")
			case "slow-reader":
				// Exceed the in-memory pipe buffer and stop consuming rows.
				rows, e := pool.QueryContext(ctx, `WITH RECURSIVE seq(n) AS (
                    SELECT 1 UNION ALL SELECT n+1 FROM seq WHERE n<500
                ) SELECT REPEAT('a', 32768) FROM seq`)
				if e != nil {
					t.Fatal(e)
				}
				defer rows.Close()
				if !rows.Next() {
					t.Fatalf("first row: %v", rows.Err())
				}
			case "mem-prepared":
				stmt, e := pool.PrepareContext(ctx, "SELECT SLEEP(?)")
				if e != nil {
					t.Fatal(e)
				}
				defer stmt.Close()
				_, err = stmt.ExecContext(ctx, 5)
			case "cancel":
				c, e := pool.Conn(ctx)
				if e != nil {
					t.Fatal(e)
				}
				defer c.Close()
				short, stop := context.WithTimeout(ctx, 150*time.Millisecond)
				_, err = c.ExecContext(short, "SELECT SLEEP(5)")
				stop()
				if !errors.Is(err, context.DeadlineExceeded) {
					t.Fatal(err)
				}
			default:
				_, err = pool.ExecContext(ctx, "SELECT SLEEP(5)")
			}
			if mode != "slow-reader" && err == nil {
				t.Fatal("slow query succeeded")
			}
			deadline := time.Now().Add(3 * time.Second)
			for db.Err() == nil && time.Now().Before(deadline) {
				time.Sleep(5 * time.Millisecond)
			}
			if !db.Closed() || !errors.Is(db.Err(), mymem.ErrQueryTimeout) || !errors.Is(db.Err(), mymem.ErrUnusable) {
				t.Fatalf("cause: %v", db.Err())
			}
			if observer.PingContext(ctx) == nil || pool.PingContext(ctx) == nil {
				t.Fatal("expired instance still accepts work")
			}
			if s, e := db.Snapshot(ctx, mymem.SnapshotOptions{KeepDatabase: true}); s != nil || !errors.Is(e, mymem.ErrQueryTimeout) {
				t.Fatalf("snapshot after expiry: %v", e)
			}
			if e := healthy.PingContext(ctx); e != nil {
				t.Fatal(e)
			}
			if e := db.Close(); e != nil || !errors.Is(db.Err(), mymem.ErrQueryTimeout) {
				t.Fatalf("close=%v cause=%v", e, db.Err())
			}
		})
	}
	a, e := snap.Fork(ctx)
	must(e)
	defer a.Close()
	b, e := snap.Fork(ctx)
	must(e)
	defer b.Close()
}

// Hold client input inside an admitted command. A concurrent snapshot must
// wake up with the timeout cause even while the driver callback is blocked.
func TestQueryTimeoutAbortsWaitingSnapshot(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	defer cancel()
	db, err := mymem.Start(ctx, mymem.Options{QueryTimeout: 500 * time.Millisecond, ServerOptions: map[string]string{"local_infile": "ON"}})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	pool := openSnapshotTestPool(t, db, true)
	defer pool.Close()
	if _, err := pool.ExecContext(ctx, "CREATE TABLE uploads(i INT)"); err != nil {
		t.Fatal(err)
	}
	entered, release := make(chan struct{}), make(chan struct{})
	mysql.RegisterReaderHandler("timeout75", func() io.Reader {
		close(entered)
		select {
		case <-release:
		case <-ctx.Done():
		}
		return strings.NewReader("1\n")
	})
	defer mysql.DeregisterReaderHandler("timeout75")
	result := make(chan error, 1)
	go func() {
		_, e := pool.ExecContext(ctx, "LOAD DATA LOCAL INFILE 'Reader::timeout75' INTO TABLE uploads")
		result <- e
	}()
	select {
	case <-entered:
	case err := <-result:
		t.Fatalf("upload ended before reader: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	snap, err := db.Snapshot(ctx, mymem.SnapshotOptions{KeepDatabase: true})
	close(release)
	if snap != nil || !errors.Is(err, mymem.ErrUnusable) || !errors.Is(err, mymem.ErrQueryTimeout) {
		t.Fatalf("capture returned %v, err=%v", snap, err)
	}
	select {
	case err := <-result:
		if err == nil {
			t.Fatal("upload succeeded after timeout")
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}
