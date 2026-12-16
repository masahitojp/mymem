# mymem v0.1.0-alpha.6

## Faster snapshots, forks and TLS connections

- Updated the embedded MySQL server to 8.4.13.1. Use `SELECT VERSION_WITH_UPDATE()` to see the full update number. `VERSION()` and the wire handshake still report 8.4.13.
- Snapshot wakes the InnoDB master thread during clean shutdown. Cold forks reuse decoded dictionary properties within each restart and recheck purge startup sooner. Shutdown and SQL readiness checks remain in place.
- On macOS, each guest now prefers a private anonymous memory mapping. This reduces startup work but can increase memory use when many children stay open simultaneously.
- Fresh TLS connections use faster checked memory accesses in OpenSSL arithmetic. In a local Apple M1 test with the Connector/Python C extension, median connect time fell from about 22 ms to 12 ms. See the [benchmark and limitations](https://github.com/masahitojp/mymem/blob/v0.1.0-alpha.6/benchmarks/tls-connect/README.md). TLS remains opt-in.

## Testing and diagnostics

- The [pytest example](https://github.com/masahitojp/mymem/blob/v0.1.0-alpha.6/README.md#isolate-pytest-tests-with-pytestmarkshadow_mysql) shows how to route existing Connector/Python calls to an isolated database with `@pytest.mark.shadow_mysql` and seed it with `mymem_prepare`.
- Developers can [capture and label CPU profiles](https://github.com/masahitojp/mymem/blob/v0.1.0-alpha.6/docs/building.md#read-guest-names-in-cpu-profiles) with original Wasm function names. Symbol maps stay outside the wheels. Profiles without matching capture receipts must be collected again for labeled reports.

## Compatibility and installation

Regenerate snapshots with the updated guest. Use matching host binaries for snapshot transfers. The public Go and Python APIs are unchanged.

```sh
python -m pip install mymem==0.1.0a6
go get github.com/masahitojp/mymem@v0.1.0-alpha.6
```

Python wheels use version `0.1.0a6` and target Linux x86_64 and aarch64, macOS 15+ arm64, and Windows x86_64.
