#!/usr/bin/env python3
"""Create GPL-2.0 corresponding source archive, provenance metadata, and SHA256SUMS for a release."""
from __future__ import annotations

import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess

REPO_ROOT = Path(__file__).resolve().parent.parent


def sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1024 * 1024), b""):
            h.update(chunk)
    return h.hexdigest()


def read_guest_sha256(repo: Path) -> str:
    ident = repo / "internal" / "generatedgo" / "guest_identity_generated.go"
    m = re.search(r'const\s+GuestSHA256\s*=\s*"([0-9a-f]{64})"', ident.read_text())
    if not m:
        raise RuntimeError(f"GuestSHA256 not found in {ident}")
    return m.group(1)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repo", type=Path, default=REPO_ROOT)
    parser.add_argument("--version", required=True, help="Release tag, e.g. v0.1.0-alpha.1")
    parser.add_argument("--dist-dir", type=Path, required=True, help="Directory containing release wheels")
    args = parser.parse_args()

    repo = args.repo.resolve()
    dist = args.dist_dir.resolve()
    dist.mkdir(parents=True, exist_ok=True)

    source_commit = subprocess.check_output(["git", "-C", str(repo), "rev-parse", "HEAD"], text=True).strip()
    source_tar = dist / f"mymem-{args.version}-source.tar.gz"
    subprocess.run(
        [
            "git",
            "-C",
            str(repo),
            "archive",
            "--format=tar.gz",
            f"--prefix=mymem-{args.version}/",
            "-o",
            str(source_tar),
            "HEAD",
        ],
        check=True,
    )

    inputs = json.loads((repo / "guest" / "inputs.json").read_text(encoding="utf-8"))
    guest_sha = read_guest_sha256(repo)

    artifacts = sorted(
        p for p in dist.iterdir()
        if p.is_file() and p.name not in ("SHA256SUMS", f"mymem-{args.version}-provenance.json")
    )
    artifact_hashes = {p.name: sha256_file(p) for p in artifacts}

    provenance = {
        "schema": "mymem-release-provenance-v1",
        "version": args.version,
        "source_commit": source_commit,
        "license": "GPL-2.0-only",
        "guest_sha256": guest_sha,
        "upstream_inputs": inputs,
        "artifacts_sha256": artifact_hashes,
    }
    prov_path = dist / f"mymem-{args.version}-provenance.json"
    prov_path.write_text(json.dumps(provenance, indent=2, sort_keys=True) + "\n", encoding="utf-8")

    all_files = sorted(p for p in dist.iterdir() if p.is_file() and p.name != "SHA256SUMS")
    sums_lines = [f"{sha256_file(p)}  {p.name}" for p in all_files]
    sums_path = dist / "SHA256SUMS"
    sums_path.write_text("\n".join(sums_lines) + "\n", encoding="utf-8")

    print(f"Wrote {source_tar.name}, {prov_path.name}, and {sums_path.name} ({len(all_files)} artifacts)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
