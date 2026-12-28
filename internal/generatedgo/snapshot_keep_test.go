package generatedgo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/masahitojp/mymem/internal/host"
	"github.com/masahitojp/mymem/internal/snapshot"
)

func TestKeepDatabaseCommandBoundary(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, err := StartMySQL84(ctx, nil, 0, io.Discard, host.StartOptions{TLS: true})
	must(err)
	s := raw.(*mysql84Service)
	defer s.Close(ctx)

	pool := func(x *mysql84Service) *sql.DB {
		p, e := sql.Open("mysql", fmt.Sprintf("root@tcp(127.0.0.1:%d)/test?readTimeout=5s&tls=skip-verify", x.port))
		must(e)
		p.SetMaxIdleConns(0)
		return p
	}
	p := pool(s)
	defer p.Close()
	c, e := p.Conn(ctx)
	must(e)
	defer c.Close()
	_, e = c.ExecContext(ctx, "CREATE TABLE t(i INT PRIMARY KEY)")
	must(e)
	_, e = c.ExecContext(ctx, "INSERT INTO t VALUES(1)")
	must(e)
	stmt, err := c.PrepareContext(ctx, "INSERT INTO t VALUES(?)")
	must(err)
	defer stmt.Close()
	injected := errors.New("lost control session")
	s.mu.Lock()
	s.snapshotHooks = &snapshotTestHooks{beforeKeepCut: func(conn *sql.Conn) error {
		if err := conn.Close(); err != nil {
			return err
		}
		return injected
	}}
	s.mu.Unlock()
	if snap, err := s.SnapshotKeep(ctx); snap != nil || !errors.Is(err, injected) {
		t.Fatalf("unexpected capture %v, %v", snap, err)
	}
	must(c.PingContext(ctx))
	must(p.PingContext(ctx))
	cut, resume := make(chan struct{}), make(chan struct{})
	admissionWait, commandWait := make(chan struct{}), make(chan struct{})
	s.mu.Lock()
	s.snapshotHooks = &snapshotTestHooks{onKeepAdmissionWait: admissionWait, beforeKeepCut: func(*sql.Conn) error {
		s.bridge.Commands.NotifyCommandWait(commandWait)
		close(cut)
		select {
		case <-resume:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}}
	s.mu.Unlock()
	type result struct {
		v *snapshot.Owned
		e error
	}
	done := make(chan result, 1)
	go func() { v, e := s.SnapshotKeep(ctx); done <- result{v, e} }()
	select {
	case <-cut:
	case r := <-done:
		t.Fatal(r.e)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	written := make(chan error, 1)
	go func() { _, e := stmt.ExecContext(ctx, 3); written <- e }()
	dialed := make(chan error, 1)
	go func() { dialed <- p.PingContext(ctx) }()
	for commandWait != nil || admissionWait != nil {
		select {
		case err := <-written:
			t.Fatalf("write escaped gate: %v", err)
		case err := <-dialed:
			t.Fatalf("dial escaped gate: %v", err)
		case <-commandWait:
			commandWait = nil
		case <-admissionWait:
			admissionWait = nil
		case <-ctx.Done():
			t.Fatalf("gate not reached (command=%t admission=%t): %v", commandWait == nil, admissionWait == nil, ctx.Err())
		}
	}
	close(resume)
	r := <-done
	must(r.e)
	defer r.v.Close()
	must(<-written)
	must(<-dialed)
	var got string
	q := "SELECT GROUP_CONCAT(i ORDER BY i) FROM t"
	must(c.QueryRowContext(ctx, q).Scan(&got))
	if got != "1,3" {
		t.Fatal(got)
	}
	for i := 0; i < 2; i++ {
		x, e := StartMySQL84(ctx, r.v, 0, io.Discard, host.StartOptions{TLS: true})
		must(e)
		f := pool(x.(*mysql84Service))
		must(f.QueryRowContext(ctx, q).Scan(&got))
		if got != "1" {
			t.Fatal(got)
		}
		_, e = f.ExecContext(ctx, "INSERT INTO t VALUES(4)")
		must(e)
		must(f.Close())
		must(x.Close(ctx))
	}
	must(c.QueryRowContext(ctx, q).Scan(&got))
	if got != "1,3" {
		t.Fatal(got)
	}
}

func TestKeepDatabaseMyISAMRefusal(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	s := startServiceForSnapshotTest(t)
	p, err := sql.Open("mysql", fmt.Sprintf("root@tcp(127.0.0.1:%d)/test?readTimeout=5s", s.port))
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	c, err := p.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	// A nonexistent table reports failure in result rows despite Query succeeding.
	if err := preloadMyISAMIndex(ctx, c, "test.missing"); err == nil {
		t.Fatal("accepted failed preload")
	}
	exec := func(q string) {
		t.Helper()
		if _, err := c.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	exec("CREATE TABLE t(id INT PRIMARY KEY) ENGINE=MyISAM DELAY_KEY_WRITE=1")
	exec("SET GLOBAL partial_revokes=ON")
	for _, scope := range []string{"test.*", "*.*"} {
		exec("REVOKE SELECT ON " + scope + " FROM 'root'@'127.0.0.1'")
		snap, err := s.SnapshotKeep(ctx)
		if snap != nil {
			snap.Close()
		}
		if snap != nil || err == nil || !strings.Contains(err.Error(), "unrestricted global SELECT") || s.Failure() != nil {
			t.Fatalf("scope %s: snapshot=%t err=%v failure=%v", scope, snap != nil, err, s.Failure())
		}
		exec("GRANT SELECT ON " + scope + " TO 'root'@'127.0.0.1'")
		snap, err = s.SnapshotKeep(ctx)
		if err != nil {
			t.Fatalf("retry after restoring %s: %v", scope, err)
		}
		snap.Close()
	}
}
