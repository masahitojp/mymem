package mymem_test

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"sync"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/masahitojp/mymem"
)

func TestServerUUID(t *testing.T) {
	if testing.Short() {
		t.Skip("MySQL E2E")
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	valid := regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$")
	var seen sync.Map
	read := func(t *testing.T, db *mymem.Database) string {
		t.Helper()
		p, err := sql.Open("mysql", db.DSN())
		if err != nil {
			t.Fatal(err)
		}
		defer p.Close()
		var id string
		if err := p.QueryRowContext(ctx, "SELECT @@server_uuid").Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	checkNew := func(t *testing.T, db *mymem.Database) string {
		t.Helper()
		id := read(t, db)
		if db.ServerUUID() != id {
			t.Fatalf("ServerUUID=%q, SQL=%q", db.ServerUUID(), id)
		}
		if !valid.MatchString(id) {
			t.Fatalf("invalid UUIDv4 %q", id)
		}
		if _, dup := seen.LoadOrStore(id, true); dup {
			t.Fatalf("duplicate server UUID %s", id)
		}
		if read(t, db) != id {
			t.Fatal("server UUID changed on reconnect")
		}
		return id
	}
	for _, keep := range []bool{false, true} {
		t.Run(fmt.Sprintf("keep=%t", keep), func(t *testing.T) {
			parent, err := mymem.Start(ctx, mymem.Options{})
			if err != nil {
				t.Fatal(err)
			}
			defer parent.Close()
			id := checkNew(t, parent)
			if err := parent.WaitDisconnected(ctx); err != nil {
				t.Fatal(err)
			}
			snap, err := parent.Snapshot(ctx, mymem.SnapshotOptions{KeepDatabase: keep, MaxForks: 4})
			if err != nil {
				t.Fatal(err)
			}
			defer snap.Close()
			if parent.ServerUUID() != id {
				t.Fatal("capture changed diagnostic identity")
			}
			t.Run("siblings", func(t *testing.T) {
				for i := range 4 {
					t.Run(fmt.Sprint(i), func(t *testing.T) {
						t.Parallel()
						child, err := snap.Fork(ctx)
						if err != nil {
							t.Fatal(err)
						}
						defer child.Close()
						checkNew(t, child)
					})
				}
			})
			if keep && read(t, parent) != id {
				t.Fatal("fork changed source UUID")
			}
		})
	}
}

// The guest has no binary log. Assign explicit GTIDs to exercise persisted
// history independently of automatic GTID generation.
func TestServerUUIDForkGTIDHistory(t *testing.T) {
	if testing.Short() {
		t.Skip("MySQL E2E")
	}
	for _, keep := range []bool{false, true} {
		t.Run(fmt.Sprintf("keep=%t", keep), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
			defer cancel()
			parent, err := mymem.Start(ctx, mymem.Options{})
			if err != nil {
				t.Fatal(err)
			}
			defer parent.Close()
			parentID := writeExplicitGTID(t, ctx, parent, 1)
			history := parentID + ":1"
			checkGTIDHistory(t, ctx, parent, history, "1")
			if err := parent.WaitDisconnected(ctx); err != nil {
				t.Fatal(err)
			}
			snap, err := parent.Snapshot(ctx, mymem.SnapshotOptions{KeepDatabase: keep})
			if err != nil {
				t.Fatal(err)
			}
			defer snap.Close()
			child, err := snap.Fork(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer child.Close()
			checkGTIDHistory(t, ctx, child, history, "1")
			childID := writeExplicitGTID(t, ctx, child, 2)
			if childID == parentID {
				t.Fatal("fork reused the source UUID")
			}
			checkGTIDHistory(t, ctx, child, history+","+childID+":2", "1,2")
			if keep {
				checkGTIDHistory(t, ctx, parent, history, "1")
			}
		})
	}
}

func writeExplicitGTID(t *testing.T, ctx context.Context, db *mymem.Database, n int) string {
	t.Helper()
	p := openSnapshotTestPool(t, db, false)
	defer p.Close()
	// GTID_NEXT is session-local. Keep the INSERT on the same connection.
	c, err := p.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	var id string
	if err := c.QueryRowContext(ctx, "SELECT @@server_uuid").Scan(&id); err != nil {
		t.Fatal(err)
	}
	exec := func(q string) {
		t.Helper()
		if _, err := c.ExecContext(ctx, q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	if n == 1 {
		exec("CREATE TABLE t (n INT PRIMARY KEY) ENGINE=InnoDB")
	}
	exec("SET GLOBAL enforce_gtid_consistency=ON")
	exec("SET GLOBAL gtid_mode=OFF_PERMISSIVE")
	exec("SET GLOBAL gtid_mode=ON_PERMISSIVE")
	exec("SET GLOBAL gtid_mode=ON")
	exec(fmt.Sprintf("SET SESSION GTID_NEXT='%s:%d'", id, n))
	exec(fmt.Sprintf("INSERT INTO t VALUES (%d)", n))
	exec("SET SESSION GTID_NEXT='AUTOMATIC'")
	return id
}

func checkGTIDHistory(t *testing.T, ctx context.Context, db *mymem.Database, want, wantRows string) {
	t.Helper()
	p := openSnapshotTestPool(t, db, false)
	defer p.Close()
	// UUID order in the serialized sets varies between runs.
	const q = `SELECT GTID_SUBSET(?, @@GLOBAL.gtid_executed) AND GTID_SUBSET(@@GLOBAL.gtid_executed, ?),
		GTID_SUBSET(?, @@GLOBAL.gtid_purged) AND GTID_SUBSET(@@GLOBAL.gtid_purged, ?),
		@@GLOBAL.gtid_executed, @@GLOBAL.gtid_purged, (SELECT GROUP_CONCAT(n ORDER BY n) FROM t)`
	var executedOK, purgedOK bool
	var executed, purged, rows string
	if err := p.QueryRowContext(ctx, q, want, want, want, want).Scan(&executedOK, &purgedOK, &executed, &purged, &rows); err != nil {
		t.Fatal(err)
	}
	if !executedOK || !purgedOK || rows != wantRows {
		t.Fatalf("executed=%q purged=%q rows=%q, want both sets=%q rows=%q", executed, purged, rows, want, wantRows)
	}
}
