# Building and Testing

## 1. Run core unit tests

```bash
GOTOOLCHAIN=go1.26.11 go test -race -count=1 ./internal/... ./internal/generatedgo/code/base ./internal/generatedgo/blockmemfstest
PYTHONPATH=python python3 -m unittest discover -s python/tests -p 'test_*_unit.py' -v
```

`internal/generatedgo` is a separate Go module, so the command lists its
two core test packages explicitly. Only test files in `internal` and
`internal/generatedgo` import `pgregory.net/rapid`.

### Live reset property tests

The normal Go suite runs four directed traces and 16 generated traces (seed
73, at most 12 actions each). Each trial uses a fresh loopback endpoint, echo children
and a two-slot pool. The separate MySQL test checks SQL rows and UUIDs.

```bash
MYMEM_LIVE_SEED=73 MYMEM_LIVE_CASES=500 go test -race -count=1 -run '^TestLiveProperties$' ./internal/live
MYMEM_LIVE_TRACE='+ARRFR-RR' go test -count=1 -run '^TestLiveProperties$' ./internal/live
go test -count=1 -run '^TestMySQL84LiveBusyRetry$' .
```

Use a positive seed and 1–10,000 cases. Explicit rapid flags and environment
variables take precedence. For these property suites, `-short` divides the
trial count by five, rounding down with a minimum of one trial.
To replay just one trace, copy the reported
`MYMEM_LIVE_TRACE`. Use `+` and `-` to connect and disconnect, `A` and `F` to
acquire and free the other slot, `R` to reset, `?` to inspect, and `C` to close
at the end. For example, `+ARRFR-RR` checks two full-pool rejections, a busy
drain, then two successful resets after disconnect. Preserve confirmed
counterexamples as readable regression tests.

### Copy-on-write isolation property tests

Three directed cases and 100 generated trials (by default) check a sealed
parent P, siblings A and B, and a grandchild G forked from sealed A. Each
trial generates up to six edits on A/B before sealing A and six on G/B
afterwards. Every retained version is compared with independent bytes after
each edit. This test runs entirely in `internal/prepared`.

```bash
go test -race -count=1 -v ./internal/prepared -run '^TestForkIsolationProperties$' -rapid.seed=73
go test -count=1 -timeout=120s -v ./internal/prepared -run '^TestForkIsolationProperties$' -rapid.seed=991 -rapid.checks=1000
```

To replay a failure, use the seed or fail file printed by rapid with
`-run '^TestForkIsolationProperties$/^generated$'`. The report includes
edits before and after the seal. Shrinking keeps the failing operation,
affected branch and invariant. Add confirmed failures as directed cases.

### FileStore boundary property tests

Eight directed cases cover block boundaries, sparse data, truncation and
regrowth, EOF, zero-length operations and rejected ranges. The `empty` and
`mapped` subtests each generate 100 trials by default. Each trial compares
up to 12 reads, writes and resizes against independent bytes. The mapped
case borrows a Go slice, without opening a file or mapping host memory.

```bash
go test -race -count=1 -v ./internal/prepared -run '^TestFileStoreBoundaryProperties$' -rapid.seed=73
go test -count=1 -timeout=120s -v ./internal/prepared -run '^TestFileStoreBoundaryProperties$' -rapid.seed=991 -rapid.checks=1000
```

Replay with the seed or fail file printed by rapid. Select the failing
route with `-run '^TestFileStoreBoundaryProperties$/^mapped$'` or
`-run '^TestFileStoreBoundaryProperties$/^empty$'`. An offset such as
`EOF-1` is relative to the model size immediately before that operation.

### BlockMemFS snapshot property tests

Three fixed traces and two generated suites check file names, retained
handles and captured bytes across rename, unlink, recreation, cut and
freeze. The `general` suite starts with one file. The `overwrite` suite
renames one open file over another and takes a writable cut before the
generated operations.

```bash
go test -race -count=1 -v ./internal/generatedgo/blockmemfstest -run '^TestBlockMemFSSnapshotProperties$' -rapid.seed=119
```

To replay a failure, use the seed or fail file printed by rapid and select
the failing subtest with `-run '^TestBlockMemFSSnapshotProperties$/^general$'`
or `-run '^TestBlockMemFSSnapshotProperties$/^overwrite$'`.

For an optional comparison against a pinned Docker reference, see
[Comparing application SQL with MySQL 8.4](mysql84-parity.md).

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
is retained for `service_pfs_resource_group.cc`). The build includes these MySQL 8.4
features (InnoDB, MyISAM, MEMORY, TempTable, CSV, JSON, CTE/Window, GIS, ngram)
while keeping the generated Go module at ~190 MiB uncompressed, below Go's
500 MiB `MaxZipFile` ceiling.

The ThinLTO link passes `-Wl,--mllvm=-exception-model=wasm,--mllvm=-wasm-enable-eh`
so clang's link-time backend preserves C++ Wasm exception catches across all targets
(including `storage/temptable` and `sql_gis`). Without both linker flags, ThinLTO
drops typed catches and allows exceptions such as `RECORD_FILE_FULL` or
`gis::not_implemented_exception` to escape the guest worker. After changing the
toolchain or link flags, run
`go test -count=1 -timeout=1m -run '^TestMySQL84(TempTableSpill|GISExceptionDoesNotStrandConnection)$' .`
to verify disk spill, GIS exception handling, and session reuse.

`wasix-redo-link-init.patch` relies on the `ut::Count` overload of
`ut::new_arr_withkey` placement-constructing every element with `T{}`. When
updating MySQL or the toolchain, verify that this still initializes every
`std::atomic<uint64_t>` to zero before the link buffer is moved into the log.
The patch retains the upstream store loop without C++20 atomic value
initialization support. In the optimized translation, check `log_sys_init`
for both full zero fills and no second per-slot store pass. Run
`go test -count=3 -run '^TestMySQL84RedoRestart$' .` after translation.

`wasix-dd-static-option-keys.patch` depends on the clean restart scope in
`wasix-restart-system-tables.patch`. When updating MySQL, verify that the
three `default_valid_option_keys` sets are still static and immutable, and
that `Properties_impl` accesses the active set for every key check. Builds
with `EXTRA_CODE_FOR_UNIT_TESTING` must keep mutable, owned sets. After
translation, check that the restart path avoids rebuilding those sets and run
`go test -count=3 -run '^TestMySQL84ConcurrentRestartMetadata$' .`.

`wasix-query-oom.patch` contains three confirmed OOM sites under the 512 MiB
guest ceiling: `table_global_status::create` uses `new (std::nothrow)` so
`ha_perfschema::rnd_init` returns `HA_ERR_OUT_OF_MEM` (SQL 1041),
`alloc_and_make_sortkey` catches `std::bad_alloc` around
`Filesort_info::commit_used_memory` so `read_all_rows` can flush and retry or
return SQL 1038, and `fil_write_initial_pages` checks `ut::aligned_zalloc` for
`nullptr` and returns `DB_OUT_OF_MEMORY` before touching linear memory address
`0` or calling `ut::aligned_free(nullptr)`. When updating MySQL or the
toolchain, verify that `table_global_status::create` calls
`operator new(size, std::nothrow)`, `alloc_and_make_sortkey` retains its Wasm
EH `catch` block after ThinLTO, and `fil_write_initial_pages` branches on null
before initializing the page buffer.

For a translator-only update, reuse the verified WASIX32 guest and
`errmsg.sys` from the same build. Rebuild the converter in that work
directory with `bash scripts/build_wasm2go.sh build/guest-work`. An optional
second argument supplies a local converter archive. Both paths verify its
SHA-256 against `guest/inputs.json` before extraction. The build runs focused
tests of the SSA and memory32 changes before compiling the converter.
If `artifacts.sha256` exists, a successful rebuild updates only the
`wasm2go-fixed` checksum. Run `sha256sum -c artifacts.sha256` from the
work directory to verify both artifacts.

The converter applies `mymem.patch` for runtime compatibility, then
`memory32-bounds-subsumption.patch` to reuse scalar bounds checks proven
on every incoming path. Atomic, SIMD and bulk operations keep their own
checks. Large constant addresses must use the per-file constant table even
when the base was hoisted into a local. Otherwise ARM64 paired loads can
fail to assemble with an out-of-range immediate.

## 3. Translate into `internal/generatedgo/code`

```bash
bash scripts/translate_guest.sh build/guest-work
```

This emits pure-Go MySQL 8.4.13.1 packages under `internal/generatedgo/code`,
installs `guest/baseoverlay/` (`BlockMemFS`, locks, `FreezeRootAt`, `CutRootAt`,
the command gate and WASIX32
sockets) and `scripts/attach_base.py` runtime patches (`AtomicWait` wakeup fix,
worker-trap propagation, per-instance fences, and `wasix-libc` `find_relpath` serialization), embeds
`errmsg.sys`, generates the compressed cold MySQL 8.4.13.1 baseline
`internal/generatedgo/cold_baseline.tar.gz` via `cmd/mymem-gen-baseline`, and
writes `guest_identity_generated.go`. Check the new guest SHA-256 against
`build/guest-work/artifacts.sha256` and update `expected_guest_sha256` in
`guest/inputs.json` when adopting a new build.

The cold template keeps the `#innodb_redo` directory and active redo files.
The encoder omits only `#innodb_redo/#ib_redo<digits>_tmp` files from the
freshly initialized datadir. MySQL 8.4 removes these spares on writable
startup and creates replacements as needed. Snapshot and Live restore
paths preserve the captured files. When upgrading MySQL, recheck the naming
and startup behavior and run the archive and redo restart tests:

```bash
go test -count=1 -run 'ColdBaseline|TestMySQL84RedoRestart' ./internal/generatedgo .
```

Keep the event numbers in `guest/patches/mysql84/wasix-command-gate.patch`
and `guest/baseoverlay/command_gate.go` aligned. The wasm2go import table
registers `mysql_command_gate`. After translation run
`go test -count=1 -run 'KeepDatabase|CommandGate' . ./internal/generatedgo ./internal/generatedgo/code/base`.

When updating wasm2go, verify that each instance owns one ThreadPool and
one MemMu and that all its workers share both pointers. The local AtomicFence
patch relies on this pairing. MemoryGrow, AccessMemory and forkRuntimeMapping
keep MemMu locked and mark entry and exit by adding one to the pool's atomic
counter. Each fence adds two, preserving parity even across wraparound.
An even result orders the fence outside the protected work. An odd result
requires repeating the operation under MemMu. A nil pool retains the lock path.
Review new MemMu users before adapting the generation guard. Run the base
race tests and the [recovery benchmark](../benchmarks/cancellation-recovery/)
when touching this protocol.

To restore the selective `MemoryEA32` optimization after translation, collect a
fresh CPU profile. Do not reuse one from a previous guest: the translated
function numbers can change.

```bash
GOTOOLCHAIN=go1.26.11 go test -count=1 -parallel=1 -run '^TestSakila$' \
  -cpuprofile="$PWD/build/guest-work/hot.cpu" -o "$PWD/build/guest-work/sakila.test" \
  ./benchmarks/sakila-modelcase -sakila.backend=mymem -sakila.inmem=true
GOTOOLCHAIN=go1.26.11 python3 scripts/apply_hot_ea32.py build/guest-work/hot.cpu
```

### Read guest names in CPU profiles

Translation extracts the Wasm function names into a separate diagnostic map.
Keep the map with the build that produced it. The generated Go module and
Python wheels do not include it. If the name section is missing or malformed,
translation warns and removes the stale map for that digest. To regenerate a
map from an existing Wasm file, run the optional extraction command below.

```bash
export GOTOOLCHAIN=go1.26.11
work=build/guest-work
guest="$work/mysql-wasix32/runtime_output_directory/mysqld"
sha=$(sha256sum "$guest" | awk '{print $1}')
map="$work/diagnostics/$sha/functions.json"
# Optional when translation already produced the map
python3 scripts/guest_symbols.py "$guest" --expected-sha256 "$sha" --out "$map"
```

Run from the repository root. Use a new output directory for each capture.
The temporary Go overlay records the compiled guest identity in the profiled
process. Test flags after `--` go directly to the test binary. The wrapper
owns `-test.cpuprofile`.

```bash
python3 scripts/guest_profile.py capture-test --map "$map" --out build/account-profile \
  --package . -- -test.run '^TestApplicationAccount$'
python3 scripts/guest_profile.py report --map "$map" build/account-profile
python3 scripts/guest_profile.py report --map "$map" --cum build/account-profile
```

For Python, first set up the Connector environment in section 5.
The sample makes 100 fresh TLS connections with the C extension. The report
includes startup and shutdown. A custom command must use the supplied
`MYMEM_HOST_BINARY`, launch exactly one host and wait for clean shutdown.

```bash
PYTHONPATH=python python3 scripts/guest_profile.py capture-host --map "$map" \
  --out build/tls-profile -- build/connector/bin/python benchmarks/guest_profile/tls_connect.py
python3 scripts/guest_profile.py report --map "$map" build/tls-profile
```

Keep `cpu.pprof`, `receipt.json` and the matching map together. Reporting
verifies the guest, map and profile hashes and appends quoted names to
`go tool pprof -symbolize=none -top` output. Missing indices appear as
`[unresolved]`. The hashes guard against accidental mix-ups in trusted local
builds. If a receipt is missing or mismatched, recover the matching files or
recapture. Function numbers can change across builds, even at the same MySQL
version. Never infer the identity of a saved profile from the checkout.
Use the original `cpu.pprof` for `apply_hot_ea32.py` on the matching translation.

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

## ICU regular expressions

The [pinned ICU data](../internal/generatedgo/icu/README.md) lives alongside
the generated code and survives retranslation. A process builds one immutable
file tree on first use. Initialization, Start and Fork mount private copy-on-write
views at `/db/lib/private`, outside the snapshotted datadir. No host ICU
installation is required.

After refreshing the resources, run these checks from the repository root.

```sh
go test -count=1 -run ICU ./internal/generatedgo .
PYTHONPATH=python python3 -m unittest discover -s python/tests -p test_packaging_unit.py
```

During baseline creation check that MY-013829 is absent. The SQL checks cover
Unicode word boundaries, grapheme clusters and named characters. A clean
startup log alone cannot detect a missing dictionary.
