package mymem_test

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"strconv"
	"strings"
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
	var version string
	if err := sqlDB.QueryRowContext(ctx, "SELECT VERSION()").Scan(&version); err != nil {
		_ = sqlDB.Close()
		_ = db.Close()
		t.Fatal(err)
	}
	if !strings.HasPrefix(version, "8.4.13") {
		_ = sqlDB.Close()
		_ = db.Close()
		t.Fatalf("version=%q, want 8.4.13*", version)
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
