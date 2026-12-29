"""Required real-driver suite, separate from the dependency-free wheel smoke test."""
from concurrent.futures import ThreadPoolExecutor
from contextlib import ExitStack
from pathlib import Path
import shutil
import socket
import ssl
import struct
import subprocess
import sys
import tempfile
import threading
import time
import unittest
from unittest import mock

import mysql.connector as connector
from mysql.connector.constants import ServerFlag
import mymem
from mymem._session import Session


class ApplicationAccount(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        if not connector.HAVE_CEXT:
            # Surface the original loader error that mysql.connector hides.
            import _mysql_connector
            raise RuntimeError("Connector/Python C extension required")
        if sys.platform == "darwin":
            import _mysql_connector
            links = subprocess.check_output(["otool", "-L", _mysql_connector.__file__], text=True)
            if (sys.version_info[:2] != (3, 11) or ssl.OPENSSL_VERSION_INFO[0] != 3
                    or "libssl.3" not in links or "libcrypto.3" not in links):
                raise RuntimeError("macOS requires Python 3.11 and OpenSSL 3")

    def test_connection_limit(self):
        for pure in (False, True):
            with self.subTest(pure=pure), mymem.start(tls=True) as db:
                self.check_connection_limit(db, pure, tls=False)
                db.wait_disconnected()
                with db.snapshot(max_forks=2) as snap, snap.live() as live:
                    self.check_connection_limit(live, pure, tls=True)
                    live.reset()

    def test_reject_mariadb_snapshot_isolation(self):
        for key, value in (("innodb_snapshot_isolation", "ON"), ("InnoDB-Snapshot-Isolation", "OFF")):
            with self.subTest(key=key), self.assertRaisesRegex(mymem.HostError, "unsupported server option") as error:
                with mymem.start(server_options={key: value}):
                    self.fail("accepted MariaDB-only option")
            self.assertEqual(error.exception.code, "invalid_options")
            self.assertEqual(error.exception.stage, "startup_options")
            self.assertFalse(error.exception.closed)

    def test_invalid_connection_limit(self):
        with self.assertRaises(ValueError):
            mymem.start(server_options={"max_connections": 2})
        for value in ("0", "01", "152", "300"):
            with self.subTest(value=value), self.assertRaises(mymem.HostError) as exc:
                mymem.start(server_options={"max_connections": value})
            self.assertEqual(exc.exception.code, "invalid_options")
            self.assertIn("1 to 151", str(exc.exception))


    def test_connection_limit_transfer(self):
        with tempfile.TemporaryDirectory() as tmp, mymem.start(
                user="app", password="sample7", server_options={"max_connections": "1"}
        ) as db, db.snapshot() as snap:
            with self.assertRaises(ValueError):
                snap.fork(server_options={"max_connections": "2"})
            source = Path(snap._session.binary)
            target = Path(tmp) / source.name
            shutil.copy2(source, target)
            with snap.fork(host_binary=target) as child, connector.connect(
                    **child.connection_info()) as conn, conn.cursor() as cur:
                cur.execute("SELECT @@global.max_connections")
                self.assertEqual(cur.fetchone(), (1,))

    def test_configured_connection_limit(self):
        for pure in (False, True):
            options = {"MAX-CONNECTIONS": "2"}
            with self.subTest(pure=pure), mymem.start(tls=True, server_options=options) as db:
                options["MAX-CONNECTIONS"] = "4"
                self.check_connection_limit(db, pure, tls=False, limit=2)
                db.wait_disconnected()
                with db.snapshot(max_forks=2) as snap, snap.live() as live:
                    self.check_connection_limit(live, pure, tls=True, limit=2)
                    live.reset()
                    self.check_connection_limit(live, pure, tls=True, limit=2)

    def test_keep_database_preserves_source_sessions(self):
        def connect(db):
            info = db.connection_info()
            return connector.connect(host=info["host"], port=info["port"], user="root",
                                     database="test", autocommit=True, use_pure=pure,
                                     connection_timeout=5, read_timeout=5)

        def query(conn, sql):
            with conn.cursor() as cur:
                cur.execute(sql)
                if cur.with_rows:
                    return cur.fetchall()

        for pure in (False, True):
            with self.subTest(pure=pure), mymem.start() as db, connect(db) as conn:
                query(conn, "CREATE TABLE t(i INT PRIMARY KEY) ENGINE=InnoDB")
                query(conn, "INSERT INTO t VALUES(1)")
                query(conn, "CREATE TABLE delayed_keys(i INT PRIMARY KEY) ENGINE=MyISAM DELAY_KEY_WRITE=1")
                query(conn, "INSERT INTO delayed_keys VALUES(1),(2),(3)")
                query(conn, "CREATE TEMPORARY TABLE tmp(i INT)")
                query(conn, "INSERT INTO tmp VALUES(7)")
                query(conn, "CREATE TABLE m(i INT) ENGINE=MEMORY")
                query(conn, "INSERT INTO m VALUES(3)")
                query(conn, "SET @k=74")
                state = "SELECT CONNECTION_ID(), @k, (SELECT i FROM tmp), (SELECT i FROM m)"
                original = query(conn, state)
                for sql, expected, release in (
                    ("BEGIN", mymem.TransactionActive, "ROLLBACK"),
                    ("LOCK TABLES t WRITE", mymem.Busy, "UNLOCK TABLES"),
                ):
                    query(conn, sql)
                    with self.assertRaises(expected) as exc:
                        db.snapshot(keep_database=True, timeout=5)
                    self.assertFalse(exc.exception.closed)
                    self.assertFalse(db.closed)
                    query(conn, release)

                with db.snapshot(keep_database=True, timeout=5) as snap:
                    query(conn, "INSERT INTO t VALUES(2)")
                    query(conn, "DELETE FROM delayed_keys WHERE i=2")
                    for _ in range(2):
                        with snap.fork() as child, connect(child) as other:
                            self.assertEqual(query(other, "SELECT * FROM t"), [(1,)])
                            self.assertEqual(query(other, "SELECT i FROM delayed_keys WHERE i=2"), [(2,)])
                            self.assertEqual(query(other, "SELECT * FROM m"), [])
                            with self.assertRaises(connector.Error) as exc:
                                query(other, "SELECT * FROM tmp")
                            self.assertEqual(exc.exception.errno, 1146)
                            query(other, "INSERT INTO t VALUES(4)")
                self.assertEqual(query(conn, "SELECT i FROM delayed_keys WHERE i=2"), [])
                self.assertEqual(query(conn, state), original)
                self.assertEqual(query(conn, "SELECT i FROM t ORDER BY i"), [(1,), (2,)])

    def test_consuming_snapshot_rollback_and_xa_matrix(self):
        for pure in (False, True):
            with self.subTest(pure=pure), mymem.start() as db:
                info = db.connection_info()
                params = dict(host=info["host"], port=info["port"], user=info["user"],
                              password=info["password"], database=info["database"],
                              use_pure=pure, connection_timeout=5, read_timeout=5,
                              ssl_disabled=True, autocommit=True)
                conn = connector.connect(**params)
                try:
                    cur = conn.cursor()
                    cur.execute("CREATE TABLE t(id INT PRIMARY KEY) ENGINE=InnoDB")
                    cur.execute("INSERT INTO t VALUES (1)")
                    cur.execute("XA START 'py73'")
                    cur.execute("INSERT INTO t VALUES (2)")
                    cur.execute("XA END 'py73'")
                    cur.execute("XA PREPARE 'py73'")
                    cur.close()

                    # Connected client + prepared XA: default -> busy, rollback -> transaction_active.
                    with self.assertRaises(mymem.Busy) as exc:
                        db.snapshot()
                    self.assertEqual(exc.exception.code, "busy")
                    self.assertFalse(exc.exception.closed)
                    self.assertFalse(db.closed)

                    with self.assertRaises(mymem.TransactionActive) as exc:
                        db.snapshot(rollback=True)
                    self.assertEqual(exc.exception.code, "transaction_active")
                    self.assertFalse(exc.exception.closed)
                    self.assertFalse(db.closed)
                finally:
                    conn.close()

                db.wait_disconnected()
                # Detached prepared XA: both default and rollback -> transaction_active.
                for rb in (False, True):
                    with self.assertRaises(mymem.TransactionActive) as exc:
                        db.snapshot(rollback=rb)
                    self.assertEqual(exc.exception.code, "transaction_active")
                    self.assertFalse(exc.exception.closed)
                    self.assertFalse(db.closed)

                # Resolve XA, then leave an uncommitted ordinary write and capture with rollback=True.
                conn2 = connector.connect(**params)
                try:
                    cur2 = conn2.cursor()
                    cur2.execute("XA ROLLBACK 'py73'")
                    cur2.execute("BEGIN")
                    cur2.execute("INSERT INTO t VALUES (3)")
                    cur2.close()

                    with self.assertRaises(mymem.Busy) as exc:
                        db.snapshot()
                    self.assertFalse(exc.exception.closed)
                    self.assertFalse(db.closed)

                    with db.snapshot(rollback=True) as snap:
                        self.assertTrue(db.closed)
                        with snap.fork() as child:
                            cinfo = child.connection_info()
                            with connector.connect(
                                host=cinfo["host"], port=cinfo["port"], user=cinfo["user"],
                                password=cinfo["password"], database=cinfo["database"],
                                use_pure=pure, connection_timeout=5, read_timeout=5,
                                ssl_disabled=True,
                            ) as cconn, cconn.cursor() as ccur:
                                ccur.execute("SELECT id FROM t ORDER BY id")
                                self.assertEqual(ccur.fetchall(), [(1,)])
                                ccur.execute("XA RECOVER")
                                self.assertEqual(ccur.fetchall(), [])
                finally:
                    try:
                        conn2.close()
                    except Exception:
                        pass

        # Full admin slot at max_connections=1 -> capacity, source retained.
        with mymem.start(server_options={"max_connections": "1"}) as db:
            info = db.connection_info()
            params = dict(host=info["host"], port=info["port"], user=info["user"],
                          password=info["password"], database=info["database"],
                          use_pure=False, connection_timeout=5, read_timeout=5,
                          ssl_disabled=True)
            with connector.connect(**params) as a, connector.connect(**params) as b:
                with self.assertRaises(mymem.HostError) as exc:
                    db.snapshot(rollback=True)
                self.assertEqual(exc.exception.code, "capacity")
                self.assertFalse(exc.exception.closed)
                self.assertFalse(db.closed)
                with a.cursor() as cur:
                    cur.execute("SELECT 1")
                    self.assertEqual(cur.fetchone(), (1,))

    def check_connection_limit(self, db, pure, tls, limit=151):
        info = db.connection_info()
        params = dict(host=info["host"], port=info["port"], use_pure=pure,
                      connection_timeout=5, read_timeout=5, ssl_disabled=not tls)

        def reject(user):
            with self.assertRaises(connector.Error) as error:
                with connector.connect(**params, user=user):
                    self.fail("unexpected connection above the session limit")
            self.assertEqual(error.exception.errno, 1040)

        with ExitStack() as stack:
            observer = stack.enter_context(connector.connect(**params, user="root"))
            cursor = stack.enter_context(observer.cursor())

            def status(key):
                cursor.execute(f"SHOW GLOBAL STATUS LIKE '{key}'")
                return int(cursor.fetchone()[1])

            cursor.execute("CREATE USER IF NOT EXISTS 'ordinary'@'%' IDENTIFIED BY ''")
            cursor.execute("SELECT @@max_connections")
            self.assertEqual(cursor.fetchone(), (limit,))
            before = status("Connection_errors_max_connections")
            # Only the probes need TLS. Keep the background sessions cheap.
            background = dict(params, user="root", ssl_disabled=True)
            for _ in range(limit - 1):
                stack.enter_context(connector.connect(**background))
            self.assertEqual(status("Threads_connected"), limit)
            reject("ordinary")
            # Wait for the rejected session to leave before testing the reserved slot.
            deadline = time.monotonic() + 5
            while status("Threads_connected") != limit:
                self.assertLess(time.monotonic(), deadline, "reserved slot not released")
                time.sleep(0.01)
            self.assertEqual(status("Connection_errors_max_connections") - before, 1)
            with connector.connect(**params, user="root"):
                self.assertEqual(status("Threads_connected"), limit + 1)
                reject("root")
                self.assertEqual(status("Connection_errors_max_connections") - before, 2)
                cursor.execute("SELECT 1")
                self.assertEqual(cursor.fetchone(), (1,))

    def check_endpoint(self, db, settings, pure):
        info = db.connection_info()
        self.assertEqual({key: info[key] for key in settings}, settings)
        # The application only substitutes host and port.
        params = dict(settings, host=info["host"], port=info["port"], use_pure=pure, connection_timeout=5)
        for _ in range(2):
            with connector.connect(**params) as conn:
                self.assertEqual(type(conn).__name__, "MySQLConnection" if pure else "CMySQLConnection")
                with conn.cursor() as cursor:
                    cursor.execute("SELECT CURRENT_USER(), DATABASE()")
                    self.assertEqual(cursor.fetchone(), (settings["user"] + "@127.0.0.1", settings["database"]))
                    cursor.execute("CREATE TEMPORARY TABLE account_probe (n INT)")
                    cursor.execute("INSERT INTO account_probe VALUES (7)")
                    cursor.execute("SELECT n FROM account_probe")
                    self.assertEqual(cursor.fetchone(), (7,))
        with self.assertRaises(connector.Error) as error:
            connector.connect(**dict(params, password="wrong"))
        self.assertIn(error.exception.errno, (1045, 2061))

    def lifecycle(self, pure):
        settings = dict(user="app-7", password=" a'?:%@/\\X\" ", database="app_test")
        with mymem.start(**settings) as db:
            self.check_endpoint(db, settings, pure)
            db.wait_disconnected()
            self.assertNotIn(settings["password"], db.logs)
            with db.snapshot(max_forks=4) as snap:
                for field, value in settings.items():
                    with self.assertRaises(ValueError):
                        snap.fork(**{field: value})
                with snap.fork() as child:
                    self.check_endpoint(child, settings, pure)
                with snap.live() as live:
                    before = live.connection_info()
                    self.check_endpoint(live, settings, pure)
                    live.reset()
                    self.assertEqual(before, live.connection_info())
                    self.check_endpoint(live, settings, pure)
                with tempfile.TemporaryDirectory() as tmp:
                    source = Path(snap._session.binary)
                    target = Path(tmp) / source.name
                    shutil.copy2(source, target)
                    with snap.fork(host_binary=target) as remote:
                        self.check_endpoint(remote, settings, pure)

    def test_query_timeout_snapshot_defaults(self):
        with mymem.start(query_timeout=0.4) as source, source.snapshot(max_forks=1) as snap:
            for name, make in (
                ("fork", snap.fork),
                ("start", lambda **kw: mymem.start(snapshot=snap, **kw)),
                ("Database", lambda **kw: mymem.Database(snapshot=snap, **kw)),
            ):
                with self.subTest(path=name, inherited=True), make() as child:
                    with connector.connect(**child.connection_info(), use_pure=True,
                                           connection_timeout=5, read_timeout=5) as conn:
                        with self.assertRaises(connector.Error):
                            conn.cmd_query("SELECT SLEEP(2)")
                            conn.get_rows()
                    with self.assertRaisesRegex(mymem.HostError, "query timeout"):
                        child.status()
                # An explicit 30 must not be confused with an omitted argument.
                with self.subTest(path=name, inherited=False), make(query_timeout=30) as child:
                    with connector.connect(**child.connection_info(), use_pure=True,
                                           connection_timeout=5, read_timeout=5) as conn:
                        conn.cmd_query("SELECT SLEEP(0.7)")
                        self.assertEqual(conn.get_rows()[0], [(0,)])

    def test_query_timeout_server_cursor_fetch(self):
        budget = 1.0
        with mymem.start(query_timeout=budget) as db:
            with connector.connect(**db.connection_info(), use_pure=True,
                                   connection_timeout=5, read_timeout=5) as conn:
                conn._socket.sock.setsockopt(socket.SOL_SOCKET, socket.SO_RCVBUF, 32768)
                stmt = conn.cmd_stmt_prepare(
                    b"WITH RECURSIVE seq(n) AS (SELECT 1 UNION ALL "
                    b"SELECT n+1 FROM seq WHERE n<768) SELECT REPEAT('x', 16384) FROM seq")
                sid = stmt["statement_id"]
                _, columns, eof = conn.cmd_stmt_execute(sid, flags=1)  # CURSOR_TYPE_READ_ONLY
                self.assertTrue(eof["status_flag"] & ServerFlag.STATUS_CURSOR_EXISTS)
                conn.cmd_stmt_fetch(sid, rows=1)
                rows, eof = conn.get_rows(binary=True, columns=columns)
                self.assertEqual(len(rows), 1)
                self.assertTrue(eof["status_flag"] & ServerFlag.STATUS_CURSOR_EXISTS)
                time.sleep(budget + 0.3)
                self.assertFalse(db.closed)

                # Prove the next FETCH started, then leave ~12 MiB unread.
                conn.cmd_stmt_fetch(sid, rows=768)
                rows, eof = conn.get_rows(count=1, binary=True, columns=columns)
                self.assertEqual(len(rows), 1)
                self.assertIsNone(eof)
                deadline = time.monotonic() + 5
                while not db.closed and time.monotonic() < deadline:
                    time.sleep(0.05)
                with self.assertRaisesRegex(mymem.HostError, "query timeout") as error:
                    db.status()
                self.assertEqual(error.exception.code, "unusable")
                self.assertTrue(error.exception.closed)

    def test_transfer_waiters_share_one_unreserved_host(self):
        with tempfile.TemporaryDirectory() as tmp, mymem.start() as db, \
                db.snapshot(max_forks=1) as snap, snap.fork() as occupied:
            target = Path(tmp) / Path(snap._session.binary).name
            shutil.copy2(snap._session.binary, target)
            waiting = threading.Event()
            reserve = snap._reserve
            targets = []

            def launch(binary):
                session = Session(binary)
                targets.append(session._process)
                return session

            def report_wait(*args):
                waiting.set()
                return reserve(*args)

            def attempt(timeout):
                try:
                    with snap.fork(host_binary=target, timeout=timeout):
                        self.fail("fork succeeded with the only slot occupied")
                except mymem.HostError as exc:
                    return exc.code

            with mock.patch("mymem._session.Session", side_effect=launch), \
                    mock.patch.object(snap, "_reserve", side_effect=report_wait), \
                    ThreadPoolExecutor(max_workers=3) as workers:
                first = workers.submit(attempt, 15)
                try:
                    self.assertTrue(waiting.wait(5))
                    others = [workers.submit(attempt, 0.5) for _ in range(2)]
                    self.assertEqual([w.result(timeout=5) for w in others], ["pool_timeout"] * 2)
                    self.assertEqual(len(targets), 1)
                    self.assertIsNone(targets[0].poll())
                    self.assertFalse(occupied.closed)
                finally:
                    snap.close()
                self.assertEqual(first.result(timeout=5), "closed")
                self.assertIsNotNone(targets[0].poll())

    def test_query_timeout_transfer_rejects_before_reservation(self):
        with mymem.start() as db, db.snapshot(max_forks=1) as snap:
            with mock.patch("mymem._session.Session") as target, mock.patch.object(snap, "_reserve") as reserve:
                target.return_value.capabilities = ("fork-limit-v1", "server-tls-v1")
                with self.assertRaisesRegex(mymem.HostError, "query-timeout-v1") as error:
                    snap.fork(host_binary=sys.executable)
                self.assertEqual(error.exception.code, "unsupported")
                reserve.assert_not_called()
                target.return_value.release.assert_called_once()
            with snap.fork(timeout=5) as child:
                self.assertFalse(child.closed)

    def test_query_timeout_tls_and_generation_isolation(self):
        with mymem.start(tls=True, query_timeout=0.4) as source, \
                source.snapshot(keep_database=True, max_forks=2) as snap:
            def expire(db, pure, prepared):
                conn = connector.connect(**db.connection_info(), use_pure=pure,
                                         connection_timeout=5, read_timeout=6)
                try:
                    with conn.cursor() as cur:
                        cur.execute("SHOW SESSION STATUS LIKE 'Ssl_cipher'")
                        self.assertTrue(cur.fetchone()[1])
                    cur = conn.cursor(prepared=prepared)
                    with self.assertRaises(connector.Error):
                        cur.execute("SELECT SLEEP(4)")
                        cur.fetchall()
                finally:
                    try:
                        conn.close()
                    except connector.Error:
                        pass

            for pure in (False, True):
                for prepared in (False, True):
                    with self.subTest(pure=pure, prepared=prepared), snap.fork(timeout=5) as child:
                        expire(child, pure, prepared)
                        with self.assertRaisesRegex(mymem.HostError, "query timeout") as error:
                            child.status()
                        self.assertEqual(error.exception.code, "unusable")
                        self.assertTrue(error.exception.closed)
                        with self.assertRaisesRegex(mymem.HostError, "query timeout") as capture:
                            child.snapshot(keep_database=prepared)
                        self.assertEqual(capture.exception.code, "unusable")
                        self.assertTrue(capture.exception.closed)
                    self.assertFalse(source.closed)
            with snap.live() as live:
                generation = live.status()["generation"]
                expire(live, True, True)
                self.assertEqual(live.status()["state"], "failed")
                live.reset(timeout=10)
                self.assertGreater(live.status()["generation"], generation)
                time.sleep(0.5)
                self.assertEqual(live.status()["state"], "ready")
            with snap.fork(timeout=5) as a, snap.fork(timeout=5) as b:
                self.assertFalse(a.closed or b.closed)

    def test_transfer_rejects_old_host_and_releases_slot(self):
        with mymem.start(user="app", password="sample7") as db:
            self.assertEqual(db.connection_info()["database"], "test")
            with db.snapshot(max_forks=1) as snap:
                with mock.patch("mymem._session.Session") as target:
                    target.return_value.capabilities = ("fork-limit-v1", "query-timeout-v1")
                    with self.assertRaises(mymem.HostError) as error:
                        snap.fork(host_binary=sys.executable)
                    self.assertEqual(error.exception.code, "unsupported")
                    target.return_value.release.assert_called_once()
                with snap.fork(timeout=5) as child:
                    self.assertEqual(child.connection_info()["user"], "app")

    def test_failed_transfer_login_releases_only_slot(self):
        request = Session.request

        def wrong_password(session, op, **fields):
            if op == "start" and "transfer_path" in fields:
                manifest = Path(fields["transfer_path"]) / "manifest.json"
                self.assertNotIn("sample7", manifest.read_text(encoding="utf-8"))
                self.assertNotIn("account", fields)
                fields["inherited_account"]["password"] = "wrong-transfer-password"
            return request(session, op, **fields)

        with mymem.start(user="app", password="sample7") as db:
            with db.snapshot(max_forks=1) as snap, tempfile.TemporaryDirectory() as tmp:
                source = Path(snap._session.binary)
                target = Path(tmp) / source.name
                shutil.copy2(source, target)
                with mock.patch.object(Session, "request", wrong_password):
                    with self.assertRaises(mymem.HostError) as error:
                        snap.fork(host_binary=target, timeout=10)
                self.assertIn("application account login failed", str(error.exception))
                self.assertNotIn("wrong-transfer-password", str(error.exception))
                with snap.fork(timeout=10) as child:
                    self.assertEqual(child.connection_info()["user"], "app")

    def check_tls_readers(self, db, identities):
        # Use separate users so one driver cannot warm the other's login.
        for pure, user, host in ((True, "reader", "%"), (False, "other", "127.0.0.1")):
            params = dict(db.connection_info(), user=user, password="sample7",
                          use_pure=pure, connection_timeout=5)
            with connector.connect(**params) as conn, conn.cursor() as cur:
                cur.execute("SHOW SESSION STATUS LIKE 'Ssl_cipher'")
                self.assertTrue(cur.fetchone()[1])
                if pure:
                    # The pinned pure driver exposes the peer via its SSL socket.
                    leaf = conn._socket.sock.getpeercert(binary_form=True)
                    self.assertTrue(leaf)
                    self.assertNotIn(leaf, identities)
                    identities.add(leaf)
                cur.execute("SELECT CURRENT_USER(), n FROM items")
                self.assertEqual(cur.fetchall(), [(user + "@" + host, 7)])
                with self.assertRaises(connector.Error) as denied:
                    cur.execute("INSERT INTO items VALUES (8)")
                self.assertEqual(denied.exception.errno, 1142)
                cur.execute("SELECT n FROM items")
                self.assertEqual(cur.fetchall(), [(7,)])
            with self.assertRaises(connector.Error) as wrong:
                connector.connect(**dict(params, password="wrong"))
            self.assertEqual(wrong.exception.errno, 1045)

    def test_tls_defaults_off(self):
        for options in ({}, {"tls": False}):
            with mymem.start(**options) as db:
                for pure in (True, False):
                    with connector.connect(**db.connection_info(), use_pure=pure) as conn, conn.cursor() as cur:
                        cur.execute("SHOW SESSION STATUS LIKE 'Ssl_cipher'")
                        self.assertFalse(cur.fetchone()[1])

    def test_sql_users_with_tls(self):
        identities = set()
        with mymem.start(tls=True, user="app", password="sample7", database="fixtures",
                         server_options={"local_infile": "ON"}) as db:
            with tempfile.TemporaryDirectory() as tmp:
                fixture = Path(tmp) / "rows.csv"
                fixture.write_bytes(b"7,a\n9,b\n")
                self.check_local_infile(db, fixture, True, user="app")
            with connector.connect(**db.connection_info(), ssl_disabled=True) as conn, conn.cursor() as cur:
                cur.execute("SHOW SESSION STATUS LIKE 'Ssl_cipher'")
                self.assertFalse(cur.fetchone()[1])
            root = dict(db.connection_info(), user="root", password="")
            with connector.connect(**root) as conn, conn.cursor() as cur:
                cur.execute("CREATE TABLE items(n INT)")
                cur.execute("INSERT INTO items VALUES (7)")
                conn.commit()
                for account in ("'reader'@'%'", "'other'@'127.0.0.1'"):
                    cur.execute(f"CREATE USER {account} IDENTIFIED BY 'sample7'")
                    cur.execute(f"GRANT SELECT ON fixtures.* TO {account}")
            self.check_tls_readers(db, identities)
            with connector.connect(**root) as conn, conn.cursor() as cur:
                cur.execute("FLUSH PRIVILEGES")
            self.check_tls_readers(db, set())
            db.wait_disconnected()
            with db.snapshot(max_forks=4) as snap:
                with self.assertRaises(ValueError):
                    snap.fork(tls=False)
                with snap.fork() as child:
                    self.check_tls_readers(child, identities)
                with snap.live() as live:
                    self.check_tls_readers(live, identities)
                    live.reset()
                    self.check_tls_readers(live, identities)
                with tempfile.TemporaryDirectory() as tmp:
                    source = Path(snap._session.binary)
                    target = Path(tmp) / source.name
                    shutil.copy2(source, target)
                    with snap.fork(host_binary=target) as remote:
                        self.check_tls_readers(remote, identities)
            self.assertEqual(len(identities), 5)

    def test_tls_transfer_rejects_old_host(self):
        with mymem.start(tls=True) as db, db.snapshot(max_forks=1) as snap:
            with mock.patch("mymem._session.Session") as target:
                target.return_value.capabilities = ("fork-limit-v1", "application-account-v1", "query-timeout-v1")
                with self.assertRaises(mymem.HostError) as error:
                    snap.fork(host_binary=sys.executable)
                self.assertEqual(error.exception.code, "unsupported")
                target.return_value.release.assert_called_once()
                target.return_value.request.assert_not_called()
            with snap.fork(timeout=5) as child, connector.connect(**child.connection_info()) as conn:
                with conn.cursor() as cur:
                    cur.execute("SHOW SESSION STATUS LIKE 'Ssl_cipher'")
                    self.assertTrue(cur.fetchone()[1])

    def check_local_infile(self, db, fixture, enabled, *, user="test"):
        for pure in (True, False):
            for client in ((True, False) if enabled else (True,)):
                with self.subTest(pure=pure, server=enabled, client=client), connector.connect(
                    **db.connection_info(), use_pure=pure, allow_local_infile=client,
                    connection_timeout=5,
                ) as conn, conn.cursor() as cursor:
                    cursor.execute("SELECT @@global.local_infile, CURRENT_USER()")
                    self.assertEqual(cursor.fetchone(), (int(enabled), user + "@127.0.0.1"))
                    with self.assertRaises(connector.Error) as denial:
                        cursor.execute("SET GLOBAL local_infile=1")
                    self.assertEqual(denial.exception.errno, 1227)
                    cursor.execute("CREATE TEMPORARY TABLE probe(n INT, s VARCHAR(8))")
                    sql = "LOAD DATA LOCAL INFILE %s INTO TABLE probe FIELDS TERMINATED BY ','"
                    if enabled and client:
                        cursor.execute(sql, (fixture.as_posix(),))
                    else:
                        with self.assertRaises(connector.Error) as refused:
                            cursor.execute(sql, (fixture.as_posix(),))
                        self.assertIn("local", str(refused.exception).lower())
                    cursor.execute("SELECT n, s FROM probe ORDER BY n")
                    self.assertEqual(cursor.fetchall(), [(7, "a"), (9, "b")] if enabled and client else [])

    def test_local_infile(self):
        settings = dict(user="test", password="test", database="app_test")
        options = {"LOCAL-INFILE": "on"}
        with tempfile.TemporaryDirectory() as tmp, mymem.start(**settings, server_options=options) as db:
            options["LOCAL-INFILE"] = "OFF"
            fixture = Path(tmp) / "rows.csv"
            fixture.write_bytes(b"7,a\n9,b\n")
            for opts in (None, {"local_infile": "OFF"}):
                with mymem.start(**settings, server_options=opts) as other:
                    self.check_local_infile(other, fixture, False)
            self.check_local_infile(db, fixture, True)
            db.wait_disconnected()
            with db.snapshot(max_forks=4) as snap:
                with self.assertRaises(ValueError):
                    snap.fork(server_options={"local_infile": "OFF"})
                with snap.fork() as child:
                    self.check_local_infile(child, fixture, True)
                with snap.live() as live:
                    self.check_local_infile(live, fixture, True)
                    live.reset()
                    self.check_local_infile(live, fixture, True)
                source = Path(snap._session.binary)
                target = Path(tmp) / source.name
                shutil.copy2(source, target)
                with snap.fork(host_binary=target) as remote:
                    self.check_local_infile(remote, fixture, True)

    def test_pure(self):
        self.lifecycle(True)

    def test_cext(self):
        self.lifecycle(False)

    def run_concurrent_logins(self, info, accounts, *, pure, cycles=25, tls_mode=False):
        n = len(accounts)
        counts = [0] * n
        errors = []
        barrier = threading.Barrier(n)
        deadline = time.monotonic() + 30.0

        def worker(idx, user, password):
            for _ in range(cycles):
                if time.monotonic() >= deadline:
                    errors.append(f"worker {idx}: exceeded deadline")
                    return
                try:
                    barrier.wait(timeout=10.0)
                    params = dict(
                        host=info["host"],
                        port=info["port"],
                        user=user,
                        password=password,
                        database=info["database"],
                        use_pure=pure,
                        connection_timeout=5,
                    )
                    if not tls_mode:
                        params["ssl_disabled"] = True
                    with connector.connect(**params) as conn, conn.cursor() as cur:
                        cur.execute("SELECT CURRENT_USER(), 1")
                        row = cur.fetchone()
                        if row != (user + "@127.0.0.1", 1):
                            errors.append(f"worker {idx}: unexpected row {row!r}")
                            barrier.abort()
                            return
                        if tls_mode:
                            cur.execute("SHOW SESSION STATUS LIKE 'Ssl_cipher'")
                            if not cur.fetchone()[1]:
                                errors.append(f"worker {idx}: missing Ssl_cipher")
                                barrier.abort()
                                return
                    counts[idx] += 1
                except Exception as exc:
                    errors.append(f"worker {idx}: {exc!r}")
                    barrier.abort()
                    return

        threads = [
            threading.Thread(target=worker, args=(i, user, pw), daemon=True)
            for i, (user, pw) in enumerate(accounts)
        ]
        for t in threads:
            t.start()
        for t in threads:
            t.join(max(0.0, deadline - time.monotonic()))
        hung = sum(t.is_alive() for t in threads)
        self.assertEqual(hung, 0, f"hung workers={hung}, counts={counts}, errors={errors[:3]}")
        self.assertEqual(errors, [], f"errors={errors[:3]}, counts={counts}")
        for idx, count in enumerate(counts):
            self.assertEqual(count, cycles, f"worker {idx} completed {count}/{cycles}: counts={counts}")

        # Verify a fresh connection still succeeds after the concurrent burst.
        user0, pw0 = accounts[0]
        params = dict(
            host=info["host"],
            port=info["port"],
            user=user0,
            password=pw0,
            database=info["database"],
            use_pure=pure,
            connection_timeout=5,
        )
        if not tls_mode:
            params["ssl_disabled"] = True
        with connector.connect(**params) as conn, conn.cursor() as cur:
            cur.execute("SELECT CURRENT_USER(), 1")
            self.assertEqual(cur.fetchone(), (user0 + "@127.0.0.1", 1))

    def test_concurrent_password_logins(self):
        # 1. Warmed non-TLS: same account with 2 and 3 workers in both driver modes.
        with mymem.start(user="test", password="test", database="app_test") as db:
            info = db.connection_info()
            for pure in (False, True):
                for workers in (2, 3):
                    with self.subTest(mode="same-nontls", pure=pure, workers=workers):
                        self.run_concurrent_logins(
                            info,
                            [("test", "test")] * workers,
                            pure=pure,
                            cycles=25,
                            tls_mode=False,
                        )

        # 2. TLS on + distinct accounts (first TLS concurrent, then warmed non-TLS concurrent).
        with mymem.start(user="test", password="test", database="app_test", tls=True) as db:
            info = db.connection_info()
            distinct = [("u1", "pw-u1"), ("u2", "pw-u2"), ("u3", "pw-u3")]
            with connector.connect(
                host=info["host"], port=info["port"], user="root", password="",
                database="app_test", use_pure=True, connection_timeout=5,
            ) as root, root.cursor() as cur:
                for u, pw in distinct:
                    cur.execute(f"CREATE USER '{u}'@'127.0.0.1' IDENTIFIED BY '{pw}'")
                    cur.execute(f"GRANT SELECT ON app_test.* TO '{u}'@'127.0.0.1'")
            for pure in (False, True):
                with self.subTest(mode="distinct-tls", pure=pure):
                    self.run_concurrent_logins(
                        info, distinct, pure=pure, cycles=8, tls_mode=True,
                    )
                with self.subTest(mode="distinct-warmed-nontls", pure=pure):
                    self.run_concurrent_logins(
                        info, distinct, pure=pure, cycles=25, tls_mode=False,
                    )

    def test_client_tcp_disconnect_keeps_instance_healthy(self):
        script = str(Path(__file__).resolve())
        for pure in (False, True):
            for mode in ("normal_close", "handshake_abort", "result_delivery_abort"):
                with self.subTest(pure=pure, mode=mode):
                    try:
                        proc = subprocess.run(
                            [sys.executable, script, "--tcp-disconnect-case", mode, "1" if pure else "0"],
                            timeout=60,
                            capture_output=True,
                            text=True,
                            check=False,
                        )
                    except subprocess.TimeoutExpired as exc:
                        self.fail(
                            f"tcp disconnect case timed out (pure={pure}, mode={mode}): "
                            f"stdout={exc.stdout!r} stderr={exc.stderr!r}"
                        )
                    if proc.returncode != 0:
                        self.fail(
                            f"tcp disconnect case failed (pure={pure}, mode={mode}, rc={proc.returncode}): "
                            f"stdout={proc.stdout!r} stderr={proc.stderr!r}"
                        )


def _run_tcp_disconnect_case(mode, pure):
    large_result_sql = (
        "WITH RECURSIVE seq(n) AS ("
        "SELECT 1 UNION ALL SELECT n + 1 FROM seq WHERE n < 500"
        ") "
        "SELECT REPEAT('a', 4096) FROM seq a "
        "CROSS JOIN (SELECT 1 UNION ALL SELECT 2 UNION ALL SELECT 3 UNION ALL SELECT 4) b"
    )
    # Winsock LINGER uses two u_short fields ("HH"); POSIX struct linger uses two int fields ("ii").
    linger_reset = struct.pack("HH" if sys.platform == "win32" else "ii", 1, 0)

    with mymem.start() as db:
        info = db.connection_info()
        params = dict(
            host=info["host"],
            port=info["port"],
            user=info["user"],
            password=info["password"],
            database=info["database"],
            use_pure=pure,
            connection_timeout=3,
            ssl_disabled=True,
        )
        held = connector.connect(**params)
        try:
            with held.cursor() as cur:
                cur.execute("SELECT CONNECTION_ID()")
                held_id = cur.fetchone()[0]
                cur.execute("SET @py_tcp_marker = 'alive'")

            if mode == "normal_close":
                with connector.connect(**params) as ctrl, ctrl.cursor() as cur:
                    cur.execute("SELECT 1")
                    row = cur.fetchone()
                    if row != (1,):
                        raise AssertionError(f"normal_close SELECT 1 = {row!r}, want (1,)")
            elif mode == "handshake_abort":
                for _ in range(5):
                    sock = socket.create_connection((info["host"], info["port"]), timeout=3)
                    try:
                        sock.setsockopt(socket.SOL_SOCKET, socket.SO_LINGER, linger_reset)
                    finally:
                        sock.close()
            elif mode == "result_delivery_abort":
                abort_conn = connector.connect(**params)
                try:
                    cur = abort_conn.cursor(buffered=False)
                    cur.execute(large_result_sql)
                    first = cur.fetchone()
                    if first is None:
                        raise AssertionError("expected at least one row before result_delivery_abort")
                    if pure:
                        raw_sock = abort_conn._socket.sock
                        raw_sock.setsockopt(socket.SOL_SOCKET, socket.SO_LINGER, linger_reset)
                        raw_sock.close()
                    else:
                        abort_conn.disconnect()
                finally:
                    try:
                        abort_conn.close()
                    except Exception:
                        pass
            else:
                raise ValueError(f"unknown mode: {mode}")

            # The held session must retain its exact connection ID and session state.
            with held.cursor() as cur:
                cur.execute("SELECT CONNECTION_ID(), @py_tcp_marker, 1")
                got = cur.fetchone()
                if got != (held_id, "alive", 1):
                    raise AssertionError(f"held session = {got!r}, want {(held_id, 'alive', 1)!r}")

            # A genuinely new connection must also succeed on the same instance.
            with connector.connect(**params) as fresh, fresh.cursor() as cur:
                cur.execute("SELECT CONNECTION_ID(), 1")
                fresh_id, one = cur.fetchone()
                if fresh_id == held_id or one != 1:
                    raise AssertionError(
                        f"fresh session = {(fresh_id, one)!r}, want distinct ID from {held_id} and 1"
                    )
        finally:
            held.close()

        db.wait_disconnected(timeout=10.0)


if __name__ == "__main__":
    if len(sys.argv) == 4 and sys.argv[1] == "--tcp-disconnect-case":
        _run_tcp_disconnect_case(sys.argv[2], sys.argv[3] == "1")
        sys.exit(0)
    result = unittest.main(exit=False, verbosity=2).result
    sys.exit(not result.wasSuccessful() or bool(result.skipped) or result.testsRun < 2)
