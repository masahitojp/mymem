package base

import (
	"encoding/binary"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestMySQLBlockMemFSDescriptorLocks(t *testing.T) {
	m := allocationModule()
	m.Threads = &ThreadPool{}
	fsys := NewBlockMemFS()
	if err := fsys.WriteFile("redo", []byte("db"), 0600); err != nil {
		t.Fatal(err)
	}
	a, b := NewWASI(WASIConfig{FS: fsys}), NewWASI(WASIConfig{FS: fsys})
	defer a.CloseDescriptors()
	defer b.CloseDescriptors()
	first := openTestFD(t, a, "redo", 2|64)
	second := openTestFD(t, a, "redo", 2|64)
	other := openTestFD(t, b, "redo", 2|64)
	want := func(operation string, got, expected int32) {
		t.Helper()
		if got != expected {
			t.Fatalf("%s: %d, want %d", operation, got, expected)
		}
	}
	want("flock", a.Fd_flock(m, first, 2, 0), 0)
	want("independent open conflicts", a.Fd_flock(m, second, 2, 0), -_wasiEAGAIN)
	want("dup", a.Fd_dup(m, first, 144), 0)
	alias := int32(binary.LittleEndian.Uint32(m.Memory[144:]))
	want("close original", a.Fd_close(m, first), 0)
	want("flock still held through dup", b.Fd_flock(m, other, 2, 0), -_wasiEAGAIN)

	done := make(chan int32, 1)
	go func() { done <- b.Fd_flock(m, other, 2, 1) }()
	deadline := time.Now().Add(2 * time.Second)
	for {
		fsys.mu.Lock()
		waiting := fsys.root.children["redo"].flockChanged != nil
		fsys.mu.Unlock()
		if waiting {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("flock waiter did not reach the filesystem")
		}
		runtime.Gosched()
	}
	want("close last duplicate", a.Fd_close(m, alias), 0)
	select {
	case rc := <-done:
		want("waiting flock", rc, 0)
	case <-time.After(2 * time.Second):
		t.Fatal("flock waiter did not wake")
	}
	want("release flock", b.Fd_flock(m, other, 0, 0), 0)

	want("process record lock", a.Mysql_fd_lock_process(m, second, 2, 0), 0)
	if err := fsys.Rename("redo", "redo-renamed"); err != nil {
		t.Fatal(err)
	}
	reopened := openTestFD(t, a, "redo-renamed", 2|64)
	want("same owner reacquires after rename", a.Mysql_fd_lock_process(m, reopened, 2, 0), 0)
	want("other owner conflicts", b.Mysql_fd_lock_process(m, other, 2, 0), -_wasiEAGAIN)
	unlocked := openTestFD(t, a, "redo-renamed", 2|64)
	want("close a descriptor that never acquired the lock", a.Fd_close(m, unlocked), 0)
	want("other owner acquires after close", b.Mysql_fd_lock_process(m, other, 2, 0), 0)
	if err := b.CloseDescriptors(); err != nil {
		t.Fatal(err)
	}
	want("take record lock after process teardown", a.Mysql_fd_lock_process(m, reopened, 2, 0), 0)
	f, err := fsys.OpenFile("redo-renamed", os.O_RDONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	t.Log("flock close and wakeup, and per-instance record lock close and teardown passed through real WASI descriptor handlers")
}
