package mymem_test

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/masahitojp/mymem"
)

func TestMySQL84ConnectionLimit(t *testing.T) {
	if testing.Short() {
		t.Skip("requires 152 simultaneous MySQL sessions")
	}
	for _, n := range []int{0, 1, 2, 4, 32, 151} {
		t.Run(strconv.Itoa(n), func(t *testing.T) { testConnectionLimit(t, n) })
	}
}

func testConnectionLimit(t *testing.T, limit int) {
	opts := mymem.Options{}
	if limit == 0 {
		limit = 151
	} else {
		opts.ServerOptions = map[string]string{"MAX-CONNECTIONS": strconv.Itoa(limit)}
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	db, err := mymem.Start(ctx, opts)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	t.Run("TCP", func(t *testing.T) { checkConnectionLimit(t, ctx, db.DSN(), nil, limit) })
	if err := db.WaitDisconnected(ctx); err != nil {
		t.Fatal(err)
	}
	snap, err := db.Snapshot(ctx, mymem.SnapshotOptions{MaxForks: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer snap.Close()
	t.Run("ForkDialContext", func(t *testing.T) {
		child, err := snap.Fork(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer child.Close()
		checkConnectionLimit(t, ctx, child.DSN(), child, limit)
		if err := child.WaitDisconnected(ctx); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("Live", func(t *testing.T) {
		live, err := snap.Live(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer live.Close()
		checkConnectionLimit(t, ctx, live.DSN(), nil, limit)
		if err := live.Reset(ctx, mymem.ResetOptions{}); err != nil {
			t.Fatal(err)
		}
		if limit == 2 {
			checkConnectionLimit(t, ctx, live.DSN(), nil, limit)
		}
	})
}

func checkConnectionLimit(t *testing.T, ctx context.Context, dsn string, mem *mymem.Database, want int) {
	pool := func(user string) *sql.DB {
		cfg, err := mysql.ParseDSN(dsn)
		if err != nil {
			t.Fatal(err)
		}
		cfg.User = user
		cfg.DBName = ""
		cfg.Timeout = 5 * time.Second
		cfg.ReadTimeout = 5 * time.Second
		if mem != nil {
			cfg.DialFunc = mem.DialContext
		}
		connector, err := mysql.NewConnector(cfg)
		if err != nil {
			t.Fatal(err)
		}
		p := sql.OpenDB(connector)
		p.SetMaxIdleConns(0)
		return p
	}
	root := pool("root")
	defer root.Close()
	ordinary := pool("ordinary")
	defer ordinary.Close()
	admin := pool("reserve")
	defer admin.Close()
	open := func(p *sql.DB) *sql.Conn {
		t.Helper()
		c, err := p.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	observer := open(root)
	defer observer.Close()
	for _, stmt := range []string{
		"CREATE USER IF NOT EXISTS 'ordinary'@'%' IDENTIFIED BY ''",
		"CREATE USER IF NOT EXISTS 'reserve'@'%' IDENTIFIED BY ''",
		"GRANT CONNECTION_ADMIN ON *.* TO 'reserve'@'%'",
	} {
		if _, err := observer.ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	var limit int
	if err := observer.QueryRowContext(ctx, "SELECT @@max_connections").Scan(&limit); err != nil || limit != want {
		t.Fatalf("limit %d: %v", limit, err)
	}
	status := func(name string) int {
		var k string
		var n int
		if err := observer.QueryRowContext(ctx, "SHOW GLOBAL STATUS LIKE '"+name+"'").Scan(&k, &n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := status("Connection_errors_max_connections")
	internal := status("Connection_errors_internal")
	// Include the observer in the limit, and hold physical connections until teardown.
	for i := 1; i < limit; i++ {
		defer open(root).Close()
	}
	if n := status("Threads_connected"); n != limit {
		t.Fatalf("connected=%d", n)
	}
	reject := func(p *sql.DB) {
		c, err := p.Conn(ctx)
		if c != nil {
			c.Close()
		}
		var sqlErr *mysql.MySQLError
		if !errors.As(err, &sqlErr) || sqlErr.Number != 1040 {
			t.Errorf("expected MySQL 1040, got %v", err)
		}
	}
	// Check the server-side boundary between attempts. Reading the first
	// ERR packet alone does not synchronize with guest session cleanup.
	waitForLimit := func() {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for status("Threads_connected") != limit {
			if time.Now().After(deadline) {
				t.Fatal("reserved slot not released")
			}
			time.Sleep(time.Millisecond)
		}
	}
	reject(ordinary)
	waitForLimit()
	if n := status("Connection_errors_max_connections") - before; n != 1 {
		t.Fatalf("ordinary rejections=%d", n)
	}
	reserved := open(admin)
	defer reserved.Close()
	if n := status("Threads_connected"); n != limit+1 {
		t.Fatalf("admin connected=%d", n)
	}
	reject(root)
	const burst = 16
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < burst; i++ {
		wg.Go(func() { <-start; reject(root) })
	}
	close(start)
	wg.Wait()
	if n := status("Connection_errors_max_connections") - before; n != 2+burst {
		t.Errorf("native rejections=%d", n)
	}
	if n := status("Connection_errors_internal") - internal; n != 0 {
		t.Errorf("internal errors=%d", n)
	}
	if err := reserved.Close(); err != nil {
		t.Fatal(err)
	}
	waitForLimit()
	again := open(admin)
	defer again.Close()
	if err := again.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
}
