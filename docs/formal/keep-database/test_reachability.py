"""Offline classifier tests and optional real-TLC mutation tests."""

import contextlib
import hashlib
import io
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

import check_reachability as checker
import fetch_tlc


class DownloadTest(unittest.TestCase):
    url = fetch_tlc.RELEASES + "/tags/v1.8.0"

    @patch("subprocess.check_output", return_value=b"data")
    def test_local_download_without_token(self, run):
        with patch.dict(os.environ, clear=True):
            self.assertEqual(fetch_tlc.download(self.url, "application/json"), b"data")
        self.assertEqual(run.call_args.kwargs["input"], b"Accept: application/json\n")

    @patch.dict(os.environ, GITHUB_TOKEN="test-secret")
    def test_authenticated_failure_logs_only_rate_limits_and_status(self):
        def fail(cmd, *, input, env):
            self.assertIn(b"Authorization: Bearer test-secret\n", input)
            self.assertNotIn("test-secret", str(cmd))
            self.assertNotIn("GITHUB_TOKEN", env)
            self.assertEqual(cmd[:2], ["curl", "-q"])
            self.assertNotIn("--location-trusted", cmd)
            Path(cmd[cmd.index("--dump-header") + 1]).write_bytes(
                b"HTTP/2 403 Forbidden\r\nX-RateLimit-Limit: 1000\r\n"
                b"x-ratelimit-remaining: 0\r\nx-ratelimit-reset: 1234\r\n"
                b"Retry-After: 30\r\nAuthorization: Bearer test-secret\r\n"
                b"Location: https://example.org/?signature=private\r\n"
                b"x-ratelimit-used: invalid\r\n")
            raise subprocess.CalledProcessError(22, cmd)

        log = io.StringIO()
        with patch("subprocess.check_output", side_effect=fail) as run, contextlib.redirect_stderr(log):
            with self.assertRaises(subprocess.CalledProcessError) as err:
                fetch_tlc.download(self.url, "application/json")
        run.assert_called_once()
        self.assertNotIn("test-secret", str(err.exception))
        self.assertEqual(log.getvalue().splitlines(), [
            "TLC HTTP 403", "X-RateLimit-Limit: 1000", "x-ratelimit-remaining: 0",
            "x-ratelimit-reset: 1234", "Retry-After: 30"])

    @patch("subprocess.check_output")
    def test_reject_foreign_origin_and_header_injection(self, run):
        with patch.dict(os.environ, GITHUB_TOKEN="test-secret"):
            with self.assertRaises(ValueError):
                fetch_tlc.download("https://example.org/", "application/json")
        with patch.dict(os.environ, GITHUB_TOKEN="bad\nExtra: header"):
            with self.assertRaises(ValueError):
                fetch_tlc.download(self.url, "application/json")
        run.assert_not_called()


class FetchTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.jar = Path(tmp.name) / "tla2tools.jar"
        stack = contextlib.ExitStack()
        self.addCleanup(stack.close)
        stack.enter_context(contextlib.redirect_stdout(io.StringIO()))
        self.download = stack.enter_context(patch.object(fetch_tlc, "download"))

    def asset(self, asset_id, data):
        return dict(name="tla2tools.jar", state="uploaded", id=asset_id,
                    digest="sha256:" + hashlib.sha256(data).hexdigest())

    def test_same_tag_replacement(self):
        for asset_id, data in [(123, b"first"), (456, b"replacement")]:
            release = dict(tag_name=fetch_tlc.TAG, assets=[self.asset(asset_id, data)])
            self.download.side_effect = [json.dumps(release), data]
            fetch_tlc.fetch(self.jar)
            self.download.assert_called_with(
                f"{fetch_tlc.RELEASES}/assets/{asset_id}", "application/octet-stream")
            self.assertEqual(self.jar.read_bytes(), data)

    def test_reject_invalid_metadata_before_download(self):
        asset = self.asset(123, b"first")
        for assets in ([], [asset, asset], [dict(asset, digest=None)],
                       [dict(asset, digest="sha256:abc")], [dict(asset, id="123")],
                       [dict(asset, state="starter")]):
            with self.subTest(assets=assets):
                self.download.side_effect = [json.dumps(dict(tag_name=fetch_tlc.TAG, assets=assets))]
                with self.assertRaises(ValueError):
                    fetch_tlc.fetch(self.jar)
                self.assertFalse(self.jar.exists())

    def test_no_unverified_jar(self):
        release = dict(tag_name=fetch_tlc.TAG, assets=[self.asset(123, b"first")])
        for response, error in [(b"replacement", ValueError),
                                (subprocess.CalledProcessError(22, "curl"), subprocess.CalledProcessError)]:
            with self.subTest(response=response):
                self.download.side_effect = [json.dumps(release), response]
                with self.assertRaises(error):
                    fetch_tlc.fetch(self.jar)
                self.assertFalse(self.jar.exists())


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

    def test_control_failures(self):
        hit = HIT.replace("NoReturnedImage", "Quiescent")
        for result in (
            subprocess.TimeoutExpired("java", 30, output=hit.encode()),
            subprocess.CompletedProcess([], 12, stdout=hit.removesuffix(DONE)),
            subprocess.CompletedProcess([], 12, stdout=hit.replace("Quiescent", "QuiescentExtra")),
        ):
            with self.subTest(result=result), patch.object(subprocess, "run", side_effect=[result]):
                with contextlib.redirect_stderr(io.StringIO()), self.assertRaisesRegex(
                    RuntimeError, "BuggyAdmissionOnly.cfg: ERROR.*Quiescent"
                ):
                    checker.check(".", "unused", 2, "BuggyAdmissionOnly.cfg", checker.WITNESS, "Quiescent")


class ConfigurationTest(unittest.TestCase):
    def test_fixed_contract(self):
        tokens = (checker.HERE / "Fixed.cfg").read_text().split()
        self.assertEqual(tokens, (
            'SPECIFICATION Spec CONSTANT Fault = "None" '
            'INVARIANTS Quiescent Consistent Complete NoFailedImage Released '
            'PROPERTIES Immutable Progress'
        ).split())

    def test_control_inventory_and_fault_identity(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            dest = root / "copy"
            dest.mkdir()
            for path in checker.HERE.glob("Buggy*.cfg"):
                shutil.copy(path, root)
            late = root / "BuggyLateWorker.cfg"
            shutil.copyfile(root / "BuggyAdmissionOnly.cfg", late)
            with self.assertRaisesRegex(ValueError, "expected CONSTANT Fault"):
                checker.copy_controls(root, dest)
            late.unlink()
            with self.assertRaisesRegex(ValueError, "missing controls.*BuggyLateWorker"):
                checker.copy_controls(root, dest)
            shutil.copy(checker.HERE / late.name, root)
            (root / "BuggyExtra.cfg").touch()
            with self.assertRaisesRegex(ValueError, "unexpected controls.*BuggyExtra"):
                checker.copy_controls(root, dest)


@unittest.skipUnless(os.getenv("TLA_JAR"), "set TLA_JAR for mutation tests")
class MutationTest(unittest.TestCase):
    def run_mutant(self, *edits, flags=()):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            for path in checker.HERE.glob("*.cfg"):
                shutil.copy(path, root)
            for name in ("KeepDatabase.tla", "check_reachability.py"):
                shutil.copyfile(checker.HERE / name, root / name)
            for filename, before, after in edits:
                path = root / filename
                text = path.read_text()
                self.assertEqual(text.count(before), 1)
                path.write_text(text.replace(before, after))
            run = subprocess.run([sys.executable, str(root / "check_reachability.py"), *flags],
                                 capture_output=True, text=True, timeout=170 if flags else 70)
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

    def test_reject_broken_controls(self):
        name = "BuggyAdmissionOnly.cfg"
        for replacement, reason in [
            ("Released", "NO_WITNESS"),
            ("NoReturnedImage", "ERROR"),
            ("(", "ERROR"),
        ]:
            with self.subTest(replacement=replacement):
                run = self.run_mutant(
                    (name, "Quiescent Consistent NoFailedImage Released", replacement),
                    flags=("--all",),
                )
                self.assertIn("DisabledReach.cfg: NO_WITNESS", run.stdout, run.stderr)
                self.assertIn(f"{name}: {reason}, expected WITNESS (Quiescent)", run.stderr)
                if replacement == "NoReturnedImage":
                    self.assertIn("(exit 12)", run.stderr)
                    self.assertTrue(any(
                        (num, level) == ("2110", "1") and "NoReturnedImage" in text.split()
                        for num, level, text in checker.messages(run.stderr)
                    ), run.stderr)
                elif replacement == "(":
                    self.assertNotIn("(exit 12)", run.stderr)


if __name__ == "__main__":
    unittest.main()
