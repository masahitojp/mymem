//go:build mymem_generated_guest

package mymem_test

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/masahitojp/mymem"
)

func TestMySQL84EndToEndSnapshotForkLive(t *testing.T) {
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
