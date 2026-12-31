#!/usr/bin/env bash
# Build the converter independently when retranslating an unchanged guest.
set -euo pipefail
export GOWORK=off GOTOOLCHAIN=go1.26.11
repo="$(realpath "$(dirname "$(realpath "$0")")/..")"
mkdir -p "${1:?usage: build_wasm2go.sh WORK [ARCHIVE]}"
work="$(realpath "$1")"
patches="$repo/guest/patches/wasm2go"
read -r url sha < <(python3 - "$repo/guest/inputs.json" <<'PY'
import json, sys
with open(sys.argv[1]) as f:
    source = json.load(f)["wasm2go"]
if not source["archive_url"].endswith("/" + source["commit"]):
    raise SystemExit("wasm2go archive URL does not match pinned commit")
print(source["archive_url"], source["archive_sha256"])
PY
)
archive="${2:-$work/converter.tar.gz}"
if [[ $# -lt 2 ]]; then
  curl --retry 3 -fsSL "$url" -o "$archive"
fi
test "$(sha256sum < "$archive" | awk '{print $1}')" = "$sha" || {
  echo "wasm2go archive SHA-256 mismatch" >&2
  exit 1
}
converter=$(mktemp -d "$work/converter.XXXXXXXX")
tar -xzf "$archive" --strip-components=1 -C "$converter"
cd "$converter"
git init -q
git apply "$patches/mymem.patch"
git apply "$patches/memory32-bounds-subsumption.patch"
go test -count=1 ./internal/ssa ./internal/ssa/pass ./internal/codegen \
  -run 'Test(TrappingLoadIsObservable|DCEKeepsTrappingLoad|MemoryAccessWidths|PureMemory32|Subsumed|ComputeSubsumedBounds)'
go build -mod=readonly -trimpath -buildvcs=false -p 4 -o "$work/wasm2go-fixed" ./cmd/wasm2go

# A converter-only rebuild must preserve the original guest checksum.
# On a fresh full build, build_guest.sh writes both entries after mysqld finishes.
manifest="$work/artifacts.sha256"
if [[ -f "$manifest" ]]; then
  digest=$(sha256sum < "$work/wasm2go-fixed" | awk '{print $1}')
  tmp=$(mktemp "$work/artifacts.sha256.XXXXXXXX")
  awk '$2 != "wasm2go-fixed"' "$manifest" > "$tmp"
  printf '%s  wasm2go-fixed\n' "$digest" >> "$tmp"
  mv "$tmp" "$manifest"
fi
