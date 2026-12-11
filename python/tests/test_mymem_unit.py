"""Offline unit tests for the Python mymem wrapper (no guest binary required)."""
from __future__ import annotations

import os
import stat
import tempfile
import unittest
from pathlib import Path
from unittest import mock

import mymem
from mymem._artifacts import ArtifactError, resolve


class TestMyMemPythonUnit(unittest.TestCase):
    def test_resolve_uses_env_host_binary(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            fake = Path(tmp) / "mymem-host"
            fake.write_text("#!/bin/sh\n")
            fake.chmod(fake.stat().st_mode | stat.S_IXUSR)
            with mock.patch.dict(os.environ, {"MYMEM_HOST_BINARY": str(fake)}, clear=False):
                resolved = resolve()
            self.assertEqual(resolved["host_binary"], str(fake.resolve()))

    def test_resolve_rejects_legacy_overrides(self) -> None:
        with self.assertRaises(ArtifactError) as ctx:
            resolve(runtime="/tmp/wasmer")
        self.assertEqual(ctx.exception.code, "artifact_mismatch")

    def test_sql_mode_validation(self) -> None:
        self.assertEqual(mymem._validate_sql_mode(""), "")
        self.assertEqual(
            mymem._validate_sql_mode("strict_trans_tables, no_engine_substitution"),
            "STRICT_TRANS_TABLES,NO_ENGINE_SUBSTITUTION",
        )
        with self.assertRaises(mymem.HostError):
            mymem._validate_sql_mode("ANSI_QUOTES")

    def test_live_cannot_be_instantiated_directly(self) -> None:
        with self.assertRaises(TypeError):
            mymem.Live()


if __name__ == "__main__":
    unittest.main()
