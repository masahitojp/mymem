package mymem

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/masahitojp/mymem/internal/host"
	stored "github.com/masahitojp/mymem/internal/snapshot"
	"github.com/masahitojp/mymem/internal/timing"
)

func TestInvalidAccount(t *testing.T) {
	for _, o := range []Options{{User: "app"}, {Password: "secret"}, {Database: "db"}, {User: "root", Password: "secret"}} {
		db, err := Start(t.Context(), o)
		var h *HostError
		if db != nil || !errors.As(err, &h) || h.Code != "invalid_options" || strings.Contains(err.Error(), "secret") {
			t.Fatalf("expected invalid_options: %v", err)
		}
	}
}

func TestApplicationAccount(t *testing.T) {
	if testing.Short() {
		t.Skip("MySQL E2E")
	}
	ctx := t.Context()
	opts := Options{User: "app-7", Password: " a'?:%@/\\X\" ", Database: "app_test", SQLMode: SQLMode("STRICT_TRANS_TABLES")}
	db, err := Start(ctx, opts)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg, err := mysql.ParseDSN(db.DSN())
	if err != nil || cfg.User != opts.User || cfg.Passwd != opts.Password || cfg.DBName != opts.Database {
		t.Fatal("DSN did not round trip")
	}
	root, err := sql.Open("mysql", (&Database{info: Options{}.connectionInfo(db.info.Port)}).DSN())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if _, err = root.Exec("CREATE DATABASE appXtest"); err != nil {
		t.Fatal(err)
	}
	if err = root.Close(); err != nil {
		t.Fatal(err)
	}
	for _, inMemory := range []bool{false, true} {
		if inMemory {
			cfg.DialFunc = db.DialContext
		}
		c, err := mysql.NewConnector(cfg)
		if err != nil {
			t.Fatal(err)
		}
		pool := sql.OpenDB(c)
		defer pool.Close()
		var u, d string
		if err := pool.QueryRowContext(ctx, "SELECT CURRENT_USER(), DATABASE()").Scan(&u, &d); err != nil || u != opts.User+"@127.0.0.1" || d != opts.Database {
			t.Fatalf("identity %q %q: %v", u, d, err)
		}
		if _, err = pool.Exec("CREATE TEMPORARY TABLE allowed(i INT)"); err != nil {
			t.Fatal(err)
		}
		_, err = pool.Exec("CREATE TABLE appXtest.denied(i INT)")
		var denial *mysql.MySQLError
		if !errors.As(err, &denial) || denial.Number != 1142 {
			t.Fatalf("expected sibling database denial: %v", err)
		}
		if err = pool.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if err = db.WaitDisconnected(ctx); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(db.Logs(), opts.Password) {
		t.Fatal("password in log")
	}
}

func TestFailedApplicationLogin(t *testing.T) {
	if testing.Short() {
		t.Skip("MySQL E2E")
	}
	ctx := t.Context()
	db, err := Start(ctx, Options{User: "app", Password: "sample7"})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if db.info.Database != "test" {
		t.Fatal("missing default schema")
	}
	s, err := db.Snapshot(ctx, SnapshotOptions{MaxForks: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	// Two slots disable Live's independent standby, so each Reset starts a child.
	orig := startGeneratedHost
	defer func() { startGeneratedHost = orig }()
	fail := true
	startGeneratedHost = func(ctx context.Context, b *stored.Owned, d time.Duration, w io.Writer, o host.StartOptions) (host.Service, error) {
		if fail {
			o.Account.Password = "incorrect-test-password"
		}
		return orig(ctx, b, d, w, o)
	}
	for i := 0; i < 3; i++ {
		f, e := s.Fork(ctx)
		if f != nil || e == nil || !strings.Contains(e.Error(), "account login failed") || strings.Contains(e.Error(), "incorrect-test-password") {
			t.Fatalf("failed authentication must release lease: %v", e)
		}
	}
	fail = false
	l, err := s.Live(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	fail = true
	gen := l.Status().Generation
	if err = l.Reset(ctx, ResetOptions{}); err == nil || l.Status().Generation != gen || l.Status().State == "ready" {
		t.Fatalf("published failed child: %v", err)
	}
	fail = false
	if err = l.Reset(ctx, ResetOptions{}); err != nil {
		t.Fatal(err)
	}
}

func TestApplicationLoginOrder(t *testing.T) {
	if testing.Short() {
		t.Skip("MySQL E2E")
	}
	for _, opts := range []Options{{}, {User: "app", Password: "sample7"}} {
		dir := t.TempDir()
		t.Setenv("MYMEM_TIMING_DIR", dir)
		ctx := t.Context()
		db, err := Start(ctx, opts)
		if err != nil {
			t.Fatal(err)
		}
		s, err := db.Snapshot(ctx, SnapshotOptions{Prewarm: 1, MaxForks: 4})
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		next := readyAccountChild(t, s)
		f, err := s.Fork(ctx)
		if err != nil || f != next {
			t.Fatalf("standby miss: %v", err)
		}
		if err = f.Close(); err != nil {
			t.Fatal(err)
		}
		readyAccountChild(t, s)
		l, err := s.Live(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer l.Close()
		next = readyAccountChild(t, s)
		if err = l.Reset(ctx, ResetOptions{}); err != nil {
			t.Fatal(err)
		}
		pool, err := sql.Open("mysql", l.DSN())
		if err != nil {
			t.Fatal(err)
		}
		var port int
		err = pool.QueryRow("SELECT @@port").Scan(&port)
		pool.Close()
		if err != nil || port != next.info.Port {
			t.Fatalf("reset standby miss: %v", err)
		}
		readyAccountChild(t, s)
		if err = l.Close(); err != nil {
			t.Fatal(err)
		}
		if err = s.Close(); err != nil {
			t.Fatal(err)
		}
		paths, err := filepath.Glob(filepath.Join(dir, "*-api_startup-*.json"))
		// Start, initial standby, and one refill per Fork, Live and Reset.
		if err != nil || len(paths) != 5 {
			t.Fatalf("got %d startups, want 5: %v", len(paths), err)
		}
		for _, path := range paths {
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var trace timing.Trace
			if err = json.Unmarshal(raw, &trace); err != nil {
				t.Fatal(err)
			}
			count := 0
			published := false
			for _, event := range trace.Events {
				switch event.Name {
				case "application_login_complete":
					count++
					if published {
						t.Fatal("login after publication")
					}
				case "host_returned":
					published = true
				}
			}
			want := 0
			if opts.User != "" {
				want = 1
			}
			if !published || count != want {
				t.Fatalf("login count %d, expected %d", count, want)
			}
		}
	}
}

// Without Snapshot.Prewarm, Live prepares its own standby when capacity allows.
// Observe the completed host starts, including the asynchronous replacement.
func TestApplicationLiveStandby(t *testing.T) {
	if testing.Short() {
		t.Skip("MySQL E2E")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	db, err := Start(ctx, Options{User: "app", Password: "sample7", ServerOptions: map[string]string{"local_infile": "ON"}})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	snap, err := db.Snapshot(ctx, SnapshotOptions{MaxForks: 3})
	if err != nil {
		t.Fatal(err)
	}
	defer snap.Close()
	orig := startGeneratedHost
	defer func() { startGeneratedHost = orig }()
	ports := make(chan int, 4)
	startGeneratedHost = func(ctx context.Context, b *stored.Owned, d time.Duration, w io.Writer, o host.StartOptions) (host.Service, error) {
		svc, err := orig(ctx, b, d, w, o)
		if err == nil {
			select {
			case ports <- svc.Port():
			case <-ctx.Done():
			}
		}
		return svc, err
	}
	live, err := snap.Live(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer live.Close()
	for i := 0; i < 2; i++ {
		var want int
		select {
		case want = <-ports:
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		if i == 1 {
			if err = live.Reset(ctx, ResetOptions{}); err != nil {
				t.Fatal(err)
			}
		}
		checkLocalInfile(t, live.DSN(), true, nil)
		pool, err := sql.Open("mysql", live.DSN())
		if err != nil {
			t.Fatal(err)
		}
		var port int
		var user string
		err = pool.QueryRowContext(ctx, "SELECT @@port, CURRENT_USER()").Scan(&port, &user)
		pool.Close()
		if err != nil || port != want || user != "app@127.0.0.1" {
			t.Fatalf("Live generation %d: got port %d, user %s: %v", i, port, user, err)
		}
	}
}

func checkLocalInfile(t *testing.T, dsn string, enabled bool, inMemory *Database) {
	t.Helper()
	ctx := t.Context()
	file := filepath.ToSlash(filepath.Join(t.TempDir(), "rows.csv"))
	if err := os.WriteFile(file, []byte("7,a\n9,b\n"), 0600); err != nil {
		t.Fatal(err)
	}
	mysql.RegisterLocalFile(file)
	defer mysql.DeregisterLocalFile(file)
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if inMemory != nil {
		cfg.DialFunc = inMemory.DialContext
	}
	connector, err := mysql.NewConnector(cfg)
	if err != nil {
		t.Fatal(err)
	}
	pool := sql.OpenDB(connector)
	defer pool.Close()
	conn, err := pool.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var got bool
	if err := conn.QueryRowContext(ctx, "SELECT @@global.local_infile").Scan(&got); err != nil || got != enabled {
		t.Fatalf("local_infile=%v, want %v: %v", got, enabled, err)
	}
	_, err = conn.ExecContext(ctx, "SET GLOBAL local_infile=1")
	var denial *mysql.MySQLError
	if !errors.As(err, &denial) || denial.Number != 1227 {
		t.Fatalf("expected SET GLOBAL denial: %v", err)
	}
	if _, err := conn.ExecContext(ctx, "CREATE TEMPORARY TABLE probe(n INT, s VARCHAR(8))"); err != nil {
		t.Fatal(err)
	}
	_, err = conn.ExecContext(ctx, "LOAD DATA LOCAL INFILE '"+strings.ReplaceAll(file, "'", "''")+"' INTO TABLE probe FIELDS TERMINATED BY ','")
	if enabled && err != nil {
		t.Fatal(err)
	}
	if !enabled && (!errors.As(err, &denial) || denial.Number != 3948) {
		t.Fatalf("expected disabled LOCAL: %v", err)
	}
	var rows string
	want := ""
	if enabled {
		want = "7a,9b"
	}
	if err := conn.QueryRowContext(ctx, "SELECT COALESCE(GROUP_CONCAT(CONCAT(n,s) ORDER BY n),'') FROM probe").Scan(&rows); err != nil || rows != want {
		t.Fatalf("rows=%q, want %q: %v", rows, want, err)
	}
}

func TestLocalInfile(t *testing.T) {
	if testing.Short() {
		t.Skip("MySQL E2E")
	}
	ctx := t.Context()
	start := func(options map[string]string) *Database {
		t.Helper()
		db, err := Start(ctx, Options{User: "app", Password: "sample7", ServerOptions: options})
		if err != nil {
			t.Fatal(err)
		}
		return db
	}
	for _, prewarm := range []int{0, 1} {
		opts := map[string]string{"local_infile": "ON", "innodb_snapshot_isolation": "OFF"}
		db := start(opts)
		defer db.Close()
		opts["local_infile"] = "OFF"
		if prewarm == 0 {
			for _, settings := range []map[string]string{nil, {"local_infile": "OFF"}} {
				other := start(settings)
				checkLocalInfile(t, other.DSN(), false, nil)
				other.Close()
			}
		}
		checkLocalInfile(t, db.DSN(), true, db)
		if err := db.WaitDisconnected(ctx); err != nil {
			t.Fatal(err)
		}
		snap, err := db.Snapshot(ctx, SnapshotOptions{Prewarm: prewarm, MaxForks: 3})
		if err != nil {
			t.Fatal(err)
		}
		defer snap.Close()
		var ready *Database
		if prewarm > 0 {
			ready = readyAccountChild(t, snap)
		}
		child, err := snap.Fork(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer child.Close()
		if ready != nil && child != ready {
			t.Fatal("missed prewarmed fork")
		}
		checkLocalInfile(t, child.DSN(), true, nil)
	}
}
