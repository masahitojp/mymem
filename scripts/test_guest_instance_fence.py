import unittest

import attach_base as patch


def section(name):
    return f"func {name}(m *Module) {{\n{patch.LOCK}\n}}\n"


BASE = "\n".join((
    patch.POOL + "\n}",
    patch.OLD_FENCE,
    section("MemoryGrow"),
    section("AccessMemory"),
))
IMAGE = section("forkRuntimeMapping")


class InstanceFenceTest(unittest.TestCase):
    def test_complete_and_idempotent(self):
        base, image = patch.patch_instance_fence(BASE, IMAGE)
        self.assertEqual(base.count(patch.FENCE_POOL), 1)
        self.assertEqual(base.count(patch.NEW_FENCE), 1)
        self.assertEqual(base.count(patch.MARKED_LOCK), 2)
        self.assertEqual(image.count(patch.MARKED_LOCK), 1)
        self.assertEqual(patch.patch_instance_fence(base, image), (base, image))

    def test_rejects_drift(self):
        for name in ("MemoryGrow", "AccessMemory", "AtomicFence", "ThreadPool"):
            with self.subTest(name=name), self.assertRaises(RuntimeError):
                patch.patch_instance_fence(BASE.replace(name, "Unknown"), IMAGE)
        for extra in (patch.OLD_FENCE, patch.POOL, section("Extra"),
                      "mu := m.MemMu", "m.MemMu.TryLock()"):
            with self.subTest(extra=extra), self.assertRaises(RuntimeError):
                patch.patch_instance_fence(BASE + extra, IMAGE)
        with self.assertRaises(RuntimeError):
            patch.patch_instance_fence(BASE, IMAGE.replace(patch.LOCK, "work()\n" + patch.LOCK))

    def test_rejects_partial_patch(self):
        base, image = patch.patch_instance_fence(BASE, IMAGE)
        for pair in ((base, IMAGE), (BASE, image),
                     (base.replace(patch.FENCE_POOL, patch.POOL), image),
                     (base, image.replace("Add(1)", "Add(2)"))):
            with self.assertRaises(RuntimeError):
                patch.patch_instance_fence(*pair)
