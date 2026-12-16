package mymem_test

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/masahitojp/mymem"
)

func TestMySQL84EndToEndSnapshotForkLive(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping MySQL 8.4 E2E in -short mode")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	db, err := mymem.Start(ctx, mymem.Options{
		SQLMode: mymem.SQLMode("STRICT_TRANS_TABLES,NO_ENGINE_SUBSTITUTION"),
	})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	sqlDB, err := sql.Open("mysql", db.DSN())
	if err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	// VERSION() intentionally omits MySQL's fourth (security update) component.
	var version, fullVersion string
	if err := sqlDB.QueryRowContext(ctx, "SELECT VERSION(), VERSION_WITH_UPDATE()").Scan(&version, &fullVersion); err != nil {
		_ = sqlDB.Close()
		_ = db.Close()
		t.Fatal(err)
	}
	if version != "8.4.13" || fullVersion != "8.4.13.1" {
		_ = sqlDB.Close()
		_ = db.Close()
		t.Fatalf("VERSION()=%q, VERSION_WITH_UPDATE()=%q, want 8.4.13 and 8.4.13.1", version, fullVersion)
	}
	for _, stmt := range []string{
		"CREATE TABLE items (id INT PRIMARY KEY, label VARCHAR(64) NOT NULL) ENGINE=InnoDB",
		"INSERT INTO items VALUES (1, 'seed')",
	} {
		if _, err := sqlDB.ExecContext(ctx, stmt); err != nil {
			_ = sqlDB.Close()
			_ = db.Close()
			t.Fatal(err)
		}
	}
	if err := sqlDB.Close(); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	if err := db.WaitDisconnected(ctx); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}

	snap, err := db.Snapshot(ctx, mymem.SnapshotOptions{MaxForks: 4})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	defer snap.Close()

	live, err := snap.Live(ctx)
	if err != nil {
		t.Fatalf("Live: %v", err)
	}
	defer live.Close()

	port := live.ConnectionInfo().Port
	c, err := sql.Open("mysql", live.DSN())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.ExecContext(ctx, "INSERT INTO items VALUES (2, 'dirty')"); err != nil {
		_ = c.Close()
		t.Fatal(err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if err := live.Reset(ctx, mymem.ResetOptions{DrainTimeout: 5 * time.Second}); err != nil {
		t.Fatalf("Live.Reset: %v", err)
	}
	if live.ConnectionInfo().Port != port {
		t.Fatalf("port changed: %d -> %d", port, live.ConnectionInfo().Port)
	}
	c2, err := sql.Open("mysql", live.DSN())
	if err != nil {
		t.Fatal(err)
	}
	defer c2.Close()
	var cnt int
	if err := c2.QueryRowContext(ctx, "SELECT COUNT(*) FROM items").Scan(&cnt); err != nil {
		t.Fatal(err)
	}
	if cnt != 1 {
		t.Fatalf("post-reset count=%d, want 1", cnt)
	}
}

func TestMySQL84NativeWireTrackingAndInMemDial(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping MySQL 8.4 E2E in -short mode")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	db, err := mymem.Start(ctx, mymem.Options{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer db.Close()

	// 1. External TCP connection via DSN must be tracked by WaitDisconnected and Snapshot Busy checks.
	tcpDB, err := sql.Open("mysql", db.DSN())
	if err != nil {
		t.Fatal(err)
	}
	tcpConn, err := tcpDB.Conn(ctx)
	if err != nil {
		_ = tcpDB.Close()
		t.Fatalf("tcpDB.Conn: %v", err)
	}
	var one int
	if err := tcpConn.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil || one != 1 {
		_ = tcpConn.Close()
		_ = tcpDB.Close()
		t.Fatalf("SELECT 1 over TCP: val=%d err=%v", one, err)
	}

	shortCtx, shortCancel := context.WithTimeout(ctx, 100*time.Millisecond)
	waitErr := db.WaitDisconnected(shortCtx)
	shortCancel()
	if !errors.Is(waitErr, context.DeadlineExceeded) {
		_ = tcpConn.Close()
		_ = tcpDB.Close()
		t.Fatalf("WaitDisconnected with active external TCP conn: got %v, want DeadlineExceeded", waitErr)
	}
	if _, snapErr := db.Snapshot(ctx, mymem.SnapshotOptions{MaxForks: 2}); !errors.Is(snapErr, mymem.ErrBusy) {
		_ = tcpConn.Close()
		_ = tcpDB.Close()
		t.Fatalf("Snapshot with active external TCP conn: got %v, want ErrBusy", snapErr)
	}

	if err := tcpConn.Close(); err != nil {
		_ = tcpDB.Close()
		t.Fatal(err)
	}
	if err := tcpDB.Close(); err != nil {
		t.Fatal(err)
	}
	if err := db.WaitDisconnected(ctx); err != nil {
		t.Fatalf("WaitDisconnected after closing external TCP conn: %v", err)
	}

	// 2. DialContext must return an in-memory net.Conn (zero OS TCP sockets) that talks full MySQL 8.4 wire.
	info := db.ConnectionInfo()
	endpoint := net.JoinHostPort(info.Host, strconv.Itoa(info.Port))
	dialNet := "mymem-test-inmem"
	var sawNonTCP bool
	mysql.RegisterDialContext(dialNet, func(dctx context.Context, addr string) (net.Conn, error) {
		c, err := db.DialContext(dctx, "tcp", addr)
		if err != nil {
			return nil, err
		}
		if _, isTCP := c.(*net.TCPConn); !isTCP {
			sawNonTCP = true
		}
		return c, nil
	})
	inMemDB, err := sql.Open("mysql", "root:@"+dialNet+"("+endpoint+")/test")
	if err != nil {
		t.Fatal(err)
	}
	var answer int
	if err := inMemDB.QueryRowContext(ctx, "SELECT 42").Scan(&answer); err != nil || answer != 42 {
		_ = inMemDB.Close()
		t.Fatalf("SELECT 42 over in-memory DialContext: val=%d err=%v", answer, err)
	}
	if !sawNonTCP {
		_ = inMemDB.Close()
		t.Fatal("expected DialContext to return an in-memory net.Conn, got *net.TCPConn")
	}

	shortCtx2, shortCancel2 := context.WithTimeout(ctx, 100*time.Millisecond)
	waitErr2 := db.WaitDisconnected(shortCtx2)
	shortCancel2()
	if !errors.Is(waitErr2, context.DeadlineExceeded) {
		_ = inMemDB.Close()
		t.Fatalf("WaitDisconnected with active in-memory DialContext conn: got %v, want DeadlineExceeded", waitErr2)
	}
	if err := inMemDB.Close(); err != nil {
		t.Fatal(err)
	}
	if err := db.WaitDisconnected(ctx); err != nil {
		t.Fatalf("WaitDisconnected after closing in-memory DialContext conn: %v", err)
	}
}

func TestMySQL84PrewarmForkAndLiveReset(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping MySQL 8.4 E2E in -short mode")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	db, err := mymem.Start(ctx, mymem.Options{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	conn, err := sql.Open("mysql", db.DSN())
	if err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(ctx, "CREATE TABLE items (id INT PRIMARY KEY, v VARCHAR(32)) ENGINE=InnoDB"); err != nil {
		_ = conn.Close()
		_ = db.Close()
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(ctx, "INSERT INTO items VALUES (1, 'seed')"); err != nil {
		_ = conn.Close()
		_ = db.Close()
		t.Fatal(err)
	}
	_ = conn.Close()
	if err := db.WaitDisconnected(ctx); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}

	// Reject invalid Prewarm values before consuming the DB.
	if _, err := db.Snapshot(ctx, mymem.SnapshotOptions{MaxForks: 2, Prewarm: 3}); err == nil {
		_ = db.Close()
		t.Fatal("expected error for Prewarm > MaxForks")
	}

	snap, err := db.Snapshot(ctx, mymem.SnapshotOptions{MaxForks: 4, Prewarm: 2})
	if err != nil {
		t.Fatalf("Snapshot(Prewarm=2): %v", err)
	}
	defer snap.Close()

	// Give background prewarmers enough time to boot both standby forks,
	// including on slower 2-vCPU CI runners.
	time.Sleep(2 * time.Second)

	// 1. Fork() must pop a pre-warmed child almost instantaneously (< 50ms).
	tFork := time.Now()
	f1, err := snap.Fork(ctx)
	forkDur := time.Since(tFork)
	if err != nil {
		t.Fatalf("Fork (prewarmed): %v", err)
	}
	t.Logf("Prewarmed Fork() latency: %v", forkDur)
	if forkDur > 50*time.Millisecond {
		_ = f1.Close()
		t.Fatalf("expected prewarmed Fork() < 50ms, took %v", forkDur)
	}
	fconn, err := sql.Open("mysql", f1.DSN())
	if err != nil {
		_ = f1.Close()
		t.Fatal(err)
	}
	var seed string
	if err := fconn.QueryRowContext(ctx, "SELECT v FROM items WHERE id = 1").Scan(&seed); err != nil || seed != "seed" {
		_ = fconn.Close()
		_ = f1.Close()
		t.Fatalf("prewarmed fork query: seed=%q err=%v", seed, err)
	}
	_ = fconn.Close()
	if err := f1.Close(); err != nil {
		t.Fatalf("f1.Close: %v", err)
	}

	// 2. Live() and Live.Reset() must also use pre-warmed standbys (< 50ms).
	live, err := snap.Live(ctx)
	if err != nil {
		t.Fatalf("Live: %v", err)
	}
	defer live.Close()
	lconn, err := sql.Open("mysql", live.DSN())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lconn.ExecContext(ctx, "INSERT INTO items VALUES (2, 'dirty')"); err != nil {
		_ = lconn.Close()
		t.Fatal(err)
	}
	_ = lconn.Close()

	// Wait for background standby replenishment (even on slower CI runners),
	// then measure Live.Reset().
	time.Sleep(2 * time.Second)
	tReset := time.Now()
	if err := live.Reset(ctx, mymem.ResetOptions{}); err != nil {
		t.Fatalf("Live.Reset: %v", err)
	}
	resetDur := time.Since(tReset)
	t.Logf("Prewarmed Live.Reset() latency: %v", resetDur)
	if resetDur > 50*time.Millisecond {
		t.Fatalf("expected prewarmed Live.Reset() < 50ms, took %v", resetDur)
	}

	lconn2, err := sql.Open("mysql", live.DSN())
	if err != nil {
		t.Fatal(err)
	}
	var count int
	if err := lconn2.QueryRowContext(ctx, "SELECT COUNT(*) FROM items").Scan(&count); err != nil || count != 1 {
		_ = lconn2.Close()
		t.Fatalf("after Live.Reset: count=%d err=%v", count, err)
	}
	_ = lconn2.Close()
}

func TestMySQL84FastDDRestartMetadata(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping MySQL 8.4 E2E in -short mode")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	verifyMetadata := func(t *testing.T, label, dsn string, expectUserTable bool) {
		t.Helper()
		conn, err := sql.Open("mysql", dsn)
		if err != nil {
			t.Fatalf("%s: sql.Open: %v", label, err)
		}
		defer conn.Close()

		var collation string
		if err := conn.QueryRowContext(
			ctx,
			"SELECT COLLATION_NAME FROM information_schema.collations WHERE COLLATION_NAME = 'utf8mb4_0900_ai_ci'",
		).Scan(&collation); err != nil || collation != "utf8mb4_0900_ai_ci" {
			t.Fatalf("%s: information_schema.collations: got %q err=%v", label, collation, err)
		}

		var charset string
		if err := conn.QueryRowContext(
			ctx,
			"SELECT CHARACTER_SET_NAME FROM information_schema.character_sets WHERE CHARACTER_SET_NAME = 'utf8mb4'",
		).Scan(&charset); err != nil || charset != "utf8mb4" {
			t.Fatalf("%s: information_schema.character_sets: got %q err=%v", label, charset, err)
		}

		var isTables int
		if err := conn.QueryRowContext(
			ctx,
			"SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'information_schema'",
		).Scan(&isTables); err != nil || isTables < 50 {
			t.Fatalf("%s: information_schema.tables count=%d (want >=50), err=%v", label, isTables, err)
		}

		if expectUserTable {
			var cols int
			if err := conn.QueryRowContext(
				ctx,
				"SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'dd_meta_check'",
			).Scan(&cols); err != nil || cols != 2 {
				t.Fatalf("%s: information_schema.columns count=%d (want 2), err=%v", label, cols, err)
			}
			rows, err := conn.QueryContext(ctx, "SHOW TABLES")
			if err != nil {
				t.Fatalf("%s: SHOW TABLES: %v", label, err)
			}
			defer rows.Close()
			found := false
			for rows.Next() {
				var tbl string
				if err := rows.Scan(&tbl); err != nil {
					t.Fatalf("%s: SHOW TABLES scan: %v", label, err)
				}
				if tbl == "dd_meta_check" {
					found = true
				}
			}
			if err := rows.Err(); err != nil {
				t.Fatalf("%s: SHOW TABLES rows.Err: %v", label, err)
			}
			if !found {
				t.Fatalf("%s: SHOW TABLES missing dd_meta_check", label)
			}
		}
	}

	db, err := mymem.Start(ctx, mymem.Options{})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	verifyMetadata(t, "fresh Start()", db.DSN(), false)

	seedConn, err := sql.Open("mysql", db.DSN())
	if err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	if _, err := seedConn.ExecContext(
		ctx,
		"CREATE TABLE dd_meta_check (id INT PRIMARY KEY, name VARCHAR(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL) ENGINE=InnoDB",
	); err != nil {
		_ = seedConn.Close()
		_ = db.Close()
		t.Fatal(err)
	}
	if err := seedConn.Close(); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	if err := db.WaitDisconnected(ctx); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	verifyMetadata(t, "Start() after DDL", db.DSN(), true)
	if err := db.WaitDisconnected(ctx); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}

	snap, err := db.Snapshot(ctx, mymem.SnapshotOptions{MaxForks: 2})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	defer snap.Close()

	fork, err := snap.Fork(ctx)
	if err != nil {
		t.Fatalf("Fork: %v", err)
	}
	defer fork.Close()
	verifyMetadata(t, "Snapshot()->Fork()", fork.DSN(), true)
}
