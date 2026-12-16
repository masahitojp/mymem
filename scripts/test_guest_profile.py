import json
from pathlib import Path
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

import guest_profile as gp

GUEST = "a" * 64
FRAME = "github.com/masahitojp/mymem/internal/generatedgo/code/p6.Fn123"


def symbols(guest=GUEST, name="real"):
    return json.dumps({"version": 1, "guest_sha256": guest,
                       "functions": [[123, name]]}).encode()


class Profiles(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.path = self.root / "functions.json"
        self.path.write_bytes(symbols())
        self.out = self.root / "out"
        self.args = SimpleNamespace(map=self.path, out=self.out)

    def test_frames(self):
        raw = (f"  1s  25%  {FRAME} (inline)\n  0  {FRAME}4\n"
               f"  1  {FRAME}.func1\n  2  other/{FRAME}\n  3  runtime.madvise\n")
        want = raw.replace(FRAME + " (inline)", FRAME + ' "a\\n\\u001b" (inline)')
        want = want.replace(FRAME + "4\n", FRAME + "4 [unresolved]\n")
        self.assertEqual(gp.annotate(raw, {123: "a\n\x1b"}), want)

    def test_producer(self):
        with self.assertRaisesRegex(ValueError, "found 0"):
            gp.collect(self.root)
        producer = self.root / "producer-1"
        producer.mkdir()
        with self.assertRaisesRegex(ValueError, "incomplete"):
            gp.collect(self.root)
        (producer / "guest").write_text("42 " + GUEST)
        (self.root / "cpu.pprof").write_bytes(b"cpu")
        with self.assertRaisesRegex(ValueError, "process identity"):
            gp.collect(self.root, 41)
        self.assertEqual(gp.collect(self.root, 42), (GUEST, b"cpu"))
        (self.root / "producer-2").mkdir()
        with self.assertRaisesRegex(ValueError, "found 2"):
            gp.collect(self.root)

    def test_wrong_producer(self):
        with patch.object(gp, "run_capture", return_value=("b" * 64, b"profile")):
            with self.assertRaisesRegex(ValueError, "compiled guest"):
                gp.capture(self.args)
        self.assertFalse(self.out.exists())

    def test_receipt_and_verified_copy(self):
        with patch.object(gp, "run_capture", return_value=(GUEST, b"profile")), \
                patch.object(gp, "pprof"):
            gp.capture(self.args)
        cpu = self.out / "cpu.pprof"

        def render(path, cumulative):
            self.assertNotEqual(path, cpu)
            self.assertEqual(path.read_bytes(), b"profile")
            self.assertTrue(cumulative)
            return FRAME

        with patch.object(gp, "pprof", render):
            self.assertEqual(gp.report(self.out, self.path, True), FRAME + ' "real"')
        self.assertEqual(cpu.read_bytes(), b"profile")
        with self.assertRaisesRegex(ValueError, "new output"):
            gp.capture(self.args)

    @patch.object(gp, "pprof")
    def test_reject_before_render(self, render):
        self.out.mkdir()
        cpu = self.out / "cpu.pprof"
        cpu.write_bytes(b"profile")
        evidence = self.out / "receipt.json"
        with self.assertRaises(FileNotFoundError):
            gp.report(self.out, self.path, False)
        original = gp.receipt(GUEST, symbols(), b"profile")
        wrong = symbols("b" * 64, "other")
        for data, profile, rec in [
                (symbols(), b"changed", original),
                (symbols(name="other"), b"profile", original),
                (wrong, b"profile", original),
                (wrong, b"profile", gp.receipt(GUEST, wrong, b"profile")),
                (symbols(), b"profile", {**original, "version": 2})]:
            self.path.write_bytes(data)
            cpu.write_bytes(profile)
            evidence.write_text(json.dumps(rec))
            with self.subTest(rec=rec), self.assertRaises(ValueError):
                gp.report(self.out, self.path, False)
        render.assert_not_called()
