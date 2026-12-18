package mymem_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net"
	"strings"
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

// Default temptable_max_ram (112 MiB) and innodb_buffer_pool_size (24 MiB) must
// stay balanced below the 512 MiB Wasm linear memory ceiling so concurrent wide
// window aggregates spill cleanly without Error 1041 OOM or Error 1135 (errno 6).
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

	var maxRAM, bpSize int64
	if err := obsDB.QueryRowContext(ctx, "SELECT @@GLOBAL.temptable_max_ram, @@GLOBAL.innodb_buffer_pool_size").Scan(&maxRAM, &bpSize); err != nil {
		t.Fatalf("read memory defaults: %v", err)
	}
	const (
		wantMaxRAM = 112 * 1024 * 1024
		wantBPSize = 24 * 1024 * 1024
	)
	if maxRAM != wantMaxRAM || bpSize != wantBPSize {
		t.Fatalf("defaults (temptable_max_ram=%d, innodb_buffer_pool_size=%d), want (%d, %d)", maxRAM, bpSize, wantMaxRAM, wantBPSize)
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

type discardMySQLLogger struct{}

func (discardMySQLLogger) Print(...any) {}

func isExpectedCancellationOrCapacityErr(qctx context.Context, err error) bool {
	if qctx.Err() != nil {
		return true
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) ||
		errors.Is(err, mysql.ErrInvalidConn) || errors.Is(err, driver.ErrBadConn) ||
		errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, net.ErrClosed) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1040 {
		// ER_CON_COUNT_ERROR: expected when cancellation backlog fills max_connections.
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "unexpected EOF") || strings.Contains(msg, "invalid connection")
}

// Verify that concurrent dual-LAG + GROUP BY + LEFT JOIN queries with rapid
// client cancellations drain cleanly after disk spills without wedging in
// InnoDB buf_LRU_get_free_block starvation (#46).
func TestMySQL84CancellationSpillDrainsWithoutBufferPoolStarvation(t *testing.T) {
	if testing.Short() {
		t.Skip("MySQL E2E")
	}
	const (
		overallTimeout = 90 * time.Second
		drainTimeout   = 75 * time.Second
	)
	ctx, cancel := context.WithTimeout(t.Context(), overallTimeout)
	defer cancel()

	db, err := mymem.Start(ctx, mymem.Options{
		QueryTimeout:    overallTimeout,
		ShutdownTimeout: 10 * time.Second,
	})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	closed := false
	defer func() {
		if !closed {
			_ = db.Close()
		}
	}()

	openQuiet := func() (*sql.DB, error) {
		cfg, err := mysql.ParseDSN(db.DSN())
		if err != nil {
			return nil, err
		}
		cfg.Timeout = 5 * time.Second
		cfg.Logger = discardMySQLLogger{}
		connector, err := mysql.NewConnector(cfg)
		if err != nil {
			return nil, err
		}
		return sql.OpenDB(connector), nil
	}

	pool, err := openQuiet()
	if err != nil {
		t.Fatalf("open pool: %v", err)
	}
	pool.SetMaxIdleConns(0)
	defer pool.Close()

	exec := func(stmt string) {
		t.Helper()
		if _, err := pool.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("exec %q: %v", stmt, err)
		}
	}
	exec("CREATE TABLE entities (id INT PRIMARY KEY, group_id INT, KEY(group_id))")
	exec("CREATE TABLE entity_events (id INT AUTO_INCREMENT PRIMARY KEY, entity_id INT, x INT, y INT, ts DATETIME(6))")
	var vals []string
	for i := 0; i < 100; i++ {
		vals = append(vals, fmt.Sprintf("(%d,%d)", i, i%10))
	}
	exec("INSERT INTO entities VALUES " + strings.Join(vals, ","))

	// Seed 20,000 events in ascending ts order and compute exact expected totals per entity.
	const totalEvents = 20000
	expectedTotals := make(map[int]int64, 100)
	prevX := make([]int, 100)
	prevY := make([]int, 100)
	seen := make([]bool, 100)
	absInt := func(v int) int64 {
		if v < 0 {
			return int64(-v)
		}
		return int64(v)
	}
	for done := 0; done < totalEvents; {
		vals = vals[:0]
		for j := 0; j < 1000 && done < totalEvents; j, done = j+1, done+1 {
			eid := done % 100
			x := done % 37
			y := done % 41
			if seen[eid] {
				expectedTotals[eid] += absInt(x-prevX[eid]) + absInt(y-prevY[eid])
			} else {
				seen[eid] = true
			}
			prevX[eid] = x
			prevY[eid] = y
			vals = append(vals, fmt.Sprintf("(%d,%d,%d,NOW(6) - INTERVAL %d SECOND)", eid, x, y, totalEvents-done))
		}
		exec("INSERT INTO entity_events (entity_id, x, y, ts) VALUES " + strings.Join(vals, ","))
	}

	const dualLagSQL = `SELECT e.id, IFNULL(d.total, 0)
FROM entities e LEFT JOIN (
  SELECT entity_id, SUM(IFNULL(dist, 0)) AS total, MAX(ts) AS last_at
  FROM (SELECT entity_id, ts,
               ABS(x - LAG(x) OVER (PARTITION BY entity_id ORDER BY ts)) +
               ABS(y - LAG(y) OVER (PARTITION BY entity_id ORDER BY ts)) AS dist
        FROM entity_events) t
  GROUP BY entity_id) d ON d.entity_id = e.id
WHERE e.group_id = ?`

	verifyGroupResult := func(label string, target *sql.DB, groupID int) {
		t.Helper()
		rows, err := target.QueryContext(ctx, dualLagSQL, groupID)
		if err != nil {
			t.Fatalf("%s query: %v", label, err)
		}
		defer rows.Close()
		got := make(map[int]int64, 10)
		for rows.Next() {
			var id int
			var total int64
			if err := rows.Scan(&id, &total); err != nil {
				t.Fatalf("%s scan: %v", label, err)
			}
			got[id] = total
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("%s rows.Err: %v", label, err)
		}
		if len(got) != 10 {
			t.Fatalf("%s row count = %d, want 10", label, len(got))
		}
		for id := groupID; id < 100; id += 10 {
			if got[id] != expectedTotals[id] {
				t.Fatalf("%s entity %d total = %d, want %d", label, id, got[id], expectedTotals[id])
			}
		}
	}

	// Pin an observer connection before starting the cancellation burst.
	obs, err := openQuiet()
	if err != nil {
		t.Fatalf("open observer: %v", err)
	}
	obs.SetMaxOpenConns(1)
	obs.SetMaxIdleConns(1)
	defer obs.Close()
	if err := obs.PingContext(ctx); err != nil {
		t.Fatalf("observer ping: %v", err)
	}

	// Warm up and verify exact 10-row aggregate output before the burst.
	verifyGroupResult("pre-burst", pool, 1)
	var statusName string
	var diskBefore int
	if err := obs.QueryRowContext(ctx, "SHOW GLOBAL STATUS LIKE 'Created_tmp_disk_tables'").Scan(&statusName, &diskBefore); err != nil {
		t.Fatalf("read pre-burst Created_tmp_disk_tables: %v", err)
	}

	const (
		workers = 32
		// Pace three full waves across the burst. Preconnecting removes the
		// pacing formerly provided by dials. This is not a max_connections test.
		waves     = 3
		burstDur  = 3 * time.Second
		maxCancel = 300 * time.Millisecond
	)
	// Preconnect every attempt. On Windows a dial can consume the entire
	// query deadline, and concurrent redials can overflow the TCP backlog.
	// Each session runs exactly one query so a cancelled connection is never reused.
	conns := make([]*sql.Conn, workers*waves)
	for i := range conns {
		c, err := pool.Conn(ctx)
		if err != nil {
			t.Fatalf("pre-open session %d: %v", i, err)
		}
		conns[i] = c
		defer c.Close() // release earlier reservations if setup fails
	}

	start := make(chan struct{})
	var started time.Time
	var (
		cancelledCount atomic.Int64
		unexpectedErr  atomic.Value
		peakRunning    atomic.Int32
		stopSampler    = make(chan struct{})
		samplerWG      sync.WaitGroup
	)
	samplerWG.Add(1)
	go func() {
		defer samplerWG.Done()
		<-start
		ticker := time.NewTicker(200 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-stopSampler:
				return
			case <-ticker.C:
				probeCtx, probeCancel := context.WithTimeout(ctx, 5*time.Second)
				var name string
				var running int32
				err := obs.QueryRowContext(probeCtx, "SHOW GLOBAL STATUS LIKE 'Threads_running'").Scan(&name, &running)
				probeCancel()
				if err != nil {
					unexpectedErr.CompareAndSwap(nil, fmt.Errorf("observer during burst: %w", err))
					return
				}
				for {
					prev := peakRunning.Load()
					if running <= prev || peakRunning.CompareAndSwap(prev, running) {
						break
					}
				}
			}
		}
	}()

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			rng := rand.New(rand.NewSource(int64(id + 1)))
			<-start
			for wave := 0; wave < waves; wave++ {
				i := wave*workers + id
				// Give the first wave a full window so the observer can sample it.
				timeout := maxCancel
				if wave > 0 {
					time.Sleep(time.Until(started.Add(time.Duration(wave) * burstDur / (waves - 1))))
					timeout = time.Duration(rng.Intn(int(maxCancel/time.Microsecond))) * time.Microsecond
				}
				qctx, qcancel := context.WithTimeout(ctx, timeout)
				rows, err := conns[i].QueryContext(qctx, dualLagSQL, id%10)
				if err != nil {
					if !isExpectedCancellationOrCapacityErr(qctx, err) {
						unexpectedErr.CompareAndSwap(nil, fmt.Errorf("worker %d unexpected query error: %w", id, err))
					} else if qctx.Err() != nil {
						cancelledCount.Add(1)
					}
				} else {
					for rows.Next() {
					}
					if rerr := rows.Err(); rerr != nil {
						if !isExpectedCancellationOrCapacityErr(qctx, rerr) {
							unexpectedErr.CompareAndSwap(nil, fmt.Errorf("worker %d unexpected rows.Err: %w", id, rerr))
						} else if qctx.Err() != nil {
							cancelledCount.Add(1)
						}
					}
					_ = rows.Close()
				}
				qcancel()
				_ = conns[i].Close()
			}
		}(i)
	}
	started = time.Now()
	close(start)
	wg.Wait()
	close(stopSampler)
	samplerWG.Wait()
	_ = pool.Close()

	if errVal := unexpectedErr.Load(); errVal != nil {
		t.Fatalf("unexpected error during cancellation burst: %v", errVal)
	}
	if cancelledCount.Load() == 0 {
		t.Fatal("expected at least one cancelled query during burst")
	}
	t.Logf("peak Threads_running=%d, cancelled=%d", peakRunning.Load(), cancelledCount.Load())
	if peak := peakRunning.Load(); peak < 32 {
		t.Fatalf("peak Threads_running during burst = %d, want >= 32", peak)
	}

	// Poll observer until all server-side queries drain; fail if observer stalls or drain exceeds drainTimeout.
	drainStarted := time.Now()
	drainDeadline := drainStarted.Add(drainTimeout)
	for {
		probeCtx, probeCancel := context.WithTimeout(ctx, 10*time.Second)
		var name string
		var running int
		err := obs.QueryRowContext(probeCtx, "SHOW GLOBAL STATUS LIKE 'Threads_running'").Scan(&name, &running)
		probeCancel()
		if err != nil {
			t.Fatalf("observer SHOW GLOBAL STATUS failed during drain: %v (db.Err=%v)", err, db.Err())
		}
		if running <= 1 {
			break
		}
		if time.Now().After(drainDeadline) {
			t.Fatalf("queries did not drain within %v: Threads_running=%d", drainTimeout, running)
		}
		time.Sleep(500 * time.Millisecond)
	}

	var name string
	var diskTables, connErrsInternal int
	if err := obs.QueryRowContext(ctx, "SHOW GLOBAL STATUS LIKE 'Created_tmp_disk_tables'").Scan(&name, &diskTables); err != nil {
		t.Fatalf("read Created_tmp_disk_tables: %v", err)
	}
	t.Logf("burst disk tables=%d, drain=%v", diskTables-diskBefore, time.Since(drainStarted))
	if diskTables <= diskBefore {
		t.Fatalf("expected disk spills during burst: Created_tmp_disk_tables before=%d after=%d", diskBefore, diskTables)
	}
	if err := obs.QueryRowContext(ctx, "SHOW GLOBAL STATUS LIKE 'Connection_errors_internal'").Scan(&name, &connErrsInternal); err != nil {
		t.Fatalf("read Connection_errors_internal: %v", err)
	}
	if connErrsInternal != 0 {
		t.Fatalf("Connection_errors_internal = %d, want 0", connErrsInternal)
	}
	if err := obs.Close(); err != nil {
		t.Fatalf("obs.Close: %v", err)
	}

	waitCtx, waitCancel := context.WithTimeout(ctx, 15*time.Second)
	defer waitCancel()
	if err := db.WaitDisconnected(waitCtx); err != nil {
		t.Fatalf("WaitDisconnected: %v", err)
	}

	fresh, err := openQuiet()
	if err != nil {
		t.Fatalf("open fresh: %v", err)
	}
	var one int
	if err := fresh.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil || one != 1 {
		_ = fresh.Close()
		t.Fatalf("fresh SELECT 1 after drain: val=%d err=%v", one, err)
	}
	// Verify exact 10-row aggregate output again on a fresh connection after recovery.
	verifyGroupResult("post-drain", fresh, 1)
	if err := fresh.Close(); err != nil {
		t.Fatalf("fresh.Close: %v", err)
	}
	if err := db.WaitDisconnected(waitCtx); err != nil {
		t.Fatalf("final WaitDisconnected: %v", err)
	}
	if err := db.Err(); err != nil {
		t.Fatalf("db.Err() before Close: %v", err)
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
