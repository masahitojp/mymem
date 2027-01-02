# mymem

Disposable, in-process MySQL 8.4.13.1 (InnoDB) instances for Go and Python tests,
powered by pure Go translated from a pinned WASIX32 `mysqld` build over an
in-memory copy-on-write `BlockMemFS`.

- **Zero external daemon or container**: runs in-process without Docker, Wasmer,
  or a system MySQL service.
- **Fast copy-on-write `Snapshot` and `Fork`**: cold-initialized and post-seed
  `BlockMemFS` baselines let each test start an isolated server without repeating
  initialization or loading fixtures again.
- **`Live` endpoint**: stable `127.0.0.1` TCP endpoint across `Live.Reset` for
  browser/HTTP/integration test suites.

## Quickstart

Seed once and run two isolated tests with the published packages.
Follow the [Go example](https://github.com/masahitojp/mymem/blob/main/docs/quickstart.md#go)
or the [Python example](https://github.com/masahitojp/mymem/blob/main/docs/quickstart.md#python).
See [environments and limits](https://github.com/masahitojp/mymem/blob/main/docs/quickstart.md#environments-and-limits)
and [troubleshooting](https://github.com/masahitojp/mymem/blob/main/docs/quickstart.md#recovery).

For downloads from GitHub Releases, see
[verifying release files](https://github.com/masahitojp/mymem/blob/main/docs/releasing.md#verify-a-github-release-file).

See the [Go and Python compatibility policy](https://github.com/masahitojp/mymem/blob/main/docs/compatibility.md)
for supported APIs, lifecycle guarantees and migration steps from alpha.

## Identify a server in test logs

The identity snippets below require a build after beta.2. They assume an
existing database or Live endpoint.

Use `db.ServerUUID()` in Go or `db.server_uuid` in Python for the UUID
reported by `SELECT @@server_uuid`. Reading this value requires no SQL
connection. It stays available after the database closes, so it cannot
tell you whether the server is running.

A Live endpoint keeps its port when a reset replaces the server. Read the
generation and UUID together when logging the current server.

```go
id := live.Identity()
log.Printf("state=%s generation=%d uuid=%s", id.State, id.Generation, id.ServerUUID)
```

```python
identity = live.identity()
print(identity.state, identity.generation, identity.server_uuid)
```

Only a ready endpoint has a serving UUID. A later reset can change the
generation before your next query. Read the identity again after reset.

## Observe lifecycle calls

These snippets require a build after beta.2. The Go snippet assumes a
context named `ctx` in a function that returns an error.

Match `begin` and `end` by process-local event ID to see which calls are
still running. Observers run inline. Keep them short and thread-safe.

```go
ctx = mymem.WithLifecycleObserver(ctx, func(_ context.Context, e mymem.LifecycleEvent) {
    log.Printf("id=%d op=%s phase=%s outcome=%s uuid=%s", e.ID, e.Operation, e.Phase, e.Outcome, e.ServerUUID)
})
db, err := mymem.Start(ctx, mymem.Options{})
if err != nil {
    return err
}
defer db.Close()
```

```python
def log_event(event):
    print(event.id, event.operation, event.phase, event.outcome, event.server_uuid)

with mymem.observe_lifecycle(log_event), mymem.start() as db:
    with db.snapshot(max_forks=2) as snap, snap.live() as live:
        live.reset()
```

Use the observed context for each Go call. Python observes calls within the
scope. See [lifecycle events](https://github.com/masahitojp/mymem/blob/main/docs/compatibility.md#lifecycle-events)
for timing, cancellation and callback behavior.

To trace Go calls with your application's tracer, copy the
[OpenTelemetry example](https://github.com/masahitojp/mymem/blob/main/docs/opentelemetry.md).
The mymem module has no OpenTelemetry dependency.

## Use your application's test account

Pass a disposable username and password to keep the same application settings
across Start, Snapshot, Fork and Live.Reset. Point the application at the returned
host and port. Omitting all three settings preserves root with an empty password
and the `test` database.

```go
db, err := mymem.Start(ctx, mymem.Options{
    User: "app", Password: "sample7", Database: "app_test",
})
if err != nil {
    return err
}
defer db.Close()
info := db.ConnectionInfo()
fmt.Println(info.Host, info.Port) // Or pass db.DSN() to go-sql-driver/mysql.
```

For Python, install the optional driver with `python -m pip install mysql-connector-python`.
On macOS, the tested setup uses CPython 3.11 with OpenSSL 3. See the
[Connector/Python setup notes](https://github.com/masahitojp/mymem/blob/main/docs/building.md#5-application-account-verification)
for C extension requirements.

```python
import mymem
import mysql.connector

with mymem.start(user="app", password="sample7", database="app_test") as db:
    with mysql.connector.connect(**db.connection_info()) as connection:
        print(connection.database)
```

- Supply user and password together. Database defaults to `test`. Use ASCII
  letters, digits, underscores and hyphens for names (1–32 characters for users,
  1–64 for databases). The user `root` and system schemas are reserved.
  Passwords accept 1–128 printable ASCII characters, including spaces.
- The application account has privileges on the selected database. Use only
  disposable test credentials. The local passwordless administrator remains
  available. Connection info and DSNs contain the password.

### Migrating server options

Remove `innodb_snapshot_isolation` from Go `ServerOptions` and Python
`server_options`, even if set to `OFF`. Earlier alpha builds accepted this
MariaDB option without applying it. MySQL 8.4 does not support it, so
startup now returns `invalid_options`. This change leaves MySQL consistent
reads and mymem's `Snapshot` API unchanged.

### Connection limits

Set `max_connections` at startup to test pool exhaustion with fewer clients.
The supported range is **1–151**, with a default of **151**.

```go
db, err := mymem.Start(ctx, mymem.Options{
    ServerOptions: map[string]string{"max_connections": "4"},
})
```

```python
with mymem.start(server_options={"max_connections": "4"}) as db:
    print(db.connection_info()["port"])
```

Use a decimal string without signs, spaces or leading zeros. Invalid values
such as `"0"`, `"04"` and `"300"` fail at startup with `invalid_options`.
Snapshots preserve the limit across forks and Live resets. A fork cannot
override it. To change the limit, start a new instance. SQL
`SET GLOBAL max_connections` alone leaves the host's admission limit unchanged.

**Memory limitation.** The guest has a 512 MiB memory ceiling. We cap the
setting at 151 because an experimental limit of 200 allowed enough concurrent
queries to exhaust guest memory and terminate the instance
([#60](https://github.com/masahitojp/mymem/issues/60)). Even within the
supported range, memory use depends on the queries. Limit active queries in
your client pool when tests build large temporary tables.

At the configured limit, MySQL rejects ordinary
accounts with error 1040 (Too many connections). One additional session is
reserved for an administrator with `CONNECTION_ADMIN`, such as the built-in
root account. Once that session is in use, MySQL rejects further logins
with 1040. These rejections increment `Connection_errors_max_connections`.

Under sustained overload, even a new handshake may have to wait for a host
transport slot. Each full admission point waits briefly, including the Live
proxy. If no slot opens, TCP clients can still see a disconnect and Go's
in-memory `DialContext` can return `ErrCapacity`. These attempts never reach
MySQL and do not increment its rejection counter.

### Diagnose temporary table spills

Performance Schema is off in the bundled guest. To check whether a query
created internal temporary tables, take two readings on the **same
connection**. In Go, reserve a `*sql.Conn` with `pool.Conn(ctx)`. In Python,
reuse one connection and fetch the full result of each statement.

```sql
SHOW SESSION STATUS LIKE 'Created_tmp_tables';
SHOW SESSION STATUS LIKE 'Created_tmp_disk_tables';

-- Replace this example with the query under investigation.
SELECT COUNT(*) FROM (SELECT DISTINCT b FROM tt) AS x;

SHOW SESSION STATUS LIKE 'Created_tmp_tables';
SHOW SESSION STATUS LIKE 'Created_tmp_disk_tables';
```

Subtract each first reading from its second reading. For example, if the
first counter increases by 2 and the second by 0, MySQL recorded two
internal temporary tables and no disk temporary tables. A positive change
in the second counter indicates disk temporary table use.
Run no other SQL on that connection between readings. A pool may route
separate calls to different sessions, and `SHOW GLOBAL STATUS` includes
other connections. These counters measure table creations, not bytes.
They cannot tell you how much guest memory or host RAM the query used.

### Query deadlines

**Migration:** the previously ignored 30-second default is now enforced.
Tests with longer commands should set a larger budget before starting the
database. For a two-minute budget, use
`mymem.Start(ctx, mymem.Options{QueryTimeout: 2 * time.Minute})` in Go or
`mymem.start(query_timeout=120)` in Python. Python's `snap.fork()`,
`mymem.start(snapshot=snap)` and `mymem.Database(snapshot=snap)` inherit
the snapshot's budget unless you explicitly pass `query_timeout`.
Python requires a host with
`query-timeout-v1`, including when using the default or transferring a
snapshot. Upgrade any custom `MYMEM_HOST_BINARY` with the Python package.

Each SQL text command, prepare, execute and cursor fetch has a separate
elapsed deadline. A batch sent as one command shares the budget. Lock
waits, slow result delivery and waiting for `LOAD DATA LOCAL` input during
dispatch count. Idle connections, time between fetches, login, internal
control SQL and waiting behind the snapshot gate do not. Cancelling a
client request alone leaves the instance usable. If the server keeps
running that command, its deadline still applies.

Expiry invalidates **all sessions of that instance**. SQL drivers may
report a lost connection. In Go, check `errors.Is(db.Err(), mymem.ErrQueryTimeout)`
and `errors.Is(db.Err(), mymem.ErrUnusable)`. Python `db.status()` raises
`HostError` with code `unusable`, `closed=True` and a query timeout message.
Close the failed instance and start or fork another. A failed Live child
requires a reset or close. Other instances remain independent.

Termination is cooperative. CPU-bound work can continue after disconnect
and a blocked client callback can return late. Keep the normal cleanup
owner and wait on any Go `CloseAsync` handle. Fork capacity remains in
use until disposal is confirmed. If shutdown itself times out, admission
can stay blocked on that snapshot.

### Keep the source open while taking a snapshot

Use `db.Snapshot(ctx, mymem.SnapshotOptions{KeepDatabase: true})` in Go or
`db.snapshot(keep_database=True, timeout=30)` in Python to fork committed
fixtures and keep using the same sessions. Connection IDs, session variables,
temporary tables, MEMORY rows, READ locks and HANDLER cursors survive on the
source. Each fork starts without session state or temporary tables and with
empty MEMORY tables. Subsequent writes are isolated.

Leave one connection slot available for the internal administrator, keep
the event scheduler off and use a deadline. Switching the scheduler off
can leave earlier jobs running. If any remain, capture returns `ErrBusy`
in Go or `Busy` in Python. The source stays open. Retry once those jobs finish.

Capture waits for handshakes, running commands and disconnect cleanup.
New connections and commands wait during the cut. Once the filesystem cut
starts it runs to completion.

Commit or roll back open transactions and resolve prepared XA transactions
first (`ErrTransactionActive` / `TransactionActive`). Release WRITE table locks
(`ErrBusy` / `Busy`). These refusals leave the source open. A full server
returns `ErrCapacity` / `HostError(code="capacity")`. KeepDatabase cannot be
combined with Rollback.

For MyISAM, KeepDatabase uses `LOAD INDEX INTO CACHE` on each persistent
MyISAM table before capture to write out delayed key blocks. Large indexes
can increase capture time and change key cache contents. The internal
administrator needs unrestricted global `SELECT` to discover all tables,
even when the application uses only InnoDB. Application grants can stay
unchanged. If enumeration or index loading fails, no snapshot is returned.

On a fork, `CHECK TABLE` can warn that a MyISAM table was open at capture.
Check the final status and investigate any error or corruption report.

### Consuming snapshots and `Rollback`

Consuming snapshots (`Snapshot` without `KeepDatabase` / `keep_database=False`)
consume the source database once preflight succeeds.

- **Default (`Rollback: false` / `rollback=False`):** refuses with `ErrBusy` /
  `Busy` while any client connection is open or registering, retaining the
  source database.
- **Explicit rollback (`Rollback: true` / `rollback=True`):** after preflight
  passes, terminates open client sessions so pending ordinary InnoDB
  transactions roll back and only committed rows are captured. Active client
  sessions are dropped implicitly.
- **Prepared XA refusal:** both default and `Rollback` consuming snapshots
  reject prepared XA transactions (attached or detached) with
  `ErrTransactionActive` / `TransactionActive`, leaving the source open for the
  coordinator to resolve.
- **Administrator slot requirement:** snapshot preflight uses a dedicated
  internal administrator connection. If all `max_connections` plus the reserved
  `CONNECTION_ADMIN` slot are occupied, capture fails with `ErrCapacity` /
  `HostError(code="capacity")` without consuming the source.

On shared runners, bound the number of queries your clients run at once.
See [Sharing CPU on CI](https://github.com/masahitojp/mymem/blob/main/docs/shared-ci.md)
for Go and Python examples, including when to use a container CPU quota.

### Test SQL-created users with mysql.connector

Use `mymem.start(tls=True)` when your setup SQL creates password-protected
users. Connector/Python can then authenticate each user directly, including
on the first connection after a fork or Live reset. This option requires a
matching host with `server-tls-v1` and is unavailable in 0.1.0a4.

The example uses the default disposable administrator to set up a table and
a read-only account. The reader connects with its own credentials.

```python
import mymem
import mysql.connector

with mymem.start(tls=True) as db:
    with mysql.connector.connect(**db.connection_info()) as admin:
        with admin.cursor() as cur:
            cur.execute("CREATE TABLE items (id INT)")
            cur.execute("INSERT INTO items VALUES (7)")
            cur.execute("CREATE USER 'reader'@'127.0.0.1' IDENTIFIED BY 'sample7'")
            cur.execute("GRANT SELECT ON test.* TO 'reader'@'127.0.0.1'")
        admin.commit()

    reader = dict(db.connection_info(), user="reader", password="sample7")
    with mysql.connector.connect(**reader) as conn, conn.cursor() as cur:
        cur.execute("SHOW SESSION STATUS LIKE 'Ssl_cipher'")
        assert cur.fetchone()[1]  # TLS was negotiated
        cur.execute("SELECT id FROM items")
        assert cur.fetchall() == [(7,)]
        try:
            cur.execute("INSERT INTO items VALUES (8)")
        except mysql.connector.Error as exc:
            assert exc.errno == 1142  # INSERT denied
        else:
            raise AssertionError("reader unexpectedly wrote to items")
```

- **Scope.** TLS is off by default. Enabling it offers encrypted connections
  and still accepts non-TLS clients. Leave `ssl_disabled` unset in
  Connector/Python. New TLS connections incur a handshake cost.
- **Trust.** Use only for local tests. Each server generates a fresh self-signed
  certificate. The default Connector/Python settings do not verify its identity.
  The example checks encryption only. Use disposable credentials.
- **Snapshots.** Create users and grant privileges before capture. Forks and
  Live resets inherit the TLS setting and the captured grants. They get new
  certificates and empty authentication caches for extra users. Use each
  endpoint's current `connection_info()` and supply the reader's username and password.

### Login limits without TLS

mymem prepares the authentication cache for the account specified at startup
on each new server. It does not prepare users added with SQL. Even with a
correct password, the first login for such a user can fail with error 1045
(pure Python) or 2061 (C extension) in Connector/Python 26.10.0. A failed
login tells you nothing about the user's table privileges.

**Reconnection limit.** After `FLUSH PRIVILEGES`, a password change or another
cache invalidation, new non-TLS connections can fail even for the startup
account. Existing sessions can remain open. For that account, start a fresh
instance or fork a snapshot with matching credentials.

### Load local test fixtures

`LOAD DATA LOCAL INFILE` requires both the instance and the client to allow
local transfers. The server defaults to OFF. Set `local_infile` to `"ON"` or
`"OFF"` at startup with a matching host binary. Snapshots, forks and Live resets
inherit this setting. It applies to every connection to that instance and
leaves the application's database grants unchanged.

Only enable client transfers for a trusted test server. A server can request
files readable by the client. Limit access to the required fixtures where
possible. See [MySQL's LOCAL security guidance](https://dev.mysql.com/doc/refman/8.4/en/load-data-local-security.html).

For Connector/Python, opt in on the connection used for seeding:

```python
with mymem.start(user="app", password="sample7", database="app_test",
                 server_options={"local_infile": "ON"}) as db:
    with mysql.connector.connect(**db.connection_info(), allow_local_infile=True) as conn:
        with conn.cursor() as cur:
            cur.execute("CREATE TABLE items (id INT, name VARCHAR(64))")
            cur.execute("LOAD DATA LOCAL INFILE 'items.csv' INTO TABLE items FIELDS TERMINATED BY ','")
        conn.commit()
```

In Go, register just the fixture path with `github.com/go-sql-driver/mysql`.
The driver's file registration is process-wide, so remove it after seeding.

```go
db, err := mymem.Start(ctx, mymem.Options{
    User: "app", Password: "sample7", Database: "app_test",
    ServerOptions: map[string]string{"local_infile": "ON"},
})
if err != nil {
    return err
}
defer db.Close()
mysql.RegisterLocalFile("items.csv")
defer mysql.DeregisterLocalFile("items.csv")
// Use db.DSN() to create the table and load 'items.csv' as above.
```

## Isolate pytest tests with `@pytest.mark.shadow_mysql`

Keep your application's normal `mysql.connector.connect()` call. The bundled
pytest plugin prepares a database once per session (once per worker with
xdist), takes a snapshot, and routes each marked test to a fresh fork.
Committed changes stay in that test's fork.

Follow the [Python installation steps](https://github.com/masahitojp/mymem/blob/main/docs/quickstart.md#python)
through the wheel install. Activate that environment and add pytest. On
macOS, use CPython 3.11 with OpenSSL 3.

```sh
. .venv/bin/activate
python -m pip install pytest "mysql-connector-python>=9,<27"
```

In `pytest.ini`, register one test endpoint without credentials. Match the
host, port and database used by the application. Set the driver explicitly
because the plugin defaults to PyMySQL.

```ini
[pytest]
mymem_route_profiles =
    app = db.example.invalid:3306/app_test
mymem_route_drivers = mysql.connector
```

In `conftest.py`, choose the same database name and return a setup function
from `mymem_prepare`. Use the source database's connection details for setup.
Commit any seed data and close all connections before the function returns.

```python
import mysql.connector
import pytest


@pytest.fixture(scope="session")
def mymem_options():
    return dict(user="app", password="sample7", database="app_test")


@pytest.fixture(scope="session")
def mymem_prepare():
    def prepare(db):
        with mysql.connector.connect(**db.connection_info()) as conn:
            with conn.cursor() as cur:
                cur.execute("CREATE TABLE items (id INT PRIMARY KEY, label VARCHAR(20))")

    return prepare
```

Save this as `test_items.py` and run `python -m pytest -q`. Both cases can
commit the same primary key because each starts with the empty table.

```python
import mysql.connector
import pytest


@pytest.mark.shadow_mysql
@pytest.mark.parametrize("value", ["first", "second"])
def test_insert(value):
    with mysql.connector.connect(
        host="db.example.invalid", port=3306, database="app_test",
        user="app", password="sample7",
    ) as conn:
        with conn.cursor() as cur:
            cur.execute("INSERT INTO items VALUES (1, %s)", (value,))
            conn.commit()
            cur.execute("SELECT label FROM items")
            assert cur.fetchall() == [(value,)]
```

Use `pytestmark = pytest.mark.shadow_mysql` to mark an entire module.
Open new, unpooled connections inside each test. The marker takes no
arguments. Connections to other hosts or ports are unaffected, so keep
your application configured for testing.

## Repository layout

- Root Go module (`github.com/masahitojp/mymem`): guest-free public Go API
  (`Start`, `Database`, `Snapshot`, `Fork`, `Live`, `Reset`, `Close`).
- `internal/`: engine-independent core (`BlockMemFS` storage via `prepared`,
  `snapshot`, `forklimit`, `live`, `host`, `control`, `disposal`, `serveropt`,
  `entropyfs`).
- `internal/generatedgo/`: MySQL 8.4.13.1 WASIX32 host adapter and generated guest
  target (`internal/generatedgo/code/`, emitted by `scripts/translate_guest.sh`).
- `cmd/mymem-host/`: standalone/shared JSON control host binary backing the
  Python package.
- `python/`: Python package (`mymem.start`, `Snapshot`, `Fork`, `Live`,
  `Live.reset`, `pytest` plugin, SQL routing; no Django integration).
- `guest/`: pinned input digests (`guest/inputs.json`), unified MySQL 8.4
  WASIX32 patches (`guest/patches/mysql84/`), `wasm2go` patches
  (`guest/patches/wasm2go/`), and `BlockMemFS` + WASIX32 socket overlay
  (`guest/baseoverlay/`).
- `scripts/`: self-contained `build_guest.sh` and `translate_guest.sh`.

## Status

Initial repository bootstrap extracted from the validated MySQL 8.4.13 +
`BlockMemFS` + WASIX32 socket spikes. See [docs/building.md](https://github.com/masahitojp/mymem/blob/main/docs/building.md)
and [docs/architecture.md](https://github.com/masahitojp/mymem/blob/main/docs/architecture.md).

## License

Licensed under GNU General Public License v2.0 (see [LICENSE](https://github.com/masahitojp/mymem/blob/main/LICENSE) and
[THIRD_PARTY_LICENSES](https://github.com/masahitojp/mymem/blob/main/THIRD_PARTY_LICENSES)).
