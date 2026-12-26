package mymem_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/masahitojp/mymem"
)

func TestMySQL84ConsumingSnapshotMatrix(t *testing.T) {
	if testing.Short() {
		t.Skip("requires live MySQL 8.4 guest")
	}
	for _, inMem := range []bool{false, true} {
		name := "TCP"
		if inMem {
			name = "DialContext"
		}
		t.Run(name, func(t *testing.T) {
			testConsumingSnapshotMatrix(t, inMem)
		})
	}
	t.Run("AdminSlotFull", testConsumingSnapshotAdminSlotFull)
	t.Run("EventSchedulerActive", testConsumingSnapshotEventSchedulerActive)
	t.Run("RevokedProcessRetainsSource", testConsumingSnapshotRevokedProcess)
	t.Run("RevokedShutdownRetainsSource", testConsumingSnapshotRevokedShutdown)
	t.Run("RevokedSystemUserRetainsSource", testConsumingSnapshotRevokedSystemUser)
	t.Run("UserNamedEventSchedulerRetired", testConsumingSnapshotUserNamedEventScheduler)
}

func openSnapshotTestPool(t *testing.T, db *mymem.Database, inMem bool) *sql.DB {
	t.Helper()
	cfg, err := mysql.ParseDSN(db.DSN())
	if err != nil {
		t.Fatal(err)
	}
	cfg.Timeout = 5 * time.Second
	cfg.ReadTimeout = 5 * time.Second
	if inMem {
		cfg.DialFunc = db.DialContext
	}
	connector, err := mysql.NewConnector(cfg)
	if err != nil {
		t.Fatal(err)
	}
	p := sql.OpenDB(connector)
	p.SetMaxIdleConns(0)
	return p
}

func verifyForkCommittedOnly(t *testing.T, ctx context.Context, snap *mymem.Snapshot, want string) {
	t.Helper()
	child, err := snap.Fork(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer child.Close()
	p := openSnapshotTestPool(t, child, false)
	defer p.Close()
	var got string
	if err := p.QueryRowContext(ctx, "SELECT COALESCE(GROUP_CONCAT(id ORDER BY id), '') FROM t").Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("restored rows = %q, want %q", got, want)
	}
	rows, err := p.QueryContext(ctx, "XA RECOVER")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	if rows.Next() {
		t.Fatal("unexpected prepared XA in restored fork")
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}

func testConsumingSnapshotMatrix(t *testing.T, inMem bool) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	// 1. Connected idle client + Rollback consumes and preserves committed rows.
	t.Run("IdleClientAndRollback", func(t *testing.T) {
		db, err := mymem.Start(ctx, mymem.Options{})
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		p := openSnapshotTestPool(t, db, inMem)
		defer p.Close()
		c, err := p.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		if _, err := c.ExecContext(ctx, "CREATE TABLE t(id INT PRIMARY KEY) ENGINE=InnoDB"); err != nil {
			t.Fatal(err)
		}
		if _, err := c.ExecContext(ctx, "INSERT INTO t VALUES (1)"); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Snapshot(ctx, mymem.SnapshotOptions{}); !errors.Is(err, mymem.ErrBusy) || db.Closed() {
			t.Fatalf("default with idle client: err=%v closed=%v", err, db.Closed())
		}
		if _, err := db.Snapshot(ctx, mymem.SnapshotOptions{Rollback: true, KeepDatabase: true}); err == nil || db.Closed() {
			t.Fatalf("invalid Rollback+KeepDatabase: err=%v closed=%v", err, db.Closed())
		}
		snap, err := db.Snapshot(ctx, mymem.SnapshotOptions{Rollback: true})
		if err != nil {
			t.Fatalf("rollback with idle client: %v", err)
		}
		defer snap.Close()
		if !db.Closed() {
			t.Fatal("expected source DB to be consumed")
		}
		verifyForkCommittedOnly(t, ctx, snap, "1")
	})

	// 2. Active ordinary InnoDB transaction: default Busy, Rollback discards uncommitted write.
	t.Run("OrdinaryPendingTx", func(t *testing.T) {
		db, err := mymem.Start(ctx, mymem.Options{})
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		p := openSnapshotTestPool(t, db, inMem)
		defer p.Close()
		c, err := p.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		for _, q := range []string{
			"CREATE TABLE t(id INT PRIMARY KEY) ENGINE=InnoDB",
			"INSERT INTO t VALUES (1)",
			"BEGIN",
			"INSERT INTO t VALUES (2)",
		} {
			if _, err := c.ExecContext(ctx, q); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := db.Snapshot(ctx, mymem.SnapshotOptions{}); !errors.Is(err, mymem.ErrBusy) || db.Closed() {
			t.Fatalf("default with pending tx: err=%v closed=%v", err, db.Closed())
		}
		snap, err := db.Snapshot(ctx, mymem.SnapshotOptions{Rollback: true})
		if err != nil {
			t.Fatalf("rollback with pending tx: %v", err)
		}
		defer snap.Close()
		if !db.Closed() {
			t.Fatal("expected source DB to be consumed")
		}
		verifyForkCommittedOnly(t, ctx, snap, "1")
	})

	// 3. Prepared XA (active client -> default Busy / Rollback TransactionActive;
	//    idle detached -> both TransactionActive; after XA ROLLBACK -> default consumes).
	t.Run("PreparedXA", func(t *testing.T) {
		db, err := mymem.Start(ctx, mymem.Options{})
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		p := openSnapshotTestPool(t, db, inMem)
		defer p.Close()
		c, err := p.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, q := range []string{
			"CREATE TABLE t(id INT PRIMARY KEY) ENGINE=InnoDB",
			"INSERT INTO t VALUES (1)",
			"XA START 'x73'",
			"INSERT INTO t VALUES (2)",
			"XA END 'x73'",
			"XA PREPARE 'x73'",
		} {
			if _, err := c.ExecContext(ctx, q); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := db.Snapshot(ctx, mymem.SnapshotOptions{}); !errors.Is(err, mymem.ErrBusy) || db.Closed() {
			t.Fatalf("default with active client + prepared XA: err=%v closed=%v", err, db.Closed())
		}
		if _, err := db.Snapshot(ctx, mymem.SnapshotOptions{Rollback: true}); !errors.Is(err, mymem.ErrTransactionActive) || db.Closed() {
			t.Fatalf("rollback with active client + prepared XA: err=%v closed=%v", err, db.Closed())
		}
		// Close client; detached prepared XA remains.
		if err := c.Close(); err != nil {
			t.Fatal(err)
		}
		if err := p.Close(); err != nil {
			t.Fatal(err)
		}
		if err := db.WaitDisconnected(ctx); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Snapshot(ctx, mymem.SnapshotOptions{}); !errors.Is(err, mymem.ErrTransactionActive) || db.Closed() {
			t.Fatalf("default with detached prepared XA: err=%v closed=%v", err, db.Closed())
		}
		if _, err := db.Snapshot(ctx, mymem.SnapshotOptions{Rollback: true}); !errors.Is(err, mymem.ErrTransactionActive) || db.Closed() {
			t.Fatalf("rollback with detached prepared XA: err=%v closed=%v", err, db.Closed())
		}
		// Coordinator resolves XA, disconnects, and default Snapshot succeeds.
		p2 := openSnapshotTestPool(t, db, inMem)
		if _, err := p2.ExecContext(ctx, "XA ROLLBACK 'x73'"); err != nil {
			t.Fatal(err)
		}
		if err := p2.Close(); err != nil {
			t.Fatal(err)
		}
		if err := db.WaitDisconnected(ctx); err != nil {
			t.Fatal(err)
		}
		snap, err := db.Snapshot(ctx, mymem.SnapshotOptions{})
		if err != nil {
			t.Fatalf("default after XA rollback: %v", err)
		}
		defer snap.Close()
		if !db.Closed() {
			t.Fatal("expected source DB to be consumed")
		}
		verifyForkCommittedOnly(t, ctx, snap, "1")
	})
}

func testConsumingSnapshotAdminSlotFull(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	db, err := mymem.Start(ctx, mymem.Options{ServerOptions: map[string]string{"max_connections": "1"}})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	p := openSnapshotTestPool(t, db, false)
	defer p.Close()
	a, err := p.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := p.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if _, err := db.Snapshot(ctx, mymem.SnapshotOptions{Rollback: true}); !errors.Is(err, mymem.ErrCapacity) || db.Closed() {
		t.Fatalf("rollback with full admin slot: err=%v closed=%v", err, db.Closed())
	}
	var one int
	if err := a.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil || one != 1 {
		t.Fatalf("source not usable after capacity refusal: %d %v", one, err)
	}
}

func testConsumingSnapshotEventSchedulerActive(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	db, err := mymem.Start(ctx, mymem.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	p := openSnapshotTestPool(t, db, false)
	if _, err := p.ExecContext(ctx, "SET GLOBAL event_scheduler = ON"); err != nil {
		t.Fatal(err)
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	if err := db.WaitDisconnected(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Snapshot(ctx, mymem.SnapshotOptions{}); !errors.Is(err, mymem.ErrBusy) || db.Closed() {
		t.Fatalf("default with event_scheduler=ON: err=%v closed=%v", err, db.Closed())
	}
	if _, err := db.Snapshot(ctx, mymem.SnapshotOptions{Rollback: true}); !errors.Is(err, mymem.ErrBusy) || db.Closed() {
		t.Fatalf("rollback with event_scheduler=ON: err=%v closed=%v", err, db.Closed())
	}
	p2 := openSnapshotTestPool(t, db, false)
	defer p2.Close()
	if _, err := p2.ExecContext(ctx, "SET GLOBAL event_scheduler = OFF"); err != nil {
		t.Fatal(err)
	}
}

func testConsumingSnapshotRevokedProcess(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	db, err := mymem.Start(ctx, mymem.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rootPool := openSnapshotTestPool(t, db, false)
	defer rootPool.Close()
	for _, q := range []string{
		"CREATE USER 'other'@'%' IDENTIFIED BY ''",
		"GRANT ALL PRIVILEGES ON test.* TO 'other'@'%'",
		"REVOKE PROCESS ON *.* FROM 'root'@'127.0.0.1'",
	} {
		if _, err := rootPool.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	cfg, err := mysql.ParseDSN(db.DSN())
	if err != nil {
		t.Fatal(err)
	}
	cfg.User = "other"
	cfg.Timeout = 5 * time.Second
	cfg.ReadTimeout = 5 * time.Second
	otherConn, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	defer otherConn.Close()
	c, err := otherConn.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	if _, err := db.Snapshot(ctx, mymem.SnapshotOptions{Rollback: true}); err == nil || db.Closed() {
		t.Fatalf("expected non-consuming failure without PROCESS privilege: err=%v closed=%v", err, db.Closed())
	}
	var one int
	if err := c.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil || one != 1 {
		t.Fatalf("source not usable after PROCESS privilege refusal: %d %v", one, err)
	}
}

func testConsumingSnapshotRevokedShutdown(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	db, err := mymem.Start(ctx, mymem.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rootPool := openSnapshotTestPool(t, db, false)
	if _, err := rootPool.ExecContext(ctx, "REVOKE SHUTDOWN ON *.* FROM 'root'@'127.0.0.1'"); err != nil {
		t.Fatal(err)
	}
	if err := rootPool.Close(); err != nil {
		t.Fatal(err)
	}
	if err := db.WaitDisconnected(ctx); err != nil {
		t.Fatal(err)
	}
	for _, rb := range []bool{false, true} {
		if _, err := db.Snapshot(ctx, mymem.SnapshotOptions{Rollback: rb}); err == nil || db.Closed() {
			t.Fatalf("rollback=%v: expected non-consuming failure without SHUTDOWN privilege: err=%v closed=%v", rb, err, db.Closed())
		}
	}
	checkPool := openSnapshotTestPool(t, db, false)
	defer checkPool.Close()
	var one int
	if err := checkPool.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil || one != 1 {
		t.Fatalf("source not usable after SHUTDOWN privilege refusal: %d %v", one, err)
	}
}

func testConsumingSnapshotRevokedSystemUser(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	db, err := mymem.Start(ctx, mymem.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rootPool := openSnapshotTestPool(t, db, false)
	defer rootPool.Close()
	for _, q := range []string{
		"CREATE USER 'sysop'@'%' IDENTIFIED BY ''",
		"GRANT ALL PRIVILEGES ON test.* TO 'sysop'@'%'",
		"GRANT SYSTEM_USER ON *.* TO 'sysop'@'%'",
		"REVOKE SYSTEM_USER ON *.* FROM 'root'@'127.0.0.1'",
	} {
		if _, err := rootPool.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	cfg, err := mysql.ParseDSN(db.DSN())
	if err != nil {
		t.Fatal(err)
	}
	cfg.User = "sysop"
	cfg.Timeout = 5 * time.Second
	cfg.ReadTimeout = 5 * time.Second
	sysPool, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	defer sysPool.Close()
	c, err := sysPool.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	if _, err := db.Snapshot(ctx, mymem.SnapshotOptions{Rollback: true}); err == nil || db.Closed() {
		t.Fatalf("expected non-consuming failure without SYSTEM_USER privilege: err=%v closed=%v", err, db.Closed())
	}
	var one int
	if err := c.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil || one != 1 {
		t.Fatalf("source not usable after SYSTEM_USER privilege refusal: %d %v", one, err)
	}
}

func testConsumingSnapshotUserNamedEventScheduler(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	db, err := mymem.Start(ctx, mymem.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rootPool := openSnapshotTestPool(t, db, false)
	defer rootPool.Close()
	for _, q := range []string{
		"CREATE TABLE t(id INT PRIMARY KEY) ENGINE=InnoDB",
		"INSERT INTO t VALUES (1)",
		"CREATE USER 'event_scheduler'@'%' IDENTIFIED BY ''",
		"GRANT ALL PRIVILEGES ON test.* TO 'event_scheduler'@'%'",
	} {
		if _, err := rootPool.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	cfg, err := mysql.ParseDSN(db.DSN())
	if err != nil {
		t.Fatal(err)
	}
	cfg.User = "event_scheduler"
	cfg.Timeout = 5 * time.Second
	cfg.ReadTimeout = 5 * time.Second
	esPool, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	defer esPool.Close()
	c, err := esPool.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	for _, q := range []string{"BEGIN", "INSERT INTO t VALUES (2)"} {
		if _, err := c.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	snap, err := db.Snapshot(ctx, mymem.SnapshotOptions{Rollback: true})
	if err != nil {
		t.Fatalf("rollback with user named event_scheduler: %v", err)
	}
	defer snap.Close()
	if !db.Closed() {
		t.Fatal("expected source DB to be consumed")
	}
	verifyForkCommittedOnly(t, ctx, snap, "1")
}

// BenchmarkMySQL84Snapshot measures clean shutdown and capture, not startup or
// disconnect. Also report time through the first read to catch deferred work.
func BenchmarkMySQL84Snapshot(b *testing.B) {
	ctx := b.Context()
	check := func(err error) {
		b.Helper()
		if err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	var throughRead time.Duration
	for i := 0; i < b.N; i++ {
		func() {
			src, err := mymem.Start(ctx, mymem.Options{})
			check(err)
			defer src.Close()
			seed, err := sql.Open("mysql", src.DSN())
			check(err)
			defer seed.Close()
			_, err = seed.ExecContext(ctx, "CREATE TABLE snapshot_seed (id INT PRIMARY KEY) ENGINE=InnoDB")
			check(err)
			_, err = seed.ExecContext(ctx, "INSERT INTO snapshot_seed VALUES (?)", i)
			check(err)
			check(seed.Close())
			check(src.WaitDisconnected(ctx))

			b.StartTimer()
			start := time.Now()
			snap, err := src.Snapshot(ctx, mymem.SnapshotOptions{})
			b.StopTimer()
			check(err)
			defer snap.Close()
			child, err := snap.Fork(ctx)
			check(err)
			defer child.Close()
			pool, err := sql.Open("mysql", child.DSN())
			check(err)
			defer pool.Close()
			var got int
			check(pool.QueryRowContext(ctx, "SELECT id FROM snapshot_seed").Scan(&got))
			throughRead += time.Since(start)
			if got != i {
				b.Fatalf("restored id = %d, want %d", got, i)
			}
		}()
	}
	b.ReportMetric(float64(throughRead)/float64(b.N)/1e6, "through-read-ms/op")
}
