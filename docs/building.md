# Building and Testing

## 1. Run core unit tests (no guest build required)

```bash
GOTOOLCHAIN=go1.26.11 go test -race . ./internal/... ./internal/generatedgo/...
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

## 3. Translate into `internal/generatedgo/code`

```bash
bash scripts/translate_guest.sh build/guest-work
```

This emits pure-Go MySQL 8.4.13 packages under `internal/generatedgo/code`,
installs `guest/baseoverlay/` (`BlockMemFS`, locks, `FreezeRootAt`, WASIX32
sockets), embeds `errmsg.sys`, and writes `guest_identity_generated.go`.

## 4. Test with the generated MySQL 8.4 guest

```bash
GOTOOLCHAIN=go1.26.11 go test -tags mymem_generated_guest -v ./...
```
