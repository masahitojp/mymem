#!/usr/bin/env python3
"""Preflight, bump, and submit a versioned mymem release to Release CI."""
from __future__ import annotations

import argparse
from pathlib import Path
import re
import subprocess
import sys

REPO_ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(REPO_ROOT / "scripts"))
import check_version  # noqa: E402

ALLOWED_PREP_FILES = {
    "python/mymem/_version.py",
    "go.mod",
    "go.work",
    "internal/control/go.mod",
    "internal/generatedgo/go.mod",
    "README.md",
    "docs/building.md",
    "docs/releasing.md",
}


def run_git(repo: Path, *args: str) -> str:
    return subprocess.check_output(["git", "-C", str(repo), *args], text=True).strip()


def preflight(repo: Path, version: str) -> None:
    check_version.parse_release_tag(version)
    branch = run_git(repo, "rev-parse", "--abbrev-ref", "HEAD")
    if branch != "main":
        raise SystemExit(f"preflight failed: current branch is {branch!r}, expected 'main'")
    dirty = run_git(repo, "status", "--porcelain")
    if dirty:
        raise SystemExit(f"preflight failed: working tree is dirty:\n{dirty}")
    subprocess.run(["git", "-C", str(repo), "fetch", "origin", "--tags", "--quiet"], check=True)
    local_sha = run_git(repo, "rev-parse", "HEAD")
    remote_sha = run_git(repo, "rev-parse", "origin/main")
    rc = subprocess.run(
        ["git", "-C", str(repo), "merge-base", "--is-ancestor", remote_sha, local_sha]
    ).returncode
    if rc != 0:
        raise SystemExit(
            f"preflight failed: origin/main ({remote_sha[:12]}) is not an ancestor of HEAD ({local_sha[:12]})"
        )
    for tag in (
        version,
        f"internal/{version}",
        f"internal/generatedgo/{version}",
        f"internal/control/{version}",
    ):
        exists = subprocess.run(
            ["git", "-C", str(repo), "rev-parse", "-q", "--verify", f"refs/tags/{tag}"],
            stdout=subprocess.DEVNULL,
            stderr=subprocess.DEVNULL,
        ).returncode
        if exists == 0:
            raise SystemExit(f"preflight failed: tag {tag!r} already exists")
    print(f"OK preflight version={version} head={local_sha[:12]} origin/main={remote_sha[:12]}")


def bump(repo: Path, version: str) -> None:
    major, minor, patch, stage, serial = check_version.parse_release_tag(version)
    ver_path = repo / "python" / "mymem" / "_version.py"
    text = ver_path.read_text(encoding="utf-8")
    for name, val in (
        ("MAJOR", str(major)),
        ("MINOR", str(minor)),
        ("PATCH", str(patch)),
        ("STAGE", f'"{stage}"'),
        ("SERIAL", str(serial)),
    ):
        text, n = re.subn(rf"(?m)^{name}\s*=\s*.*$", f"{name} = {val}", text, count=1)
        if n != 1:
            raise SystemExit(f"failed to update {name} in {ver_path}")
    ver_path.write_text(text, encoding="utf-8")

    for rel in ("go.mod", "internal/control/go.mod", "internal/generatedgo/go.mod"):
        p = repo / rel
        g = p.read_text(encoding="utf-8")
        for mod in check_version.MODULE_PATHS:
            g = re.sub(rf"(?m)^(\s*{re.escape(mod)}\s+)\S+(\s*)$", rf"\g<1>{version}\g<2>", g)
        p.write_text(g, encoding="utf-8")

    work_path = repo / "go.work"
    w = work_path.read_text(encoding="utf-8")
    for mod in check_version.MODULE_PATHS:
        w = re.sub(rf"(?m)^(replace\s+{re.escape(mod)}\s+)\S+(\s+=>\s+.*)$", rf"\g<1>{version}\g<2>", w)
    work_path.write_text(w, encoding="utf-8")

    print(f"Updated _version.py, go.work, and go.mod submodule versions to {version}")


def submit(repo: Path, version: str, operation: str, publish_pypi: bool) -> None:
    check_version.parse_release_tag(version)
    branch = run_git(repo, "rev-parse", "--abbrev-ref", "HEAD")
    if branch != "main":
        raise SystemExit(f"submit failed: current branch is {branch!r}, expected 'main'")

    subprocess.run(
        [sys.executable, str(repo / "scripts" / "check_version.py"), "--release-tag", version],
        check=True,
    )

    notes_rel = f"release/NOTES-{version}.md"
    allowed = set(ALLOWED_PREP_FILES) | {notes_rel}
    porcelain = subprocess.check_output(
        ["git", "-C", str(repo), "status", "--porcelain", "-uall"], text=True
    )
    dirty_lines = [l for l in porcelain.splitlines() if l.strip()]
    changed = [line[3:].strip() for line in dirty_lines]
    unexpected = [f for f in changed if f not in allowed]
    if unexpected:
        raise SystemExit(f"submit failed: unexpected dirty files outside release prep scope: {unexpected}")

    if changed:
        subprocess.run(["git", "-C", str(repo), "add", "--", *changed], check=True)
        subprocess.run(
            ["git", "-C", str(repo), "commit", "-m", f"release: prepare {version}"],
            check=True,
        )

    subprocess.run(["git", "-C", str(repo), "push", "origin", "main"], check=True)
    local_sha = run_git(repo, "rev-parse", "HEAD")
    remote_line = run_git(repo, "ls-remote", "origin", "refs/heads/main")
    remote_sha = remote_line.split()[0]
    if remote_sha != local_sha:
        raise SystemExit(f"remote origin/main {remote_sha} != local HEAD {local_sha}")

    cmd = [
        "gh",
        "workflow",
        "run",
        "release.yml",
        "--ref",
        "main",
        "-f",
        f"operation={operation}",
        "-f",
        f"candidate_ref={local_sha}",
        "-f",
        f"version={version}",
        "-f",
        f"publish_pypi={'true' if publish_pypi else 'false'}",
    ]
    subprocess.run(cmd, cwd=repo, check=True)

    run_url = ""
    try:
        out = subprocess.check_output(
            ["gh", "run", "list", "--workflow=release.yml", "--limit", "1", "--json", "url", "--jq", ".[0].url"],
            cwd=repo,
            text=True,
        ).strip()
        run_url = out
    except subprocess.CalledProcessError:
        pass

    print("Release submitted.")
    print(f"Version: {version}")
    print(f"Candidate: {local_sha}")
    print(f"Operation: {operation}")
    print(f"Workflow: {run_url or '(check Actions tab for release.yml)'}")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="cmd", required=True)

    p_pre = sub.add_parser("preflight")
    p_pre.add_argument("version")

    p_bump = sub.add_parser("bump")
    p_bump.add_argument("version")

    p_sub = sub.add_parser("submit")
    p_sub.add_argument("version")
    p_sub.add_argument("--operation", choices=["verify", "release"], default="release")
    p_sub.add_argument("--publish-pypi", action="store_true")

    args = parser.parse_args()
    if args.cmd == "preflight":
        preflight(REPO_ROOT, args.version)
    elif args.cmd == "bump":
        bump(REPO_ROOT, args.version)
    elif args.cmd == "submit":
        submit(REPO_ROOT, args.version, args.operation, args.publish_pypi)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
