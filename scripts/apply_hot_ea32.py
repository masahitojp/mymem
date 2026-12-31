#!/usr/bin/env python3
"""Selectively rewrite hot generated functions from base.MemoryEA to inlineable base.MemoryEA32.

Only addresses in profiled functions with a recognized memory32 form are
rewritten. Keep other sites on the general helper to limit binary growth.
"""
import argparse
from collections import defaultdict
from pathlib import Path
import re
import subprocess
import sys


# Only rewrite the simple unsigned memory32 alias form. Nested expressions
# retain their existing checked address.
PAT_CAST = re.compile(r"base\.MemoryEA\(m, v\((u\([^()\n]+\))\), (\d+), (\d+)\)")
PAT_CONST = re.compile(r"base\.MemoryEA\(m, (\d+), (\d+), (\d+)\)")


def _repl(match: re.Match[str]) -> str:
    addr = match.group(1)
    off = int(match.group(2))
    sz = int(match.group(3))
    return f"base.MemoryEA32(m, {addr}, {off}, {off + sz})"


def extract_hot_functions(repo: Path, profile: Path, nodecount: int) -> dict[str, set[str]]:
    out = subprocess.check_output(
        ["go", "tool", "pprof", "-top", "-cum", f"-nodecount={nodecount}", str(profile)],
        cwd=repo,
        text=True,
    )
    hot_by_pkg: dict[str, set[str]] = defaultdict(set)
    for line in out.splitlines():
        m = re.search(r"/code/(p\d+)\.(Fn\d+)\b", line)
        if m:
            hot_by_pkg[m.group(1)].add(m.group(2))
    return hot_by_pkg


def apply_hot_ea32(code_dir: Path, hot_by_pkg: dict[str, set[str]]) -> tuple[int, int]:
    # Check all packages before modifying any of them.
    for pkg in hot_by_pkg:
        aliases = (code_dir / pkg / f"{pkg}.go").read_text()
        for name, typ in (("u", "uint32"), ("v", "uint64")):
            if not re.search(rf"^[ \t]*{name}\s*=\s*{typ}\s*$", aliases, re.M):
                raise ValueError(f"unexpected memory32 alias {name} in {pkg}")

    rewritten_sites = 0
    rewritten_fns = 0
    for pkg, fns in sorted(hot_by_pkg.items()):
        path = code_dir / pkg / f"{pkg}_pure.go"
        if not path.is_file():
            continue
        parts = re.split(r"(?m)^(?=func Fn\d+\()", path.read_text())
        out_parts: list[str] = []
        for part in parts:
            fm = re.match(r"^func (Fn\d+)\(", part)
            if fm and fm.group(1) in fns:
                part, n1 = PAT_CAST.subn(_repl, part)
                part, n2 = PAT_CONST.subn(_repl, part)
                if n1 + n2 > 0:
                    rewritten_fns += 1
                    rewritten_sites += n1 + n2
            out_parts.append(part)
        path.write_text("".join(out_parts))
    return rewritten_fns, rewritten_sites


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("profile", type=Path, help="CPU pprof profile collected from the current translated guest")
    parser.add_argument(
        "--code-dir",
        type=Path,
        default=Path(__file__).resolve().parent.parent / "internal/generatedgo/code",
        help="Path to internal/generatedgo/code",
    )
    parser.add_argument("--nodecount", type=int, default=2000, help="pprof nodecount ceiling")
    args = parser.parse_args()

    repo = Path(__file__).resolve().parent.parent
    hot_by_pkg = extract_hot_functions(repo, args.profile.resolve(), args.nodecount)
    if not hot_by_pkg:
        raise SystemExit(f"no generated code/pN.Fn* functions found in {args.profile}")
    fns, sites = apply_hot_ea32(args.code_dir.resolve(), hot_by_pkg)
    if not sites:
        raise SystemExit("no hot memory32 sites matched")
    print(f"Rewrote {sites} MemoryEA call sites across {fns} hot functions in {args.code_dir}")


if __name__ == "__main__":
    main()
