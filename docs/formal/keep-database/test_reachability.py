"""Offline classifier tests and optional real-TLC mutation tests."""

import contextlib
import io
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

import check_reachability as checker


def frame(number, level=0, text="test"):
    return f"@!@!@STARTMSG {number}:{level} @!@!@\n{text}\n@!@!@ENDMSG {number} @!@!@\n"


DONE = frame(2186)
CLEAN = frame(2193) + DONE
HIT = frame(2110, 1, "NoReturnedImage") + frame(2121, 1) + DONE


class ClassifierTest(unittest.TestCase):
    def test_outcomes(self):
        self.assertEqual(checker.classify(12, HIT), checker.WITNESS)
        self.assertEqual(checker.classify(0, CLEAN), checker.NO_WITNESS)

    def test_fail_closed(self):
        for code, log in [
            (0, HIT), (12, CLEAN), (0, DONE), (12, HIT.removesuffix(DONE)),
            (12, HIT.replace("NoReturnedImage", "NoReturnedImageExtra")),
            (12, HIT.replace("2110", "2229")), (12, frame(2229, 1) + HIT),
            (12, HIT.replace("ENDMSG 2110", "ENDMSG 2121")),
            (0, CLEAN[:-5]), (12, frame(2193) + HIT), (151, frame(2229, 1) + DONE),
        ]:
            with self.subTest(code=code, log=log):
                self.assertEqual(checker.classify(code, log), checker.ERROR)

    def test_timeout_is_never_a_witness_or_a_clean_search(self):
        timeout = subprocess.TimeoutExpired("java", 30, output=HIT.encode())
        with patch.object(subprocess, "run", side_effect=timeout), contextlib.redirect_stderr(io.StringIO()):
            for expected in (checker.WITNESS, checker.NO_WITNESS):
                with self.assertRaisesRegex(RuntimeError, "timeout"):
                    checker.check(".", "unused", 2, "Reach.cfg", expected)


@unittest.skipUnless(os.getenv("TLA_JAR"), "set TLA_JAR for mutation tests")
class MutationTest(unittest.TestCase):
    def run_mutant(self, *edits):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            for name in ("KeepDatabase.tla", "Fixed.cfg", "Reach.cfg", "check_reachability.py"):
                shutil.copyfile(checker.HERE / name, root / name)
            for filename, before, after in edits:
                path = root / filename
                text = path.read_text()
                self.assertEqual(text.count(before), 1)
                path.write_text(text.replace(before, after))
            run = subprocess.run([sys.executable, str(root / "check_reachability.py")],
                                 capture_output=True, text=True, timeout=70)
            self.assertNotEqual(run.returncode, 0)
            return run

    def assert_reach_failure(self, reason, *edits):
        run = self.run_mutant(*edits)
        self.assertIn("Fixed.cfg: PASS", run.stdout, run.stderr)
        self.assertIn("Reach.cfg: " + reason, run.stderr)

    def test_missing_committed_row(self):
        # Drop the same row everywhere so Consistent still holds.
        run = self.run_mutant((
            "KeepDatabase.tla",
            "contents |-> rows, index |-> keys, durable |-> logs",
            r'contents |-> rows \ {"a"}, index |-> keys \ {"a"}, durable |-> logs \ {"a"}',
        ))
        self.assertIn("Fixed.cfg: ERROR, expected PASS (exit 12)", run.stderr)
        self.assertTrue(any(
            (num, level) == ("2110", "1") and "Complete" in text.split()
            for num, level, text in checker.messages(run.stderr)
        ), run.stderr)

    def test_refuse_every_capture(self):
        self.assert_reach_failure("NO_WITNESS", ("KeepDatabase.tla", 'Fault # "DisableCut"', "FALSE"))

    def test_other_violation(self):
        self.assert_reach_failure(
            "ERROR",
            ("KeepDatabase.tla", "NoReturnedImage == ~ReturnedImage", 'Wrong == phase # "control"'),
            ("Reach.cfg", "NoReturnedImage", "Wrong"),
        )

    def test_malformed_config(self):
        self.assert_reach_failure("ERROR", ("Reach.cfg", "NoReturnedImage", "("))


if __name__ == "__main__":
    unittest.main()
