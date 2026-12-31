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

func TestMySQL84ICURegexp(t *testing.T) {
	if testing.Short() {
		t.Skip("MySQL 8.4 E2E")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	check := func(dsn string) {
		t.Helper()
		db, err := sql.Open("mysql", dsn)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		conn, err := db.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		if _, err := conn.ExecContext(ctx, "SET NAMES utf8mb4 COLLATE utf8mb4_0900_ai_ci"); err != nil {
			t.Fatal(err)
		}
		// Use text backslashes irrespective of NO_BACKSLASH_ESCAPES. Binary
		// CHAR(92) would reject the pattern before ICU sees it.
		for _, tc := range []struct {
			expr string
			want int
		}{
			{"REGEXP_LIKE('東京',CONCAT('(?w)',CHAR(92 USING utf8mb4),'b東京'))", 1},
			{"REGEXP_LIKE('東京都',CONCAT('(?w)',CHAR(92 USING utf8mb4),'b東',CHAR(92 USING utf8mb4),'b'))", 0},
			{"REGEXP_LIKE('ภาษาไทย',CONCAT('(?w)',CHAR(92 USING utf8mb4),'bภาษา',CHAR(92 USING utf8mb4),'b'))", 1},
			{"REGEXP_LIKE(CONVERT(0x65CC81 USING utf8mb4),CONCAT('^',CHAR(92 USING utf8mb4),'X$'))", 1},
			{"REGEXP_LIKE('A',CONCAT(CHAR(92 USING utf8mb4),'N{LATIN CAPITAL LETTER A}'))", 1},
		} {
			var got int
			if err := conn.QueryRowContext(ctx, "SELECT "+tc.expr).Scan(&got); err != nil || got != tc.want {
				t.Fatalf("%s: got %d, %v, want %d", tc.expr, got, err, tc.want)
			}
		}
		var n int
		err = conn.QueryRowContext(ctx, "SELECT REGEXP_LIKE('x','[')").Scan(&n)
		var me *mysql.MySQLError
		if !errors.As(err, &me) || me.Number != 3696 || string(me.SQLState[:]) != "HY000" {
			t.Fatalf("invalid pattern: %v", err)
		}
		if err := conn.QueryRowContext(ctx, "SELECT 1").Scan(&n); err != nil || n != 1 {
			t.Fatalf("session after regexp error: %d, %v", n, err)
		}
	}
	db, err := mymem.Start(ctx, mymem.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	check(db.DSN())
	if err := db.WaitDisconnected(ctx); err != nil {
		t.Fatal(err)
	}
	snap, err := db.Snapshot(ctx, mymem.SnapshotOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer snap.Close()
	child, err := snap.Fork(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer child.Close()
	check(child.DSN())
}
