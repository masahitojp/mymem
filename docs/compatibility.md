# Go and Python compatibility through 0.1.0

This policy covers the beta releases, release candidates and 0.1.0.
It makes no commitment for later versions. If you use an alpha release,
review the [migration checklist](#migrating-from-alpha) before upgrading.

## What stays compatible

Existing callers can rely on documented public names, arguments,
defaults, error codes and lifecycle behavior. This includes which operations
consume a database, which failures allow a retry and which state survives a
reset. New optional features must preserve existing calls and defaults.

Before making an incompatible change, maintainers must deprecate the affected
behavior in an earlier release, review the change separately and publish
release notes with a migration example. This also applies to changes that
keep a signature but change its default or who owns cleanup.

Use error codes and types for control flow. Message wording, diagnostic
stage names, log text, private modules, generated code and the host protocol
can change. Use the host shipped with the Python wheel. Upgrade a custom
`MYMEM_HOST_BINARY` together with the package.

The policy covers the documented behavior of each binding independently.
Timings, throughput, memory use and the exact automatic fork limit can vary.
Set an explicit limit when a test depends on capacity.

## Public API by task

The UUID accessors, Live identity and [lifecycle events](#lifecycle-events)
were added after beta.2. The [Quickstart](quickstart.md) uses only APIs
available in the pinned packages.

| Task | Go | Python |
| --- | --- | --- |
| Start a database | `Start(ctx, Options{…})` | `start(...)` or `Database(...)` |
| Connect | `ConnectionInfo()`, `DSN()`, `DialContext(...)` | `connection_info()` |
| Wait for clients to leave | `WaitDisconnected(ctx)` | `wait_disconnected(timeout=5)` |
| Capture a baseline | `Snapshot(ctx, SnapshotOptions{…})` | `snapshot(timeout=120, ...)` |
| Inspect capacity and fork | `MaxForks()`, `Fork(ctx)` | `max_forks`, `fork(timeout=None)` |
| Create a stable TCP endpoint | `Live(ctx)` | `live()` |
| Inspect and reset the endpoint | `Status()`, `Reset(ctx, ResetOptions{…})` | `status()`, `reset(timeout=120, drain_timeout=5)` |
| Inspect a database | `Err()`, `Closed()`, `Logs()` | `status()`, `closed`, `logs` |
| Read the server UUID | `Database.ServerUUID()` | `db.server_uuid` |
| Read the serving generation and UUID | `Live.Identity()` | `live.identity()` |
| Observe lifecycle calls | `WithLifecycleObserver`, `LifecycleEvent` | `observe_lifecycle`, `LifecycleEvent` |
| Release resources | `Close()`, database `CloseAsync(ctx)` | `close()` or a `with` block |

### Startup and connections

- Omitting account settings selects local `root` with an empty password and
  database `test`. Supply user and password together for an application
  account. Connection details can contain credentials.
- Startup, shutdown and per-command timeouts default to 120, 30 and 30 seconds,
  respectively. Go uses zero durations for these defaults. Python takes
  positive, finite seconds. In Go, use a context to set a deadline for
  `Snapshot` or `Live.Reset`. Snapshot sealing and reset cleanup can continue
  past the deadline. If reset has already committed, cancellation still
  results in success.
- Omit `SQLMode` / `sql_mode` to keep the MySQL default. Pass
  `mymem.SQLMode("")` / `sql_mode=""` to clear it. Supported startup server
  options are `local_infile` (default `OFF`) and `max_connections` (1–151,
  default 151). Both bindings accept string values.
- Both bindings offer loopback TCP. Go also supports in-memory dialing.
  Python's `tls=True` offers TLS with a self-signed identity. It defaults to
  off and is inherited by forks and Live resets.

### Choose a snapshot mode

| Mode | Before capture | After success |
| --- | --- | --- |
| Default | Commit or roll back, close physical connections including idle pool sessions, then wait for disconnect. Connected clients cause `busy`. | The source is consumed. |
| `Rollback` / `rollback=True` | After preflight, the server terminates client sessions and rolls back pending ordinary InnoDB writes. | The source is consumed. The snapshot preserves committed rows in persistent InnoDB tables. |
| `KeepDatabase` / `keep_database=True` | Finish transactions, release WRITE locks and stop scheduled work. Commands can wait during capture. | The source and its sessions remain open, retaining temporary tables and MEMORY rows. |

In all three modes, forks start without temporary tables and with empty
MEMORY tables.

Leave a connection slot for the internal administrator. Resolve prepared XA
transactions, including detached ones, before capture. A preflight refusal
leaves the source available. A consuming capture can fail after taking
ownership of the source, so check the error's closed flag before retrying.
Combining both flags raises a Go `HostError` with code `invalid_options` or
a Python `ValueError`. See the [online capture requirements](../README.md#keep-the-source-open-while-taking-a-snapshot)
for MyISAM privileges and scheduler restrictions.

### Fork, reset and cleanup

A snapshot is an immutable, process-local baseline. Writes to a fork stay
private to that fork. Keep the snapshot open while creating children or
resetting Live. Go `MaxForks: 0` and Python `max_forks=None` select a finite
automatic limit. Go also offers `Prewarm`, disabled by default. In Python,
`fork(timeout=...)` bounds the wait for capacity. Startup has its own timeout.

After beta.2, each Start, Fork and Live generation has its own UUIDv4.
Reconnecting to the same server returns the same value from `SELECT @@server_uuid`.
Through beta.2, independent servers could share the template UUID. If your
tests cache a server UUID, read it again after a successful Live reset.
Use the snapshot's application data to identify a shared seed.

`Database.ServerUUID()` in Go and `db.server_uuid` in Python retain the
startup UUID after close, failure or a consuming snapshot. This value alone
does not indicate server health.

`Live.Identity()` in Go and `live.identity()` in Python return a point-in-time
sample of state, generation and UUID. Outside the ready state the UUID is
empty in Go and `None` in Python. A busy reset preserves the old generation.
A failed replacement has no serving UUID until a successful retry.
The existing status and connection metadata formats stay unchanged.

Python reads Live identity through the host control channel. A transport
failure raises `HostError`. An older host without `server-uuid-v1` raises
`HostError` with code `unsupported` on identity access. Neither accessor
opens a MySQL connection or falls back to SQL.

Live keeps the same endpoint across resets. Close client pools first.
The default drain timeout is five seconds. A busy reset preserves the old
generation and its data. A successful reset replaces it with a fresh child
from the baseline. If replacement fails, retry reset or close Live.

Close clients, then children and Live, then the snapshot. In Go, retain any
non-nil `CloseHandle` returned by `CloseAsync`, even alongside an error.
Call `Wait(ctx)` with a usable context. Cancelling the wait leaves cleanup
running. A fork slot can remain occupied until `Disposed()` confirms cleanup.

### Handle failures

Ordinary SQL errors come from the driver. For lifecycle failures, use
`errors.Is` and `errors.As` with `*mymem.HostError` in Go, or catch
`mymem.HostError` and inspect `code` and `closed` in Python.

| Condition | Go | Python | Recovery |
| --- | --- | --- | --- |
| Busy | `ErrBusy` | `Busy` | Remove the blocker and retry. |
| Active transaction | `ErrTransactionActive` | `TransactionActive` | Finish the transaction or resolve prepared XA. |
| Capacity exhausted | `ErrCapacity` | `capacity` | Release the required resource before retrying. |
| Closed handle | `ErrClosed` | `closed` or `unusable`, depending on the operation | Obtain a new handle. |
| Instance invalidated | `ErrUnusable` | `unusable` | Close the instance and start or fork a replacement. |

After `db.close()` in Python, `db.status()` raises `HostError` with
`code="closed"`. Calling `db.connection_info()` raises `HostError` with
`code="unusable"`. Both errors have `closed=True`.

### Python test integration

Use `mymem.import_dump` to load fixtures or return a callback or
`mymem.PrepareCommand` from `mymem_prepare`. The pytest plugin uses
`mymem_options` and `mymem_max_forks` for setup. Its `mymem_snapshot`,
`mymem_fork`, `mymem_connection_info` and `mymem_app_db` fixtures support
per-test isolation. The supplied fork waits up to 30 seconds for capacity
by default (`mymem_fork_timeout`).

[`@pytest.mark.shadow_mysql`](../README.md#isolate-pytest-tests-with-pytestmarkshadow_mysql)
takes no arguments and redirects only registered targets. The default driver
is PyMySQL. Select `mysql.connector` explicitly when using Connector/Python.

## Lifecycle events

Go `WithLifecycleObserver` and Python `observe_lifecycle` select one callback
per caller context. The innermost registration wins. Pass `nil` or `None` to
mask it. Registration does not follow a database handle. Pass the context
to each Go goroutine. In Python, set the scope in each worker or explicitly
propagate the context using `contextvars.copy_context()`.

Each public `start`, `snapshot`, `fork`, `live` or `reset` emits a `begin`
before validation and an `end` after the operation releases its locks.
Python construction from a snapshot counts as one fork. Close, SQL,
standby creation and internal retries emit no lifecycle events.
IDs distinguish concurrent calls within a process. Ends can arrive out of
order. An unmatched begin can indicate an operation still in progress.
Use an independent timer if you need an alert.

- Go uses `StartedAt`, `EndedAt` and monotonic `Duration`. Python uses Unix
  `started_at_ns`, `ended_at_ns` and monotonic `duration_ns`. Elapsed time
  includes the begin callback and excludes the end callback.
- The end outcome is `ok` or `error`. An error carries a coarse category,
  with `other` as fallback. Raw errors, SQL and credentials are excluded.
  The Go callback receives the caller's context with observation masked.
  Treat its values as private application data.
- Source UUID identifies the snapshot source. Server UUID identifies the
  successful start, fork or serving Live generation. A successful reset
  reports its own committed generation even if cancellation follows commit.
  Check `HasGeneration` in Go or compare against `None` in Python because
  generation zero is valid. Older hosts can omit identities.
- Observers execute synchronously on the calling goroutine or thread.
  Python rejects async functions and objects with async `__call__` at
  scope entry with `TypeError`. Return values are ignored, so synchronous
  wrappers must not return coroutines for mymem to await.
  A slow callback delays return and can consume deadline budget. Reading
  status is allowed. Avoid lifecycle mutations. Callback panics in Go and
  ordinary Python exceptions are isolated. Process termination, Goexit and
  Python process-control exceptions are outside this guarantee.

## Migrating from alpha

1. Remove `innodb_snapshot_isolation` from `ServerOptions` / `server_options`,
   even when set to `OFF`. Earlier builds silently ignored this MariaDB option.
   The host now rejects it with `invalid_options`.
2. Review long-running commands. The previously ignored 30-second budget now
   applies to each external command, including lock waits and result delivery.
   For two minutes, use `mymem.Options{QueryTimeout: 2 * time.Minute}` or
   `mymem.start(query_timeout=120)`. Expiry invalidates all sessions on that
   instance. Go exposes `ErrQueryTimeout` and `ErrUnusable` through `db.Err()`.
   Python's `db.status()` raises `HostError` with `code="unusable"` and
   `closed=True`. Python requires a host with `query-timeout-v1` even for the
   default budget. See [query deadlines](../README.md#query-deadlines).
3. Audit callers that set `Rollback` or `rollback=True`. Remove the flag if
   a connected client should prevent capture. Keeping it explicitly allows
   disconnection and loss of uncommitted ordinary InnoDB writes.
4. To keep the source open, use `mymem.SnapshotOptions{KeepDatabase: true}`
   or `db.snapshot(keep_database=True)`. Earlier builds could reject this mode
   as unsupported. After success, the caller still owns the source and must
   close it separately.
