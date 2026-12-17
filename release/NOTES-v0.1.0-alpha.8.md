# mymem v0.1.0-alpha.8

## Client disconnects

A client disconnecting during the MySQL handshake or while receiving results could terminate the entire database with signal 13. The serving guest now ignores SIGPIPE and returns the broken-pipe error to the affected operation. Other sessions keep their connection IDs and session state, and new clients can connect to the same instance (#34, #35).

Regression tests cover greeting and result writes, normal shutdown, and TCP disconnects in Go and both Connector/Python modes. Unrelated guest signals and worker failures retain their existing behavior.

## Restart performance

The embedded MySQL 8.4.13.1 guest avoids redundant InnoDB redo link initialization, compares dictionary properties in eight-byte chunks, and reuses static dictionary option keys during restart (#30, #32).

## Compatibility and installation

Regenerate snapshots with the updated guest. Use matching host binaries for snapshot transfers. The public Go and Python APIs are unchanged.

```sh
python -m pip install mymem==0.1.0a8
go get github.com/masahitojp/mymem@v0.1.0-alpha.8
```

Python wheels target Linux x86_64 and aarch64, macOS 15+ arm64, and Windows x86_64.
