# Architecture

`mymem` compiles MySQL 8.4.13.1 (`mysqld`) to WASIX32 WebAssembly, translates the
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
  -> pure-Go translated MySQL 8.4.13.1 (mysqld)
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

- **Guest linear memory**: Each instance has a private 512 MiB address-space
  reservation, not 512 MiB of committed RAM. On macOS, mymem prefers anonymous
  memory to avoid file-backed heap faults during startup. This gives each live
  guest its own copy of the initial data segments. If that mapping fails, or on
  other platforms, mymem tries a private copy-on-write mapping of the shared
  data image, then falls back to Go-managed memory. The guest still runs its
  initializers, and mapped memory is released after its workers have exited.
- **Embedded cold baseline**: `scripts/translate_guest.sh` pre-generates a
  compressed cold MySQL 8.4.13.1 datadir (`internal/generatedgo/cold_baseline.tar.gz`
  via `cmd/mymem-gen-baseline`) initialized with `--initialize-insecure`,
  `test` database, and `root@127.0.0.1`. On the first fresh `Start`, `mymem`
  inflates the embedded archive directly into a sparse `prepared.Root` (skipping
  all-zero 4 KiB blocks and falling back to live `--initialize-insecure` if the
  embedded blob is empty) and mounts a private copy-on-write view for every
  subsequent `Start`.
- **Server identity** is assigned after mounting the private datadir and
  before starting each serving guest, including prewarmed forks. The Go host
  uses `crypto/rand` to write a UUIDv4 to the private `auto.cnf`. Concurrent
  guests can generate duplicate UUIDs if left to initialize this file
  themselves. The shared root and captured GTID history stay intact. A missing
  file is created. Unexpected contents stop startup to preserve unknown settings.
  The host retains the UUID written to disk. Each snapshot keeps its source
  identity separately from each child's UUID. Live reads state, generation
  and serving UUID under the endpoint mutex. Reset captures the committed
  pair while replacing the child. A control reply can carry a newer status
  sample if another reset completed in the meantime.
- **Query deadlines** use the guest command gate after admission. The
  per-session timer covers COM_QUERY, COM_STMT_PREPARE, COM_STMT_EXECUTE
  and COM_STMT_FETCH. Each callback checks both the session object and
  the active command under the gate mutex. Leave checks the monotonic
  deadline too, so a delayed callback cannot lose an expiry. The gate
  publishes the first timeout under the service mutex. Transport shutdown
  and cooperative termination run separately because bridge closure
  reenters the gate. Guest exit preserves the original failure.
- **Control connections** bind the session ID in the protocol-10 server
  greeting on the host-created server pipe before authentication. The
  greeting precedes TLS. External TCP and DialContext sessions never use
  this wrapper, including clients logged in as root. An initial error
  packet passes through to the driver. An invalid or unbound greeting
  closes the control pipe. Close discards any partial greeting.
- **Cross-host Python forks** check the target host's capabilities before
  reserving a slot. Each snapshot allows one unreserved target process
  at a time. Other cross-host callers wait without launching a process.
  They share one deadline per request across this wait and slot acquisition.
  Target startup and cleanup can still outlast that deadline. Local forks
  and snapshot close do not acquire the target lock. The
  [TLA+ models](formal/query-timeout/) cover this admission rule and query
  timeout ordering.
- **Online snapshot** (`KeepDatabase`) pauses host admission and pins one
  private administrator connection. The per-instance WASIX command gate
  tracks authentication, dispatch and teardown. Idle packet reads stay
  outside the gate. MySQL reports transaction and WRITE lock state on
  command exit. Once active work drains, only the pinned session can issue
  commands. A separate counter tracks scheduled jobs from before thread
  creation through cleanup, including failed spawns. Capture refuses with
  `busy` while any remain, since a job could be waiting on a paused client.
  New jobs wait at the sealed gate. The administrator also checks the
  scheduler setting and XA recovery list and runs
  `LOAD INDEX INTO CACHE` for each persistent MyISAM table before
  `FLUSH ENGINE LOGS`. A global read lock would conflict with READ locks
  and HANDLER cursors. `BlockMemFS.CutRootAt` takes an atomic copy-on-write
  root while the source keeps writable handles. Each fork performs InnoDB
  recovery on its own copy. The host releases the gate locally even if the
  control connection fails. The [KeepDatabase TLA+ model](formal/keep-database/)
  checks capture ordering, failure handling and progress under finite load.
- **MyISAM index consistency** depends on the pinned guest's
  `storage/myisam/mi_preload.cc` flushing delayed key blocks before preload.
  While the gate is sealed, the control connection verifies global SELECT
  visibility, enumerates tables across schemas, and requires an explicit
  successful status row per table. `FLUSH ENGINE LOGS` alone leaves delayed
  key blocks in memory. Recheck `TestKeepDatabaseMyISAMDelayedIndexes` on
  guest upgrades, including primary and secondary reads before `CHECK TABLE`.
- **Consuming snapshot**: Cleanly shuts down the source `mysqld` via SQL `SHUTDOWN`
  (`innodb_fast_shutdown=1`), joins all guest workers, closes WASI descriptors,
  and freezes `/db/data` via `BlockMemFS.FreezeRootAt`. During pre-DD shutdown,
  a per-instance WASIX event interrupts the InnoDB master's one-second sleep.
  The server still waits for the separate acknowledgement that the master has
  finished using the data dictionary.
- **Fork**: Mounts the frozen `prepared.Root` onto a fresh private `BlockMemFS`
  via `MapPreparedHandles` and starts `mysqld` directly without re-initializing.
  During InnoDB startup, the WASIX32 guest constructs each 64-bit atomic in
  the `recent_written` and `recent_closed` redo rings once. C++20 value
  initialization zeros every slot, even on reused storage, before the rings
  are published. The capacities and live atomic operations are unchanged.
  If the purge coordinator is still initializing, the
  WASIX guest rechecks its state after 1 ms, then every 50 ms as upstream does.
  The shorter first wait does not bypass the purge or SQL readiness checks.
- **Dictionary restart**: During a full, normal restart, `create_tables()` can
  reuse the parsed outer `SYSTEM_TABLES` property within the same MySQL thread.
  Each lookup still fetches the current value and checks its length and every
  byte before reuse. The WASIX guest compares complete eight-byte chunks and
  then any remaining bytes. A mismatch triggers a fresh parse.
  Outside that lookup, table, column and index options created by the same
  restart thread can refer to their guest's immutable sets of permitted key
  names. Clones retain those references, not pointers to the source object.
  Option values and non-static key sets remain independently owned, and key
  validation is unchanged.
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
external TCP client to use fast authentication even when TLS is disabled.
Taking an already prepared child performs no additional login.

A snapshot retains account rows and grants in the datadir and copies the
configured application's connection settings in memory. Each restored server
performs the startup login only for that account. A login failure aborts
startup without changing privileges.
Fork and Live inherit their settings from the snapshot. The Python shared
host advertises `application-account-v1`. When switching hosts the wrapper
requires that capability on both ends and sends the inherited settings in
the private control request, outside the handoff files.

Accounts created later through SQL have no automatic login step. A full
login through a compatible client can populate the cache for one server
process. Fork and Live.Reset replace that process state, so the first
non-TLS Connector/Python connection for an additional user can fail again. A
successful CREATE USER or GRANT alone does not populate the cache.

An administrative cache flush or credential change can also prevent
subsequent non-TLS Connector/Python logins for the configured account. A fresh
Start or a restore with matching credentials prepares that account again.

## Optional TLS for Python test instances

`mymem.start(tls=True)` requires the `server-tls-v1` host capability. The
shared host carries the flag in its baseline. A transfer checks the target
capability before exporting and sends the flag on the target start request.
A fork cannot override it. The default does no certificate generation.

Before starting each TLS-enabled server, including standby children, Go
generates a P-256 key and self-signed certificate for 127.0.0.1. The files live
in the guest's private in-memory /db directory outside the captured /db/data.
The server uses explicit paths to avoid the packaged baseline's shared TLS
identity. The internal readiness connection trusts only the fresh certificate
and checks the address. Startup cannot succeed with a plaintext fallback.

External TCP clients choose whether to negotiate TLS. Connector/Python can
perform full `caching_sha2_password` authentication over TLS without a previous
login for the SQL-created user. Clients do not inherit the host's certificate
trust. There is no stable CA or production identity guarantee. Live keeps the
endpoint address across resets while the certificate changes with the server.
