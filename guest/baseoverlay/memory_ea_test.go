package base

import (
	"sync"
	"sync/atomic"
	"testing"
	"unsafe"
)

func newTestMemModule(initialPages, maxPages int) *Module {
	initial := uint64(initialPages) * 65536
	ceiling := uint64(maxPages) * 65536
	mem := make([]byte, ceiling)
	ms := &atomic.Uint64{}
	ms.Store(initial)
	return &Module{
		Memory:    mem,
		MaxMem:    ceiling,
		M:         unsafe.Pointer(unsafe.SliceData(mem)),
		MemMu:     &sync.Mutex{},
		MemSize:   ms,
		MemShared: true,
	}
}

func assertPanicsMemoryOOB(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("expected OOB panic, got nil")
		}
		if s, ok := r.(string); !ok || s != "wasm: memory access out of bounds" {
			t.Fatalf("unexpected panic value: %#v", r)
		}
	}()
	fn()
}

func TestMemoryEACachedBoundAndTraps(t *testing.T) {
	m := newTestMemModule(2, 8) // 128 KiB logical, 512 KiB backing
	bound := uint64(2 * 65536)

	if m.CachedMemSize != 0 {
		t.Fatalf("expected initial CachedMemSize=0, got %d", m.CachedMemSize)
	}

	// First call populates CachedMemSize via memoryEASlow.
	if got := MemoryEA(m, 0, 16, 4); got != 16 {
		t.Fatalf("MemoryEA(0,16,4)=%d, want 16", got)
	}
	if m.CachedMemSize != bound {
		t.Fatalf("expected CachedMemSize=%d after first access, got %d", bound, m.CachedMemSize)
	}

	// Exact boundary passes; bound+1 traps even though backing memory is larger.
	if got := MemoryEA(m, bound-8, 0, 8); got != bound-8 {
		t.Fatalf("MemoryEA(bound-8,0,8)=%d, want %d", got, bound-8)
	}
	if got := MemoryEA(m, bound, 0, 0); got != bound {
		t.Fatalf("MemoryEA(bound,0,0)=%d, want %d", got, bound)
	}
	assertPanicsMemoryOOB(t, func() { _ = MemoryEA(m, bound-7, 0, 8) })
	assertPanicsMemoryOOB(t, func() { _ = MemoryEA(m, bound, 0, 1) })

	// uint64 overflow edge cases must all trap.
	assertPanicsMemoryOOB(t, func() { _ = MemoryEA(m, ^uint64(0), 1, 1) })
	assertPanicsMemoryOOB(t, func() { _ = MemoryEA(m, 1, ^uint64(0), 1) })
	assertPanicsMemoryOOB(t, func() { _ = MemoryEA(m, 1, 0, ^uint64(0)) })
	assertPanicsMemoryOOB(t, func() { _ = MemoryEA(m, 1<<32, 0, 1) })

	// Growth refreshes CachedMemSize on the growing goroutine.
	if prev := MemoryGrow(m, 2); prev != 2 {
		t.Fatalf("MemoryGrow(2)=%d, want 2", prev)
	}
	newBound := uint64(4 * 65536)
	if m.CachedMemSize != newBound {
		t.Fatalf("expected CachedMemSize=%d after grow, got %d", newBound, m.CachedMemSize)
	}
	if got := MemoryEA(m, newBound-4, 0, 4); got != newBound-4 {
		t.Fatalf("MemoryEA after grow = %d, want %d", got, newBound-4)
	}
}

func TestMemoryEAConcurrentGrowRaceFree(t *testing.T) {
	parent := newTestMemModule(1, 32)
	// Warm parent cache before spawning worker module copies (matching ThreadLaunch).
	if got := MemoryEA(parent, 0, 0, 4); got != 0 {
		t.Fatalf("unexpected ea: %d", got)
	}

	const workers = 4
	const steps = 16
	var grown atomic.Int32
	grown.Store(1)

	var wg sync.WaitGroup
	for range workers {
		child := new(Module)
		*child = *parent
		wg.Add(1)
		go func(m *Module) {
			defer wg.Done()
			for target := int32(1); target <= steps; {
				cur := grown.Load()
				if cur < target {
					continue
				}
				// Access last 8 bytes of the newly published page; forces slow-path refresh.
				addr := uint64(cur)*65536 - 8
				if got := MemoryEA(m, addr, 0, 8); got != addr {
					t.Errorf("MemoryEA(%d)=%d, want %d", addr, got, addr)
					return
				}
				target = cur + 1
			}
		}(child)
	}

	for p := int32(2); p <= steps; p++ {
		if prev := MemoryGrow(parent, 1); prev != p-1 {
			t.Fatalf("MemoryGrow step %d returned %d", p, prev)
		}
		grown.Store(p)
	}
	wg.Wait()
}

func TestMemoryEA32CachedBoundAndTraps(t *testing.T) {
	m := newTestMemModule(2, 8) // 128 KiB logical, 512 KiB backing
	bound := uint32(2 * 65536)

	if m.CachedMemSize != 0 {
		t.Fatalf("expected initial CachedMemSize=0, got %d", m.CachedMemSize)
	}

	// First call populates CachedMemSize via memoryEA32Slow.
	if got := MemoryEA32(m, 0, 16, 20); got != 16 {
		t.Fatalf("MemoryEA32(0,16,20)=%d, want 16", got)
	}
	if m.CachedMemSize != uint64(bound) {
		t.Fatalf("expected CachedMemSize=%d after first access, got %d", bound, m.CachedMemSize)
	}

	// Exact boundary passes; bound+1 traps even though backing memory is larger.
	if got := MemoryEA32(m, bound-8, 0, 8); got != uint64(bound-8) {
		t.Fatalf("MemoryEA32(bound-8,0,8)=%d, want %d", got, bound-8)
	}
	if got := MemoryEA32(m, bound, 0, 0); got != uint64(bound) {
		t.Fatalf("MemoryEA32(bound,0,0)=%d, want %d", got, bound)
	}
	assertPanicsMemoryOOB(t, func() { _ = MemoryEA32(m, bound-7, 0, 8) })
	assertPanicsMemoryOOB(t, func() { _ = MemoryEA32(m, bound, 0, 1) })

	// High 32-bit addr + high 32-bit static offset + 8-byte access must not wrap and must trap.
	assertPanicsMemoryOOB(t, func() { _ = MemoryEA32(m, ^uint32(0), 0xffffffff, uint64(0xffffffff)+8) })
	assertPanicsMemoryOOB(t, func() { _ = MemoryEA32(m, ^uint32(0), 0, 1) })

	// Growth refreshes CachedMemSize on the growing goroutine.
	if prev := MemoryGrow(m, 2); prev != 2 {
		t.Fatalf("MemoryGrow(2)=%d, want 2", prev)
	}
	newBound := uint32(4 * 65536)
	if m.CachedMemSize != uint64(newBound) {
		t.Fatalf("expected CachedMemSize=%d after grow, got %d", newBound, m.CachedMemSize)
	}
	if got := MemoryEA32(m, newBound-4, 0, 4); got != uint64(newBound-4) {
		t.Fatalf("MemoryEA32 after grow = %d, want %d", got, newBound-4)
	}
}

func TestMemoryEA32ConcurrentGrowRaceFree(t *testing.T) {
	parent := newTestMemModule(1, 32)
	if got := MemoryEA32(parent, 0, 0, 4); got != 0 {
		t.Fatalf("unexpected ea: %d", got)
	}

	const workers = 4
	const steps = 16
	var grown atomic.Int32
	grown.Store(1)

	var wg sync.WaitGroup
	for range workers {
		child := new(Module)
		*child = *parent
		wg.Add(1)
		go func(m *Module) {
			defer wg.Done()
			for target := int32(1); target <= steps; {
				cur := grown.Load()
				if cur < target {
					continue
				}
				addr := uint32(cur)*65536 - 8
				if got := MemoryEA32(m, addr, 0, 8); got != uint64(addr) {
					t.Errorf("MemoryEA32(%d)=%d, want %d", addr, got, addr)
					return
				}
				target = cur + 1
			}
		}(child)
	}

	for p := int32(2); p <= steps; p++ {
		if prev := MemoryGrow(parent, 1); prev != p-1 {
			t.Fatalf("MemoryGrow step %d returned %d", p, prev)
		}
		grown.Store(p)
	}
	wg.Wait()
}
