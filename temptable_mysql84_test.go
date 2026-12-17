package mymem_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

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
