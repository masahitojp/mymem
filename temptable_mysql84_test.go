package mymem_test

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/masahitojp/mymem"
)

// The TempTable allocator throws Result::RECORD_FILE_FULL to request a
// spill. Losing the C++ catch at link time strands the client in Query.
func TestMySQL84TempTableSpill(t *testing.T) {
	if testing.Short() {
		t.Skip("MySQL E2E")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := mymem.Start(ctx, mymem.Options{ShutdownTimeout: 5 * time.Second})
	check(err)
	defer func() { check(db.Close()) }()
	pool, err := sql.Open("mysql", db.DSN())
	check(err)
	defer pool.Close()
	// Pin a single session for status deltas and connection reuse.
	conn, err := pool.Conn(ctx)
	check(err)
	defer conn.Close()
	for _, stmt := range []string{
		"CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(100))",
		"SET SESSION cte_max_recursion_depth = 20000",
		`INSERT INTO t WITH RECURSIVE seq(j) AS (
			SELECT 0 UNION ALL SELECT j+1 FROM seq WHERE j < 19999
		) SELECT j, j % 997, REPEAT(MD5(j), 3) FROM seq`,
		"SET GLOBAL temptable_max_ram = 2097152",
	} {
		_, err := conn.ExecContext(ctx, stmt)
		check(err)
	}
	diskTables := func() int {
		var name string
		var count int
		check(conn.QueryRowContext(ctx, "SHOW SESSION STATUS LIKE 'Created_tmp_disk_tables'").Scan(&name, &count))
		return count
	}
	for _, tc := range []struct {
		query string
		want  int
	}{
		{"SELECT COUNT(*) FROM (SELECT b FROM t GROUP BY b HAVING COUNT(*) = 1) g", 20000},
		{"SELECT COUNT(*) FROM (SELECT DISTINCT b FROM t) d", 20000},
		{"SELECT SUM(x) FROM (SELECT a - LAG(a) OVER (PARTITION BY a % 100 ORDER BY id) AS x FROM t) w", 35700},
	} {
		before := diskTables()
		var got int
		if err := conn.QueryRowContext(ctx, tc.query).Scan(&got); err != nil {
			t.Fatalf("%s: %v", tc.query, err)
		}
		if got != tc.want {
			t.Fatalf("%s: got %d, want %d", tc.query, got, tc.want)
		}
		if diskTables() <= before {
			t.Fatalf("%s: expected spill to disk", tc.query)
		}
	}
}

// Default temptable_max_ram (128 MiB) must stay well below the 512 MiB Wasm
// linear memory ceiling so concurrent wide window aggregates spill cleanly
// instead of triggering Error 1041 OOM or Error 1135 (errno 6) on new threads.
func TestMySQL84TempTableDefaultRamPreventsOOMAnd1135(t *testing.T) {
	if testing.Short() {
		t.Skip("MySQL E2E")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()

	db, err := mymem.Start(ctx, mymem.Options{ShutdownTimeout: 10 * time.Second})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	closed := false
	defer func() {
		if !closed {
			_ = db.Close()
		}
	}()

	openBounded := func(rwTimeout time.Duration) (*sql.DB, error) {
		cfg, err := mysql.ParseDSN(db.DSN())
		if err != nil {
			return nil, err
		}
		cfg.Timeout = 5 * time.Second
		cfg.ReadTimeout = rwTimeout
		cfg.WriteTimeout = rwTimeout
		connector, err := mysql.NewConnector(cfg)
		if err != nil {
			return nil, err
		}
		return sql.OpenDB(connector), nil
	}

	obsDB, err := openBounded(15 * time.Second)
	if err != nil {
		t.Fatalf("open obsDB: %v", err)
	}
	obsDB.SetMaxOpenConns(1)
	defer obsDB.Close()

	var maxRAM int64
	if err := obsDB.QueryRowContext(ctx, "SELECT @@GLOBAL.temptable_max_ram").Scan(&maxRAM); err != nil {
		t.Fatalf("read @@GLOBAL.temptable_max_ram: %v", err)
	}
	const wantMaxRAM = 128 * 1024 * 1024
	if maxRAM != wantMaxRAM {
		t.Fatalf("@@GLOBAL.temptable_max_ram = %d, want %d", maxRAM, wantMaxRAM)
	}

	for _, stmt := range []string{
		"CREATE TABLE t_wide (id INT PRIMARY KEY, a INT, b VARCHAR(256))",
		"SET SESSION cte_max_recursion_depth = 20000",
		`INSERT INTO t_wide WITH RECURSIVE seq(j) AS (
			SELECT 0 UNION ALL SELECT j+1 FROM seq WHERE j < 19999
		) SELECT j, j % 997, REPEAT(MD5(j), 7) FROM seq`,
	} {
		if _, err := obsDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("seed %q: %v", stmt, err)
		}
	}

	const (
		workerCount = 48
		probeCount  = 20 // exceeds default thread_cache_size (9) to exercise pthread_create
		wideSQL     = `SELECT COUNT(*), SUM(LENGTH(prev_b)) FROM (
			SELECT b, LAG(b) OVER (PARTITION BY a % 50 ORDER BY id) AS prev_b
			FROM t_wide
		) w`
	)

	workerPool, err := openBounded(90 * time.Second)
	if err != nil {
		t.Fatalf("open workerPool: %v", err)
	}
	workerPool.SetMaxOpenConns(workerCount)
	workerPool.SetMaxIdleConns(workerCount)
	defer workerPool.Close()

	workers := make([]*sql.Conn, 0, workerCount)
	for i := 0; i < workerCount; i++ {
		c, err := workerPool.Conn(ctx)
		if err != nil {
			t.Fatalf("pre-open worker %d: %v", i, err)
		}
		workers = append(workers, c)
	}

	startGate := make(chan struct{})
	stopProbe := make(chan struct{})
	var probeErr atomic.Value
	var probeOpened atomic.Int32
	var probeWG sync.WaitGroup
	probeWG.Add(1)
	go func() {
		defer probeWG.Done()
		probePool, err := openBounded(10 * time.Second)
		if err != nil {
			probeErr.Store(err)
			return
		}
		probePool.SetMaxOpenConns(probeCount)
		defer probePool.Close()

		held := make([]*sql.Conn, 0, probeCount)
		defer func() {
			for _, c := range held {
				_ = c.Close()
			}
		}()
		<-startGate
		for len(held) < probeCount {
			select {
			case <-stopProbe:
				return
			default:
			}
			c, err := probePool.Conn(ctx)
			if err != nil {
				probeErr.Store(err)
				return
			}
			var one int
			if err := c.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil || one != 1 {
				_ = c.Close()
				probeErr.Store(err)
				return
			}
			held = append(held, c)
			probeOpened.Add(1)
			time.Sleep(10 * time.Millisecond)
		}
	}()

	var queryErrs sync.Map
	var workerWG sync.WaitGroup
	for i, c := range workers {
		workerWG.Add(1)
		go func(idx int, conn *sql.Conn) {
			defer workerWG.Done()
			<-startGate
			var cnt int
			var sumLen int64
			if err := conn.QueryRowContext(ctx, wideSQL).Scan(&cnt, &sumLen); err != nil {
				queryErrs.Store(idx, err)
				return
			}
			if cnt != 20000 || sumLen <= 0 {
				queryErrs.Store(idx, sql.ErrNoRows)
			}
		}(i, c)
	}

	close(startGate)
	workerWG.Wait()
	close(stopProbe)
	probeWG.Wait()

	for _, c := range workers {
		_ = c.Close()
	}
	_ = workerPool.Close()

	if errVal := probeErr.Load(); errVal != nil {
		t.Fatalf("concurrent new-connection probe failed (opened=%d): %v", probeOpened.Load(), errVal)
	}
	queryErrs.Range(func(k, v any) bool {
		t.Fatalf("worker %v failed under default 128 MiB temptable_max_ram: %v", k, v)
		return false
	})

	var statusName string
	var diskTables, connErrsInternal int
	if err := obsDB.QueryRowContext(ctx, "SHOW GLOBAL STATUS LIKE 'Created_tmp_disk_tables'").Scan(&statusName, &diskTables); err != nil {
		t.Fatalf("read Created_tmp_disk_tables: %v", err)
	}
	if diskTables == 0 {
		t.Fatalf("Created_tmp_disk_tables = 0, expected TempTable spill under 128 MiB cap")
	}
	if err := obsDB.QueryRowContext(ctx, "SHOW GLOBAL STATUS LIKE 'Connection_errors_internal'").Scan(&statusName, &connErrsInternal); err != nil {
		t.Fatalf("read Connection_errors_internal: %v", err)
	}
	if connErrsInternal != 0 {
		t.Fatalf("Connection_errors_internal = %d, want 0", connErrsInternal)
	}

	if err := obsDB.Close(); err != nil {
		t.Fatalf("obsDB.Close: %v", err)
	}
	waitCtx, waitCancel := context.WithTimeout(ctx, 10*time.Second)
	defer waitCancel()
	if err := db.WaitDisconnected(waitCtx); err != nil {
		t.Fatalf("WaitDisconnected: %v", err)
	}

	// Verify a fresh connection succeeds after quiescence.
	freshDB, err := openBounded(5 * time.Second)
	if err != nil {
		t.Fatalf("open freshDB: %v", err)
	}
	var one int
	if err := freshDB.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil || one != 1 {
		_ = freshDB.Close()
		t.Fatalf("fresh SELECT 1 after pressure: val=%d err=%v", one, err)
	}
	if err := freshDB.Close(); err != nil {
		t.Fatalf("freshDB.Close: %v", err)
	}
	if err := db.WaitDisconnected(waitCtx); err != nil {
		t.Fatalf("final WaitDisconnected: %v", err)
	}
	closed = true
	if err := db.Close(); err != nil {
		t.Fatalf("db.Close: %v", err)
	}
}

// Verify C++ Wasm exception catches remain intact outside storage/temptable
// (specifically sql_gis / Boost.Geometry under ThinLTO).
func TestMySQL84GISExceptionDoesNotStrandConnection(t *testing.T) {
	if testing.Short() {
		t.Skip("MySQL E2E")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	db, err := mymem.Start(ctx, mymem.Options{ShutdownTimeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	closed := false
	defer func() {
		if !closed {
			_ = db.Close()
		}
	}()

	pool, err := sql.Open("mysql", db.DSN())
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer pool.Close()

	conn, err := pool.Conn(ctx)
	if err != nil {
		t.Fatalf("pool.Conn: %v", err)
	}
	defer conn.Close()

	var geom []byte
	err = conn.QueryRowContext(
		ctx,
		"SELECT ST_Buffer(ST_GeomFromText('LINESTRING(0 0, 1 1)', 4326), 10)",
	).Scan(&geom)
	var mysqlErr *mysql.MySQLError
	if !errors.As(err, &mysqlErr) || mysqlErr.Number != 3618 {
		t.Fatalf("ST_Buffer(geographic LINESTRING) err = %v, want MySQL error 3618", err)
	}

	// Same pinned session must stay usable immediately after the caught GIS exception.
	var one int
	if err := conn.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil || one != 1 {
		t.Fatalf("same-session SELECT 1 after GIS error: val=%d err=%v", one, err)
	}
	if err := conn.Close(); err != nil {
		t.Fatalf("conn.Close: %v", err)
	}
	if err := pool.Close(); err != nil {
		t.Fatalf("pool.Close: %v", err)
	}

	// A fresh connection must also succeed and the instance must shut down cleanly.
	fresh, err := sql.Open("mysql", db.DSN())
	if err != nil {
		t.Fatalf("open fresh: %v", err)
	}
	if err := fresh.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil || one != 1 {
		_ = fresh.Close()
		t.Fatalf("fresh SELECT 1 after GIS error: val=%d err=%v", one, err)
	}
	if err := fresh.Close(); err != nil {
		t.Fatalf("fresh.Close: %v", err)
	}
	if err := db.WaitDisconnected(ctx); err != nil {
		t.Fatalf("WaitDisconnected: %v", err)
	}
	closed = true
	if err := db.Close(); err != nil {
		t.Fatalf("db.Close: %v", err)
	}
}
