# mymem v0.1.0-alpha.10

## Exception handling and WASIX host stability

Enabled WebAssembly C++ exception handling across the entire ThinLTO link for the MySQL 8.4.13.1 guest, replacing the `storage/temptable`-only workaround from `v0.1.0-alpha.9`. This restores C++ `catch` handlers across all server targets—including `sql_gis` (fixing hangs on `ST_Buffer` for geographic `LINESTRING` values)—and adds a worker exit guard in `base.ThreadLaunch` so any uncaught guest Wasm exception fails cleanly rather than stranding client connections (#43, #48).

Hardened the WASIX host descriptor and futex layer by delegating `FD_CLOEXEC` tracking to `WasiStubs.Fd_cloexec` (preventing descriptor metadata leaks across `Fd_close` / FD reuse and supporting socket descriptors), clamping `Futex_wait` duration overflow, and returning `ENOSYS` instead of panicking on unsupported `Path_open2` flags or `Fd_dup2` (#45, #47).

## Compatibility and installation

The public Go and Python APIs are unchanged. Because the MySQL 8.4.13.1 guest binary was rebuilt, regenerate snapshots with the updated guest and use matching host binaries for snapshot transfers.

```sh
python -m pip install mymem==0.1.0a10
go get github.com/masahitojp/mymem@v0.1.0-alpha.10
```

Python wheels target Linux x86_64 and aarch64, macOS 15+ arm64, and Windows x86_64.
