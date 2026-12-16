# mymem v0.1.0-alpha.7

## Concurrent password authentication and worker-trap propagation

- Fixed concurrent password-authenticated logins (`caching_sha2_password`, warmed non-TLS and TLS) hanging against a single instance (#28). The WASIX32 OpenSSL 3.5.10 guest build now enables POSIX threading (`threads no-thread-pool` / `OPENSSL_THREADS`) with real pthread locks and Wasm atomic reference counting, and guards against silent threading disablement during builds.
- Fixed guest worker-trap teardown so a panicked worker wakes `WasiStubs.Poll_oneoff`, socket waits, and `AtomicWait` immediately, releasing active client connections and closing the listener instead of stranding clients.
- Fixed `mysql84Service.stopGuest` so `Close()` and `SnapshotHeap()` deterministically preserve guest/worker exit errors whenever shutdown wait completes before context cancellation, preventing abnormal exits from being treated as clean shutdowns or producing snapshots.
- Rebuilt and retranslated the embedded MySQL 8.4.13.1 WASIX32 guest (`961ceb8d6b03052261271031a8237d8d24037e1280f74326eb53c0f9a990b979`) with fresh Sakila and TLS `MemoryEA32` optimizations.

## Verification and formal model

- Added concurrent password-login regression coverage in Go (`TestConcurrentApplicationAccountLogins`) and Connector/Python (`test_concurrent_password_logins`), plus unit and service-level worker-trap teardown tests.
- Added the `GuestTrapLifecycle` TLA+ model ([docs/formal/guest-trap-lifecycle/](https://github.com/masahitojp/mymem/tree/v0.1.0-alpha.7/docs/formal/guest-trap-lifecycle)) verifying worker-trap teardown liveness and error-preservation safety invariants.

## Compatibility and installation

Regenerate snapshots with the updated guest. Use matching host binaries for snapshot transfers. The public Go and Python APIs are unchanged.

```sh
python -m pip install mymem==0.1.0a7
go get github.com/masahitojp/mymem@v0.1.0-alpha.7
```

Python wheels use version `0.1.0a7` and target Linux x86_64 and aarch64, macOS 15+ arm64, and Windows x86_64.
