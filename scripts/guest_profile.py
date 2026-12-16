"""Capture and annotate local mymem CPU profiles from a verified guest."""

import argparse
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile

from guest_symbols import digest, load_map, publish

ROOT = Path(__file__).resolve().parents[1]
OVERLAYS = ROOT / "scripts/profile_overlay"
FRAME = re.compile(r"(?<!\S)github\.com/masahitojp/mymem/internal/generatedgo/code/p\d+\.Fn(\d+)(?=\s|$)")


def build(tmp, package=None):
    """Only the temporary executable contains the producer marker."""
    binary = tmp / "producer"
    replacements = {}
    if package:
        directory = ROOT / "internal/generatedgo/binding"
        kind = "test"
        command = ["go", "test", "-c"]
    else:
        directory = ROOT / "cmd/mymem-host"
        kind = "host"
        package = "./cmd/mymem-host"
        command = ["go", "build"]
        main = directory / "main.go"
        src = main.read_text()
        anchor = "func run() error {"
        if src.count(anchor) != 1:
            raise ValueError("host run() changed, review the profiling overlay")
        patched = tmp / "main.go"
        patched.write_text(src.replace(anchor, "func runUnprofiled() error {"))
        replacements[str(main)] = str(patched)
    extra = directory / "zz_guest_profile.go"
    if extra.exists():
        raise ValueError(f"overlay would overwrite {extra}")
    replacements[str(extra)] = str(OVERLAYS / f"{kind}.go.txt")
    overlay = tmp / "overlay.json"
    overlay.write_text(json.dumps({"Replace": replacements}))
    subprocess.run([*command, "-overlay", overlay, "-o", binary, package], cwd=ROOT, check=True)
    return binary


def collect(tmp, pid=None):
    producers = list(tmp.glob("producer-*"))
    if len(producers) != 1:
        raise ValueError(f"expected one profiling process, found {len(producers)}")
    directory = producers[0]
    if not (directory / "guest").is_file():
        raise ValueError("incomplete profile: producer did not finish")
    marker = (directory / "guest").read_text()
    if pid is not None:
        prefix = f"{pid} "
        if not marker.startswith(prefix):
            raise ValueError("test process identity mismatch")
        marker = marker[len(prefix):]
        directory = tmp
    return marker, (directory / "cpu.pprof").read_bytes()


def run_capture(args, tmp):
    if not args.command:
        raise ValueError("supply test flags or a workload after --")
    env = dict(os.environ, MYMEM_PROFILE_DIR=str(tmp))
    if args.mode == "capture-host":
        env["MYMEM_HOST_BINARY"] = str(build(tmp))
        subprocess.run(args.command, env=env, check=True)
        return collect(tmp)

    if any(re.match(r"^-{1,2}(?:test\.)?cpuprofile(?:=|$)", arg) for arg in args.command):
        raise ValueError("capture-test owns -test.cpuprofile")
    if not re.fullmatch(r"\.(?:/[\w.-]+)*", args.package) or ".." in args.package:
        raise ValueError("expected one repository-relative package such as ./benchmarks/sakila-modelcase")
    binary = build(tmp, args.package)
    command = [binary, f"-test.cpuprofile={tmp / 'cpu.pprof'}", *args.command]
    with subprocess.Popen(command, cwd=ROOT / args.package, env=env) as process:
        if process.wait():
            raise subprocess.CalledProcessError(process.returncode, command)
    return collect(tmp, process.pid)


def receipt(guest, symbols, profile):
    return {"version": 1, "guest_sha256": guest, "map_sha256": digest(symbols),
            "profile_sha256": digest(profile)}


def pprof(path, cumulative=False):
    command = ["go", "tool", "pprof", "-symbolize=none", "-top"]
    if cumulative:
        command.append("-cum")
    return subprocess.check_output([*command, path], text=True)


def capture(args):
    symbols = args.map.read_bytes()
    guest, _ = load_map(symbols)
    if args.out.exists():
        raise ValueError("choose a new output directory")
    with tempfile.TemporaryDirectory() as td:
        producer, profile = run_capture(args, Path(td).resolve())
        if guest != producer:
            raise ValueError("map does not match the compiled guest")
        # Reject truncated or invalid output before publishing a receipt.
        raw = Path(td) / "verify.cpu"
        raw.write_bytes(profile)
        pprof(raw)
    args.out.mkdir(parents=True, mode=0o700)
    publish(args.out / "cpu.pprof", profile)
    publish(args.out / "receipt.json", json.dumps(receipt(guest, symbols, profile)).encode())


def annotate(text, names):
    def label(match):
        name = names.get(int(match[1]))
        return match[0] + " " + (json.dumps(name) if name else "[unresolved]")
    return FRAME.sub(label, text)


def report(directory, map_path, cumulative):
    evidence = json.loads((directory / "receipt.json").read_bytes())
    symbols = map_path.read_bytes()
    profile = (directory / "cpu.pprof").read_bytes()
    guest, names = load_map(symbols)
    if evidence != receipt(guest, symbols, profile) or type(evidence["version"]) is not int:
        raise ValueError("receipt mismatch: check the guest, map, profile and version")
    with tempfile.TemporaryDirectory() as td:
        raw = Path(td) / "cpu.pprof"
        raw.write_bytes(profile)
        return annotate(pprof(raw, cumulative), names)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    modes = parser.add_subparsers(dest="mode", required=True)
    for mode in ("capture-test", "capture-host", "report"):
        sub = modes.add_parser(mode)
        sub.add_argument("--map", type=Path, required=True)
        if mode == "report":
            sub.add_argument("--cum", action="store_true")
            sub.add_argument("directory", type=Path)
        else:
            sub.add_argument("--out", type=Path, required=True)
            if mode == "capture-test":
                sub.add_argument("--package", default=".")
            sub.add_argument("command", nargs=argparse.REMAINDER)
    args = parser.parse_args()
    try:
        if args.mode == "report":
            sys.stdout.write(report(args.directory, args.map, args.cum))
        else:
            if args.command[:1] == ["--"]:
                args.command.pop(0)
            capture(args)
    except (OSError, ValueError, subprocess.CalledProcessError) as exc:
        parser.error(str(exc))


if __name__ == "__main__":
    main()
