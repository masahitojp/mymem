# mymem

Disposable, in-process MySQL 8.4 (InnoDB) instances for Go and Python tests,
powered by pure Go translated from a pinned WASIX32 `mysqld` build over an
in-memory copy-on-write `BlockMemFS`.

- **Zero external daemon or container**: runs in-process without Docker, Wasmer,
  or a system MySQL service.
- **Fast copy-on-write `Snapshot` and `Fork`**: cold-initialized and post-seed
  `BlockMemFS` baselines boot forked MySQL 8.4.13 instances in ~420–570 ms on
  Linux amd64.
- **`Live` endpoint**: stable `127.0.0.1` TCP endpoint across `Live.Reset` for
  browser/HTTP/integration test suites.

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
- **Reconnection limit:** Each new server prepares the MySQL authentication
  cache. After `FLUSH PRIVILEGES`, a password change or another cache invalidation,
  new Connector/Python connections may fail even with valid credentials.
  Existing sessions can remain open. Start a fresh instance or fork a snapshot
  with matching credentials. mymem does not automatically repair the cache.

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

## Repository layout

- Root Go module (`github.com/masahitojp/mymem`): guest-free public Go API
  (`Start`, `Database`, `Snapshot`, `Fork`, `Live`, `Reset`, `Close`).
- `internal/`: engine-independent core (`BlockMemFS` storage via `prepared`,
  `snapshot`, `forklimit`, `live`, `host`, `control`, `disposal`, `serveropt`,
  `entropyfs`).
- `internal/generatedgo/`: MySQL 8.4.13 WASIX32 host adapter and generated guest
  target (`internal/generatedgo/code/`, emitted by `scripts/translate_guest.sh`).
- `cmd/mymem-host/`: standalone/shared JSON control host binary backing the
  Python package.
- `python/`: Python package (`mymem.start`, `Snapshot`, `Fork`, `Live`,
  `Live.reset`, `pytest` plugin, SQL routing; no Django integration).
- `guest/`: pinned input digests (`guest/inputs.json`), unified MySQL 8.4.13
  WASIX32 patches (`guest/patches/mysql84/`), `wasm2go` patches
  (`guest/patches/wasm2go/`), and `BlockMemFS` + WASIX32 socket overlay
  (`guest/baseoverlay/`).
- `scripts/`: self-contained `build_guest.sh` and `translate_guest.sh`.

## Status

Initial repository bootstrap extracted from the validated MySQL 8.4.13 +
`BlockMemFS` + WASIX32 socket spikes. See [docs/building.md](docs/building.md)
and [docs/architecture.md](docs/architecture.md).

## License

Licensed under GNU General Public License v2.0 (see [LICENSE](LICENSE) and
[THIRD_PARTY_LICENSES](THIRD_PARTY_LICENSES)).
