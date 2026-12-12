#!/usr/bin/env python3
"""Validate mymem version consistency, Go module bounds, and optional release tag alignment."""
from __future__ import annotations

import argparse
import os
from pathlib import Path
import re
import runpy
import sys

REPO_ROOT = Path(__file__).resolve().parent.parent
GO_MAX_ZIP_MIB = 500.0
TAG_RE = re.compile(r"^v(\d+)\.(\d+)\.(\d+)(?:-(alpha|beta|rc)\.([1-9]\d*))?$")
MODULE_PATHS = [
    "github.com/masahitojp/mymem/internal",
    "github.com/masahitojp/mymem/internal/control",
    "github.com/masahitojp/mymem/internal/generatedgo",
]


def parse_release_tag(tag: str) -> tuple[int, int, int, str, int]:
    m = TAG_RE.fullmatch(tag)
    if not m:
        raise ValueError(f"unsupported release tag {tag!r}; expected vX.Y.Z or vX.Y.Z-(alpha|beta|rc).N")
    major, minor, patch = int(m.group(1)), int(m.group(2)), int(m.group(3))
    stage = m.group(4) or ""
    serial = int(m.group(5)) if m.group(5) else 0
    return major, minor, patch, stage, serial


def load_version_module(repo: Path) -> dict:
    return runpy.run_path(str(repo / "python" / "mymem" / "_version.py"))


def check_setup_cfg(repo: Path) -> None:
    cfg = (repo / "python" / "setup.cfg").read_text()
    expected = "version = attr: mymem._version.PYTHON_VERSION"
    if expected not in cfg:
        raise SystemExit(f"python/setup.cfg must contain {expected!r}")


def check_generated_module_size(repo: Path) -> tuple[int, float]:
    gen_dir = repo / "internal" / "generatedgo"
    if not (gen_dir / "code").is_dir():
        raise SystemExit(f"missing generated Go code directory: {gen_dir / 'code'}")
    total_bytes = 0
    count = 0
    for root, _, files in os.walk(gen_dir):
        for fn in files:
            p = Path(root) / fn
            if p.is_file():
                total_bytes += p.stat().st_size
                count += 1
    mib = total_bytes / (1024 * 1024)
    if mib >= GO_MAX_ZIP_MIB:
        raise SystemExit(
            f"internal/generatedgo uncompressed size is {mib:.2f} MiB (>= {GO_MAX_ZIP_MIB:.0f} MiB Go MaxZipFile limit)"
        )
    return count, mib


def check_go_mod_requires(repo: Path, expected_version: str | None) -> None:
    go_mods = [
        repo / "go.mod",
        repo / "internal" / "control" / "go.mod",
        repo / "internal" / "generatedgo" / "go.mod",
    ]
    for path in go_mods:
        text = path.read_text()
        for mod in MODULE_PATHS:
            m = re.search(rf"^\s*{re.escape(mod)}\s+(\S+)\s*$", text, re.M)
            if not m:
                continue
            ver = m.group(1)
            if expected_version is not None:
                if ver != expected_version:
                    raise SystemExit(
                        f"{path.relative_to(repo)} requires {mod} {ver}, expected {expected_version}"
                    )
            else:
                if ver != "v0.0.0" and not TAG_RE.fullmatch(ver):
                    raise SystemExit(
                        f"{path.relative_to(repo)} has invalid version {ver!r} for {mod}"
                    )


    work_text = (repo / "go.work").read_text()
    for mod in MODULE_PATHS:
        m = re.search(rf"^replace\s+{re.escape(mod)}\s+(\S+)\s+=>\s+", work_text, re.M)
        if not m:
            raise SystemExit(f"go.work missing replace directive for {mod}")
        ver = m.group(1)
        if expected_version is not None and ver != expected_version:
            raise SystemExit(f"go.work replaces {mod} at {ver}, expected {expected_version}")


def check_release_notes(repo: Path, tag: str) -> Path:
    notes = repo / "release" / f"NOTES-{tag}.md"
    if not notes.is_file():
        raise SystemExit(f"missing release notes file: {notes.relative_to(repo)}")
    text = notes.read_text()
    if tag not in text:
        raise SystemExit(f"{notes.relative_to(repo)} must mention release tag {tag!r}")
    return notes


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repo", type=Path, default=REPO_ROOT)
    parser.add_argument("--release-tag", help="Verify exact release tag alignment across _version.py, go.mod, and release notes")
    args = parser.parse_args()
    repo = args.repo.resolve()

    ver = load_version_module(repo)
    check_setup_cfg(repo)
    nfiles, gen_mib = check_generated_module_size(repo)

    if args.release_tag:
        parse_release_tag(args.release_tag)
        if ver["GIT_TAG"] != args.release_tag:
            raise SystemExit(
                f"python/mymem/_version.py GIT_TAG={ver['GIT_TAG']!r} does not match --release-tag {args.release_tag!r}"
            )
        check_go_mod_requires(repo, args.release_tag)
        notes = check_release_notes(repo, args.release_tag)
        print(
            f"OK release-check tag={args.release_tag} python={ver['PYTHON_VERSION']} "
            f"generatedgo={gen_mib:.2f}MiB ({nfiles} files) notes={notes.relative_to(repo)}"
        )
    else:
        check_go_mod_requires(repo, None)
        print(
            f"OK version-check tag={ver['GIT_TAG']} python={ver['PYTHON_VERSION']} "
            f"generatedgo={gen_mib:.2f}MiB ({nfiles} files)"
        )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
