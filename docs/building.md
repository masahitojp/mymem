# Building and Testing

## 1. Run core unit tests

```bash
GOTOOLCHAIN=go1.26.11 go test -race ./internal/... ./internal/generatedgo/code/base
PYTHONPATH=python python3 -m unittest discover -s python/tests -p 'test_*_unit.py' -v
```

## 2. Build MySQL 8.4.13.1 WASIX32 guest and patched `wasm2go`

Requires Linux amd64, Go 1.26.11, CMake, Ninja, GCC/G++, Python 3, curl, and
`apt-get download` (for the pinned `bison`/`m4` packages available on Ubuntu 26.10).
The MySQL source tag and commit are pinned in `guest/inputs.json`.

```bash
bash scripts/build_guest.sh build/guest-work
```

Outputs:
- `build/guest-work/mysql-wasix32/runtime_output_directory/mysqld`
- `build/guest-work/mysql-wasix32/share/english/errmsg.sys`
- `build/guest-work/wasm2go-fixed`

The WASIX32 build compiles MySQL 8.4.13.1 with `MinSizeRel` (`-Os`) + ThinLTO
(`-flto=thin`), `-ffunction-sections -fdata-sections -Wl,--gc-sections,--strip-debug`,
`-Oz` specifically on `sql_gis` (Boost.Geometry, via `guest/patches/mysql84/wasix-sql-gis-oz.py`),
unused storage engines (`ARCHIVE`, `BLACKHOLE`, `FEDERATED`) / profiling / client
protocol tracing disabled, and 21 `DISABLE_PSI_*=ON` flags (`DISABLE_PSI_THREAD=OFF`
is retained for `service_pfs_resource_group.cc`). This keeps full MySQL 8.4 feature
compatibility (InnoDB, MyISAM, MEMORY, TempTable, CSV, JSON, CTE/Window, GIS, ngram)
while keeping the generated Go module at ~386 MiB uncompressed, below Go's
500 MiB `MaxZipFile` ceiling.

## 3. Translate into `internal/generatedgo/code`

```bash
bash scripts/translate_guest.sh build/guest-work
```

This emits pure-Go MySQL 8.4.13.1 packages under `internal/generatedgo/code`,
installs `guest/baseoverlay/` (`BlockMemFS`, locks, `FreezeRootAt`, WASIX32
sockets) and `scripts/attach_base.py` runtime patches (`AtomicWait` wakeup fix,
worker-trap propagation, and `wasix-libc` `find_relpath` serialization), embeds
`errmsg.sys`, generates the compressed cold MySQL 8.4.13.1 baseline
`internal/generatedgo/cold_baseline.tar.gz` via `cmd/mymem-gen-baseline`, and
writes `guest_identity_generated.go`. Check the new guest SHA-256 against
`build/guest-work/artifacts.sha256` and update `expected_guest_sha256` in
`guest/inputs.json` when adopting a new build.

To restore the selective `MemoryEA32` optimization after translation, collect a
fresh CPU profile. Do not reuse one from a previous guest: the translated
function numbers can change.

```bash
GOTOOLCHAIN=go1.26.11 go test -count=1 -parallel=1 -run '^TestSakila$' \
  -cpuprofile="$PWD/build/guest-work/hot.cpu" -o "$PWD/build/guest-work/sakila.test" \
  ./benchmarks/sakila-modelcase -sakila.backend=mymem -sakila.inmem=true
GOTOOLCHAIN=go1.26.11 python3 scripts/apply_hot_ea32.py build/guest-work/hot.cpu
```

## 4. Test Go and Python with the generated MySQL 8.4 guest

Use `SELECT VERSION_WITH_UPDATE()` to verify the full `8.4.13.1` update.
`SELECT VERSION()` and the wire handshake still report `8.4.13`.

```bash
GOTOOLCHAIN=go1.26.11 go test -v -count=1 .
GOTOOLCHAIN=go1.26.11 go build -o build/mymem-host ./cmd/mymem-host
PYTHONPATH=python MYMEM_HOST_BINARY="$PWD/build/mymem-host" python3 -m unittest discover -s python/tests -v
```

For serial cold Fork latency, seed Sakila once and use a fresh child for each
iteration. `ns/op` includes opening the in-memory client and the first `SELECT 1`;
`fork-ms/op` measures only `Snapshot.Fork`. Fixture checks and cleanup are untimed.

```bash
GOTOOLCHAIN=go1.26.11 go test -run '^$' -bench '^BenchmarkColdFork$' \
  -benchtime=20x -count=1 ./benchmarks/sakila-modelcase
```

## 5. Application account verification

After Sakila, profile fresh TLS connections in both Connector/Python modes.
The [TLS comparison and regeneration notes](../benchmarks/tls-connect/README.md)
describe the additional checked rewrites and plaintext controls for #20.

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
