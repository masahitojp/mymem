package base

import (
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func newFenceModule() *Module {
	m := newTestMemModule(1, 65)
	m.Threads = &ThreadPool{}
	return m
}

func TestAtomicFenceMemoryExclusion(t *testing.T) {
	m := newFenceModule()
	other := newFenceModule()
	if AtomicFence(newTestMemModule(1, 1)) != 0 {
		t.Fatal("nil pool")
	}
	for _, op := range []string{"access", "grow", "failure"} {
		entered, release := make(chan struct{}), make(chan struct{})
		done, passed := make(chan struct{}), make(chan struct{})
		unblock := sync.OnceFunc(func() { close(release) })
		t.Cleanup(unblock)
		block := func() { close(entered); <-release }
		m.PrepareMemoryGrow = func(a, b uint64) error {
			block()
			if op == "failure" {
				return errors.New("inject")
			}
			m.Memory[a] = 21
			return nil
		}
		child := *m
		go func() {
			defer close(done)
			if op == "access" {
				AccessMemory(m, func(b []byte) { block(); b[3] = 17 })
			} else {
				n := MemoryGrow(m, 1)
				if (op == "grow" && n != 1) || (op == "failure" && n != -1) {
					t.Error(n)
				}
			}
		}()
		<-entered
		// Observe the first RMW before checking the slow path.
		odd := m.Threads.fenceEpoch.Load()
		if odd&1 != 1 {
			t.Fatal(op, odd)
		}
		go func() { AtomicFence(&child); close(passed) }()
		deadline := time.Now().Add(3 * time.Second)
		for m.Threads.fenceEpoch.Load() == odd {
			if time.Now().After(deadline) {
				t.Fatal("fence not entered")
			}
			runtime.Gosched()
		}
		if AtomicFence(other) != 0 {
			t.Fatal("other")
		}
		select {
		case <-passed:
			t.Fatal("crossed memory critical section")
		default:
		}
		unblock()
		<-passed
		if m.Memory[3] != 17 || op != "access" && (m.Memory[65536] != 21 || MemBound(m) != 131072) {
			t.Fatal(op)
		}
		<-done
		if m.Threads.fenceEpoch.Load() != odd+5 {
			t.Fatalf("%s: expected both fence operations and memory exit", op)
		}
	}
	func() { defer func() { recover() }(); AccessMemory(m, func([]byte) { panic("injected") }) }()
	if m.Threads.fenceEpoch.Load()&1 != 0 {
		t.Fatal("panic left memory epoch odd")
	}
	AtomicFence(m)
	m.Threads.fenceEpoch.Store(^uint64(1))
	AtomicFence(m)
	if m.Threads.fenceEpoch.Load() != 0 {
		t.Fatal("wrap")
	}
	if other.Threads.fenceEpoch.Load() != 6 {
		t.Fatal("unrelated instance advanced its fence counter")
	}
}

func TestAtomicFenceConcurrentGrowth(t *testing.T) {
	m := newFenceModule()
	m.PrepareMemoryGrow = func(a, b uint64) error { m.Memory[a] = byte(a >> 16); return nil }
	start := make(chan struct{})
	for i := 0; i < 8; i++ {
		if ThreadLaunch(m, func(c *Module, tid int32) {
			<-start
			if c.Threads != m.Threads || c.MemMu != m.MemMu {
				panic("not shared")
			}
			for j := 0; j < 8; j++ {
				if MemoryGrow(c, 1) < 1 {
					panic("grow")
				}
				for k := 0; k < 100; k++ {
					AtomicFence(c)
					AtomicRmwAdd32At(c, 0, 1)
				}
				n := MemBound(c)
				if c.Memory[n-65536] != byte(n>>16-1) {
					panic("visibility")
				}
			}
		}) <= 0 {
			t.Fatal("spawn")
		}
	}
	close(start)
	if x := m.Threads.WaitThreads(); x != nil {
		t.Fatal(x)
	}
	if MemBound(m) != 65<<16 || atomic.LoadUint32(AtomicPtr32At(m, 0)) != 6400 || MemoryGrow(m, 1) != -1 {
		t.Fatal("size/count")
	}
	if m.Threads.fenceEpoch.Load()&1 != 0 {
		t.Fatal("memory epoch stayed odd after growth")
	}
}

// These litmus tests exercise data publication alongside the fence. The
// exclusion test above checks the fence protocol itself.
func TestAtomicFencePublication(t *testing.T) {
	m := newFenceModule()
	ForceContendedAtomics(m)
	c := *m
	var ack atomic.Int32
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := int32(1); i <= 20000; i++ {
			for ack.Load() != i-1 {
				runtime.Gosched()
			}
			m.Memory[20] = byte(i)
			AtomicFence(m)
			AtomicRmwXchg32At(m, 0, i)
		}
	}()
	for i := int32(1); i <= 20000; i++ {
		for atomic.LoadUint32(AtomicPtr32At(&c, 0)) != uint32(i) {
			runtime.Gosched()
		}
		AtomicFence(&c)
		if c.Memory[20] != byte(i) {
			t.Fatal(i)
		}
		ack.Store(i)
	}
	<-done
}

func TestAtomicFenceStoreBuffering(t *testing.T) {
	m := newFenceModule()
	ForceContendedAtomics(m)
	var x, y atomic.Uint32
	var wg sync.WaitGroup
	for i := 0; i < 3000; i++ {
		x.Store(0)
		y.Store(0)
		var a, b uint32
		wg.Add(2)
		go func() { defer wg.Done(); x.Store(1); AtomicFence(m); a = y.Load() }()
		go func() { defer wg.Done(); y.Store(1); AtomicFence(m); b = x.Load() }()
		wg.Wait()
		if a == 0 && b == 0 {
			t.Fatal(i)
		}
	}
}

func TestAtomicFenceEarlyReturns(t *testing.T) {
	m := newFenceModule()
	for _, n := range []int32{0, -1, 65} {
		before := m.Threads.fenceEpoch.Load()
		expected := int32(-1)
		if n == 0 {
			expected = 1
		}
		if MemoryGrow(m, n) != expected || m.Threads.fenceEpoch.Load() != before+2 || MemBound(m) != 65536 {
			t.Fatal(n)
		}
	}
	before := m.Threads.fenceEpoch.Load()
	mem, size, e := forkRuntimeMapping(m)
	if mem != nil || e != nil || size != 65536 || m.Threads.fenceEpoch.Load() != before+2 {
		t.Fatalf("missing mapping: %d %d %v", len(mem), size, e)
	}
	if !m.MemMu.TryLock() {
		t.Fatal("lost unlock")
	}
	m.MemMu.Unlock()
}
