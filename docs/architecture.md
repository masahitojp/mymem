# Architecture

`mymem` compiles MySQL 8.4.13 (`mysqld`) to WASIX32 WebAssembly, translates the
resulting module into pure Go with patched `wasm2go`, and runs it in-process
over an in-memory copy-on-write filesystem (`BlockMemFS`) and a Go-host-owned
in-memory WASIX32 socket bridge (`InMemSocketBridge`).

```text
Go caller (DialContext -> buffered in-memory pipe, zero OS TCP)
  or external TCP / Python caller (127.0.0.1:port -> Go host net.Listener)
  -> public Database / Snapshot / Live API (github.com/masahitojp/mymem)
  -> internal/generatedgo/binding -> mysql84Service (host.Service)
     - single Go-owned 127.0.0.1:0 listener + server-side connection tracking
     - zero-copy handoff into InMemListener (waitSource -> Poll_oneoff)
  -> BlockMemFS (CoW prepared.Root) + WASIX32 virtual socket layer
  -> pure-Go translated MySQL 8.4.13 (mysqld)
```

## Native Wire (In-Memory Socket Bridge)

- **Zero C++ wire patches**: `mysqld` speaks its real MySQL 8.4 native wire
  protocol unchanged through standard WASIX32 socket calls.
- **Same-process Go `DialContext`**: creates a 64 KiB buffered full-duplex
  in-memory `net.Conn` (`NewBufferedPipe`) and enqueues the server end directly
  into `mysqld`'s `InMemListener` without creating any OS TCP socket.
- **External TCP / Python (`DSN`, `cmd/mymem-host`)**: `mysql84Service` owns
  the single `127.0.0.1:0` `net.Listener` (no port-reservation race), enforces
  admission and capacity, wraps the accepted `net.Conn` with server-side
  disconnect tracking, and hands it straight to `mysqld`'s accept queue without
  relay goroutines or framing copies.
- **Accurate drain tracking**: `Active()`, `Busy()`, `WaitDisconnected()`,
  `Snapshot`, and `Live.Reset` track both in-memory `DialContext` and external
  TCP connections until `mysqld` closes the server-side descriptor.

## Storage, Snapshot, and Fork

- **Embedded cold baseline**: `scripts/translate_guest.sh` pre-generates a
  compressed cold MySQL 8.4.13 datadir (`internal/generatedgo/cold_baseline.tar.gz`
  via `cmd/mymem-gen-baseline`) initialized with `--initialize-insecure`,
  `test` database, and `root@127.0.0.1`. On the first fresh `Start`, `mymem`
  inflates the embedded archive directly into a sparse `prepared.Root` (skipping
  all-zero 4 KiB blocks and falling back to live `--initialize-insecure` if the
  embedded blob is empty) and mounts a private copy-on-write view for every
  subsequent `Start`.
- **Snapshot**: Cleanly shuts down the source `mysqld` via SQL `SHUTDOWN`
  (`innodb_fast_shutdown=0`), joins all guest worker goroutines and WASI
  descriptors, and freezes `/db/data` via `BlockMemFS.FreezeRootAt`.
- **Fork**: Mounts the frozen `prepared.Root` onto a fresh private `BlockMemFS`
  via `MapPreparedHandles` and starts `mysqld` directly without re-initializing.
- **Disposable `Close()`**: Non-snapshot instances terminate cooperatively via
  `WasiStubs.Terminate(module)`, unwinding parked WASI/futex/poll waits in
  sub-millisecond time while still joining all guest goroutines cleanly.
- **Live**: `internal/live` maintains a stable localhost TCP endpoint and swaps
  between freshly forked MySQL 8.4 children on `Live.Reset` after draining active
  client connections.

## Application accounts and authentication

With application credentials configured, the Go host creates one loopback
account in the fresh instance's private datadir after internal root readiness.
It grants privileges only on the requested schema, escaping underscores in
the grant pattern. Internal management and snapshot shutdown still use root.
The default path adds no application connection.

The MySQL 8.4 `caching_sha2_password` cache lives in the server process.
The host opens a separate connection through the in-memory pipe, performs
full authentication with the Go driver and closes that connection before
returning the server or offering it as a standby. This allows the first
external TCP client to use fast authentication despite disabled TLS.
Taking an already prepared child performs no additional login.

A snapshot retains account rows and grants in the datadir and copies the
connection settings in memory. Each restored server authenticates against
those rows. A login failure aborts startup without changing privileges.
Fork and Live inherit their settings from the snapshot. The Python shared
host advertises `application-account-v1`. When switching hosts the wrapper
requires that capability on both ends and sends the inherited settings in
the private control request, outside the handoff files.

An administrative cache flush or credential change can prevent subsequent
Connector/Python logins. Ordinary reconnects rely on the cache remaining
intact. Use a fresh Start or restore an unchanged baseline to recover.
