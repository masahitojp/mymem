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
    def test_identity_requires_host_capability_only_on_access(self):
        for cls, read in ((mymem.Database, lambda db: db.server_uuid),
                          (mymem.Live, lambda live: live.identity())):
            obj = cls.__new__(cls)
            obj._session = mock.Mock(capabilities=())
            with self.assertRaises(mymem.HostError) as raised:
                read(obj)
            self.assertEqual(raised.exception.code, "unsupported")
            obj._session.request.assert_not_called()

    def test_identity_rejects_malformed_host_fields(self):
        from mymem.live import _identity
        for bad in (None, {}, {"state": "ready", "generation": 2, "server_uuid": "invalid"},
                    {"state": "failed", "generation": 0, "server_uuid": "stale"},
                    {"state": "closed", "generation": True, "server_uuid": ""}):
            with self.assertRaises(mymem.HostError) as raised:
                _identity(bad)
            self.assertEqual(raised.exception.code, "protocol")
        for state in ("draining", "switching", "failed", "closed"):
            self.assertIsNone(_identity(dict(state=state, generation=3, server_uuid="")).server_uuid)

    def test_account_validation_before_resolve(self):
        with mock.patch("mymem.resolve", side_effect=AssertionError("resolved too early")):
            for values in ({"user": "app"}, {"database": "db"}, {"password": "secret"},
                           {"user": "Root", "password": "secret"},
                           {"user": "x:y", "password": "secret"},
                           {"user": "app", "password": None},
                           {"user": "app", "password": "secret", "database": ""},
                           {"user": "app", "password": "secret", "database": "Sys"},
                           {"user": "app", "password": "secret", "database": "a%b"},
                           {"user": "app", "password": "secret\n"},
                           {"user": "app", "password": "a" * 129}):
                with self.assertRaises(mymem.HostError) as exc:
                    mymem.start(**values)
                self.assertEqual(exc.exception.code, "invalid_options")
                self.assertNotIn("secret", str(exc.exception))

    def test_tls_requires_bool_and_matching_host(self):
        with mock.patch("mymem.resolve", side_effect=AssertionError("resolved too early")):
            for value in (None, 1, 0, "ON", "False"):
                with self.assertRaises(TypeError):
                    mymem.start(tls=value)
        with mock.patch("mymem.resolve", return_value={"host_binary": "unused"}), \
                mock.patch("mymem._session.Session") as session:
            session.return_value.capabilities = ("application-account-v1", "query-timeout-v1")
            with self.assertRaises(mymem.HostError) as exc:
                mymem.start(tls=True)
            self.assertEqual(exc.exception.code, "unsupported")
            session.return_value.release.assert_called_once()
            session.return_value.request.assert_not_called()

    def test_query_timeout_requires_matching_host_even_by_default(self):
        for options in ({}, {"query_timeout": 0.25}):
            with self.subTest(options=options), mock.patch("mymem.resolve", return_value={"host_binary": "unused"}), \
                    mock.patch("mymem._session.Session") as session:
                session.return_value.capabilities = ("server-tls-v1",)
                with self.assertRaisesRegex(mymem.HostError, "query-timeout-v1") as exc:
                    mymem.start(**options)
                self.assertEqual(exc.exception.code, "unsupported")
                session.return_value.request.assert_not_called()
                session.return_value.release.assert_called_once()

    def test_account_rejects_old_host(self):
        with mock.patch("mymem.resolve", return_value={"host_binary": "unused"}), \
                mock.patch("mymem._session.Session") as session:
            session.return_value.capabilities = ("query-timeout-v1",)
            with self.assertRaises(mymem.HostError) as exc:
                mymem.start(user="app", password="secret")
            self.assertEqual(exc.exception.code, "unsupported")
            session.return_value.release.assert_called_once()
            session.return_value.request.assert_not_called()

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
