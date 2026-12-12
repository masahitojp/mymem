# mymem v0.1.0-alpha.1

First alpha prerelease of `mymem`: disposable in-process MySQL 8.4.13 instances for Go and Python tests, compiled from MySQL 8.4.13 WASIX32 to pure Go (`CGO_ENABLED=0`) with zero external Docker, `mysqld`, or CGO runtime dependencies.

## Highlights

- **Pure-Go embedded MySQL 8.4.13 runtime:** Supports `Start`, `Snapshot`, `Fork`, and `Live` (`Live.Reset`) with copy-on-write `BlockMemFS` storage, embedded compressed cold baseline (`cold_baseline.tar.gz`), and native MySQL wire protocol over TCP or in-memory `DialContext`.
- **Full MySQL 8.4 core SQL compatibility:** Verified with InnoDB, MyISAM, MEMORY, TempTable, CSV, JSON, recursive CTEs, window functions, GIS, and `ngram` full-text search.
- **Go library (`github.com/masahitojp/mymem@v0.1.0-alpha.1`):** Works out of the box with `go get` (no build tags or CGO required).
- **Python package & pytest plugin (`mymem==0.1.0a1`):** Host-only static platform wheels (`< 50 MiB` each) bundling verified `mymem-host` binaries with SHA-256 manifest checks.

## Supported platforms

- Linux x86_64 (`manylinux_2_28_x86_64` / `musllinux_1_2_x86_64`)
- Linux aarch64 (`manylinux_2_28_aarch64` / `musllinux_1_2_aarch64`)
- macOS arm64 (macOS 15+, `macosx_15_0_arm64`)
- Windows x86_64 (Windows 11 / build 22000+, `win_amd64`)

## Install

Go:

```bash
go get github.com/masahitojp/mymem@v0.1.0-alpha.1
```

Python:

```bash
pip install --pre mymem==0.1.0a1
```

## Notes & Scope

- Pre-release (`alpha.1`); API and performance characteristics (including Fork / `Live.Reset` latency optimizations tracked in #2) may evolve before `v0.1.0`.
- Licensed under `GPL-2.0-only`. Corresponding source archive, upstream provenance (`mymem-v0.1.0-alpha.1-provenance.json`), and `SHA256SUMS` are attached to this release.
