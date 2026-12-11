# Architecture

`mymem` compiles MySQL 8.4.13 (`mysqld`) to WASIX32 WebAssembly, translates the
resulting module into pure Go with patched `wasm2go`, and runs it in-process
over an in-memory copy-on-write filesystem (`BlockMemFS`) and loopback-only
WASIX32 host sockets.

```text
Go caller (or future Python managed host)
  -> public Database / Snapshot / Live API (github.com/masahitojp/mymem)
  -> internal/generatedgo/binding -> mysql84Service (host.Service)
  -> BlockMemFS (CoW prepared.Root) + WASIX32 loopback sockets (127.0.0.1)
  -> pure-Go translated MySQL 8.4.13 (mysqld)
```

## Storage, Snapshot, and Fork

- **Process-local cold baseline**: The first fresh `Start` runs
  `mysqld --initialize-insecure --skip-networking --init-file=/db/init.sql`
  once, freezes `/db/data` (InnoDB tablespaces, `test` database, `root@127.0.0.1`,
  and generated SSL/RSA keys) into an immutable `prepared.Root`, and mounts a
  private copy-on-write view for every subsequent `Start`.
- **Snapshot**: Cleanly shuts down the source `mysqld` via SQL `SHUTDOWN`
  (`innodb_fast_shutdown=0`), joins all guest worker goroutines and WASI
  descriptors, and freezes `/db/data` via `BlockMemFS.FreezeRootAt`.
- **Fork**: Mounts the frozen `prepared.Root` onto a fresh private `BlockMemFS`
  via `MapPreparedHandles` and starts `mysqld` directly without re-initializing.
- **Live**: `internal/live` maintains a stable localhost TCP endpoint and swaps
  between freshly forked MySQL 8.4 children on `Live.Reset` after draining active
  client connections.
