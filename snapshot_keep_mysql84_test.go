package mymem_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/masahitojp/mymem"
)

func TestMySQL84KeepDatabase(t *testing.T) {
	for _, mode := range []string{"begin", "write", "read", "handler", "xa", "repeat", "half", "capacity"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
			defer cancel()
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			o := mymem.Options{}
			if mode == "capacity" {
				o.ServerOptions = map[string]string{"max_connections": "1"}
			}
			d, e := mymem.Start(ctx, o)
			must(e)
			defer d.Close()
			p := openSnapshotTestPool(t, d, mode == "repeat" || mode == "write")
			defer p.Close()
			c, e := p.Conn(ctx)
			must(e)
			defer c.Close()
			exec := func(s string) { t.Helper(); _, e := c.ExecContext(ctx, s); must(e) }
			exec("CREATE TABLE t(id INT PRIMARY KEY) ENGINE=InnoDB")
			exec("INSERT INTO t VALUES(1),(2)")
			exec("SET @keep=74")
			var id int
			must(c.QueryRowContext(ctx, "SELECT CONNECTION_ID()").Scan(&id))
			opts := mymem.SnapshotOptions{KeepDatabase: true}
			reject := func(want error) {
				t.Helper()
				s, e := d.Snapshot(ctx, opts)
				if s != nil || !errors.Is(e, want) || d.Closed() || d.Err() != nil {
					t.Fatalf("want=%v got=%v closed=%v", want, e, d.Closed())
				}
				t.Log(e)
			}
			capture := func() *mymem.Snapshot {
				t.Helper()
				s, e := d.Snapshot(ctx, opts)
				must(e)
				if d.Closed() {
					t.Fatal("source closed")
				}
				t.Cleanup(func() { s.Close() })
				return s
			}
			switch mode {
			case "begin":
				exec("BEGIN")
				reject(mymem.ErrTransactionActive)
				exec("INSERT INTO t VALUES(11)")
				reject(mymem.ErrTransactionActive)
				exec("ROLLBACK")
			case "write":
				exec("LOCK TABLES t WRITE")
				reject(mymem.ErrBusy)
				exec("UNLOCK TABLES")
			case "xa":
				xa, err := p.Conn(ctx)
				must(err)
				defer xa.Close()
				for _, q := range []string{"XA START 'x74'", "INSERT INTO t VALUES(11)", "XA END 'x74'", "XA PREPARE 'x74'"} {
					_, err = xa.ExecContext(ctx, q)
					must(err)
				}
				must(xa.Close())
				reject(mymem.ErrTransactionActive)
				exec("XA ROLLBACK 'x74'")
			case "read":
				exec("LOCK TABLES t READ")
			case "handler":
				exec("HANDLER t OPEN")
				var x int
				must(c.QueryRowContext(ctx, "HANDLER t READ FIRST").Scan(&x))
				if x != 1 {
					t.Fatal(x)
				}
			case "half":
				raw, e := d.DialContext(ctx, "tcp", fmt.Sprintf("127.0.0.1:%d", d.ConnectionInfo().Port))
				must(e)
				defer raw.Close()
				must(raw.SetReadDeadline(time.Now().Add(2 * time.Second)))
				_, e = raw.Read(make([]byte, 1))
				must(e)
				short, stop := context.WithTimeout(ctx, 150*time.Millisecond)
				defer stop()
				s, e := d.Snapshot(short, opts)
				if s != nil || !errors.Is(e, context.DeadlineExceeded) || d.Closed() {
					t.Fatalf("raw: %v", e)
				}
				must(raw.Close())
			case "capacity":
				b, e := p.Conn(ctx)
				must(e)
				reject(mymem.ErrCapacity)
				must(b.Close())
			}
			first := capture()
			if mode == "read" {
				var n int
				must(c.QueryRowContext(ctx, "SELECT COUNT(*) FROM t").Scan(&n))
				_, e = c.ExecContext(ctx, "INSERT INTO t VALUES(9)")
				var me *mysql.MySQLError
				if n != 2 || !errors.As(e, &me) || me.Number != 1099 {
					t.Fatalf("READ lost: %v", e)
				}
				t.Log(e)
				exec("UNLOCK TABLES")
			}
			if mode == "handler" {
				var x int
				must(c.QueryRowContext(ctx, "HANDLER t READ NEXT").Scan(&x))
				if x != 2 {
					t.Fatal(x)
				}
				exec("HANDLER t CLOSE")
			}
			var got, k int
			must(c.QueryRowContext(ctx, "SELECT CONNECTION_ID(),@keep").Scan(&got, &k))
			if got != id || k != 74 {
				t.Fatal(got, k)
			}
			exec("INSERT INTO t VALUES(3)")
			if mode == "repeat" {
				exec("ALTER TABLE t ADD COLUMN v INT DEFAULT 9")
				second := capture()
				exec("INSERT INTO t(id) VALUES(4)")
				must(c.Close())
				must(p.Close())
				must(d.Close())
				verifyForkCommittedOnly(t, ctx, second, "1,2,3")
			}
			for i := 0; i < 2; i++ {
				verifyForkCommittedOnly(t, ctx, first, "1,2")
			}
		})
	}
}

// A client waiting for a named lock is inside dispatch. The snapshot must
// time out and reopen the gate so the owner can release the lock.
func TestKeepDatabaseCancelDuringCommand(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	db, err := mymem.Start(ctx, mymem.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	p := openSnapshotTestPool(t, db, true)
	defer p.Close()
	owner, err := p.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	var acquired int
	if err := owner.QueryRowContext(ctx, "SELECT GET_LOCK('keep_gate',0)").Scan(&acquired); err != nil || acquired != 1 {
		t.Fatalf("lock: %v %d", err, acquired)
	}
	result := make(chan error, 1)
	go func() {
		var got int
		err := p.QueryRowContext(ctx, "SELECT GET_LOCK('keep_gate',10)").Scan(&got)
		if err == nil && got != 1 {
			err = fmt.Errorf("lock timed out")
		}
		result <- err
	}()
	for {
		var n int
		if err := owner.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.PROCESSLIST WHERE INFO = 'SELECT GET_LOCK(''keep_gate'',10)'").Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n == 1 {
			break
		}
		select {
		case err := <-result:
			t.Fatalf("waiter exited early: %v", err)
		case <-time.After(5 * time.Millisecond):
		}
	}
	short, stop := context.WithTimeout(ctx, 150*time.Millisecond)
	defer stop()
	snap, err := db.Snapshot(short, mymem.SnapshotOptions{KeepDatabase: true})
	if snap != nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("snapshot while busy: %v", err)
	}
	if _, err := owner.ExecContext(ctx, "SELECT RELEASE_LOCK('keep_gate')"); err != nil {
		t.Fatal(err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
	snap, err = db.Snapshot(ctx, mymem.SnapshotOptions{KeepDatabase: true})
	if err != nil {
		t.Fatal(err)
	}
	defer snap.Close()
}

// Stopping the scheduler does not join its workers. Hold an event inside
// a transaction until the capture attempt returns, independent of CPU speed.
func TestKeepDatabaseOutstandingEvent(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	db, err := mymem.Start(ctx, mymem.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	p := openSnapshotTestPool(t, db, false)
	defer p.Close()
	c, err := p.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	exec := func(q string) {
		t.Helper()
		if _, err := c.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	exec("CREATE TABLE t (id INT PRIMARY KEY) ENGINE=InnoDB")
	exec("SELECT GET_LOCK('keep_release', 0)")
	exec("SET GLOBAL event_scheduler=ON")
	exec(`CREATE EVENT keep_event ON SCHEDULE AT CURRENT_TIMESTAMP DO
 BEGIN
 START TRANSACTION;
 INSERT INTO t VALUES (1);
 DO GET_LOCK('keep_started',0);
 DO GET_LOCK('keep_release',30);
 COMMIT;
 END`)
	waitFor := func(q string) {
		t.Helper()
		for {
			var yes bool
			if err := c.QueryRowContext(ctx, q).Scan(&yes); err != nil {
				t.Fatal(err)
			}
			if yes {
				return
			}
			select {
			case <-ctx.Done():
				t.Fatalf("%s: %v", q, ctx.Err())
			case <-time.After(10 * time.Millisecond):
			}
		}
	}
	waitFor("SELECT IS_USED_LOCK('keep_started') IS NOT NULL")
	exec("SET GLOBAL event_scheduler=OFF")
	opts := mymem.SnapshotOptions{KeepDatabase: true}
	snap, err := db.Snapshot(ctx, opts)
	if snap != nil {
		snap.Close()
	}
	if snap != nil || !errors.Is(err, mymem.ErrBusy) || db.Closed() || db.Err() != nil {
		t.Fatalf("expected busy and usable source, snapshot=%t err=%v closed=%t failure=%v", snap != nil, err, db.Closed(), db.Err())
	}
	exec("SELECT RELEASE_LOCK('keep_release')")
	waitFor("SELECT COUNT(*)=1 FROM t")
	for {
		snap, err = db.Snapshot(ctx, opts)
		if !errors.Is(err, mymem.ErrBusy) {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(10 * time.Millisecond):
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	defer snap.Close()
	verifyForkCommittedOnly(t, ctx, snap, "1")
}
