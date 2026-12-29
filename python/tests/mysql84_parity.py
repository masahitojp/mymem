"""Opt-in, disposable MySQL comparison. See docs/mysql84-parity.md."""
from contextlib import contextmanager
from decimal import Decimal
import multiprocessing
import os
from pathlib import Path
import platform
import secrets
import signal
import subprocess
import sys
import tempfile
import time

import mysql.connector as sql
import mymem


IMAGE = "mysql@sha256:40cbe63f35f4ebcf8261d4bf3eceabce8a7d0043fef38b36315206a0c91a60ea"
MODE = ("ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,"
        "ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION")
# Same fixture and independent expectations as TestMySQL84TempTableSpill.
SPILLS = [
    ("group", "SELECT COUNT(*) FROM (SELECT b FROM t GROUP BY b HAVING COUNT(*) = 1) g", 20000),
    ("distinct", "SELECT COUNT(*) FROM (SELECT DISTINCT b FROM t) d", 20000),
    ("window", "SELECT SUM(x) FROM (SELECT a - LAG(a) OVER "
     "(PARTITION BY a % 100 ORDER BY id) AS x FROM t) w", Decimal("35700")),
]


def docker(*args, env=None):
    return subprocess.check_output(["docker", *args], env=env, timeout=15,
                                   stderr=subprocess.STDOUT, text=True).strip()


@contextmanager
def reference():
    # Never target an existing server. Keep credentials out of command lines.
    endpoint = docker(
        "context", "inspect", "--format", "{{.Endpoints.docker.Host}}")
    if not endpoint.startswith("unix://") or not os.getenv("DOCKER_HOST", "unix://").startswith("unix://"):
        raise RuntimeError("A local Docker Unix socket is required")
    print("reference", IMAGE, docker("image", "inspect", IMAGE, "--format",
                                    "{{.Os}}/{{.Architecture}} {{.Id}}"), flush=True)
    password = secrets.token_hex(16)
    name = "mymem-parity-" + secrets.token_hex(10)
    print("container", name, flush=True)
    with tempfile.TemporaryDirectory() as directory:
        cidfile = Path(directory) / "cid"
        try:
            docker("run", "-d", "--pull=never", "--name", name, "--cidfile", str(cidfile),
                   "-p", "127.0.0.1::3306", "-e", "MYSQL_ROOT_PASSWORD", IMAGE,
                   "--max-connections=2", "--temptable-max-mmap=0",
                   env=dict(os.environ, MYSQL_ROOT_PASSWORD=password))
            cid = cidfile.read_text().strip()
            port = int(docker("port", cid, "3306/tcp").removeprefix("127.0.0.1:"))
            for _ in range(45):
                if "port: 3306 " in docker("logs", cid):
                    break
                time.sleep(1)
            else:
                raise TimeoutError("reference startup")
            yield port, password
        finally:
            # docker run can fail after creation. Never remove by name on failure.
            primary = sys.exception()
            try:
                if cidfile.exists() and (cid := cidfile.read_text().strip()):
                    docker("rm", "-f", "-v", cid)
            except (OSError, subprocess.SubprocessError) as cleanup:
                if primary is None:
                    raise
                primary.add_note(f"Also failed to remove {name}: {cleanup}")


def cases(pipe, port, password):
    def timed(fn):
        def call(*args, **kwargs):
            pipe.send(("start", fn.__name__))
            try:
                return fn(*args, **kwargs)
            finally:
                pipe.send(("end",))
        return call

    @timed
    def query(conn, statement):
        with conn.cursor() as cur:
            cur.execute(statement)
            return cur.fetchall() if cur.with_rows else []

    @timed
    def connect(user="root", secret=password):
        return sql.connect(host="127.0.0.1", port=port, user=user, password=secret,
                           connection_timeout=5, read_timeout=10, write_timeout=5,
                           use_pure=True, ssl_disabled=False, autocommit=True,
                           time_zone="+00:00", sql_mode=MODE,
                           charset="utf8mb4", collation="utf8mb4_0900_ai_ci")

    def check(name, actual, expected):
        # Preserve type differences such as Decimal('1') vs 1 and NULL vs 'NULL'.
        pipe.send(("case", name, repr(actual), repr(expected)))

    def reject(name, observer, operation, expected):
        try:
            operation()
        except sql.Error as exc:
            check(name, (exc.errno, exc.sqlstate), expected)
        else:
            raise RuntimeError(name + " unexpectedly succeeded")
        check(name + ".health", query(observer, "SELECT 1"), [(1,)])

    def session(c):
        query(c, "SET SESSION TRANSACTION ISOLATION LEVEL REPEATABLE READ")
        if not query(c, "SHOW SESSION STATUS LIKE 'Ssl_cipher'")[0][1]:
            raise RuntimeError("TLS required")
        settings = query(c, "SELECT VERSION(),@@autocommit,@@transaction_isolation,"
                         "@@time_zone,@@sql_mode,@@collation_connection,@@max_connections,"
                         "@@internal_tmp_mem_storage_engine,@@temptable_max_mmap")
        if settings != [("8.4.13", 1, "REPEATABLE-READ", "+00:00", MODE,
                         "utf8mb4_0900_ai_ci", 2, "TempTable", 0)]:
            raise RuntimeError(f"unmatched prerequisites: {settings}")
        return settings

    with connect() as a:
        print("TLS active, settings", session(a), flush=True)

        def q(stmt):
            return query(a, stmt)

        q("CREATE DATABASE probe71 CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci")
        q("USE probe71")
        q("CREATE TABLE items(id INT PRIMARY KEY, v INT) ENGINE=InnoDB")
        q("START TRANSACTION")
        q("INSERT INTO items VALUES(1,NULL)")
        q("COMMIT")
        rows = "SELECT id,v FROM probe71.items ORDER BY id"
        with connect() as reader:
            session(reader)
            check("committed", query(reader, rows), [(1, None)])
            q("START TRANSACTION")
            q("INSERT INTO items VALUES(2,42)")
            check("pending.writer", q(rows), [(1, None), (2, 42)])
            check("pending.reader", query(reader, rows), [(1, None)])
            q("ROLLBACK")
            check("rollback", q(rows), [(1, None)])
        reject("duplicate", a, lambda: q("INSERT INTO items VALUES(1,42)"), (1062, "23000"))
        check("unchanged", q(rows), [(1, None)])
        alter = "ALTER TABLE items ADD COLUMN flag INT DEFAULT 7"
        q(alter)
        reject("ddl", a, lambda: q(alter), (1060, "42S21"))
        check("default", q("SELECT id,flag FROM items ORDER BY id"), [(1, 7)])

        q("CREATE TABLE t(id INT PRIMARY KEY,a INT,b VARCHAR(100)) ENGINE=InnoDB")
        q("SET SESSION cte_max_recursion_depth=20000")
        q("INSERT INTO t WITH RECURSIVE seq(j) AS (SELECT 0 UNION ALL "
          "SELECT j+1 FROM seq WHERE j<19999) SELECT j,j%997,REPEAT(MD5(j),3) FROM seq")
        q("SET GLOBAL temptable_max_ram=2097152")
        if q("SELECT @@temptable_max_ram") != [(2097152,)]:
            raise RuntimeError("TempTable RAM mismatch")

        def disk():
            return int(q("SHOW SESSION STATUS LIKE 'Created_tmp_disk_tables'")[0][1])

        for name, statement, expected in SPILLS:
            before = disk()
            result = q(statement)
            check(name + ".spill", disk() > before, True)
            check(name, result, [(expected,)])
            check(name + ".health", q("SELECT 1"), [(1,)])

        secret = secrets.token_hex(16)
        q(f"CREATE USER 'reader71'@'%' IDENTIFIED BY '{secret}'")
        q("GRANT SELECT ON probe71.* TO 'reader71'@'%'")
        reject("login", a, lambda: connect("reader71", "wrong"), (1045, "28000"))
        with connect("reader71", secret) as reader:
            session(reader)
            check("grant", query(reader, "SELECT id,a FROM probe71.t ORDER BY id LIMIT 2"),
                  [(0, 0), (1, 1)])
            reject("denied", reader, lambda: query(reader, "DELETE FROM probe71.t WHERE id=-1"),
                   (1142, "42000"))
            reject("ordinary", a, lambda: connect("reader71", secret), (1040, "08004"))
            with connect() as admin:
                check("reserved", query(admin, "SELECT 1"), [(1,)])
                reject("full", a, connect, (1040, None))
        for attempt in range(11):
            try:
                fresh = connect("reader71", secret)
                break
            except sql.Error as exc:
                if exc.errno != 1040 or attempt == 10:
                    raise
                time.sleep(0.05)
        print("reconnect retries", attempt, flush=True)
        with fresh:
            check("reconnected", query(fresh, rows), [(1, None)])


def worker(pipe, target):
    # Isolate the wheel host with its worker for hard timeouts.
    os.setsid()
    try:
        if target is None:
            with mymem.start(tls=True, server_options={"max_connections": "2"}) as db:
                cases(pipe, db.connection_info()["port"], "")
        else:
            cases(pipe, *target)
    except sql.Error as exc:
        raise RuntimeError(f"unexpected SQL error {exc.errno}/{exc.sqlstate}") from None
    pipe.send(("done",))


def run(label, target=None):
    ctx = multiprocessing.get_context("spawn")
    rx, tx = ctx.Pipe(duplex=False)
    child = ctx.Process(target=worker, args=(tx, target))
    started = time.monotonic()
    deadline = limit = started + 120
    results = {}
    operation = "startup"
    child.start()
    tx.close()
    try:
        while True:
            remaining = limit - time.monotonic()
            if remaining <= 0 or not rx.poll(remaining):
                raise TimeoutError(f"{label}: {operation}")
            try:
                event, *data = rx.recv()
            except EOFError:
                raise RuntimeError(label + " worker exited early") from None
            if event == "done":
                break
            if event == "start":
                operation = data[0]
                limit = min(deadline, time.monotonic() + 15)
            elif event == "end":
                operation = "between operations"
                limit = deadline
            else:
                name, actual, expected = data
                print(f"{label} +{time.monotonic()-started:.3f}s {name}: {actual}", flush=True)
                if name in results:
                    raise RuntimeError("duplicate case " + name)
                results[name] = actual, expected
        child.join(max(0, deadline - time.monotonic()))
        if child.exitcode != 0:
            raise RuntimeError(label + " worker failed")
        return results
    finally:
        rx.close()
        if child.is_alive():
            try:
                os.killpg(child.pid, signal.SIGKILL)
            except ProcessLookupError:
                child.kill()
            child.join()


def verify_build():
    root = Path(__file__).resolve().parents[2]
    if os.getenv("MYMEM_HOST_BINARY") or sql.__version__ != "26.10.0":
        raise RuntimeError("Use the matching wheel and pinned connector")
    if subprocess.check_output(["git", "status", "--porcelain"], cwd=root):
        raise RuntimeError("Run parity checks from a clean checkout")
    sha = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=root, text=True).strip()
    package = Path(mymem.__file__).resolve().parent
    host = package / "_native" / "mymem-host"
    metadata = subprocess.check_output(["go", "version", "-m", str(host)], text=True)
    settings = {line.strip() for line in metadata.splitlines()}
    if not {f"build\tvcs.revision={sha}", "build\tvcs.modified=false"} <= settings:
        raise RuntimeError(f"Rebuild the wheel from clean HEAD {sha}: host revision mismatch or missing stamp")

    def sources(directory):
        return {p.relative_to(directory): p.read_bytes() for p in directory.rglob("*.py")}

    if sources(package) != sources(root / "python" / "mymem"):
        raise RuntimeError("Installed Python sources differ from this checkout")
    print(sha, platform.platform(), sql.__version__, package, flush=True)


if __name__ == "__main__":
    verify_build()
    local = run("mymem")
    with reference() as target:
        remote = run("mysql", target)
    if len(local) != 30 or local.keys() != remote.keys():
        raise RuntimeError(f"incomplete matrix: {list(local)} vs {list(remote)}")
    for key in sorted(local):
        actual, expected = local[key]
        if remote[key] != local[key] or actual != expected:
            raise RuntimeError(f"{key}: mymem={actual} mysql={remote[key][0]} expected={expected}")
    print(f"PASS: {len(local)} paired checks")
