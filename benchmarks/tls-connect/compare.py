"""Compare two local mymem hosts using short-lived Connector/Python connections."""

import argparse
from contextlib import ExitStack, contextmanager
import json
from math import ceil
from pathlib import Path
from statistics import median
import subprocess
import sys
import time

import mysql.connector
import mymem


@contextmanager
def load(workers):
    processes = []
    try:
        for _ in range(workers):
            processes.append(subprocess.Popen([sys.executable, "-c", """
import hashlib, time
data = bytes(65536)
until = time.monotonic() + 60
while time.monotonic() < until:
    hashlib.sha256(data).digest()
"""]))
        time.sleep(0.3)
        yield
        if any(p.poll() is not None for p in processes):
            raise RuntimeError("CPU worker ended early, discard this run")
    finally:
        for p in processes:
            p.terminate()
            p.wait()


def cpu_ms(db):
    pid = db._session._process.pid
    value = subprocess.check_output(["ps", "-p", str(pid), "-o", "time="], text=True)
    return sum(float(t) * 60**i for i, t in enumerate(reversed(value.strip().split(":")))) * 1000


def sample(db, pure, tls, count):
    options = dict(db.connection_info(), use_pure=pure, ssl_disabled=not tls, connection_timeout=8)
    with mysql.connector.connect(**options) as conn, conn.cursor() as cursor:
        cursor.execute("SHOW SESSION STATUS LIKE 'Ssl_cipher'")
        if bool(cursor.fetchone()[1]) != tls:
            raise RuntimeError("unexpected TLS state")
    times = []
    start = cpu_ms(db)
    for _ in range(count):
        t = time.perf_counter_ns()
        conn = mysql.connector.connect(**options)
        times.append((time.perf_counter_ns() - t) / 1e6)
        conn.close()
    return times, cpu_ms(db) - start


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("baseline", type=Path)
    parser.add_argument("candidate", type=Path)
    parser.add_argument("--workers", type=int, choices=range(9), default=0)
    parser.add_argument("--plain-only", action="store_true", help="run ten blocks of plaintext controls")
    parser.add_argument("--reverse", action="store_true")
    args = parser.parse_args()
    order = [1, 0, 0, 1] if args.reverse else [0, 1, 1, 0]
    if args.plain_only:
        order = (order + [1 - i for i in order]) * 5
    with ExitStack() as stack:
        hosts = []
        for path in (args.baseline, args.candidate):
            db = mymem.start(host_binary=str(path.resolve()), tls=True, user="app", password="sample7")
            hosts.append(stack.enter_context(db))
        if hosts[0]._session.guest_identity != hosts[1]._session.guest_identity:
            raise RuntimeError("host guest SHA-256 mismatch")
        results = []
        with load(args.workers):
            for pure in (False, True):
                for tls in ((False,) if args.plain_only else (True, False)):
                    times = [[], []]
                    cpu = [0, 0]
                    for i in order:
                        batch, elapsed = sample(hosts[i], pure, tls, 50)
                        times[i].extend(batch)
                        cpu[i] += elapsed
                    for i, values in enumerate(times):
                        results.append(dict(pure=pure, tls=tls, workers=args.workers,
                                            host=("base", "candidate")[i], n=len(values),
                                            median_ms=median(values),
                                            p95_ms=sorted(values)[ceil(len(values) * .95) - 1],
                                            host_cpu_ms=cpu[i] / len(values)))
        print(json.dumps(results, indent=2))


if __name__ == "__main__":
    main()
