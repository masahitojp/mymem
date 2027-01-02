import threading
import unittest
from concurrent.futures import ThreadPoolExecutor
from functools import partial
from unittest.mock import patch

import mymem


class LifecycleUnit(unittest.TestCase):
    def test_async_observers_rejected_before_entering_scope(self):
        async def observe(event):
            pass

        async def stream(event):
            yield event

        class Observer:
            async def __call__(self, event):
                pass

        events = []
        with mymem.observe_lifecycle(events.append):
            for callback in (observe, partial(observe), Observer(), partial(Observer()), stream):
                with self.subTest(callback=callback), self.assertRaisesRegex(TypeError, "synchronous"):
                    with mymem.observe_lifecycle(callback):
                        self.fail("entered scope with an async observer")
            with self.assertRaises(ValueError):
                mymem.start(wasmer_dir="invalid")
        self.assertEqual([e.phase for e in events], ["begin", "end"])

    def test_scopes_failures_and_redaction(self):
        events = []
        inner = []

        def observe(event):
            events.append(event)
            raise RuntimeError("observer failure")

        with mymem.observe_lifecycle(observe):
            with self.assertRaisesRegex(ValueError, "wasmer_dir"):
                mymem.start(wasmer_dir="sentinel-secret")
            with mymem.observe_lifecycle(inner.append):
                with self.assertRaises(mymem.HostError):
                    mymem.Database(password="sentinel-secret")
            with self.assertRaises(TypeError):
                mymem.Database(snapshot="sentinel-secret")

        for pair in (events[:2], inner, events[2:]):
            self.assertEqual([e.phase for e in pair], ["begin", "end"])
            self.assertEqual(pair[0].id, pair[1].id)
            self.assertEqual(pair[1].error_code, "invalid_options")
            self.assertNotIn("sentinel-secret", repr(pair))
        self.assertEqual(events[-1].operation, "fork")

    def test_observer_is_masked_during_callback(self):
        seen = []

        def observe(event):
            seen.append(event)
            if len(seen) == 1:
                with self.assertRaises(ValueError):
                    mymem.start(wasmer_dir="nested")

        with mymem.observe_lifecycle(observe):
            with self.assertRaises(ValueError):
                mymem.start(wasmer_dir="outer")
        self.assertEqual([e.phase for e in seen], ["begin", "end"])

    def test_concurrent_contexts_and_disabled_path(self):
        barrier = threading.Barrier(2)

        def worker():
            events = []
            with mymem.observe_lifecycle(events.append):
                barrier.wait(5)
                with self.assertRaises(ValueError):
                    mymem.start(wasmer_dir="invalid")
            return events

        with ThreadPoolExecutor(2) as pool:
            a, b = [f.result() for f in [pool.submit(worker), pool.submit(worker)]]
        self.assertEqual((len(a), len(b)), (2, 2))
        self.assertNotEqual(a[0].id, b[0].id)
        with patch("mymem._lifecycle.LifecycleEvent") as event:
            with self.assertRaises(ValueError):
                mymem.start(wasmer_dir="invalid")
            event.assert_not_called()
