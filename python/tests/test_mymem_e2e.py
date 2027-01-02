"""End-to-end verification of the Python mymem API against a built mymem-host.

Run with:
    PYTHONPATH=python MYMEM_HOST_BINARY=/path/to/mymem-host python3 -m unittest discover -s python/tests -v
"""
from __future__ import annotations

from concurrent.futures import ThreadPoolExecutor
import os
import threading
from unittest import mock
import socket
import struct
import time
import unittest
import uuid

import mymem


class _TinyMySQLClient:
    """Minimal stdlib MySQL 8.4 wire client (empty password root over TCP)."""

    def __init__(self, host: str, port: int, user: str = "root", database: str = "test", timeout: float = 30.0):
        self._sock = socket.create_connection((host, port), timeout=timeout)
        self._sock.settimeout(timeout)
        self._handshake(user, database)

    def _recv_exact(self, n: int) -> bytes:
        buf = bytearray()
        while len(buf) < n:
            chunk = self._sock.recv(n - len(buf))
            if not chunk:
                raise ConnectionError("unexpected EOF from MySQL server")
            buf.extend(chunk)
        return bytes(buf)

    def _read_packet(self) -> tuple[int, bytes]:
        header = self._recv_exact(4)
        length = header[0] | (header[1] << 8) | (header[2] << 16)
        seq = header[3]
        payload = self._recv_exact(length)
        return seq, payload

    def _write_packet(self, seq: int, payload: bytes) -> None:
        n = len(payload)
        header = bytes((n & 0xFF, (n >> 8) & 0xFF, (n >> 16) & 0xFF, seq & 0xFF))
        self._sock.sendall(header + payload)

    @staticmethod
    def _parse_err(payload: bytes) -> RuntimeError:
        errno = struct.unpack_from("<H", payload, 1)[0]
        msg = payload[3:].decode("utf-8", errors="replace")
        return RuntimeError(f"MySQL error {errno}: {msg}")

    def _handshake(self, user: str, database: str) -> None:
        seq, greeting = self._read_packet()
        if not greeting or greeting[0] == 0xFF:
            raise self._parse_err(greeting)
        # Capability flags: CLIENT_LONG_PASSWORD | CLIENT_FOUND_ROWS | CLIENT_LONG_FLAG |
        # CLIENT_CONNECT_WITH_DB | CLIENT_PROTOCOL_41 | CLIENT_SECURE_CONNECTION | CLIENT_PLUGIN_AUTH
        caps = 0x00000001 | 0x00000002 | 0x00000004 | 0x00000008 | 0x00000200 | 0x00008000 | 0x00080000
        body = bytearray()
        body.extend(struct.pack("<II B", caps, 16 * 1024 * 1024, 45))  # utf8mb4_general_ci (45)
        body.extend(b"\x00" * 23)
        body.extend(user.encode("utf-8") + b"\x00")
        body.append(0)  # empty auth response length for empty password
        body.extend(database.encode("utf-8") + b"\x00")
        body.extend(b"caching_sha2_password\x00")
        self._write_packet(seq + 1, bytes(body))

        while True:
            _, resp = self._read_packet()
            if not resp:
                raise ConnectionError("empty handshake response")
            tag = resp[0]
            if tag == 0x00:
                return
            if tag == 0x01 and len(resp) >= 2 and resp[1] == 0x03:
                # caching_sha2_password fast auth success; OK packet follows
                continue
            if tag == 0xFF:
                raise self._parse_err(resp)
            raise RuntimeError(f"unexpected handshake packet tag 0x{tag:02x}")

    @staticmethod
    def _read_lenenc_int(data: bytes, pos: int) -> tuple[int | None, int]:
        first = data[pos]
        if first < 0xFB:
            return first, pos + 1
        if first == 0xFB:
            return None, pos + 1
        if first == 0xFC:
            return struct.unpack_from("<H", data, pos + 1)[0], pos + 3
        if first == 0xFD:
            v = data[pos + 1] | (data[pos + 2] << 8) | (data[pos + 3] << 16)
            return v, pos + 4
        return struct.unpack_from("<Q", data, pos + 1)[0], pos + 9

    def query(self, sql: str) -> list[tuple[str | None, ...]]:
        self._write_packet(0, b"\x03" + sql.encode("utf-8"))
        _, first = self._read_packet()
        if not first:
            raise ConnectionError("empty query response")
        if first[0] == 0x00:
            return []
        if first[0] == 0xFF:
            raise self._parse_err(first)
        col_count, _ = self._read_lenenc_int(first, 0)
        assert col_count is not None
        for _ in range(col_count):
            self._read_packet()
        _, eof = self._read_packet()
        if eof[0] != 0xFE:
            raise RuntimeError(f"expected column EOF packet, got 0x{eof[0]:02x}")
        rows: list[tuple[str | None, ...]] = []
        while True:
            _, pkt = self._read_packet()
            if pkt[0] == 0xFE and len(pkt) < 9:
                break
            if pkt[0] == 0xFF:
                raise self._parse_err(pkt)
            pos = 0
            vals: list[str | None] = []
            for _ in range(col_count):
                n, pos = self._read_lenenc_int(pkt, pos)
                if n is None:
                    vals.append(None)
                else:
                    vals.append(pkt[pos : pos + n].decode("utf-8"))
                    pos += n
            rows.append(tuple(vals))
        return rows

    def close(self) -> None:
        try:
            self._write_packet(0, b"\x01")
        except OSError:
            pass
        self._sock.close()

    def __enter__(self) -> "_TinyMySQLClient":
        return self

    def __exit__(self, *args) -> None:
        self.close()


def _connect(info: dict) -> _TinyMySQLClient:
    return _TinyMySQLClient(
        host=info["host"],
        port=info["port"],
        user=info["user"],
        database=info["database"],
    )


class TestMyMemPythonE2E(unittest.TestCase):
    def test_lifecycle_observer(self):
        if not os.environ.get("MYMEM_HOST_BINARY") and not (mymem._artifacts.NATIVE_ROOT / "manifest.json").is_file():
            self.skipTest("requires a host")
        events = []
        statuses = []
        caller = threading.get_ident()

        def observe(event):
            events.append((threading.get_ident(), event))
            if event.operation == "reset":
                statuses.append(live.status()["generation"])
            raise RuntimeError("observer failure")

        with mymem.observe_lifecycle(observe), mymem.start() as db:
            with db.snapshot(max_forks=4) as snap:
                with self.assertRaises(ValueError):
                    snap.fork(sql_mode="invalid")
                with snap.fork() as child:
                    child_id = child.server_uuid
                with mymem.start(snapshot=snap) as sibling:
                    sibling_id = sibling.server_uuid
                with snap.live() as live:
                    initial = live.identity()
                    self.assertIsNone(live.reset())
                    current = live.identity()
        self.assertEqual(statuses, [0, 1])
        self.assertTrue(all(tid == caller for tid, _ in events))
        pairs = [e for _, e in events]
        expected = ["start", "snapshot", "fork", "fork", "fork", "live", "reset"]
        self.assertEqual([e.operation for e in pairs], [op for op in expected for _ in range(2)])
        self.assertEqual(len({e.id for e in pairs}), len(expected))
        for begin, end in zip(pairs[::2], pairs[1::2]):
            self.assertEqual((begin.phase, end.phase), ("begin", "end"))
            self.assertEqual(begin.id, end.id)
            self.assertGreaterEqual(end.duration_ns, 0)
            if begin.operation != "start":
                self.assertEqual(begin.source_uuid, db.server_uuid)
        self.assertEqual(pairs[5].error_code, "invalid_options")
        self.assertEqual([e.server_uuid for e in pairs[1::2]],
                         [db.server_uuid, None, None, child_id, sibling_id,
                          initial.server_uuid, current.server_uuid])
        self.assertEqual([pairs[-3].generation, pairs[-1].generation], [0, 1])

    def test_observer_busy_then_retry(self):
        if not os.environ.get("MYMEM_HOST_BINARY") and not (mymem._artifacts.NATIVE_ROOT / "manifest.json").is_file():
            self.skipTest("requires a host")
        events = []
        with mymem.start() as db, db.snapshot(max_forks=4) as snap, snap.live() as live:
            initial = live.identity()
            with mymem.observe_lifecycle(events.append):
                with _connect(live.connection_info()) as client:
                    self.assertEqual(client.query("SELECT 1"), [("1",)])
                    with self.assertRaises(mymem.Busy):
                        live.reset(drain_timeout=0.05)
                    self.assertEqual(live.identity(), initial)
                live.reset()
            self.assertEqual([e.phase for e in events], ["begin", "end", "begin", "end"])
            self.assertEqual((events[1].outcome, events[1].error_code), ("error", "busy"))
            self.assertIsNone(events[1].server_uuid)
            self.assertEqual(events[3].server_uuid, live.identity().server_uuid)
            self.assertEqual(events[3].generation, initial.generation + 1)

    def test_identity_with_delayed_reset_reply(self):
        if not os.environ.get("MYMEM_HOST_BINARY") and not (mymem._artifacts.NATIVE_ROOT / "manifest.json").is_file():
            self.skipTest("requires a host")
        with mymem.start() as db, db.snapshot(max_forks=4, keep_database=True) as snap:
            with snap.fork() as fork, _connect(fork.connection_info()) as client:
                self.assertEqual(client.query("SELECT @@server_uuid")[0][0], fork.server_uuid)
                self.assertNotEqual(db.server_uuid, fork.server_uuid)
            with snap.live() as live, ThreadPoolExecutor(1) as pool:
                request = live._request
                pending = threading.Event()
                release = threading.Event()

                def delayed(op, **fields):
                    result = request(op, **fields)
                    if op == "live_reset" and not pending.is_set():
                        pending.set()
                        self.assertTrue(release.wait(15))
                    return result

                observed = []
                reset = live._reset
                committed = []

                def capture(*args):
                    result = reset(*args)
                    committed.append(result)
                    return result

                def observed_reset():
                    with mymem.observe_lifecycle(observed.append), mock.patch.object(live, "_reset", capture):
                        live.reset()
                    return committed[-1]

                with mock.patch.object(live, "_request", delayed):
                    first = pool.submit(observed_reset)
                    try:
                        self.assertTrue(pending.wait(15))
                        self.assertEqual([e.phase for e in observed], ["begin"])
                        one = live.identity()
                        two = reset(120, 5)
                    finally:
                        release.set()
                    self.assertEqual(first.result(), one)
                    self.assertEqual([e.phase for e in observed], ["begin", "end"])
                    self.assertEqual(observed[-1].generation, one.generation)
                    self.assertEqual(observed[-1].server_uuid, one.server_uuid)
                    self.assertEqual((one.generation, two.generation), (1, 2))
                    self.assertNotEqual(one.server_uuid, two.server_uuid)
                    self.assertEqual(live.identity(), two)
                    self.assertEqual(db.server_uuid, snap._source_uuid)

    def test_start_snapshot_fork_live_reset(self) -> None:
        host_binary = os.environ.get("MYMEM_HOST_BINARY") or None
        bundled_manifest = mymem._artifacts.NATIVE_ROOT / "manifest.json"
        if not host_binary and not bundled_manifest.is_file():
            self.skipTest("MYMEM_HOST_BINARY is not set and no bundled wheel is installed")

        seen = set()

        def check_new_server(client, expected):
            value = client.query("SELECT @@server_uuid")[0][0]
            self.assertEqual(value, expected)
            self.assertEqual(uuid.UUID(value).version, 4)
            self.assertNotIn(value, seen)
            seen.add(value)

        # Exercise the bundled word-break data through the installed wheel.
        word_break = (
            "SELECT REGEXP_LIKE('東京', "
            "CONCAT('(?w)', CHAR(92 USING utf8mb4) COLLATE utf8mb4_general_ci, 'b東京'))"
        )
        t0 = time.monotonic()
        with mymem.start(host_binary=host_binary) as db:
            start_ms = (time.monotonic() - t0) * 1000
            info = db.connection_info()
            source = db.server_uuid
            self.assertNotIn("server_uuid", info)
            with _connect(info) as conn:
                check_new_server(conn, db.server_uuid)
                self.assertEqual(conn.query(word_break), [("1",)])
                version = conn.query("SELECT VERSION()")[0][0]
                self.assertIsNotNone(version)
                self.assertTrue(version.startswith("8.4."), f"expected MySQL 8.4.x, got {version!r}")
                conn.query("CREATE TABLE items (id INT PRIMARY KEY, name VARCHAR(64)) ENGINE=InnoDB")
                conn.query("INSERT INTO items VALUES (1, 'seed')")
                self.assertEqual(conn.query("SELECT id, name FROM items ORDER BY id"), [("1", "seed")])

            db.wait_disconnected()
            t_snap = time.monotonic()
            with db.snapshot(max_forks=4) as snap:
                snap_ms = (time.monotonic() - t_snap) * 1000

                self.assertEqual(source, db.server_uuid)
                # Fork 1: mutate and verify isolation
                t_fork = time.monotonic()
                with snap.fork() as fork1:
                    fork1_ms = (time.monotonic() - t_fork) * 1000
                    with _connect(fork1.connection_info()) as c1:
                        check_new_server(c1, fork1.server_uuid)
                        self.assertEqual(c1.query(word_break), [("1",)])
                        self.assertEqual(c1.query("SELECT id, name FROM items ORDER BY id"), [("1", "seed")])
                        c1.query("INSERT INTO items VALUES (2, 'fork1')")
                        self.assertEqual(
                            c1.query("SELECT id, name FROM items ORDER BY id"),
                            [("1", "seed"), ("2", "fork1")],
                        )

                # Fork 2: must see clean seed baseline
                with snap.fork() as fork2:
                    with _connect(fork2.connection_info()) as c2:
                        check_new_server(c2, fork2.server_uuid)
                        self.assertEqual(c2.query("SELECT id, name FROM items ORDER BY id"), [("1", "seed")])

                # Live: stable port across Reset()
                t_live = time.monotonic()
                with snap.live() as live:
                    live_ms = (time.monotonic() - t_live) * 1000
                    live_info = live.connection_info()
                    port_before = live_info["port"]
                    gen_before = live.status()["generation"]

                    with _connect(live_info) as cl:
                        check_new_server(cl, live.identity().server_uuid)
                        self.assertEqual(cl.query("SELECT id, name FROM items ORDER BY id"), [("1", "seed")])
                        cl.query("INSERT INTO items VALUES (99, 'dirty-live')")
                        self.assertEqual(
                            cl.query("SELECT id, name FROM items ORDER BY id"),
                            [("1", "seed"), ("99", "dirty-live")],
                        )

                    t_reset = time.monotonic()
                    live.reset()
                    reset_ms = (time.monotonic() - t_reset) * 1000

                    self.assertEqual(live.connection_info()["port"], port_before)
                    self.assertGreater(live.status()["generation"], gen_before)

                    with _connect(live.connection_info()) as cl2:
                        check_new_server(cl2, live.identity().server_uuid)
                        self.assertEqual(cl2.query(word_break), [("1",)])
                        self.assertEqual(cl2.query("SELECT id, name FROM items ORDER BY id"), [("1", "seed")])

                    live.reset()
                    self.assertEqual(live.identity().generation, gen_before + 2)
                    with _connect(live_info) as cl3:
                        check_new_server(cl3, live.identity().server_uuid)
                self.assertEqual(live.identity(), mymem.LiveIdentity("closed", gen_before + 2, None))
                print(
                    f"\n[mymem Python E2E] version={version} start={start_ms:.0f}ms "
                    f"snapshot={snap_ms:.0f}ms fork={fork1_ms:.0f}ms live={live_ms:.0f}ms reset={reset_ms:.0f}ms"
                )


if __name__ == "__main__":
    unittest.main()
