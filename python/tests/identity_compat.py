"""Run with the candidate wheel installed, passing the beta.2 Python executable."""
import os
import subprocess
import sys
import unittest

import mymem
from test_mymem_e2e import _connect


class TestIdentityCompatibility(unittest.TestCase):
    def test_old_client_new_host(self):
        host = mymem.resolve()["host_binary"]
        subprocess.run([legacy_python, "-I", "-c", """
import mymem
import sys
if hasattr(mymem.Database, "server_uuid"):
    raise AssertionError("expected the beta.2 client")
with mymem.start(host_binary=sys.argv[1]) as db, db.snapshot(max_forks=4) as snap:
    with snap.fork() as fork:
        fork.wait_disconnected()
    with snap.live() as live:
        live.reset()
        if live.status()["generation"] != 1:
            raise AssertionError("reset failed")
""", host], check=True, timeout=120)

    def test_new_client_old_host_and_remote_fork(self):
        old_host = subprocess.check_output(
            [legacy_python, "-I", "-c", 'import mymem; print(mymem.resolve()["host_binary"])'],
            text=True, timeout=30).strip()
        events = []
        with mymem.observe_lifecycle(events.append), mymem.start(host_binary=old_host) as db:
            with self.assertRaises(mymem.HostError) as exc:
                _ = db.server_uuid
            self.assertEqual(exc.exception.code, "unsupported")
            with db.snapshot(max_forks=4) as snap:
                with snap.live() as live:
                    with self.assertRaises(mymem.HostError) as exc:
                        live.identity()
                    self.assertEqual(exc.exception.code, "unsupported")
                    live.reset()
                    self.assertEqual(live.status()["generation"], 1)
                self.assertEqual([e.operation for e in events[1::2]], ["start", "snapshot", "live", "reset"])
                self.assertTrue(all(e.server_uuid is None and e.generation is None for e in events))
                # The target host supplies the UUID even when the source lacks it.
                with snap.fork(host_binary=mymem.resolve()["host_binary"]) as fork:
                    with _connect(fork.connection_info()) as client:
                        self.assertEqual(events[-1].server_uuid, fork.server_uuid)
                        self.assertEqual(fork.server_uuid, client.query("SELECT @@server_uuid")[0][0])


if __name__ == "__main__":
    os.environ.pop("MYMEM_HOST_BINARY", None)
    legacy_python = sys.argv.pop(1)
    unittest.main(verbosity=2)
