#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off
export GOTOOLCHAIN=go1.26.11

repo="$(realpath "$(dirname "$(realpath "$0")")/..")"
work="$(realpath "${1:-$repo/build/guest-work}")"
out="$repo/internal/generatedgo/code"
guest="$work/mysql-wasix32/runtime_output_directory/mysqld"
errmsg="$work/mysql-wasix32/share/english/errmsg.sys"
converter="$work/wasm2go-fixed"
mysql_version=$(python3 -c 'import json, sys; print(json.load(sys.stdin)["mysql"]["version"])' <"$repo/guest/inputs.json")

test -x "$converter"
test -s "$guest"
test -s "$errmsg"

guest_sha="$(sha256sum "$guest" | awk '{print $1}')"
rm -rf "$out"
mkdir -p "$out"

echo "[1/4] Translating mysqld WASIX32 -> pure Go into internal/generatedgo/code"
"$converter" -pure -pkg code \
  -import github.com/masahitojp/mymem/internal/generatedgo/code \
  -i "$guest" -out-dir "$out"

echo "[2/4] Installing BlockMemFS, locks, Snapshot/Fork, and WASIX32 socket overlay"
python3 "$repo/scripts/attach_base.py" "$repo/guest/baseoverlay" "$out/base"

echo "[3/4] Embedding errmsg.sys and recording guest SHA-256"
cp "$errmsg" "$repo/internal/generatedgo/errmsg.sys"
: > "$repo/internal/generatedgo/cold_baseline.tar.gz"
test "$guest_sha" = "$(sha256sum "$guest" | awk '{print $1}')" || {
  echo "Guest changed during translation" >&2
  exit 1
}
symbols="$work/diagnostics/$guest_sha/functions.json"
if ! python3 "$repo/scripts/guest_symbols.py" "$guest" --expected-sha256 "$guest_sha" --out "$symbols"; then
  rm -f "$symbols"
  echo "Warning: function names unavailable for $guest_sha" >&2
fi
cat > "$repo/internal/generatedgo/guest_identity_generated.go" <<EOF
package generatedgo

import _ "embed"

// GuestSHA256 identifies the translated MySQL $mysql_version WASIX32 guest binary.
const GuestSHA256 = "$guest_sha"

//go:embed errmsg.sys
var embeddedErrmsgSys []byte

//go:embed cold_baseline.tar.gz
var embeddedColdBaseline []byte
EOF

echo "[4/4] Generating embedded cold MySQL $mysql_version baseline (cold_baseline.tar.gz)"
(cd "$repo" && GOWORK=auto go run ./cmd/mymem-gen-baseline -out "$repo/internal/generatedgo/cold_baseline.tar.gz")

echo "[done] Translated MySQL $mysql_version ($guest_sha) into $out"
echo "Run tests with: go test ."
