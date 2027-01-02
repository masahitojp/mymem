# Seed once, isolate two tests

Choose [Go](#go) or [Python](#python). Each example starts MySQL locally,
inserts row **1** and takes one snapshot. Test A commits row **2** in its
own fork. Test B commits row **3** in a fresh fork. Seeing **1, 3** in
test B proves that the seed survived and test A's write stayed private.

These examples use the published **beta.2** packages. The server identity
and lifecycle observer examples in the README require newer code. See the
[compatibility policy](compatibility.md#public-api-by-task) for details.

Start in an empty directory for each language. You need no repository
checkout, Docker or running MySQL service. Use the default passwordless
local administrator only for disposable tests. See [supported environments and limits](#environments-and-limits)
before running on a shared machine.

## Go

Use a POSIX shell and Go 1.26.11. Downloading and compiling the generated
MySQL module for the first time can take several minutes.

```sh
export GOWORK=off
go mod init example.org/quickstart
go get github.com/masahitojp/mymem@v0.1.0-beta.2 github.com/go-sql-driver/mysql@v1.10.1
```

Save as `quickstart_test.go`. The seed pool closes before snapshot capture.
Each subtest closes its pool before releasing the fork.

```go
package quickstart

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/masahitojp/mymem"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func closeResource(t *testing.T, closeFn func() error) {
	t.Helper()
	if err := closeFn(); err != nil {
		t.Error(err)
	}
}

func seed(t *testing.T, ctx context.Context, db *mymem.Database) {
	t.Helper()
	pool, err := sql.Open("mysql", db.DSN())
	check(t, err)
	defer closeResource(t, pool.Close)

	_, err = pool.ExecContext(ctx, "CREATE TABLE items (id INT PRIMARY KEY) ENGINE=InnoDB")
	check(t, err)
	_, err = pool.ExecContext(ctx, "INSERT INTO items VALUES (1)")
	check(t, err)
}

func TestIsolation(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	db, err := mymem.Start(ctx, mymem.Options{})
	check(t, err)
	defer closeResource(t, db.Close)

	seed(t, ctx, db)
	check(t, db.WaitDisconnected(ctx))
	snap, err := db.Snapshot(ctx, mymem.SnapshotOptions{MaxForks: 1})
	check(t, err)
	defer closeResource(t, snap.Close)

	for _, id := range []int{2, 3} {
		t.Run(fmt.Sprint(id), func(t *testing.T) {
			child, err := snap.Fork(ctx)
			check(t, err)
			defer closeResource(t, child.Close)
			pool, err := sql.Open("mysql", child.DSN())
			check(t, err)
			defer closeResource(t, pool.Close)

			_, err = pool.ExecContext(ctx, "INSERT INTO items VALUES (?)", id)
			check(t, err)
			var got string
			row := pool.QueryRowContext(ctx, "SELECT GROUP_CONCAT(id ORDER BY id) FROM items")
			check(t, row.Scan(&got))
			if want := fmt.Sprint("1,", id); got != want {
				t.Fatalf("got %s, want %s", got, want)
			}
			t.Logf("ids: %s", got)
		})
	}
}
```

```sh
go test -count=1 -v -timeout=90s .
```

Look for `ids: 1,2`, then `ids: 1,3` and `PASS`. Use `-count=1` to run the
test again without reusing a cached result.

## Python

These commands use CPython 3.11 with OpenSSL 3 on macOS arm64. The wheel
includes the mymem host. Use a fresh virtual environment and the pure
Python mode of Connector/Python.

```sh
unset MYMEM_HOST_BINARY PYTHONPATH
python3.11 -m venv .venv
.venv/bin/python -m pip install --only-binary=:all: mymem==0.1.0b2 mysql-connector-python==26.10.0
```

Save as `quickstart.py`. Each insert commits immediately. The connection
closes before its fork leaves the `with` block.

```python
import mysql.connector
import mymem


def connect(db):
    return mysql.connector.connect(
        **db.connection_info(), use_pure=True, autocommit=True,
        connection_timeout=5, read_timeout=10,
    )


with mymem.start() as db:
    with connect(db) as conn, conn.cursor() as cur:
        cur.execute("CREATE TABLE items (id INT PRIMARY KEY) ENGINE=InnoDB")
        cur.execute("INSERT INTO items VALUES (1)")

    db.wait_disconnected()
    with db.snapshot(max_forks=1, timeout=60) as snap:
        for item_id in (2, 3):
            with snap.fork(timeout=10) as child, connect(child) as conn, conn.cursor() as cur:
                cur.execute("INSERT INTO items VALUES (%s)", (item_id,))
                cur.execute("SELECT id FROM items ORDER BY id")
                ids = [row[0] for row in cur.fetchall()]
                if ids != [1, item_id]:
                    raise AssertionError(f"unexpected ids: {ids}")
                print(ids)
```

```sh
.venv/bin/python -I quickstart.py
```

The script should print these two lines.

```text
[1, 2]
[1, 3]
```

## Fork or Live?

Use a fork when each test can take a new connection address. The examples
commit the seed, close all physical connections and wait for the server to
observe the disconnect. A successful default snapshot consumes the source.
Keep the snapshot open until you finish creating children. The examples
run sequentially and free the only fork slot before starting the next test.

Use Live when a browser test or long-running application needs the same
host and port across tests. Live needs at least two slots for the current
child and its replacement. Change the examples to `MaxForks: 2` or
`max_forks=2` before capture. Create the endpoint with `snap.Live(ctx)`
in Go or `snap.live()` in Python. Keep the snapshot open through all resets.
If Go returns a non-nil Live handle alongside a creation error, close
that handle and report any cleanup error.

1. Stop new requests, finish transactions and release checked-out connections.
   Close the application pool, including idle sessions. In Go, close the
   `*sql.DB` after returning any borrowed connections. In Python, a pooled
   connection's `close()` can just return it to the pool. Use unpooled
   connections if you cannot drain the pool.
2. Call `live.Reset(ctx, mymem.ResetOptions{})` or `live.reset()`.
   The default drain timeout is five seconds. Reconnect to the same address
   only after success. The new child starts from the original seed.
3. Close clients and Live before closing the snapshot at teardown.

## Recovery

- **Busy during capture or reset.** Check for open sessions first. A busy
  reset keeps the old data. In Go, use `errors.Is(err, mymem.ErrBusy)`.
  In Python, catch `mymem.Busy`. Check the source's `Closed()` or `closed`
  before retrying a failed capture. A failure after acceptance can consume it.
- **Busy after clients have drained.** Close unused forks and allow cleanup
  to finish. In Go, a standby starting with `Prewarm: 1` and `MaxForks: 2`
  can temporarily occupy the replacement slot. Retry within a deadline or
  leave more headroom. Three slots worked in [one trial](https://github.com/masahitojp/mymem/issues/67)
  but capacity depends on the workload. Avoid parsing error messages.
- **Replacement failed.** Keep traffic paused. Retry reset explicitly or
  close Live and create a new endpoint.
- **Unusable database.** In Go, check `errors.Is(db.Err(), mymem.ErrUnusable)`.
  In Python, wrap `db.status()` in a `try` block and check
  `exc.code == "unusable"` inside `except mymem.HostError as exc:`.
  Close the failed instance and start or fork another. A client timeout
  alone does not tell you whether the server stopped executing the command.

## Environments and limits

Both examples passed on macOS arm64 using the published beta.2 packages
outside the checkout. The earlier beta.1 check also ran on macOS arm64.
The Linux and Windows rows list [published wheel targets](https://github.com/masahitojp/mymem/releases/tag/v0.1.0-beta.2)
and the Python versions used for wheel checks.

| Platform | Python wheel | Quickstart verification |
| --- | --- | --- |
| macOS 15+ arm64 | CPython 3.11 with OpenSSL 3 | Go 1.26.11 with go-sql-driver/mysql 1.10.1 and CPython 3.11.18 with Connector/Python 26.10.0 (pure mode) |
| Linux x86_64 and aarch64 | manylinux 2.28 or musllinux 1.2, Python 3.12 in CI | Not run here |
| Windows amd64 | Python 3.11 in CI | Not run here |

On macOS, check the interpreter with
`python3.11 -c 'import ssl; print(ssl.OPENSSL_VERSION)'`. The pinned Linux
Connector/Python C extension needs the OpenSSL 3.2 symbol version. See
[connector setup](building.md#5-application-account-verification) for details.

Each MySQL guest has a 512 MiB memory ceiling. Host memory and the total
across multiple instances can be higher. Limit concurrent queries and fork
counts on [shared runners](shared-ci.md). The automatic fork limit is a
capacity estimate. Large sorts and temporary tables can still exhaust memory.

For application tests, see [test accounts](../README.md#use-your-applications-test-account)
and [pytest routing](../README.md#isolate-pytest-tests-with-pytestmarkshadow_mysql).
Before upgrading from alpha.13, read the [migration checklist](compatibility.md#migrating-from-alpha).
The newer Rollback and KeepDatabase behavior, enforced query deadlines and
rejection of `innodb_snapshot_isolation` arrived after alpha.13.
