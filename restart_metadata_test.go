package mymem_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/masahitojp/mymem"
)

// The same table name has a different definition in each source. A clean
// restart must resolve metadata from its own dictionary, even during parallel
// forks and after another child has changed the table.
func TestMySQL84ConcurrentRestartMetadata(t *testing.T) {
	if testing.Short() {
		t.Skip("MySQL E2E")
	}
	for _, typ := range []string{"int", "bigint"} {
		t.Run(typ, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
			defer cancel()
			parent, err := mymem.Start(ctx, mymem.Options{})
			if err != nil {
				t.Fatal(err)
			}
			defer parent.Close()
			seed, err := sql.Open("mysql", parent.DSN())
			if err != nil {
				t.Fatal(err)
			}
			defer seed.Close()
			if _, err := seed.ExecContext(ctx, `CREATE TABLE restart_meta (
				id `+typ+` PRIMARY KEY,
				kind ENUM('`+typ+`','other') NOT NULL DEFAULT '`+typ+`',
				flags BIT(5) NOT NULL DEFAULT b'10101',
				KEY by_kind (kind) COMMENT '`+typ+`' INVISIBLE
			) ENGINE=InnoDB ROW_FORMAT=DYNAMIC`); err != nil {
				t.Fatal(err)
			}
			wantDDL := restartTableDDL(t, ctx, seed)
			if err := seed.Close(); err != nil {
				t.Fatal(err)
			}
			if err := parent.WaitDisconnected(ctx); err != nil {
				t.Fatal(err)
			}
			snap, err := parent.Snapshot(ctx, mymem.SnapshotOptions{})
			if err != nil {
				t.Fatal(err)
			}
			defer snap.Close()
			for range 2 {
				checkRestartMetadata(t, ctx, snap, typ, wantDDL)
			}
		})
	}
}

func restartTableDDL(t *testing.T, ctx context.Context, db *sql.DB) string {
	t.Helper()
	var name, ddl string
	if err := db.QueryRowContext(ctx, "SHOW CREATE TABLE restart_meta").Scan(&name, &ddl); err != nil {
		t.Fatal(err)
	}
	return ddl
}

func checkRestartMetadata(t *testing.T, ctx context.Context, snap *mymem.Snapshot, typ, wantDDL string) {
	t.Helper()
	child, err := snap.Fork(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer child.Close()
	conn, err := sql.Open("mysql", child.DSN())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var got, key string
	err = conn.QueryRowContext(ctx, `SELECT DATA_TYPE, COLUMN_KEY FROM information_schema.columns
		WHERE table_schema = DATABASE() AND table_name = 'restart_meta' AND column_name = 'id'`).Scan(&got, &key)
	if err != nil || got != typ || key != "PRI" {
		t.Fatalf("id = %s %s, want %s PRI: %v", got, key, typ, err)
	}
	if ddl := restartTableDDL(t, ctx, conn); ddl != wantDDL {
		t.Fatalf("restarted definition:\n%s\nwant:\n%s", ddl, wantDDL)
	}
	if _, err := conn.ExecContext(ctx, "INSERT INTO restart_meta (id) VALUES (1)"); err != nil {
		t.Fatal(err)
	}
	var kind string
	var flags int
	err = conn.QueryRowContext(ctx, "SELECT kind, flags+0 FROM restart_meta WHERE id=1").Scan(&kind, &flags)
	if err != nil || kind != typ || flags != 21 {
		t.Fatalf("defaults = %s %d, want %s 21: %v", kind, flags, typ, err)
	}
	if _, err := conn.ExecContext(ctx, "ALTER TABLE restart_meta ADD COLUMN child_only INT, ALTER INDEX by_kind VISIBLE"); err != nil {
		t.Fatal(err)
	}
}
