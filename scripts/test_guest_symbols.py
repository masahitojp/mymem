import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

from guest_symbols import digest, extract, load_map, publish

HEADER = b"\0asm\1\0\0\0"


def field(data):
    assert len(data) < 128
    return bytes([len(data)]) + data


def names(rows):
    return HEADER + b"\0" + field(field(b"name") + b"\1" + field(rows))


class Symbols(unittest.TestCase):
    def test_absolute_indices(self):
        # One imported function at index zero, two definitions and a gap in names.
        wasm = (HEADER + b"\x01" + field(b"\1\x60\0\0")
                + b"\x02" + field(b"\1\1m\1f\0\0")
                + b"\x03" + field(b"\2\0\0")
                + b"\x0a" + field(b"\2\2\0\x0b\2\0\x0b")
                + names(b"\2\0\1x\2\1x")[8:])
        data = json.dumps(extract(wasm)).encode()
        self.assertEqual(load_map(data), (digest(wasm), {0: "x", 2: "x"}))
        self.assertEqual(data, json.dumps(extract(wasm)).encode())

    def test_multibyte_index_and_unknown_section(self):
        wasm = HEADER + b"\0" + field(field(b"other")) + names(b"\1\x80\1\1A")[8:]
        self.assertEqual(extract(wasm)["functions"], [(128, "A")])

    def test_invalid(self):
        bad = [b"", HEADER, HEADER + b"\0\xff\xff\xff\xff\x10",
               HEADER + b"\0\x80", names(b"\0"), names(b"\1\0\2a"),
               names(b"\1\0\1\xff"), names(b"\2\0\1x\0\1y"),
               names(b"\1\0\1x!"), names(b"\1\0\1x")[:-1]]
        for data in bad:
            with self.subTest(data=data), self.assertRaises(ValueError):
                extract(data)

    def test_map(self):
        obj = extract(names(b"\1\0\1a"))
        for patch in [{"version": 2}, {"guest_sha256": "xyz"}, {"functions": [[-1, "a"]]},
                      {"functions": [[1, "a"], [1, "b"]]}, {"functions": [[1, 1]]}]:
            with self.subTest(patch=patch), self.assertRaises(ValueError):
                load_map(json.dumps({**obj, **patch}))

    def test_publish_replaces(self):
        with tempfile.TemporaryDirectory() as td:
            path = Path(td) / "dir" / "functions.json"
            publish(path, b"old")
            publish(path, b"new")
            self.assertEqual(path.read_bytes(), b"new")
            self.assertEqual(list(path.parent.iterdir()), [path])

    @unittest.skipUnless(shutil.which("bash") and shutil.which("sha256sum"), "Unix translation")
    def test_translation_removes_stale_map_without_aborting(self):
        # Run the real hook in a disposable tree with stub converter and baseline steps.
        with tempfile.TemporaryDirectory() as td:
            root = Path(td)
            work = root / "work"
            for path in ("scripts", "guest", "work/mysql-wasix32/runtime_output_directory",
                         "work/mysql-wasix32/share/english"):
                (root / path).mkdir(parents=True)
            for script in ("translate_guest.sh", "guest_symbols.py"):
                shutil.copy(Path(__file__).with_name(script), root / "scripts")
            (root / "scripts/attach_base.py").touch()
            (root / "guest/inputs.json").write_text('{"mysql":{"version":"test"}}')
            for cmd in (work / "wasm2go-fixed", root / "go"):
                cmd.write_text("#!/bin/sh\nexit 0\n")
                cmd.chmod(0o700)
            (work / "mysql-wasix32/share/english/errmsg.sys").write_bytes(b"x")
            (work / "mysql-wasix32/runtime_output_directory/mysqld").write_bytes(HEADER)
            stale = work / "diagnostics" / digest(HEADER) / "functions.json"
            publish(stale, b"stale")
            result = subprocess.run(
                ["bash", "scripts/translate_guest.sh", work], cwd=root,
                env=dict(os.environ, PATH=str(root) + os.pathsep + os.environ["PATH"]),
                capture_output=True, text=True)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertIn("Warning: function names unavailable", result.stderr)
            self.assertFalse(stale.exists())
