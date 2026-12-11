# mymem

Disposable, in-process MySQL 8.4 (InnoDB) instances for Go and Python tests,
powered by pure Go translated from a pinned WASIX32 `mysqld` build over an
in-memory copy-on-write `BlockMemFS`.

- **Zero external daemon or container**: runs in-process without Docker, Wasmer,
  or a system MySQL service.
- **Fast copy-on-write `Snapshot` and `Fork`**: cold-initialized and post-seed
  `BlockMemFS` baselines boot forked MySQL 8.4.13 instances in ~420–570 ms on
  Linux amd64.
- **`Live` endpoint**: stable `127.0.0.1` TCP endpoint across `Live.Reset` for
  browser/HTTP/integration test suites.

## Repository layout

- Root Go module (`github.com/masahitojp/mymem`): guest-free public Go API
  (`Start`, `Database`, `Snapshot`, `Fork`, `Live`, `Reset`, `Close`).
- `internal/`: engine-independent core (`BlockMemFS` storage via `prepared`,
  `snapshot`, `forklimit`, `live`, `host`, `control`, `disposal`, `serveropt`,
  `entropyfs`).
- `internal/generatedgo/`: MySQL 8.4.13 WASIX32 host adapter and generated guest
  target (`internal/generatedgo/code/`, emitted by `scripts/translate_guest.sh`).
- `cmd/mymem-host/`: standalone/shared JSON control host binary backing the
  Python package.
- `python/`: Python package (`mymem.start`, `Snapshot`, `Fork`, `Live`,
  `Live.reset`, `pytest` plugin, SQL routing; no Django integration).
- `guest/`: pinned input digests (`guest/inputs.json`), unified MySQL 8.4.13
  WASIX32 patches (`guest/patches/mysql84/`), `wasm2go` patches
  (`guest/patches/wasm2go/`), and `BlockMemFS` + WASIX32 socket overlay
  (`guest/baseoverlay/`).
- `scripts/`: self-contained `build_guest.sh` and `translate_guest.sh`.

## Status

Initial repository bootstrap extracted from the validated MySQL 8.4.13 +
`BlockMemFS` + WASIX32 socket spikes. See [docs/building.md](docs/building.md)
and [docs/architecture.md](docs/architecture.md).

## License

Licensed under GNU General Public License v2.0 (see [LICENSE](LICENSE) and
[THIRD_PARTY_LICENSES](THIRD_PARTY_LICENSES)).
