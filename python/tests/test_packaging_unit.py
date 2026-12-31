"""Unit tests for version consistency and wheel packaging across all v0.1 platforms."""
from pathlib import Path
import hashlib
import importlib.util
import json
import tempfile
import unittest
import zipfile

REPO_ROOT = Path(__file__).resolve().parents[2]


def _load_script(name: str):
    path = REPO_ROOT / "scripts" / name
    spec = importlib.util.spec_from_file_location(name.removesuffix(".py"), path)
    mod = importlib.util.module_from_spec(spec)
    assert spec and spec.loader
    spec.loader.exec_module(mod)
    return mod


class TestPackagingUnit(unittest.TestCase):
    def test_version_formatting(self) -> None:
        from mymem import _version

        self.assertEqual(_version.format_versions(0, 1, 0, "dev", 0), ("0.1.0.dev0", "v0.1.0-dev.0"))
        self.assertEqual(_version.format_versions(0, 1, 0, "alpha", 1), ("0.1.0a1", "v0.1.0-alpha.1"))
        self.assertEqual(_version.format_versions(0, 1, 0, "beta", 2), ("0.1.0b2", "v0.1.0-beta.2"))
        self.assertEqual(_version.format_versions(0, 1, 0, "rc", 3), ("0.1.0rc3", "v0.1.0-rc.3"))
        self.assertEqual(_version.format_versions(0, 1, 0, "", 0), ("0.1.0", "v0.1.0"))
        with self.assertRaises(ValueError):
            _version.format_versions(0, 1, 0, "alpha", 0)
        with self.assertRaises(ValueError):
            _version.format_versions(0, 1, 0, "", 1)

    def test_check_version_passes_repo(self) -> None:
        cv = _load_script("check_version.py")
        cv.check_setup_cfg(REPO_ROOT)
        _, mib = cv.check_generated_module_size(REPO_ROOT)
        self.assertLess(mib, 500.0)
        cv.check_go_mod_requires(REPO_ROOT, None)

    def test_mysql_icu_resources(self) -> None:
        icu = REPO_ROOT / "internal/generatedgo/icu"
        mysql = json.loads((REPO_ROOT / "guest/inputs.json").read_text())["mysql"]
        self.assertIn(mysql["source_commit"], (icu / "README.md").read_text())
        paths = sorted(p for p in (icu / "icudt77l").rglob("*") if p.is_file())
        self.assertEqual(len(paths), 42)
        expected = [
            f"{hashlib.sha256(p.read_bytes()).hexdigest()}  {p.relative_to(icu).as_posix()}"
            for p in paths
        ]
        self.assertEqual((icu / "SHA256SUMS").read_text().splitlines(), expected)

    def test_build_wheel_manifests_all_four_platforms(self) -> None:
        bw = _load_script("build_wheel.py")
        self.assertEqual(
            sorted(bw.PLATFORMS),
            ["darwin-arm64", "linux-aarch64", "linux-x86_64", "windows-x86_64"],
        )
        with tempfile.TemporaryDirectory() as td:
            td_path = Path(td)
            dummy = td_path / "dummy-host"
            dummy.write_bytes(b"#!/bin/sh\necho ok\n")
            dummy.chmod(0o755)
            out_dir = td_path / "dist"
            for plat in sorted(bw.PLATFORMS):
                whl = bw.build_wheel(REPO_ROOT, plat, out_dir, host_binary=dummy)
                manifest = bw.verify_wheel(whl, expected_platform=plat)
                with zipfile.ZipFile(whl) as archive:
                    notices = next(n for n in archive.namelist() if n.endswith("/licenses/THIRD_PARTY_LICENSES"))
                    icu = (REPO_ROOT / "internal/generatedgo/icu/LICENSE.txt").read_bytes()
                    self.assertIn(b"UNICODE LICENSE V3", icu)
                    self.assertIn(b"Chinese/Japanese Word Break Dictionary Data", icu)
                    self.assertIn(icu, archive.read(notices))
                self.assertEqual(manifest["platform"], plat)
                self.assertEqual(manifest["runtime_kind"], "generated-go")
                self.assertEqual(len(manifest["guest_sha256"]), 64)


if __name__ == "__main__":
    unittest.main()
