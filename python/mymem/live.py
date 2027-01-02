"""Stable local endpoint over private children owned by the Go host."""
import threading
import uuid
from typing import NamedTuple

from ._lifecycle import _observed


class LiveIdentity(NamedTuple):
    """One endpoint observation. Only a ready generation has a serving UUID."""
    state: str
    generation: int
    server_uuid: str | None


def _identity(value, *, committed=False):
    from . import HostError, _server_uuid
    if isinstance(value, dict):
        state = value.get("state")
        generation = value.get("generation")
        if type(generation) is int and generation >= 0:
            if state == "ready":
                return LiveIdentity(state, generation, _server_uuid(value.get("server_uuid")))
            if (not committed and state in ("draining", "switching", "failed", "closed")
                    and value.get("server_uuid") == ""):
                return LiveIdentity(state, generation, None)
    raise HostError("Invalid Live identity from host", code="protocol", stage="identity")


class Live:
    """Create with Snapshot.live(); quiesce app work/connections before reset."""

    def __init__(self, *args, **kwargs):
        raise TypeError("Create a Live with Snapshot.live()")

    @classmethod
    def _from_snapshot(cls, snapshot):
        from . import HostError
        self = cls.__new__(cls)
        self._lock = threading.RLock()
        self._closed = self._closing = False
        self._close_done = threading.Event()
        self._close_error = None
        self._handle = None
        self._identity_generation = 0
        self._status = {"state": "closed", "generation": 0, "active_connections": 0}
        with snapshot._lock:
            if snapshot._closed:
                raise HostError("Snapshot is closed", code="closed", stage="live_precondition", closed=False)
            if snapshot.max_forks < 2:
                raise HostError("Live requires max_forks >= 2; capture with an explicit limit of at least 2",
                                code="invalid_options", stage="live_precondition", closed=False)
            if snapshot._admission_error is not None:
                raise snapshot._admission_error
            session = snapshot._session
            if "live-v1" not in session.capabilities:
                raise HostError("Host lacks live-v1; use the matching new host binary/wheel",
                                code="unsupported", stage="live_capability", closed=False)
            session.retain()
            self._session = session
            self._snapshot = snapshot
            options = snapshot._options.copy()
        try:
            reply = session.request("live_create", handle=snapshot._handle,
                                    log_path=str(session.root / ("live-" + uuid.uuid4().hex)),
                                    response_timeout=options["startup_timeout"] + 15)
            ready = reply["live"]
            self._handle = ready["handle"]
            self._info = {k: ready[k] for k in ("host", "port", "user", "password", "database")}
            self._status = reply["status"]
            # Hosts predating lifecycle events may support UUIDs but omit this field.
            initial = reply.get("initial_identity")
            self._initial_identity = _identity(initial) if initial is not None else None
        except BaseException as original:
            try:
                if self._handle is not None and not session.failed:
                    session.request("live_close", handle=self._handle, response_timeout=None)
            except BaseException as cleanup:
                raise BaseExceptionGroup("Live creation and cleanup failed", [original, cleanup])
            finally:
                session.release()
            raise
        return self

    @property
    def closed(self):
        with self._lock:
            return self._closed or self._session.failed

    def connection_info(self):
        """Endpoint metadata stays readable after Close; then it cannot be used."""
        return self._info.copy()

    def _request(self, op, **fields):
        from . import HostError
        with self._lock:
            if self._closed or self._closing:
                raise HostError("Live is closed", code="closed", stage="live_control", closed=True)
            handle = self._handle
        return self._session.request(op, handle=handle, response_timeout=None, **fields)

    def identity(self):
        """Read a coherent state, generation and UUID from the host without SQL."""
        from . import _require_identity
        _require_identity(self._session)
        with self._lock:
            if self._closed:
                return LiveIdentity("closed", self._status["generation"], None)
        reply = self._request("live_identity")
        observed = _identity(reply.get("identity"))
        with self._lock:
            if self._closed:
                return LiveIdentity("closed", self._status["generation"], None)
            # Identity has no connection counts. Keep its generation separate
            # rather than combining fields sampled at different times.
            self._identity_generation = max(self._identity_generation, observed.generation)
        return observed

    def _remember_status(self, status):
        # Replies can arrive out of order. Caller holds _lock.
        if not self._closed and status["generation"] >= self._status["generation"]:
            self._status = status

    def status(self):
        with self._lock:
            if self._closed:
                return self._status.copy()
        reply = self._request("live_status")
        with self._lock:
            self._remember_status(reply["status"])
            return self._status.copy()

    @_observed("reset")
    def reset(self, *, timeout=120, drain_timeout=5):
        """Restore baseline after all physical SQL sessions close.

        Busy preserves the current generation. Replacement failure refuses SQL
        until an explicit successful reset. Any exception stops test admission.
        The host owns the deadline and the reset's authoritative commit outcome;
        compensating cleanup may outlast timeout.
        """
        return self._reset(timeout, drain_timeout)

    def _reset(self, timeout, drain_timeout):
        from . import _positive
        for value in (timeout, drain_timeout):
            if isinstance(value, bool):
                raise ValueError("timeouts must be positive finite numbers")
            _positive(value)
        # Include cleanup retries in this recovery attempt's boundary: debt
        # arriving during a retry must survive this Reset's successful reply.
        with self._snapshot._lock:
            debt_version = self._snapshot._debt_version
        with self._session._lock:
            owners = [o for o in self._session._handoffs if o.parent() is self._snapshot and o.error is not None]
        for owner in owners:
            owner.retry()
        reply = self._request("live_reset", timeout=f"{timeout}s", drain_timeout=f"{drain_timeout}s")
        with self._snapshot._lock:
            if self._snapshot._debt_version == debt_version:
                self._snapshot._admission_error = None
        with self._lock:
            self._remember_status(reply["status"])

        # Keep the per-call result separate from the latest endpoint status.
        if "server-uuid-v1" in self._session.capabilities:
            return _identity(reply.get("committed_identity"), committed=True)

    def close(self):
        with self._lock:
            first = not self._closing
            self._closing = True
        if not first:
            self._close_done.wait()
            if self._close_error is not None:
                raise self._close_error
            return
        try:
            if not self._session.failed:
                reply = self._session.request("live_close", handle=self._handle, response_timeout=None)
                with self._lock:
                    self._remember_status(reply.get("status", self._status))
        except BaseException as exc:
            self._close_error = exc
            raise
        finally:
            with self._lock:
                self._closed = True
                generation = max(self._status["generation"], self._identity_generation)
                self._status = dict(self._status, state="closed", generation=generation)
            try:
                self._session.release()
            finally:
                self._close_done.set()

    def __enter__(self):
        if self.closed:
            from . import HostError
            raise HostError("Live is closed", code="closed", stage="live_control", closed=True)
        return self

    def __exit__(self, kind, original, traceback):
        try:
            self.close()
        except BaseException as cleanup:
            if original is not None:
                raise BaseExceptionGroup("Application and Live cleanup failed", [original, cleanup])
            raise
