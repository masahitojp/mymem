#!/usr/bin/env python3
"""Install BlockMemFS, lock hooks, Snapshot/Fork helpers, and WASIX32 sockets into generated code/base."""
from pathlib import Path
import re
import shutil
import sys


# A worker copies Module by value. Keep the counter in the shared ThreadPool
# without adding a new pointer to every generated constructor.
POOL = """type ThreadPool struct {
\tnextTID   atomic.Int32
\twg        sync.WaitGroup
\tRelpathMu sync.Mutex"""
FENCE_POOL = POOL + """

	// Even outside memory critical sections. See AtomicFence.
	fenceEpoch atomic.Uint64"""
LOCK = """	m.MemMu.Lock()
	defer m.MemMu.Unlock()"""
MARKED_LOCK = LOCK + """
	if p := m.Threads; p != nil {
		p.fenceEpoch.Add(1)
		defer p.fenceEpoch.Add(1) // even again before unlocking, including on panic
	}"""
OLD_FENCE = """// atomicFence is a sequentially consistent full barrier. Locking any mutex
// provides one under the Go memory model, and memMu is always present.
//
//go:noinline
func AtomicFence(m *Module) int32 {
	m.MemMu.Lock()
	m.MemMu.Unlock()
	return 0
}"""
NEW_FENCE = """// AtomicFence orders all agents of this instance on one atomic word.
// Each read-modify-write observes its predecessor. Adding two preserves
// the low bit through wraparound. An even result orders the fence outside
// the memory critical sections. On odd, wait for the holder and perform
// the ordering operation again under MemMu.
//
//go:noinline
func AtomicFence(m *Module) int32 {
	p := m.Threads
	if p != nil && p.fenceEpoch.Add(2)&1 == 0 {
		return 0
	}
	m.MemMu.Lock()
	if p != nil {
		p.fenceEpoch.Add(2)
	}
	m.MemMu.Unlock()
	return 0
}"""


def patch_instance_fence(base: str, image: str) -> tuple[str, str]:
    """Update the entire MemMu protocol or reject mixed/unknown output."""
    patched = "fenceEpoch" in base or "fenceEpoch" in image
    fence = NEW_FENCE if patched else OLD_FENCE
    if base.count(POOL) != 1 or base.count(fence) != 1:
        raise RuntimeError("unexpected ThreadPool or AtomicFence")
    # Account for every reference, including aliases and TryLock.
    lock = MARKED_LOCK if patched else LOCK
    sites = (
        (base.replace(fence, ""), ("MemoryGrow", "AccessMemory")),
        (image, ("forkRuntimeMapping",)),
    )
    for text, names in sites:
        rest = text.replace(lock, "").replace(FENCE_POOL, "")
        if text.count(lock) != len(names) or re.search(r"\.\s*MemMu\b|\bfenceEpoch\b", rest):
            raise RuntimeError("unexpected MemMu or fenceEpoch sites")
        for name in names:
            signature = f"func {name}(m *Module"
            if text.count(signature) != 1:
                raise RuntimeError(f"missing or duplicate {name}")
            body = text.split(signature, 1)[1].partition("\n")[2]
            if not body.lstrip("\n").startswith(lock + "\n"):
                raise RuntimeError(f"unexpected {name} memory prologue")
    if patched:
        if base.count(FENCE_POOL) != 1:
            raise RuntimeError("partial instance fence patch")
        return base, image
    base = base.replace(POOL, FENCE_POOL)
    base = base.replace(OLD_FENCE, NEW_FENCE).replace(LOCK, MARKED_LOCK)
    return base, image.replace(LOCK, MARKED_LOCK)


def main() -> None:
    if len(sys.argv) != 3:
        raise SystemExit("usage: attach_base.py OVERLAY_DIR GENERATED_BASE_DIR")
    overlay, target = Path(sys.argv[1]).resolve(), Path(sys.argv[2]).resolve()
    for src in sorted(overlay.glob("*.go")):
        shutil.copy2(src, target / src.name)

    base_go = target / "base.go"
    text = base_go.read_text()
    anchor = "func (w *WasiStubs) releaseRecordLocksLocked(op *wasiOpen) {"
    if text.count(anchor) != 1:
        raise RuntimeError("unexpected generated record-lock release path in base.go")
    hook = """
\tif file, ok := op.f.(*blockMemFile); ok {
\t\tfile.fsys.mu.Lock()
\t\tdelete(file.node.recordOwners, w)
\t\tfile.fsys.mu.Unlock()
\t\treturn
\t}"""
    if hook.strip() not in text:
        text = text.replace(anchor, anchor + hook, 1)

    poll_anchor = """\t\tif op.listener != nil && streamPolled(op.listener) {

\t\t\taddHost(i, probeKey{op: op}, op.listener, hostWantInput)
\t\t\tcontinue
\t\t}"""
    if text.count(poll_anchor) != 1:
        raise RuntimeError("unexpected generated Poll_oneoff listener path in base.go")
    poll_hook = """
\t\tif ws, ok := op.listener.(waitSource); ok {
\t\t\taddEntry(i, probeKey{op: op}, hostWaitFD{source: ws})
\t\t\tcontinue
\t\t}"""
    if poll_hook.strip() not in text:
        text = text.replace(poll_anchor, poll_anchor + poll_hook, 1)

    wait_before = """\tunpark := func() {
\t\tm.Threads.parkMu.Lock()
\t\tdefer m.Threads.parkMu.Unlock()
\t\twaiters := m.Threads.parked[ea]
\t\tfor i, c := range waiters {
\t\t\tif c == ch {
\t\t\t\tm.Threads.parked[ea] = append(waiters[:i], waiters[i+1:]...)
\t\t\t\tbreak
\t\t\t}
\t\t}
\t\tif len(m.Threads.parked[ea]) == 0 {
\t\t\tdelete(m.Threads.parked, ea)
\t\t}
\t}"""
    wait_after = """\tunpark := func() bool {
\t\tm.Threads.parkMu.Lock()
\t\tdefer m.Threads.parkMu.Unlock()
\t\twaiters := m.Threads.parked[ea]
\t\tremoved := false
\t\tfor i, c := range waiters {
\t\t\tif c == ch {
\t\t\t\tm.Threads.parked[ea] = append(waiters[:i], waiters[i+1:]...)
\t\t\t\tremoved = true
\t\t\t\tbreak
\t\t\t}
\t\t}
\t\tif len(m.Threads.parked[ea]) == 0 {
\t\t\tdelete(m.Threads.parked, ea)
\t\t}
\t\treturn removed
\t}"""
    if wait_after not in text:
        if text.count(wait_before) != 1:
            raise RuntimeError("unexpected generated AtomicWait unpark path in base.go")
        text = text.replace(wait_before, wait_after, 1)

    select_before = """\tcase <-timer.C:
\t\tunpark()
\t\treturn 2"""
    select_after = """\tcase <-timer.C:
\t\tif !unpark() {
\t\t\tm.Threads.endIfStopped()
\t\t\treturn 0
\t\t}
\t\treturn 2"""
    if select_after not in text:
        if text.count(select_before) != 1:
            raise RuntimeError("unexpected generated AtomicWait timer select path in base.go")
        text = text.replace(select_before, select_after, 1)

    pool_before = """type ThreadPool struct {
\tnextTID atomic.Int32
\twg      sync.WaitGroup"""
    pool_after = POOL
    if pool_after not in text:
        if text.count(pool_before) != 1:
            raise RuntimeError("unexpected generated ThreadPool struct in base.go")
        text = text.replace(pool_before, pool_after, 1)

    trap_before = """\t\t\t\tm.Threads.trapMu.Lock()
\t\t\t\tif m.Threads.trap == nil {
\t\t\t\t\tm.Threads.trap = r
\t\t\t\t}
\t\t\t\tm.Threads.trapMu.Unlock()
\t\t\t}"""
    trap_after = """\t\t\t\tm.Threads.trapMu.Lock()
\t\t\t\tif m.Threads.trap == nil {
\t\t\t\t\tm.Threads.trap = r
\t\t\t\t}
\t\t\t\tm.Threads.trapMu.Unlock()
\t\t\t\tif w, ok := m.Wasi_snapshot_preview1.(*WasiStubs); ok {
\t\t\t\t\tw.Terminate(m)
\t\t\t\t} else {
\t\t\t\t\tm.Threads.stop(r)
\t\t\t\t}
\t\t\t}"""
    if trap_after not in text:
        if text.count(trap_before) != 1:
            raise RuntimeError("unexpected generated ThreadLaunch trap handler in base.go")
        text = text.replace(trap_before, trap_after, 1)

    exc_before = """\t\tbody(child, tid)
\t}()"""
    exc_after = """\t\tbody(child, tid)
\t\tif child.ExcPending != 0 {
\t\t\tpanic(fmt.Sprintf("wasi thread %d exited with uncaught wasm exception (tag=%d, val=%#x)", tid, child.ExcTag, child.ExcVals[0]))
\t\t}
\t}()"""
    if exc_after not in text:
        if text.count(exc_before) != 1:
            raise RuntimeError("unexpected generated ThreadLaunch body call in base.go")
        text = text.replace(exc_before, exc_after, 1)

    cached_field_before = "\tM                      unsafe.Pointer\n"
    cached_field_after = (
        "\tM                      unsafe.Pointer\n"
        "\tCachedMemSize          uint64\n"
    )
    if cached_field_after not in text:
        if text.count(cached_field_before) != 1:
            raise RuntimeError("unexpected generated Module.M field in base.go")
        text = text.replace(cached_field_before, cached_field_after, 1)

    grow_before = """func MemoryGrow(m *Module, n int32) int32 {

	m.MemMu.Lock()
	defer m.MemMu.Unlock()
	cur := m.MemSize.Load()
	prev := int32(cur >> 16)
	if n == 0 {
		return prev
	}
	if n < 0 {
		return -1
	}
	want := cur + uint64(n)*65536
	if want > m.MaxMem {
		return -1
	}
	if want > WasmMemHardCap() {
		return -1
	}
	if m.MemShared {

		if want > uint64(len(m.Memory)) {
			return -1
		}
		if m.PrepareMemoryGrow != nil && m.PrepareMemoryGrow(cur, want) != nil {
			return -1
		}
		m.MemSize.Store(want)
		return prev
	}
	if m.MemReserve != nil && want <= uint64(len(m.MemReserve)) {

		if err := commitLinearMemory(m.MemReserve, cur, want); err != nil {

			println("wasm2go: memory.grow:", err.Error())
			return -1
		}
		m.Memory = m.MemReserve[:want:want]
		m.MemSize.Store(want)
		return prev
	}
	if want <= uint64(cap(m.Memory)) {

		m.Memory = m.Memory[:want]
		m.MemSize.Store(want)
		return prev
	}

	newCap := uint64(cap(m.Memory)) * 2
	if newCap < want {
		newCap = want
	}
	newCap = min(newCap, m.MaxMem, WasmMemHardCap())

	grown, err := AdoptLinearMemory(m, want, newCap)
	if err != nil {

		println("wasm2go: memory.grow:", err.Error())
		return -1
	}
	copy(grown, m.Memory)
	m.Memory = grown
	m.MemSize.Store(want)

	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	return prev
}
"""
    # Refresh the local cache on all four successful growth paths.
    grow_after = re.sub(
        r"(?m)^([ \t]*)m[.]MemSize[.]Store[(]want[)]$",
        r"\g<0>\n\1m.CachedMemSize = want",
        grow_before,
    )
    if grow_after not in text:
        if text.count(grow_before) != 1:
            raise RuntimeError("unexpected generated MemoryGrow MemSize.Store path in base.go")
        text = text.replace(grow_before, grow_after, 1)

    if text.count("m.MemSize.Store(0)") != 1 or text.count(".MemSize.Store(") != 5:
        raise RuntimeError("unexpected generated MemSize stores")
    text = text.replace("m.MemSize.Store(0)", "m.MemSize.Store(0)\n\tm.CachedMemSize = 0")
    ea_before = """//go:noinline
func MemoryEA(m *Module, addr, offset, size uint64) uint64 {
\tif !MemoryInBounds(m, addr, offset, size) {
\t\tpanic("wasm: memory access out of bounds")
\t}
\treturn addr + offset
}"""
    ea_after = """// memoryEASlow refreshes this goroutine's monotonic CachedMemSize from the
// shared atomic MemSize and traps if the access is genuinely out of bounds.
//
//go:noinline
func memoryEASlow(m *Module, addr, offset, size uint64) {
\tbound := m.MemSize.Load()
\tm.CachedMemSize = bound
\tif addr <= bound && offset <= bound-addr && size <= bound-addr-offset {
\t\treturn
\t}
\tpanic("wasm: memory access out of bounds")
}

// MemoryEA checks a Wasm32 linear-memory effective address against this
// goroutine's private monotonic CachedMemSize before falling back to
// memoryEASlow. Its Go inline cost is intentionally slightly above the default
// budget (80) so cold call sites stay out-of-line (preventing .gopclntab bloat).
func MemoryEA(m *Module, addr, offset, size uint64) uint64 {
\tif addr+offset+size > m.CachedMemSize || addr|offset|size > 0xffffffff {
\t\tmemoryEASlow(m, addr, offset, size)
\t}
\treturn addr + offset
}

// memoryEA32Slow refreshes this goroutine's monotonic CachedMemSize from the
// shared atomic MemSize and traps if end exceeds the logical memory bound.
//
//go:noinline
func memoryEA32Slow(m *Module, end uint64) {
\tb := m.MemSize.Load()
\tm.CachedMemSize = b
\tif end <= b {
\t\treturn
\t}
\tpanic("wasm: memory access out of bounds")
}

// MemoryEA32 is the inlineable fast-path variant of MemoryEA (Go inline cost
// 77 <= 80) used selectively by hot translated functions (scripts/apply_hot_ea32.py).
// Callers supply a 32-bit Wasm address, a 32-bit static memarg offset, and
// end = offset + accessSize so uint64(addr)+end cannot overflow uint64.
func MemoryEA32(m *Module, addr uint32, offset, end uint64) uint64 {
\tif uint64(addr)+end > m.CachedMemSize {
\t\tmemoryEA32Slow(m, uint64(addr)+end)
\t}
\treturn uint64(addr) + offset
}"""
    if ea_after not in text:
        if text.count(ea_before) != 1:
            raise RuntimeError("unexpected generated MemoryEA in base.go")
        text = text.replace(ea_before, ea_after, 1)

    image_go = target / "sharedimage.go"
    text, image = patch_instance_fence(text, image_go.read_text())
    for src in target.glob("*.go"):
        if src not in (base_go, image_go) and not src.name.endswith("_test.go"):
            if re.search(r"\.\s*MemMu\b", src.read_text()):
                raise RuntimeError(f"unexpected MemMu use in {src.name}")
    base_go.write_text(text)
    image_go.write_text(image)

    # Guard upstream wasix-libc libpreopen.c find_relpath(): it unlocks cwd_lock
    # before writing into and scanning its static global path buffer, causing
    # data races when multiple threads open/stat relative paths concurrently.
    patch_wasix_find_relpath(target.parent)


def patch_wasix_find_relpath(code_dir: Path) -> None:
    sig = re.compile(
        r"^func (Fn\d+)\(m \*base\.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32\) int32 \{",
        re.M,
    )
    guard = (
        "\tif m.Threads != nil {\n"
        "\t\tm.Threads.RelpathMu.Lock()\n"
        "\t\tdefer m.Threads.RelpathMu.Unlock()\n"
        "\t}\n"
    )
    pure_files = sorted(code_dir.glob("p*/p*_pure.go"))
    if not pure_files:
        return
    hits: list[tuple[Path, re.Match[str]]] = []
    for path in pure_files:
        txt = path.read_text()
        for m in sig.finditer(txt):
            end = txt.find("\n}\n", m.start())
            body = txt[m.start():end] if end != -1 else txt[m.start():]
            if (
                "+ -46 {" in body
                and "== 47 {" in body
                and "= h(" in body
                and "base.MemoryEA(m, 0," in body
            ):
                hits.append((path, m))
    if len(hits) != 1:
        raise RuntimeError(f"expected 1 wasix-libc find_relpath match, found {len(hits)}")
    path, match = hits[0]
    txt = path.read_text()
    insert_at = match.end() + 1
    if txt.startswith(guard, insert_at):
        return
    path.write_text(txt[:insert_at] + guard + txt[insert_at:])


if __name__ == "__main__":
    main()
