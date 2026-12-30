"""Check KeepDatabase safety first, then search for a completed capture."""

import argparse
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile

HERE = Path(__file__).resolve().parent
WITNESS = "WITNESS"
NO_WITNESS = "NO_WITNESS"
ERROR = "ERROR"
CONTROLS = {
    "AdmissionOnly": "Quiescent",
    "LateWorker": "Quiescent",
    "SkipPreload": "Consistent",
    "IgnoreStatus": "NoFailedImage",
    "SkipResume": "Released",
}


def messages(output):
    """Parse TLC -tool frames, ignoring unframed SANY diagnostics."""
    current = None
    body = []
    for line in output.splitlines():
        if not line.startswith("@!@!@"):
            if current:
                body.append(line)
            continue
        start = re.fullmatch(r"@!@!@STARTMSG (\d+):(\d+) @!@!@", line)
        if start and not current:
            current = start.groups()
            body = []
        elif current and line == f"@!@!@ENDMSG {current[0]} @!@!@":
            yield (*current, "\n".join(body))
            current = None
        else:
            raise ValueError("invalid TLC message boundary")
    if current:
        raise ValueError("incomplete TLC output")


def classify(code, output, invariant="NoReturnedImage"):
    try:
        frames = list(messages(output))
    except ValueError:
        return ERROR
    if not frames or frames[-1][:2] != ("2186", "0"):  # TLC_FINISHED
        return ERROR
    errors = [(num, text) for num, level, text in frames if level == "1"]
    success = any((num, level) == ("2193", "0") for num, level, _ in frames)
    if code == 0 and success and not errors:
        return NO_WITNESS
    # 2121 introduces the counterexample trace, not a second violation.
    violations = [(num, text) for num, text in errors if num != "2121"]
    if code == 12 and not success and len(violations) == 1:
        num, text = violations[0]
        if num == "2110" and re.search(rf"\b{re.escape(invariant)}\b", text):
            return WITNESS
    return ERROR


def check(directory, jar, workers, config, expected, invariant="NoReturnedImage"):
    target = f"{expected} ({invariant})" if expected == WITNESS else expected
    cmd = ["java", "-XX:+UseParallelGC", "-cp", str(jar), "tlc2.TLC",
           "-workers", str(workers), "-tool", "-noGenerateSpecTE",
           "-config", config, "KeepDatabase.tla"]
    try:
        run = subprocess.run(cmd, cwd=directory, stdout=subprocess.PIPE,
                             stderr=subprocess.STDOUT, text=True, timeout=30)
    except subprocess.TimeoutExpired as exc:
        print((exc.stdout or b"").decode(errors="replace"), file=sys.stderr)
        raise RuntimeError(f"{config}: ERROR (30s timeout), expected {target}") from exc
    outcome = classify(run.returncode, run.stdout, invariant)
    if config.endswith("Fixed.cfg") and outcome == NO_WITNESS:
        outcome = "PASS"
    if outcome != expected:
        print(run.stdout, file=sys.stderr)
        raise RuntimeError(f"{config}: {outcome}, expected {target} (exit {run.returncode})")
    print(f"{config}: {target if config.startswith('Buggy') else outcome}", flush=True)


def copy_controls(source, directory):
    expected = {f"Buggy{fault}.cfg" for fault in CONTROLS}
    actual = {p.name for p in source.glob("Buggy*.cfg")}
    if expected != actual:
        raise ValueError(f"missing controls: {sorted(expected - actual)}, "
                         f"unexpected controls: {sorted(actual - expected)}")
    for fault in CONTROLS:
        name = f"Buggy{fault}.cfg"
        config = (source / name).read_text()
        # Two controls violate Quiescent. Check the injected fault independently.
        header = f'SPECIFICATION Spec CONSTANT Fault = "{fault}"'.split()
        if config.split()[:len(header)] != header:
            raise ValueError(f'{name}: expected CONSTANT Fault = "{fault}" after SPECIFICATION Spec')
        (directory / name).write_text(config)


def disable_cut(config):
    assignment = 'CONSTANT Fault = "None"'
    if config.count(assignment) != 1:
        raise ValueError("expected exactly one fault-free configuration assignment")
    return config.replace(assignment, 'CONSTANT Fault = "DisableCut"')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--workers", type=int, default=2)
    parser.add_argument("--self-test", action="store_true", help="also check the disabled Cut control")
    parser.add_argument("--all", action="store_true", help="run the self-test and all Buggy controls")
    args = parser.parse_args()
    if args.workers < 1 or not os.environ.get("TLA_JAR"):
        parser.error("set TLA_JAR and use a positive worker count")
    jar = Path(os.environ["TLA_JAR"]).resolve(strict=True)
    with tempfile.TemporaryDirectory() as tmp:
        directory = Path(tmp)
        for name in ("KeepDatabase.tla", "Fixed.cfg", "Reach.cfg"):
            shutil.copyfile(HERE / name, directory / name)
        check(directory, jar, args.workers, "Fixed.cfg", "PASS")
        check(directory, jar, args.workers, "Reach.cfg", WITNESS)
        if args.self_test or args.all:
            disabled = (HERE / "DisabledReach.cfg").read_text()
            if disabled != disable_cut((directory / "Reach.cfg").read_text()):
                raise ValueError("DisabledReach.cfg must differ only in Fault")
            (directory / "DisabledReach.cfg").write_text(disabled)
            (directory / "DisabledFixed.cfg").write_text(disable_cut((directory / "Fixed.cfg").read_text()))
            check(directory, jar, args.workers, "DisabledFixed.cfg", "PASS")
            check(directory, jar, args.workers, "DisabledReach.cfg", NO_WITNESS)
        if args.all:
            copy_controls(HERE, directory)
            for fault, invariant in CONTROLS.items():
                check(directory, jar, args.workers, f"Buggy{fault}.cfg", WITNESS, invariant)


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, RuntimeError) as exc:
        sys.exit(str(exc))
