package mymem_test

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/masahitojp/mymem"
)

// Exercise both redo link rings past their first wrap, then restart from a
// clean snapshot. Only committed batches should survive in either child.
func TestMySQL84RedoRestart(t *testing.T) {
	if testing.Short() {
		t.Skip("MySQL E2E")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	parent, err := mymem.Start(ctx, mymem.Options{})
	check(err)
	defer parent.Close()
	pool, err := sql.Open("mysql", parent.DSN())
	check(err)
	defer pool.Close()
	_, err = pool.ExecContext(ctx, `CREATE TABLE redo_batches (
		id INT PRIMARY KEY, payload VARBINARY(4096) NOT NULL
	) ENGINE=InnoDB`)
	check(err)

	const writers, batches, rows = 4, 16, 16
	before := redoLSN(t, ctx, pool)
	writeRedoBatches(t, ctx, pool, writers, batches, rows)
	if t.Failed() {
		return
	}
	after := redoLSN(t, ctx, pool)
	// recent_written and recent_closed have 1<<20 and 1<<21 slots,
	// indexed by the low bits of the log sequence number.
	if after <= before+(1<<21) {
		t.Fatalf("insufficient redo progress: LSN %d -> %d", before, after)
	}
	check(pool.Close())
	check(parent.WaitDisconnected(ctx))
	snap, err := parent.Snapshot(ctx, mymem.SnapshotOptions{})
	check(err)
	defer snap.Close()

	for i := range 2 {
		t.Run(fmt.Sprintf("child%d", i), func(t *testing.T) {
			child, err := snap.Fork(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer child.Close()
			db, err := sql.Open("mysql", child.DSN())
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if got := redoLSN(t, ctx, db); got < after {
				t.Fatalf("LSN regressed on restart: %d -> %d", after, got)
			}
			const want = writers * batches * rows
			var total, valid int
			err = db.QueryRowContext(ctx, `SELECT COUNT(*), COUNT(CASE
				WHEN id >= 0 AND id < ? AND payload = REPEAT(CHAR(65 + MOD(id, 23)), 4096)
				THEN 1 END) FROM redo_batches`, want).Scan(&total, &valid)
			if err != nil {
				t.Fatal(err)
			}
			if total != want || valid != want {
				t.Fatalf("got %d rows, %d valid; want %d committed rows", total, valid, want)
			}
			if i == 0 {
				if _, err := db.ExecContext(ctx, "DELETE FROM redo_batches WHERE id = 0"); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func writeRedoBatches(t *testing.T, ctx context.Context, pool *sql.DB, writers, batches, rows int) {
	t.Helper()
	// Reserve distinct connections before releasing the writers together.
	conns := make([]*sql.Conn, writers)
	for i := range conns {
		conn, err := pool.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		conns[i] = conn
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i, conn := range conns {
		wg.Go(func() {
			<-start
			for batch := 0; batch <= batches; batch++ {
				// Rolled-back final batches use IDs outside the committed range.
				first := (batch*writers + i) * rows
				if err := writeRedoBatch(ctx, conn, first, rows, batch == batches); err != nil {
					t.Errorf("writer %d, batch %d: %v", i, batch, err)
					return
				}
			}
		})
	}
	close(start)
	wg.Wait()
}

func writeRedoBatch(ctx context.Context, conn *sql.Conn, first, rows int, rollback bool) error {
	values := make([]string, rows)
	for i := range values {
		id := first + i
		values[i] = fmt.Sprintf("(%d, REPEAT(CHAR(%d), 4096))", id, 65+id%23)
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "INSERT INTO redo_batches VALUES "+strings.Join(values, ",")); err != nil {
		return err
	}
	if rollback {
		return tx.Rollback()
	}
	return tx.Commit()
}

func redoLSN(t *testing.T, ctx context.Context, db *sql.DB) uint64 {
	t.Helper()
	var typ, name, status string
	if err := db.QueryRowContext(ctx, "SHOW ENGINE INNODB STATUS").Scan(&typ, &name, &status); err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile(`Log sequence number\s+([0-9]+)`).FindStringSubmatch(status)
	if match == nil {
		t.Fatal("missing log sequence number in InnoDB status")
	}
	lsn, err := strconv.ParseUint(match[1], 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	return lsn
}
