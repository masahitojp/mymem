#!/usr/bin/env python3
"""Apply the unified MySQL 8.4 WASIX32 patch set in deterministic order."""
from pathlib import Path
import subprocess
import sys


def main() -> None:
    if len(sys.argv) != 2:
        raise SystemExit("usage: apply_all.py MYSQL_SOURCE_DIR")
    mysql_dir = Path(sys.argv[1]).resolve()
    patches = Path(__file__).resolve().parent

    # 1. Scoped 32-bit WASIX pointer gate in top-level CMakeLists.txt
    cmake = mysql_dir / "CMakeLists.txt"
    text = cmake.read_text()
    needle = 'MESSAGE(FATAL_ERROR "MySQL supports only 64-bit platforms.")'
    if text.count(needle) != 1:
        raise RuntimeError("unexpected CMakeLists.txt 64-bit pointer check")
    cmake.write_text(
        text.replace(
            needle,
            """IF(CMAKE_SYSTEM_NAME STREQUAL "WASIX"
        AND CMAKE_SYSTEM_PROCESSOR STREQUAL "wasm32"
        AND SIZEOF_VOIDP EQUAL 4 AND MYSQL_EXPERIMENT_WASIX32)
      MESSAGE(WARNING "MySQL WASIX32 build with 4-byte pointers")
    ELSE()
      MESSAGE(FATAL_ERROR "MySQL supports only 64-bit platforms.")
    ENDIF()""",
            1,
        )
    )

    def run(script: str, *args: str) -> None:
        subprocess.run([sys.executable, str(patches / script), *args], cwd=mysql_dir, check=True)

    # 2. Core WASIX timers, DNS, headers, and build integration
    run("apply-timer.py", str(patches / "wasix_timers.cc"))
    run("without-dns-srv.py")
    for script in (
        "host-protoc.py",
        "wasix-zlib.py",
        "wasix-icu.py",
        "wasix-resource.py",
        "wasix-binlog-header.py",
        "wasix-mysqld.py",
        "wasix-signal.py",
        "wasix-daemon.py",
        "wasix-event-header.py",
        "wasix-final-link.py",
    ):
        run(script)
    run("wasix-file-lock.py", str(patches / "wasix_file_lock.h"))

    # 3. WASIX32 static linking, I/O, locking, and cooperative SQL shutdown
    for script in ("static-mysql.py", "madvise.py", "writable.py", "io32.py"):
        run(script)
    run("record-lock.py", "mysql")
    run("init-signal.py")
    run("wasix-shutdown.py")
    run("wasix-sql-gis-oz.py")
    run("wasix-fast-timer-init.py")
    run("wasix-fast-dd-restart.py")
    for patch in (
        "wasix-restart-system-tables.patch",
        "wasix-dd-static-option-keys.patch",
        "wasix-master-shutdown.patch",
        "wasix-purge-startup.patch",
        "wasix-redo-link-init.patch",
        "wasix-query-oom.patch",
        "wasix-command-gate.patch",
    ):
        subprocess.run(["git", "apply", str(patches / patch)], cwd=mysql_dir, check=True)


if __name__ == "__main__":
    main()
