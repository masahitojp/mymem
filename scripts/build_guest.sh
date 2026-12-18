#!/usr/bin/env bash
set -euo pipefail
export GOWORK=off
export GOTOOLCHAIN=go1.26.11

repo="$(realpath "$(dirname "$(realpath "$0")")/..")"
work="$(realpath -m "${1:-$repo/build/guest-work}")"
mkdir -p "$work"/{tmp,logs,go-cache,go-mod}

export TMPDIR="$work/tmp"
export GOTMPDIR="$work/tmp"
export GOCACHE="$work/go-cache"
export GOMODCACHE="$work/go-mod"

mysql_patches="$repo/guest/patches/mysql84"
wasm2go_patches="$repo/guest/patches/wasm2go"

cd "$work"
fetch() {
  curl --retry 3 -fsSL "$1" -o "$2"
  echo "$3  $2" | sha256sum -c
}

read -r mysql_version mysql_tag mysql_commit mysql_repo < <(python3 - "$repo/guest/inputs.json" <<'PY'
import json, sys
with open(sys.argv[1]) as f:
    mysql = json.load(f)["mysql"]
print(mysql["version"], mysql["tag"], mysql["source_commit"], mysql["repo"])
PY
)
test "$mysql_tag" = "mysql-$mysql_version"
echo "[1/4] Downloading pinned toolchain, MySQL $mysql_version, dependencies, and wasm2go"
(
  fetch https://github.com/wasix-org/llvm-project/releases/download/21.1.206/LLVM-Linux-x86_64-gnu.tar.gz llvm.tar.gz ab32cf976226dc9478c9cb8331fa877163ff34d78b190fb201d6eac92cb7dab0
  mkdir -p llvm
  tar -xzf llvm.tar.gz -C llvm
) >logs/llvm.log 2>&1 &
llvm_pid=$!

(
  fetch https://github.com/wasix-org/wasix-libc/releases/download/v2026-10-02.1/sysroot-eh.tar.gz sysroot.tar.gz 9fcd78df833720c5a02c41c4380df1b5eb8977957ffb77caf81f22cb298383ea
  mkdir -p libc/sysroot
  tar -xzf sysroot.tar.gz -C libc/sysroot
) >logs/sdk.log 2>&1 &
sdk_pid=$!

(
  fetch https://github.com/openssl/openssl/releases/download/openssl-3.5.10/openssl-3.5.10.tar.gz openssl.tar.gz 809c73022dfbda5dc7c6c6908cb838d59cbbace61c02f4e6b5cbf0b3c456ca03
  fetch https://ftp.gnu.org/gnu/ncurses/ncurses-6.5.tar.gz ncurses.tar.gz 136d91bc269a9a5785e5f9e980bc76ab57428f604ce3e5a5a90cebc767971cc6
  mkdir -p openssl ncurses
  tar -xzf openssl.tar.gz --strip-components=1 -C openssl
  tar -xzf ncurses.tar.gz --strip-components=1 -C ncurses
) >logs/deps.log 2>&1 &
deps_pid=$!

(
  mkdir -p host-debs host-tools
  cd host-debs
  apt-get download 'bison=2:3.8.2+dfsg-1ubuntu1' 'm4=1.4.21-1'
  sha256sum -c <<'CHECKSUMS'
3a0bac825157806578a26d1a82444efb257f7b88011ce71fb43d1137e9148c80  bison_2%3a3.8.2+dfsg-1ubuntu1_amd64.deb
1890e37e38fd64bc10630e508f4a013a76bddbe05be2ed89e68df28463712b55  m4_1.4.21-1_amd64.deb
CHECKSUMS
  for pkg in ./*.deb; do dpkg-deb -x "$pkg" ../host-tools; done
) >logs/host-tools.log 2>&1 &
hosttools_pid=$!

(
  git init -q mysql
  ref="refs/tags/$mysql_tag"
  git -C mysql fetch -q --depth 1 "${MYSQL_SOURCE_URL:-$mysql_repo}" "$ref:$ref"
  python3 "$repo/scripts/git_identity.py" --root "$work/mysql" inspect "$ref" >"$work/mysql-identity.json"
  test "$(git -C mysql rev-parse "$ref^{commit}")" = "$mysql_commit"
  git -C mysql checkout -q --detach "$mysql_commit"
) >logs/mysql-fetch.log 2>&1 &
mysql_pid=$!

(
  fetch https://codeload.github.com/goccy/wasm2go/tar.gz/00aa9c706bd201543ed977474c4ad419be9f3809 converter.tar.gz 0f0f6efba81c3245227eca86e74455e875fd9a9ff49a4032ea893093d3023192
  mkdir -p converter
  tar -xzf converter.tar.gz --strip-components=1 -C converter
  cd converter
  git init -q
  for name in imported-memory.patch relaxed-madd.patch pure-memory32.patch controlled-thread-traps.patch host-logical-memory.patch linear-memory-owner.patch helper-bridge.patch export-collision.patch zero-bulk-bounds.patch wait-timeout-range.patch thread-id-range.patch memory32-bounds-subsumption.patch; do
    git apply --unidiff-zero "$wasm2go_patches/$name"
  done
  python3 "$wasm2go_patches/register-import.py" "$work/converter"
  git apply "$wasm2go_patches/dead-catch.patch"
  go build -mod=readonly -trimpath -buildvcs=false -p 4 -o "$work/wasm2go-fixed" ./cmd/wasm2go
) >logs/converter.log 2>&1 &
converter_pid=$!

for pid in "$llvm_pid" "$sdk_pid" "$deps_pid" "$hosttools_pid" "$mysql_pid"; do wait "$pid"; done

sysroot="$work/libc/sysroot/wasix-sysroot-eh/sysroot"
builtin=$(llvm/bin/clang --target=wasm32-wasi --print-libgcc-file-name)
mkdir -p "$(dirname "$builtin")"
cp "$sysroot/lib/wasm32-wasi/libclang_rt.builtins-wasm32.a" "$builtin"

echo "[2/4] Building native MySQL host generators + WASIX32 OpenSSL & ncurses"
(
  mkdir -p openssl-host
  tar -xzf openssl.tar.gz --strip-components=1 -C openssl-host
  (
    cd openssl-host
    ./Configure linux-x86_64 --prefix="$work/host-ssl" --libdir=lib no-shared no-tests no-apps no-module
    make -j 8 build_libs
    make install_dev
  ) >logs/host-ssl.log 2>&1
  export PATH="$work/host-tools/usr/bin:$PATH"
  export BISON_PKGDATADIR="$work/host-tools/usr/share/bison"
  export M4="$work/host-tools/usr/bin/m4"
  export PKG_CONFIG_LIBDIR="$work/host-ssl/lib/pkgconfig"
  export PKG_CONFIG_SYSROOT_DIR= PKG_CONFIG_PATH=
  cmake --fresh -G Ninja -S mysql -B mysql-host \
    -DCMAKE_BUILD_TYPE=Release -DWITH_UNIT_TESTS=OFF -DWITH_ROUTER=OFF \
    -DWITH_NDB=OFF -DWITH_NDBCLUSTER_STORAGE_ENGINE=OFF -DWITHOUT_GROUP_REPLICATION=ON \
    -DWITHOUT_SERVER=OFF -DWITH_TIRPC=bundled -DWITH_SSL=system \
    -DOPENSSL_ROOT_DIR="$work/host-ssl" -DOPENSSL_USE_STATIC_LIBS=ON \
    -DOPENSSL_INCLUDE_DIR="$work/host-ssl/include" \
    -DOPENSSL_SSL_LIBRARY="$work/host-ssl/lib/libssl.a" \
    -DOPENSSL_CRYPTO_LIBRARY="$work/host-ssl/lib/libcrypto.a" \
    -DBISON_EXECUTABLE="$work/host-tools/usr/bin/bison" >logs/host-generators.log 2>&1
  cmake --build mysql-host --parallel "${MYMEM_HOST_JOBS:-8}" --target \
    comp_err protoc gen_lex_hash gen_lex_token gen_keyword_list uca9dump comp_sql >>logs/host-generators.log 2>&1
) &
hostgen_pid=$!

(
  export CC="$work/llvm/bin/clang" AR="$work/llvm/bin/llvm-ar" RANLIB="$work/llvm/bin/llvm-ranlib"
  cd openssl
  ./Configure gcc --prefix="$sysroot" --libdir=lib/wasm32-wasi \
    --openssldir=/etc/ssl --target=wasm32-wasi --sysroot="$sysroot" -pthread \
    -Oz -ffunction-sections -fdata-sections \
    threads no-thread-pool \
    no-asm no-shared no-dso no-module no-tests no-apps no-async no-ui-console \
    no-dgram no-dtls no-quic no-secure-memory \
    no-ml-kem no-ml-dsa no-slh-dsa no-cms no-ocsp no-ts no-srp no-ct no-gost \
    no-aria no-bf no-blake2 no-camellia no-cast no-chacha no-idea no-mdc2 \
    no-poly1305 no-rc2 no-rc4 no-rc5 no-rmd160 no-scrypt no-seed no-siphash \
    no-sm2 no-sm3 no-sm4 no-whirlpool no-comp no-psk no-nextprotoneg
  grep -q 'define OPENSSL_THREADS' include/openssl/configuration.h
  make -j 8 build_libs
  make install_dev
) >logs/openssl.log 2>&1 &
openssl_pid=$!

(
  export CC="$work/llvm/bin/clang --target=wasm32-wasi --sysroot=$sysroot -pthread"
  export AR="$work/llvm/bin/llvm-ar" RANLIB="$work/llvm/bin/llvm-ranlib" BUILD_CC=gcc
  cd ncurses
  ./configure --host=wasm32-unknown-wasi --prefix="$sysroot" \
    --libdir="$sysroot/lib/wasm32-wasi" --enable-overwrite --disable-widec \
    --without-cxx --without-cxx-binding --without-ada --without-progs \
    --without-tests --without-manpages --without-debug --without-shared \
    --with-normal --disable-db-install
  make -j 6
  make install.libs
) >logs/curses.log 2>&1 &
curses_pid=$!

wait "$hostgen_pid"
wait "$openssl_pid"
wait "$curses_pid"

echo "[3/4] Patching and configuring MySQL $mysql_version WASIX32"
python3 "$mysql_patches/apply_all.py" "$work/mysql" >logs/patches.log 2>&1

cat > toolchain.cmake <<'CMAKE'
set(CMAKE_SYSTEM_NAME WASIX)
set(CMAKE_SYSTEM_PROCESSOR wasm32)
set(CMAKE_SYSROOT "$ENV{MYSQL_WASIX_SYSROOT}")
set(CMAKE_C_COMPILER clang)
set(CMAKE_CXX_COMPILER clang++)
set(CMAKE_C_COMPILER_TARGET wasm32-wasi)
set(CMAKE_CXX_COMPILER_TARGET wasm32-wasi)
set(CMAKE_FIND_ROOT_PATH_MODE_PROGRAM NEVER)
set(CMAKE_FIND_ROOT_PATH_MODE_LIBRARY ONLY)
set(CMAKE_FIND_ROOT_PATH_MODE_INCLUDE ONLY)
set(CMAKE_FIND_ROOT_PATH_MODE_PACKAGE ONLY)
set(CMAKE_C_COMPILE_OPTIONS_IPO "-flto=thin")
set(CMAKE_CXX_COMPILE_OPTIONS_IPO "-flto=thin")
CMAKE

export PATH="$work/mysql-host/runtime_output_directory:$work/host-tools/usr/bin:$work/llvm/bin:$PATH"
export BISON_PKGDATADIR="$work/host-tools/usr/share/bison"
export M4="$work/host-tools/usr/bin/m4"
export MYSQL_WASIX_SYSROOT="$sysroot"
libdir="$sysroot/lib/wasm32-wasi"
export PKG_CONFIG_LIBDIR="$libdir/pkgconfig"
export PKG_CONFIG_SYSROOT_DIR= PKG_CONFIG_PATH=

build_jobs="${MYMEM_BUILD_JOBS:-12}"

# Note: DISABLE_PSI_THREAD must stay OFF because MySQL 8.4
# storage/perfschema/service_pfs_resource_group.cc references
# pfs_set_thread_resource_group_vc unconditionally.
cmake -G Ninja -S mysql -B mysql-wasix32 \
  -DCMAKE_POLICY_DEFAULT_CMP0069=NEW \
  -DCMAKE_INTERPROCEDURAL_OPTIMIZATION=ON \
  -DCMAKE_BUILD_TYPE=MinSizeRel \
  -DCMAKE_C_FLAGS_MINSIZEREL="-Os -DNDEBUG" \
  -DCMAKE_CXX_FLAGS_MINSIZEREL="-Os -DNDEBUG" \
  -DCMAKE_TOOLCHAIN_FILE="$work/toolchain.cmake" \
  -DCMAKE_CXX_STANDARD=20 -DCMAKE_CXX_STANDARD_REQUIRED=ON \
  -UHAVE_SYS_MMAN_H -DTMPDIR=/tmp \
  -DMYSQL_EXPERIMENT_WASIX32=ON \
  -DCMAKE_EXE_LINKER_FLAGS="-flto=thin -Xlinker --mllvm=-mattr=+atomics,+bulk-memory,+mutable-globals,+exception-handling -Wl,--mllvm=-exception-model=wasm,--mllvm=-wasm-enable-eh,--import-memory,--max-memory=536870912,--gc-sections,--strip-debug,--thinlto-jobs=$build_jobs" \
  -DCMAKE_C_FLAGS="-pthread -ffunction-sections -fdata-sections -D_WASI_EMULATED_MMAN -idirafter$mysql_patches/static-loader" \
  -DCMAKE_CXX_FLAGS="-pthread -ffunction-sections -fdata-sections -D_WASI_EMULATED_MMAN -fwasm-exceptions -idirafter$mysql_patches/static-loader" \
  -DCMAKE_C_STANDARD_LIBRARIES="-lwasi-emulated-mman" \
  -DCMAKE_CXX_STANDARD_LIBRARIES="-lwasi-emulated-mman -lunwind" \
  -DWITH_WASIX_TIMERS=ON -DWITHOUT_WASIX_DNS_SRV=ON \
  -DHAVE_CLOCK_GETTIME_EXITCODE=0 -DHAVE_CLOCK_REALTIME_EXITCODE=0 \
  -DWITH_SSL=system -DOPENSSL_ROOT_DIR="$sysroot" -DOPENSSL_USE_STATIC_LIBS=ON \
  -DOPENSSL_SSL_LIBRARY="$libdir/libssl.a" -DOPENSSL_CRYPTO_LIBRARY="$libdir/libcrypto.a" \
  -DOPENSSL_INCLUDE_DIR="$sysroot/include" \
  -DWITH_EDITLINE=bundled -DCURSES_NCURSES_LIBRARY="$libdir/libncurses.a" \
  -DCURSES_INCLUDE_PATH="$sysroot/include" \
  -DBISON_EXECUTABLE="$work/host-tools/usr/bin/bison" \
  -Dprotobuf_BUILD_SHARED_LIBS=OFF -Dprotobuf_BUILD_PROTOC_BINARIES=OFF -Dprotobuf_BUILD_LIBPROTOC=OFF \
  -DMYSQL_WASIX_HOST_PROTOC="$work/mysql-host/runtime_output_directory/protoc" \
  -DWITH_MYSQLX=OFF -DWITHOUT_GROUP_REPLICATION=ON -DWITH_UNIT_TESTS=OFF -DWITH_ROUTER=OFF \
  -DWITH_NDB=OFF -DWITH_NDBCLUSTER_STORAGE_ENGINE=OFF -DWITHOUT_SERVER=OFF \
  -DWITH_ARCHIVE_STORAGE_ENGINE=OFF \
  -DWITH_BLACKHOLE_STORAGE_ENGINE=OFF \
  -DWITH_FEDERATED_STORAGE_ENGINE=OFF \
  -DENABLED_PROFILING=OFF \
  -DWITH_CLIENT_PROTOCOL_TRACING=OFF \
  -DDISABLE_PSI_COND=ON -DDISABLE_PSI_DATA_LOCK=ON -DDISABLE_PSI_ERROR=ON \
  -DDISABLE_PSI_FILE=ON -DDISABLE_PSI_IDLE=ON -DDISABLE_PSI_MEMORY=ON \
  -DDISABLE_PSI_METADATA=ON -DDISABLE_PSI_METRICS=ON -DDISABLE_PSI_MUTEX=ON \
  -DDISABLE_PSI_RWLOCK=ON -DDISABLE_PSI_SOCKET=ON -DDISABLE_PSI_SP=ON \
  -DDISABLE_PSI_STAGE=ON -DDISABLE_PSI_STATEMENT=ON -DDISABLE_PSI_STATEMENT_DIGEST=ON \
  -DDISABLE_PSI_TABLE=ON -DDISABLE_PSI_THREAD=OFF -DDISABLE_PSI_TLS_CHANNEL=ON \
  -DDISABLE_PSI_TRANSACTION=ON -DDISABLE_PSI_SERVER_TELEMETRY_TRACES=ON \
  -DDISABLE_PSI_SERVER_TELEMETRY_LOGS=ON -DDISABLE_PSI_PS=ON \
  >logs/configure.log 2>&1

echo "[4/4] Building mysqld WASIX32"
cmake --build mysql-wasix32 --parallel "$build_jobs" --target mysqld -- -k 12 >logs/build.log 2>&1
wait "$converter_pid"

guest="$work/mysql-wasix32/runtime_output_directory/mysqld"
sha256sum "$guest" "$work/wasm2go-fixed" | sed "s|$work/||" >"$work/artifacts.sha256"
cat "$work/artifacts.sha256"
echo "[done] Built $guest and $work/wasm2go-fixed"
