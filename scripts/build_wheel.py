#!/usr/bin/env python3
"""Build and verify platform-specific generated-Go host-only Python wheels for mymem."""
from __future__ import annotations

import argparse
import base64
import hashlib
import json
import os
from pathlib import Path
import re
import runpy
import stat
import subprocess
import sys
import tempfile
import zipfile

REPO_ROOT = Path(__file__).resolve().parent.parent
MAX_WHEEL_BYTES = 100 * 1024 * 1024  # PyPI default 100 MiB ceiling

PLATFORMS: dict[str, dict[str, object]] = {
    "linux-x86_64": {
        "goos": "linux",
        "goarch": "amd64",
        "wheel_tag": "py3-none-manylinux_2_28_x86_64.musllinux_1_2_x86_64",
        "host_name": "mymem-host",
        "manifest": {
            "version": 1,
            "platform": "linux-x86_64",
            "architecture": "x86_64",
            "minimum_glibc": "2.28",
            "minimum_musl": "1.2",
            "runtime_kind": "generated-go",
        },
    },
    "linux-aarch64": {
        "goos": "linux",
        "goarch": "arm64",
        "wheel_tag": "py3-none-manylinux_2_28_aarch64.musllinux_1_2_aarch64",
        "host_name": "mymem-host",
        "manifest": {
            "version": 1,
            "platform": "linux-aarch64",
            "architecture": "aarch64",
            "minimum_glibc": "2.28",
            "minimum_musl": "1.2",
            "runtime_kind": "generated-go",
        },
    },
    "darwin-arm64": {
        "goos": "darwin",
        "goarch": "arm64",
        "wheel_tag": "py3-none-macosx_15_0_arm64",
        "host_name": "mymem-host",
        "manifest": {
            "version": 1,
            "platform": "darwin-arm64",
            "architecture": "arm64",
            "minimum_macos": 15,
            "runtime_kind": "generated-go",
        },
    },
    "windows-x86_64": {
        "goos": "windows",
        "goarch": "amd64",
        "wheel_tag": "py3-none-win_amd64",
        "host_name": "mymem-host.exe",
        "manifest": {
            "version": 1,
            "platform": "windows-x86_64",
            "architecture": "x86_64",
            "minimum_windows_build": 22000,
            "runtime_kind": "generated-go",
        },
    },
}


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1024 * 1024), b""):
            h.update(chunk)
    return h.hexdigest()


def sha256_bytes_b64(data: bytes) -> str:
    return base64.urlsafe_b64encode(hashlib.sha256(data).digest()).rstrip(b"=").decode("ascii")


def read_guest_sha256(repo: Path) -> str:
    ident = repo / "internal" / "generatedgo" / "guest_identity_generated.go"
    m = re.search(r'const\s+GuestSHA256\s*=\s*"([0-9a-f]{64})"', ident.read_text())
    if not m:
        raise RuntimeError(f"GuestSHA256 not found in {ident}")
    return m.group(1)


def read_python_version(repo: Path) -> str:
    mod = runpy.run_path(str(repo / "python" / "mymem" / "_version.py"))
    return str(mod["PYTHON_VERSION"])


def build_host_binary(repo: Path, platform_id: str, out_path: Path) -> Path:
    spec = PLATFORMS[platform_id]
    env = os.environ.copy()
    env["CGO_ENABLED"] = "0"
    env["GOOS"] = str(spec["goos"])
    env["GOARCH"] = str(spec["goarch"])
    env["GOWORK"] = "auto"
    env.setdefault("GOTOOLCHAIN", "go1.26.11")
    cmd = [
        "go",
        "build",
        "-trimpath",
        "-ldflags=-s -w",
        "-o",
        str(out_path),
        "./cmd/mymem-host",
    ]
    subprocess.run(cmd, cwd=repo, env=env, check=True)
    return out_path


def _add_bytes(
    zf: zipfile.ZipFile,
    arcname: str,
    data: bytes,
    records: list[tuple[str, str, int]],
    mode: int = 0o644,
) -> None:
    zi = zipfile.ZipInfo(arcname, date_time=(2026, 1, 1, 0, 0, 0))
    zi.compress_type = zipfile.ZIP_DEFLATED
    zi.external_attr = (stat.S_IFREG | mode) << 16
    zf.writestr(zi, data)
    records.append((arcname, f"sha256={sha256_bytes_b64(data)}", len(data)))


def _add_file(
    zf: zipfile.ZipFile,
    arcname: str,
    src: Path,
    records: list[tuple[str, str, int]],
    mode: int = 0o644,
) -> None:
    data = src.read_bytes()
    _add_bytes(zf, arcname, data, records, mode=mode)


def build_wheel(repo: Path, platform_id: str, out_dir: Path, host_binary: Path | None = None) -> Path:
    if platform_id not in PLATFORMS:
        raise ValueError(f"unsupported platform {platform_id!r}; expected one of {sorted(PLATFORMS)}")
    spec = PLATFORMS[platform_id]
    version = read_python_version(repo)
    guest_sha = read_guest_sha256(repo)
    wheel_tag = str(spec["wheel_tag"])
    host_name = str(spec["host_name"])
    out_dir.mkdir(parents=True, exist_ok=True)
    wheel_path = out_dir / f"mymem-{version}-{wheel_tag}.whl"
    dist_info = f"mymem-{version}.dist-info"

    with tempfile.TemporaryDirectory(prefix="mymem-wheel-") as td:
        if host_binary is None:
            host_path = build_host_binary(repo, platform_id, Path(td) / host_name)
        else:
            host_path = host_binary.resolve()
            if not host_path.is_file():
                raise FileNotFoundError(f"host binary not found: {host_path}")

        host_sha = sha256_file(host_path)
        manifest = dict(spec["manifest"])
        manifest["guest_sha256"] = guest_sha
        manifest["sha256"] = {host_name: host_sha}
        manifest_bytes = (json.dumps(manifest, indent=2, sort_keys=True) + "\n").encode("utf-8")

        records: list[tuple[str, str, int]] = []
        with zipfile.ZipFile(wheel_path, "w", compression=zipfile.ZIP_DEFLATED, compresslevel=6) as zf:
            pkg_root = repo / "python" / "mymem"
            for src in sorted(pkg_root.rglob("*.py")):
                rel = src.relative_to(repo / "python").as_posix()
                _add_file(zf, rel, src, records, mode=0o644)

            _add_bytes(zf, "mymem/_native/manifest.json", manifest_bytes, records, mode=0o644)
            _add_file(zf, f"mymem/_native/{host_name}", host_path, records, mode=0o755)

            readme_text = (repo / "README.md").read_text(encoding="utf-8")
            metadata = (
                "Metadata-Version: 2.1\n"
                "Name: mymem\n"
                f"Version: {version}\n"
                "Summary: Disposable in-process MySQL 8.4 instances for Go and Python tests\n"
                "License: GPL-2.0-only\n"
                "Requires-Python: >=3.10\n"
                "Description-Content-Type: text/markdown\n"
                "\n"
                f"{readme_text}"
            ).encode("utf-8")
            _add_bytes(zf, f"{dist_info}/METADATA", metadata, records)

            tag_lines = "".join(f"Tag: {t}\n" for t in _expand_tags(wheel_tag))
            wheel_meta = (
                "Wheel-Version: 1.0\n"
                "Generator: mymem-build-wheel\n"
                "Root-Is-Purelib: false\n"
                f"{tag_lines}"
            ).encode("utf-8")
            _add_bytes(zf, f"{dist_info}/WHEEL", wheel_meta, records)

            entry_points = b"[pytest11]\nmymem = mymem.pytest_plugin\n"
            _add_bytes(zf, f"{dist_info}/entry_points.txt", entry_points, records)

            for lic in ("LICENSE", "THIRD_PARTY_LICENSES"):
                lic_path = repo / lic
                if lic_path.is_file():
                    _add_file(zf, f"{dist_info}/licenses/{lic}", lic_path, records)

            record_name = f"{dist_info}/RECORD"
            record_lines = [f"{name},{digest},{size}" for name, digest, size in records]
            record_lines.append(f"{record_name},,")
            record_bytes = ("\n".join(record_lines) + "\n").encode("utf-8")
            zi = zipfile.ZipInfo(record_name, date_time=(2026, 1, 1, 0, 0, 0))
            zi.compress_type = zipfile.ZIP_DEFLATED
            zi.external_attr = (stat.S_IFREG | 0o644) << 16
            zf.writestr(zi, record_bytes)

    verify_wheel(wheel_path, expected_platform=platform_id)
    return wheel_path


def _expand_tags(wheel_tag: str) -> list[str]:
    py, abi, plat = wheel_tag.split("-", 2)
    return [f"{py}-{abi}-{p}" for p in plat.split(".")]


def verify_wheel(wheel_path: Path, expected_platform: str | None = None) -> dict:
    size = wheel_path.stat().st_size
    if size >= MAX_WHEEL_BYTES:
        raise RuntimeError(
            f"wheel {wheel_path.name} is {size / (1024*1024):.2f} MiB (>= 100 MiB PyPI limit)"
        )
    with zipfile.ZipFile(wheel_path, "r") as zf:
        names = set(zf.namelist())
        if "mymem/_native/manifest.json" not in names:
            raise RuntimeError(f"{wheel_path.name} missing mymem/_native/manifest.json")
        manifest = json.loads(zf.read("mymem/_native/manifest.json").decode("utf-8"))
        plat = manifest.get("platform")
        if expected_platform is not None and plat != expected_platform:
            raise RuntimeError(f"expected platform {expected_platform!r}, got {plat!r}")
        if manifest.get("runtime_kind") != "generated-go" or manifest.get("version") != 1:
            raise RuntimeError(f"invalid manifest header: {manifest}")
        host_name = "mymem-host.exe" if str(plat).startswith("windows-") else "mymem-host"
        host_member = f"mymem/_native/{host_name}"
        if host_member not in names:
            raise RuntimeError(f"{wheel_path.name} missing {host_member}")
        info = zf.getinfo(host_member)
        mode = (info.external_attr >> 16) & 0o777
        if not (mode & 0o111):
            raise RuntimeError(f"{host_member} is not executable in wheel (mode={oct(mode)})")
        actual_sha = hashlib.sha256(zf.read(host_member)).hexdigest()
        expected_sha = manifest["sha256"][host_name]
        if actual_sha != expected_sha:
            raise RuntimeError(f"host sha256 mismatch in {wheel_path.name}: {actual_sha} != {expected_sha}")
    return manifest


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repo", type=Path, default=REPO_ROOT)
    parser.add_argument("--platform", choices=sorted(PLATFORMS), help="Target platform to build")
    parser.add_argument("--out-dir", type=Path, default=REPO_ROOT / "dist")
    parser.add_argument("--host-binary", type=Path, help="Optional prebuilt mymem-host binary to package")
    parser.add_argument("--verify-wheel", type=Path, help="Verify an existing wheel archive")
    args = parser.parse_args()

    if args.verify_wheel:
        manifest = verify_wheel(args.verify_wheel, expected_platform=args.platform)
        sz_mib = args.verify_wheel.stat().st_size / (1024 * 1024)
        print(f"OK wheel={args.verify_wheel.name} size={sz_mib:.2f}MiB platform={manifest['platform']}")
        return 0

    if not args.platform:
        parser.error("--platform is required unless --verify-wheel is set")

    wheel = build_wheel(args.repo.resolve(), args.platform, args.out_dir.resolve(), args.host_binary)
    sz_mib = wheel.stat().st_size / (1024 * 1024)
    print(f"Built {wheel} ({sz_mib:.2f} MiB)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
