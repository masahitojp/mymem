"""Disposable independent MySQL 8.4 instances and process-local prepared baselines."""
from collections.abc import Mapping
import math
from pathlib import Path
import re
import threading
import time
import uuid

from ._artifacts import ArtifactError, resolve
from ._version import PYTHON_VERSION
from ._lifecycle import LifecycleEvent, observe_lifecycle, _observed

__version__ = PYTHON_VERSION
_STARTUP_REPLY_MARGIN = 15


class HostError(RuntimeError):
    def __init__(self, message, *, code=None, stage=None, closed=False):
        super().__init__(message)
        self.code = code
        self.stage = stage
        self.closed = closed


class Busy(HostError):
    pass


class TransactionActive(HostError):
    pass


def _server_uuid(value):
    if not isinstance(value, str) or not re.fullmatch(
        r"[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}", value
    ):
        raise HostError("Invalid server UUID from host", code="protocol", stage="identity")
    return value


def _require_identity(session):
    if "server-uuid-v1" not in session.capabilities:
        raise HostError("Host lacks server-uuid-v1", code="unsupported", stage="identity")


def _positive(value):
    if not isinstance(value, (int, float)) or not math.isfinite(value) or value <= 0:
        raise ValueError("timeouts must be positive and finite")
    return value


_MAX_SQL_MODE_BYTES = 4096
_SQL_MODE_IDENT = re.compile(r"[A-Za-z][A-Za-z0-9_]*")
_FORBIDDEN_INPUT_SQL_MODES = frozenset({
    "ANSI_QUOTES",
    "NO_BACKSLASH_ESCAPES",
    "ORACLE",
    "EMPTY_STRING_IS_NULL",
    "ANSI",
    "POSTGRESQL",
    "MSSQL",
    "DB2",
    "MAXDB",
})


def _validate_sql_mode(raw):
    try:
        encoded_len = len(raw.encode("utf-8"))
    except UnicodeEncodeError as exc:
        raise HostError("invalid sql_mode encoding",
                        code="invalid_options", stage="sql_mode", closed=False) from exc
    if encoded_len > _MAX_SQL_MODE_BYTES:
        raise HostError(f"sql_mode exceeds {_MAX_SQL_MODE_BYTES} bytes",
                        code="invalid_options", stage="sql_mode", closed=False)
    if raw == "":
        return ""
    tokens = []
    for part in raw.split(","):
        tok = part.strip(" \t")
        if not tok:
            raise HostError("sql_mode contains an empty flag",
                            code="invalid_options", stage="sql_mode", closed=False)
        if not _SQL_MODE_IDENT.fullmatch(tok):
            raise HostError(f"invalid sql_mode flag {tok!r}",
                            code="invalid_options", stage="sql_mode", closed=False)
        upper = tok.upper()
        if upper in _FORBIDDEN_INPUT_SQL_MODES:
            raise HostError(f"unsupported sql_mode flag {upper!r}",
                            code="invalid_options", stage="sql_mode", closed=False)
        tokens.append(upper)
    return ",".join(tokens)


def _copy_server_options(value):
    if value is None:
        return None
    if not isinstance(value, Mapping):
        raise ValueError("server_options must be a mapping of str to str")
    copied = {}
    for key, val in value.items():
        if not isinstance(key, str) or not isinstance(val, str):
            raise ValueError("server_options keys and values must be str")
        copied[key] = val
    return copied or None


_OMITTED = object()


def _account_options(snapshot, user, password, database):
    if user is password is database is _OMITTED:
        return snapshot._account if snapshot is not None else None
    if snapshot is not None:
        raise ValueError("application account cannot be overridden on restore")
    if database is _OMITTED:
        database = "test"
    if not (isinstance(user, str) and re.fullmatch(r"[A-Za-z0-9_-]{1,32}", user)
            and user.lower() != "root"
            and isinstance(password, str) and re.fullmatch(r"[ -~]{1,128}", password)
            and isinstance(database, str) and re.fullmatch(r"[A-Za-z0-9_-]{1,64}", database)
            and database.lower() not in {"mysql", "sys", "information_schema", "performance_schema"}):
        raise HostError("Invalid application account", code="invalid_options", stage="account")
    return user, password, database


def _require_start_features(session, account, tls):
    if "query-timeout-v1" not in session.capabilities:
        raise HostError("Host lacks query-timeout-v1; use the matching new host binary/wheel",
                        code="unsupported", stage="startup_options", closed=False)
    if tls and "server-tls-v1" not in session.capabilities:
        raise HostError("Host lacks server-tls-v1", code="unsupported", stage="startup_options")
    if account is not None and "application-account-v1" not in session.capabilities:
        raise HostError("Host lacks application-account-v1", code="unsupported", stage="account")


def _reserve_target(snapshot, binary, source, handle, deadline):
    """Check the live target before spending a slot. Retire failures before yielding the turn."""
    from ._session import Session
    with snapshot._target_turn(deadline):
        target = Session(binary)
        try:
            target.retain()
        except BaseException:
            target._finish(force=True)
            raise
        try:
            _require_start_features(target, snapshot._account, snapshot._tls)
            if target.guest_identity != source.guest_identity:
                raise HostError("Snapshot guest identity mismatch", code="snapshot_failed", closed=False)
            if "fork-limit-v1" not in target.capabilities:
                raise HostError("Target host lacks fork-limit-v1", code="unsupported", stage="fork_capability")
            if snapshot._sql_mode is not None and "sql-mode-v1" not in target.capabilities:
                raise HostError("Host lacks sql-mode-v1; use the matching new host binary/wheel",
                                code="unsupported", stage="start_options", closed=False)
            if snapshot._server_options is not None and "server-options-v1" not in target.capabilities:
                raise HostError("Target host lacks server-options-v1; use the matching new host binary/wheel",
                                code="unsupported", stage="startup_options", closed=False)
            return target, snapshot._reserve(source, handle, deadline)
        except BaseException:
            target.release()
            raise


class Database:
    """A disposable MySQL instance.

    query_timeout is the per-command budget in seconds (default 30).
    Starting from a snapshot inherits its budget unless explicitly overridden.
    It includes result delivery and in-command client input. Expiry
    invalidates every connection to this instance. Close it after failure.
    Client cancellation alone does not invalidate the database.
    """

    @_observed("start")
    def __init__(self, *, host_binary=None, runtime=None, module=None, log_path=None,
                 wasmer_dir=None, query_timeout=_OMITTED, startup_timeout=120,
                 shutdown_timeout=30, snapshot=None, fork_timeout=None, sql_mode=None,
                 server_options=None, tls=_OMITTED, user=_OMITTED, password=_OMITTED, database=_OMITTED):
        if wasmer_dir is not None:
            raise ValueError("wasmer_dir is retired; generated-Go requires no Wasmer cache")
        if snapshot is not None and not isinstance(snapshot, Snapshot):
            raise TypeError("snapshot must be a live Snapshot handle; saved snapshots are no longer supported")
        if query_timeout is _OMITTED:
            query_timeout = 30 if snapshot is None else snapshot._options.get("query_timeout", 30)
        for v in (query_timeout, startup_timeout, shutdown_timeout):
            _positive(v)
        requested_log = Path(log_path).absolute() if log_path is not None else None
        if snapshot is not None and tls is not _OMITTED:
            raise ValueError("tls cannot be overridden on fork")
        if tls is not _OMITTED and not isinstance(tls, bool):
            raise TypeError("tls must be a bool")
        self._tls = snapshot._tls if snapshot is not None else tls is True
        self._account = _account_options(snapshot, user, password, database)
        if snapshot is not None and sql_mode is not None:
            raise ValueError("sql_mode cannot be set when starting from a Snapshot")
        if snapshot is not None and server_options is not None:
            raise ValueError("server_options cannot be overridden on fork")
        if sql_mode is not None and not isinstance(sql_mode, str):
            raise TypeError("sql_mode must be a str or None")
        canonical_sql_mode = None if sql_mode is None else _validate_sql_mode(sql_mode)
        effective_server_options = (_copy_server_options(server_options) if snapshot is None
                                    else _copy_server_options(getattr(snapshot, "_server_options", None)))
        from ._forklimit import wait_nanoseconds
        wait_nanoseconds(fork_timeout)
        if snapshot is None and fork_timeout is not None:
            raise ValueError("fork_timeout requires a Snapshot")
        try:
            resolved = resolve(host_binary, runtime, module)
        except ArtifactError as exc:
            raise HostError(str(exc), code=exc.code,
                            stage="platform" if exc.code == "unsupported_platform" else "artifact_validation") from exc
        self._options = dict(host_binary=resolved["host_binary"], query_timeout=query_timeout,
                             startup_timeout=startup_timeout, shutdown_timeout=shutdown_timeout)
        self._sql_mode = snapshot._sql_mode if snapshot is not None else canonical_sql_mode
        self._server_options = effective_server_options
        self._shutdown_timeout = shutdown_timeout
        self._lock = threading.RLock()
        self._closed = False
        self._logs = ""
        self._session = None
        self._handle = None
        self._remote = None
        self._close_error = None
        from ._session import Session
        transfer = None
        source_session = None
        reservation = None
        source_handle = None
        if snapshot is None:
            session = Session(resolved["host_binary"])
            try:
                session.retain()
            except BaseException:
                session._finish(force=True)
                raise
            try:
                _require_start_features(session, self._account, self._tls)
            except BaseException:
                session.release()
                raise
            if canonical_sql_mode is not None and "sql-mode-v1" not in session.capabilities:
                session.release()
                raise HostError("Host lacks sql-mode-v1; use the matching new host binary/wheel",
                                code="unsupported", stage="start_options", closed=False)
            if effective_server_options is not None and "server-options-v1" not in session.capabilities:
                session.release()
                raise HostError("Host lacks server-options-v1; use the matching new host binary/wheel",
                                code="unsupported", stage="startup_options", closed=False)
        else:
            # Only copy immutable input and retain under the parent lock.
            # Capacity/transfer waits and releases must not exclude Close.
            with snapshot._lock:
                if snapshot._closed:
                    raise ValueError("Snapshot is closed")
                session = snapshot._session
                session.retain()
                source_handle = snapshot._handle
            try:
                _require_start_features(session, self._account, self._tls)
                deadline = None if fork_timeout is None else time.monotonic() + fork_timeout
                if str(Path(resolved["host_binary"]).absolute()) == session.binary:
                    reservation = snapshot._reserve(session, source_handle, deadline)
                else:
                    source_session = session
                    session, reservation = _reserve_target(
                        snapshot, resolved["host_binary"], source_session, source_handle, deadline)
                    transfer = source_session.root / ("handoff-" + uuid.uuid4().hex)
                    from ._handoff import RemoteLease
                    self._remote = RemoteLease(snapshot, source_session, source_handle, reservation, transfer, session)
                    reply = source_session.request("handoff", handle=source_handle, reservation=reservation,
                                                   transfer_path=str(transfer), response_timeout=startup_timeout+_STARTUP_REPLY_MARGIN,
                                                   _cleanup=self._remote.late_export)
                    self._remote.exported = True
                    transfer = Path(reply["transfer_path"])
            except BaseException:
                if self._remote is None:
                    if reservation is not None:
                        try: snapshot._session.request("fork_cancel", handle=source_handle, reservation=reservation, response_timeout=5, _cleanup=False)
                        finally:
                            if session is not snapshot._session: session.release()
                            snapshot._session.release()
                    else:
                        if session is not snapshot._session:
                            session.release()
                        snapshot._session.release()
                else:
                    if session is not source_session: session.release()
                raise
        self._session = session
        self._owned_log = log_path is None
        self.log_path = requested_log if requested_log is not None else session.root / ("db-" + uuid.uuid4().hex + ".log")
        if self._remote is not None:
            self._remote.log_path, self._remote.owned_log = self.log_path, self._owned_log
        target_request_started = False
        try:
            self.log_path.parent.mkdir(parents=True, exist_ok=True)
            fields = dict(log_path=str(self.log_path), query_timeout=f"{query_timeout}s",
                          startup_timeout=f"{startup_timeout}s", shutdown_timeout=f"{shutdown_timeout}s", owned_log=self._owned_log)
            if snapshot is None or transfer is not None:
                if self._tls:
                    fields["tls"] = True
                if transfer is not None:
                    fields["transfer_path"] = str(transfer)
                if self._account is not None:
                    key = "inherited_account" if transfer is not None else "account"
                    fields[key] = dict(zip(("user", "password", "database"), self._account))
                if self._sql_mode is not None:
                    fields["sql_mode"] = self._sql_mode
                if effective_server_options is not None:
                    fields["server_options"] = dict(effective_server_options)
                target_request_started = True
                reply = session.request("start", response_timeout=startup_timeout+_STARTUP_REPLY_MARGIN,
                                        _cleanup=None if self._remote is None else self._remote.late_start, **fields)
            else:
                reply = session.request("fork", handle=source_handle, reservation=reservation,
                                        response_timeout=startup_timeout+_STARTUP_REPLY_MARGIN, **fields)
            ready = reply["database"]
            self._handle = ready["handle"]
            if self._remote is not None:
                self._remote.target_handle = self._handle
            self._server_uuid = (_server_uuid(ready.get("server_uuid"))
                                 if "server-uuid-v1" in session.capabilities else None)
            self.id = ready["id"]
            self.capabilities = tuple(ready["capabilities"])
            self.diagnostics = {key: ready[key] for key in ("pid", "runtime_pid")}
            self.diagnostics["host_pid"] = self.diagnostics.pop("pid")
            self._connection_info = {key: ready[key] for key in ("host", "port", "user", "password", "database")}
            if self._remote is not None:
                self._remote.remove_scratch()
        except BaseException:
            try:
                if self._remote is not None and not target_request_started:
                    # No target request exists to own a late result. Exported
                    # source state must still be acknowledged and reclaimed.
                    self._remote.finish({"disposed": True})
                if self._handle is not None and not session.failed:
                    try:
                        cleanup = session.request("db_close", handle=self._handle, response_timeout=shutdown_timeout+25,
                                                  _cleanup=False if self._remote is None else self._remote.late_close)
                        if self._remote is not None: self._remote.finish(cleanup)
                    except Exception:
                        pass
            finally:
                try:
                    if reservation is not None and self._remote is None:
                        session.request("fork_cancel", handle=source_handle, reservation=reservation, response_timeout=5, _cleanup=False)
                finally:
                    self._dispose()
            raise

    def _request(self, op, response_timeout=10, **fields):
        if self._closed:
            raise HostError("Database is closed", code="closed", closed=True)
        return self._session.request(op, response_timeout=response_timeout, handle=self._handle, **fields)

    def status(self):
        with self._lock:
            reply = self._request("status")
            self._logs = reply.pop("logs", self._logs)
            return reply

    @property
    def closed(self):
        if self._closed or self._session.failed:
            return True
        try:
            self.status()
        except HostError as exc:
            if exc.closed:
                return True
            raise
        return False

    @property
    def logs(self):
        with self._lock:
            if not self._closed and not self._session.failed:
                self._logs = self._request("logs").get("logs", self._logs)
            return self._logs

    @property
    def server_uuid(self):
        """Startup UUID retained after close or consuming capture, independent of health."""
        _require_identity(self._session)
        return self._server_uuid

    def connection_info(self):
        if self.closed:
            raise HostError("Database is closed", code="unusable", closed=True)
        return self._connection_info.copy()

    def wait_disconnected(self, timeout=5):
        _positive(timeout)
        deadline = time.monotonic() + timeout
        while self.status()["active_connections"]:
            if time.monotonic() >= deadline:
                raise TimeoutError("SQL connections are still active")
            time.sleep(0.005)

    def close(self):
        with self._lock:
            if self._closed:
                if self._remote is not None and self._remote.error is not None:
                    self._remote.retry()
                if self._close_error is not None:
                    raise self._close_error
                return
            try:
                if not self._session.failed:
                    reply = self._request("db_close", self._shutdown_timeout+25,
                                          _cleanup=None if self._remote is None else self._remote.late_close,
                                          _cleanup_errors=False)
                    self._logs = reply.get("logs", self._logs)
                    if self._remote is not None:
                        self._remote.finish(reply)
                elif self._remote is not None:
                    self._remote.finish({"disposed": False})
            except HostError as exc:
                reply = getattr(exc, "response", {})
                if self._remote is not None and reply:
                    self._remote.finish(reply)
                if not exc.closed or reply.get("disposed") is False or (self._remote is not None and not reply):
                    self._close_error = exc
                    raise
            except BaseException as exc:
                self._close_error = exc
                raise
            finally:
                self._dispose()

    @_observed("snapshot")
    def snapshot(self, *, max_forks=None, rollback=False, timeout=120, keep_database=False):
        """Capture a baseline for independent Forks, optionally preserving this DB.

        With keep_database=True, existing sessions retain their state. New
        commands wait while the host captures committed data. Open transactions
        and prepared XA raise TransactionActive. WRITE table locks, an enabled
        event scheduler or unfinished scheduled jobs raise Busy.
        Leave one administrator slot available and use rollback=False.
        The internal administrator needs unrestricted global SELECT to list
        MyISAM tables. Loading their indexes can increase capture time.
        Forks start without temporary tables and with empty MEMORY tables.

        Consuming snapshots (keep_database=False) consume this DB on success or
        on failure after preflight acceptance. With rollback=False (default),
        active client connections fail with Busy and retain the source. With
        rollback=True, open client sessions are terminated after preflight so
        pending ordinary transactions roll back and only committed rows are
        captured. Both modes require an available administrator connection slot
        (HostError code "capacity" on MySQL 1040) and reject prepared XA
        transactions with TransactionActive while retaining the source.
        """
        _positive(timeout)
        from ._forklimit import capacity
        limit = capacity(max_forks)
        if not isinstance(rollback, bool):
            raise ValueError("rollback must be a bool")
        if not isinstance(keep_database, bool):
            raise ValueError("keep_database must be a bool")
        if keep_database and rollback:
            raise ValueError("rollback cannot be combined with keep_database")
        if keep_database and "keep-database-v1" not in self._session.capabilities:
            raise HostError("Host lacks keep-database-v1; use the matching new host binary/wheel",
                            code="unsupported", stage="snapshot_options", closed=False)
        fields = {"keep_database": True} if keep_database else {}
        if "fork-limit-v1" not in self._session.capabilities:
            raise HostError("Host lacks fork-limit-v1; use the matching new host binary/wheel",
                            code="unsupported", stage="fork_capability", closed=False)
        with self._lock:
            try:
                reply = self._request("snapshot", response_timeout=None, rollback=rollback, timeout=f"{timeout}s", max_forks=limit,
                                      _cleanup=None if self._remote is None else self._remote.late_capture,
                                      _cleanup_errors=False, **fields)
            except HostError as exc:
                if exc.closed:
                    try:
                        if self._remote is not None and hasattr(exc, "response"):
                            self._remote.finish(exc.response)
                    finally:
                        self._dispose()
                raise
            self._logs = reply.get("logs", self._logs)
            closed = reply.get("closed", not keep_database)
            baseline = None
            try:
                baseline = Snapshot._from_host(self._session, reply["snapshot"], self._options, reply["max_forks"])
                baseline._source_uuid = self._server_uuid
                baseline._tls = self._tls
                baseline._account = self._account
                baseline._sql_mode = self._sql_mode
                baseline._server_options = dict(self._server_options) if self._server_options is not None else None
                if closed and self._remote is not None:
                    self._remote.finish(reply)
            except BaseException:
                try:
                    if baseline is not None:
                        baseline.close()
                    else:
                        self._session.request("snapshot_close", handle=reply["snapshot"], response_timeout=60, _cleanup=False)
                finally:
                    if closed:
                        self._dispose()
                raise
            if closed:
                self._dispose()
            return baseline

    def _dispose(self):
        if self._closed:
            return
        self._closed = True
        try:
            self._logs = self.log_path.read_text(errors="replace")[-16384:]
        except OSError:
            pass
        try:
            if self._owned_log and (self._remote is None or self._remote.target_done):
                self.log_path.unlink(missing_ok=True)
        finally:
            self._session.release()

    def __enter__(self):
        if self.closed:
            raise HostError("Database is closed", code="closed", closed=True)
        return self

    def __exit__(self, *exc):
        self.close()


def start(**options):
    """Start a local test database.

    tls=True offers TLS with a new self-signed identity on each server.
    It does not require encryption. Forks and Live resets inherit the setting.
    """
    return Database(**options)


from .snapshot import Snapshot
from .live import Live, LiveIdentity
from .dump import DumpImportError, import_dump

from ._prepare import PrepareCommand
