# Building and Testing

## 1. Run core unit tests

```bash
GOTOOLCHAIN=go1.26.11 go test -race ./internal/... ./internal/generatedgo/code/base
PYTHONPATH=python python3 -m unittest discover -s python/tests -p 'test_*_unit.py' -v
```

## 2. Build MySQL 8.4.13 WASIX32 guest and patched `wasm2go`

Requires Linux amd64, Go 1.26.11, CMake, Ninja, GCC/G++, Python 3, curl, and
`apt-get download` (for pinned `bison`/`m4` build tools).

```bash
bash scripts/build_guest.sh build/guest-work
```

Outputs:
- `build/guest-work/mysql-wasix32/runtime_output_directory/mysqld`
- `build/guest-work/mysql-wasix32/share/english/errmsg.sys`
- `build/guest-work/wasm2go-fixed`

The WASIX32 build compiles MySQL 8.4.13 with `MinSizeRel` (`-Os`) + ThinLTO
(`-flto=thin`), `-ffunction-sections -fdata-sections -Wl,--gc-sections,--strip-debug`,
`-Oz` specifically on `sql_gis` (Boost.Geometry, via `guest/patches/mysql84/wasix-sql-gis-oz.py`),
unused storage engines (`ARCHIVE`, `BLACKHOLE`, `FEDERATED`) / profiling / client
protocol tracing disabled, and 21 `DISABLE_PSI_*=ON` flags (`DISABLE_PSI_THREAD=OFF`
is retained for `service_pfs_resource_group.cc`). This keeps full MySQL 8.4 feature
compatibility (InnoDB, MyISAM, MEMORY, TempTable, CSV, JSON, CTE/Window, GIS, ngram)
while shrinking the full Go module to ~405 MiB uncompressed (~58 MiB ZIP, well under
Go's 500 MiB `MaxZipFile` ceiling) and stripped `mymem-host` wheels to ~49 MiB ZIP.

## 3. Translate into `internal/generatedgo/code`

```bash
bash scripts/translate_guest.sh build/guest-work
```

This emits pure-Go MySQL 8.4.13 packages under `internal/generatedgo/code`,
installs `guest/baseoverlay/` (`BlockMemFS`, locks, `FreezeRootAt`, WASIX32
sockets) and `scripts/attach_base.py` runtime patches (`AtomicWait` wakeup fix,
worker-trap propagation, and `wasix-libc` `find_relpath` serialization), embeds
`errmsg.sys`, generates the compressed cold MySQL 8.4.13 baseline
`internal/generatedgo/cold_baseline.tar.gz` via `cmd/mymem-gen-baseline`, and
writes `guest_identity_generated.go`.

## 4. Test Go and Python with the generated MySQL 8.4 guest

```bash
GOTOOLCHAIN=go1.26.11 go test -v -count=1 .
GOTOOLCHAIN=go1.26.11 go build -o build/mymem-host ./cmd/mymem-host
PYTHONPATH=python MYMEM_HOST_BINARY="$PWD/build/mymem-host" python3 -m unittest discover -s python/tests -v
```

## 5. Application account verification

Run the dependency-free tests above first. In a separate venv, install
the test driver and exercise the local host with both Connector/Python modes.
On macOS use CPython 3.11 with OpenSSL 3. The suite checks the interpreter
and the C extension's linked libraries. The TLS tests use separate SQL-created
readers for each driver mode so a successful login cannot warm the other
mode's cache. They check the negotiated cipher, reader identity, SELECT,
denied INSERT, cache invalidation and certificate rotation across forks,
transfers and Live resets. They also cover refusal by older hosts.

```bash
python3.11 -m venv build/connector
build/connector/bin/python -m pip install -r python/tests/requirements-connector.txt
PYTHONPATH=python MYMEM_HOST_BINARY="$PWD/build/mymem-host" build/connector/bin/python python/tests/connector_account_e2e.py
GOTOOLCHAIN=go1.26.11 go test -run '^$' -bench '^BenchmarkAccountLifecycle$' -benchtime=20x -count=1 -timeout 5m .
```

For wheel CI, build one native wheel in `dist/` and run
`bash python/tests/run_connector_wheel.sh` with the chosen Python on PATH.
Use Python 3.12 on Linux and 3.11 on macOS and Windows. The script installs
the wheel into a separate venv and clears source and host overrides.
On Linux the pinned Connector/Python 26.10.0 C extension requires the
`OPENSSL_3.2.0` symbol version. If Python loads the system OpenSSL 3.0 first,
Connector/Python may report `HAVE_CEXT=False`. The wheel test script puts the
connector's own `mysql/vendor` directory first on `LD_LIBRARY_PATH` for its
test process. The mymem package leaves your application's environment unchanged.

The benchmark alternates default and configured runs, waits for ready
standbys, verifies child identity and reports median and p95 milliseconds.
