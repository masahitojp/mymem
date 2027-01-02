"""Caller-scoped lifecycle notifications. No observer crosses the host boundary."""
from contextlib import contextmanager
from contextvars import ContextVar
from dataclasses import dataclass, replace
from functools import partial, wraps
from inspect import isasyncgenfunction, iscoroutinefunction
from itertools import count
import time


@dataclass(frozen=True, slots=True)
class LifecycleEvent:
    """Paired by id in this process. Wall times and monotonic duration use ns."""
    id: int
    operation: str
    phase: str
    started_at_ns: int
    source_uuid: str | None = None
    ended_at_ns: int | None = None
    duration_ns: int | None = None
    outcome: str | None = None
    error_code: str | None = None
    server_uuid: str | None = None
    generation: int | None = None


_observer = ContextVar("mymem_lifecycle", default=None)
_ids = count(1)


@contextmanager
def observe_lifecycle(observer):
    """Observe begin/end inline in the current context. Use None to mask an outer scope."""
    if observer is not None and not callable(observer):
        raise TypeError("observer must be callable or None")
    callback = observer
    while isinstance(callback, partial):
        callback = callback.func
    for fn in (callback, getattr(callback, "__call__", None)):
        if iscoroutinefunction(fn) or isasyncgenfunction(fn):
            raise TypeError("lifecycle observer must be synchronous")
    token = _observer.set(observer)
    try:
        yield
    finally:
        _observer.reset(token)


def _notify(observer, event):
    token = _observer.set(None)
    try:
        observer(event)
    except Exception:
        # Never turn an ordinary observer error into a lost resource or retry.
        pass
    finally:
        _observer.reset(token)


def _error_code(exc):
    from . import HostError
    if isinstance(exc, HostError) and exc.code in (
        "unusable", "busy", "capacity", "closed", "transaction_active",
        "invalid_options", "unsupported", "timeout", "cancelled",
    ):
        return exc.code
    if isinstance(exc, (ValueError, TypeError)):
        return "invalid_options"
    if isinstance(exc, TimeoutError):
        return "timeout"
    return "other"


def _observed(operation):
    """Wrap the outer call so cleanup and lock release precede end delivery."""
    def decorate(fn):
        @wraps(fn)
        def call(self, *args, **kwargs):
            observer = _observer.get()
            if observer is None:
                result = fn(self, *args, **kwargs)
                return None if operation == "reset" else result

            op = operation
            if operation == "start":
                from .snapshot import Snapshot
                snapshot = kwargs.get("snapshot")
                if snapshot is not None:
                    op = "fork"
                source = snapshot._source_uuid if isinstance(snapshot, Snapshot) else None
            elif operation == "snapshot":
                source = self._server_uuid
            elif operation == "reset":
                source = self._snapshot._source_uuid
            else:
                source = self._source_uuid

            begin = LifecycleEvent(next(_ids), op, "begin", time.time_ns(), source)
            start = time.monotonic_ns()
            _notify(observer, begin)
            code = server = generation = None
            try:
                if operation == "fork":
                    # Snapshot.fork delegates to Database after validating its
                    # arguments. The delegated constructor is not another call.
                    with observe_lifecycle(None):
                        result = fn(self, *args, **kwargs)
                else:
                    result = fn(self, *args, **kwargs)
                if operation == "start":
                    server = self._server_uuid
                elif operation == "fork":
                    server = result._server_uuid
                elif operation in ("live", "reset"):
                    identity = result._initial_identity if operation == "live" else result
                    if identity is not None:
                        server, generation = identity.server_uuid, identity.generation
                return None if operation == "reset" else result
            except BaseException as exc:
                code = _error_code(exc)
                raise
            finally:
                _notify(observer, replace(
                    begin, phase="end", ended_at_ns=time.time_ns(),
                    duration_ns=time.monotonic_ns() - start,
                    outcome="ok" if code is None else "error", error_code=code,
                    server_uuid=server, generation=generation,
                ))
        return call
    return decorate
