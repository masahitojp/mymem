import tempfile
import unittest
from pathlib import Path

from apply_hot_ea32 import apply_hot_ea32


class HotMemory32(unittest.TestCase):
    def setUp(self):
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.code = Path(work.name)
        for pkg in ("p0", "p1"):
            folder = self.code / pkg
            folder.mkdir()
            (folder / f"{pkg}.go").write_text("type (\n\tu = uint32\n\tv = uint64\n)\n")
            (folder / f"{pkg}_pure.go").write_text("""func Fn1() {
    base.MemoryEA(m, v(u(a+b)), 4, 8)
    base.MemoryEA(m, 0, 12, 4)
    base.MemoryEA(m, v(u(other(a))), 0, 8)
    base.AtomicEA(m, a, 4, 4)
}
func Fn2() {
    base.MemoryEA(m, v(u(b)), 0, 4)
}
""")

    def test_only_simple_profiled_accesses(self):
        hot = {"p0": {"Fn1"}}
        self.assertEqual(apply_hot_ea32(self.code, hot), (1, 2))
        text = (self.code / "p0/p0_pure.go").read_text()
        self.assertIn("base.MemoryEA32(m, u(a+b), 4, 12)", text)
        self.assertIn("base.MemoryEA32(m, 0, 12, 16)", text)
        self.assertIn("base.MemoryEA(m, v(u(other(a))), 0, 8)", text)
        self.assertIn("base.AtomicEA(m, a, 4, 4)", text)
        self.assertIn("base.MemoryEA(m, v(u(b)), 0, 4)", text)
        self.assertEqual(apply_hot_ea32(self.code, hot), (0, 0))

    def test_alias_mismatch_fails_before_any_rewrite(self):
        (self.code / "p1/p1.go").write_text("type (\n\tmu = uint32\n\tv = uint64\n)\n")
        first = self.code / "p0/p0_pure.go"
        original = first.read_bytes()
        with self.assertRaisesRegex(ValueError, "alias u in p1"):
            apply_hot_ea32(self.code, {"p0": {"Fn1"}, "p1": {"Fn1"}})
        self.assertEqual(first.read_bytes(), original)
