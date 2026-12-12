# mymem v0.1.0-alpha.2

Alpha prerelease focusing on `Fork` and `Live.Reset` latency reduction (Issue #2), bringing pre-warmed `Fork()` down to microseconds and `Live.Reset()` to single-digit milliseconds while also cutting on-demand `Fork()` CPU time by ~31.5%.

## Highlights

- **Sub-10ms `Live.Reset()` and microsecond pre-warmed `Fork()`:**
  - `internal/live.Endpoint` now keeps a 1-slot background standby fork automatically (for both Go and Python `Live` endpoints when `MaxForks >= 3`, preserving exact slot accounting for `MaxForks == 2`), with in-flight standby join when `Reset()` is called while replenishment is still running.
  - Added `SnapshotOptions.Prewarm` (bounded by `[0, MaxForks]`) so callers can pre-warm standby forks on a `Snapshot` and replenish asynchronously on take/close.
  - Measured results: Go pre-warmed `Fork()` ~28 µs, Go `Live.Reset()` ~3.3–4.5 ms, Python `Live.reset()` ~5.8–5.9 ms (down from ~352–369 ms in `v0.1.0-alpha.1`).
- **Faster on-demand `Fork()` and lower guest CPU overhead:**
  - Switched per-fork WASM linear memory allocation to `base.SharedImage` (`mmap` copy-on-write via `code.NewWithMemory` + deterministic `UnmapMemory` on POSIX; transparent fallback on Windows), eliminating per-fork 512 MiB Go-heap allocation/zeroing.
  - Added `guest/patches/mysql84/wasix-fast-timer-init.py` to populate known WASIX32 clock metadata in `mysys/my_rdtsc.cc` without the 10M-iteration calibration busy-spin (~29.3% of fork CPU in `v0.1.0-alpha.1`).
  - Tuned embedded InnoDB startup flags (`innodb-buffer-pool-size=12M`, `innodb-log-buffer-size=1M`, `innodb-checksum-algorithm=none`, `innodb-adaptive-hash-index=OFF`, `innodb-change-buffering=none`, `innodb-stats-persistent=OFF`) and enabled `innodb_fast_shutdown=1` during `Snapshot()`.
  - Measured results: single on-demand `Fork()` median 369 ms → 281 ms (min 213 ms, -24%), total fork CPU samples -31.5%, Sakila 100-case benchmark (`-parallel 8`, `inmem`) 5.24–5.37 s → 4.66–4.85 s.

## Supported platforms

- Linux x86_64 (`manylinux_2_28_x86_64` / `musllinux_1_2_x86_64`)
- Linux aarch64 (`manylinux_2_28_aarch64` / `musllinux_1_2_aarch64`)
- macOS arm64 (macOS 15+, `macosx_15_0_arm64`)
- Windows x86_64 (Windows 11 / build 22000+, `win_amd64`)

## Install

Go:

```bash
go get github.com/masahitojp/mymem@v0.1.0-alpha.2
```

Python:

```bash
pip install --pre mymem==0.1.0a2
```

## Notes & Scope

- Pre-release (`alpha.2`); API and performance characteristics may continue to evolve before `v0.1.0`.
- Licensed under `GPL-2.0-only`. Corresponding source archive, upstream provenance (`mymem-v0.1.0-alpha.2-provenance.json`), and `SHA256SUMS` are attached to this release.
