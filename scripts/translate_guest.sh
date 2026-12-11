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

test -x "$converter"
test -s "$guest"
test -s "$errmsg"

rm -rf "$out"
mkdir -p "$out"

echo "[1/3] Translating mysqld WASIX32 -> pure Go into internal/generatedgo/code"
"$converter" -pure -pkg code \
  -import github.com/masahitojp/mymem/internal/generatedgo/code \
  -i "$guest" -out-dir "$out"

echo "[2/3] Installing BlockMemFS, locks, Snapshot/Fork, and WASIX32 socket overlay"
python3 "$repo/scripts/attach_base.py" "$repo/guest/baseoverlay" "$out/base"

echo "[3/3] Embedding errmsg.sys and recording guest SHA-256"
cp "$errmsg" "$repo/internal/generatedgo/errmsg.sys"
guest_sha="$(sha256sum "$guest" | awk '{print $1}')"
cat > "$repo/internal/generatedgo/guest_identity_generated.go" <<EOF
//go:build mymem_generated_guest

package generatedgo

import _ "embed"

// GuestSHA256 identifies the translated MySQL 8.4.13 WASIX32 guest binary.
const GuestSHA256 = "$guest_sha"

//go:embed errmsg.sys
var embeddedErrmsgSys []byte
EOF

echo "[done] Translated MySQL 8.4.13 ($guest_sha) into $out"
echo "Run tests with: go test -tags mymem_generated_guest ./..."
