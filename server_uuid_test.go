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
