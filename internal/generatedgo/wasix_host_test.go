package generatedgo

import (
	"encoding/binary"
	"math"
	"sync/atomic"
	"testing"
	"unsafe"

	"github.com/masahitojp/mymem/internal/generatedgo/code/base"
)

func newTestWasixHost(t *testing.T) (*wasixHost, *base.Module) {
	t.Helper()
	fsys := base.NewBlockMemFS()
	if err := fsys.WriteFile("probe.txt", []byte("ok"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	wasi := base.NewWASI(base.WASIConfig{
		FS:        entropyFS{fsys},
		NetAccess: func(string) bool { return true },
	})
	t.Cleanup(func() { _ = wasi.CloseDescriptors() })
	h := &wasixHost{
		WasiStubs: wasi,
		fsys:      fsys,
		cwd:       "/",
	}
	mem := make([]byte, 4096)
	sz := &atomic.Uint64{}
	sz.Store(uint64(len(mem)))
	m := &base.Module{
		Memory:                 mem,
		M:                      unsafe.Pointer(unsafe.SliceData(mem)),
		MemSize:                sz,
		MemShared:              true,
		Wasi_snapshot_preview1: wasi,
		Threads:                &base.ThreadPool{},
	}
	return h, m
}

func TestWasixHostFDFlagsLifecycleAndSockets(t *testing.T) {
	h, m := newTestWasixHost(t)

	const (
		pathPtr    = 64
		fdOutPtr   = 128
		dupOutPtr  = 136
		flagsPtr   = 144
		sockOutPtr = 152
	)
	copy(m.Memory[pathPtr:], "probe.txt")
	pathLen := int32(len("probe.txt"))

	// Open with CLOEXEC=1 via Path_open2.
	if errno := h.Path_open2(m, 3, 0, pathPtr, pathLen, 0, ^int64(0), ^int64(0), 0, 1, fdOutPtr); errno != 0 {
		t.Fatalf("Path_open2(CLOEXEC=1) errno = %d, want 0", errno)
	}
	fd := int32(binary.LittleEndian.Uint32(m.Memory[fdOutPtr:]))

	if errno := h.Fd_fdflags_get(m, fd, flagsPtr); errno != 0 {
		t.Fatalf("Fd_fdflags_get(open fd) errno = %d, want 0", errno)
	}
	if got := binary.LittleEndian.Uint16(m.Memory[flagsPtr:]); got != 1 {
		t.Fatalf("Fd_fdflags_get(open fd) = %d, want 1", got)
	}

	// Fd_dup must start with CLOEXEC=0 even when source has CLOEXEC=1.
	if errno := h.Fd_dup(m, fd, dupOutPtr); errno != 0 {
		t.Fatalf("Fd_dup errno = %d, want 0", errno)
	}
	dupFD := int32(binary.LittleEndian.Uint32(m.Memory[dupOutPtr:]))
	if errno := h.Fd_fdflags_get(m, dupFD, flagsPtr); errno != 0 {
		t.Fatalf("Fd_fdflags_get(dupFD) errno = %d, want 0", errno)
	}
	if got := binary.LittleEndian.Uint16(m.Memory[flagsPtr:]); got != 0 {
		t.Fatalf("Fd_fdflags_get(dupFD) = %d, want 0", got)
	}

	// Closing fd via WasiStubs.Fd_close must clear CLOEXEC state and return EBADF (8).
	if errno := h.WasiStubs.Fd_close(m, fd); errno != 0 {
		t.Fatalf("Fd_close errno = %d, want 0", errno)
	}
	if errno := h.Fd_fdflags_get(m, fd, flagsPtr); errno != 8 {
		t.Fatalf("Fd_fdflags_get(closed fd) errno = %d, want 8 (EBADF)", errno)
	}

	// Reopening with CLOEXEC=0 (which may reuse fd) must never inherit stale CLOEXEC=1.
	if errno := h.Path_open2(m, 3, 0, pathPtr, pathLen, 0, ^int64(0), ^int64(0), 0, 0, fdOutPtr); errno != 0 {
		t.Fatalf("Path_open2(CLOEXEC=0) errno = %d, want 0", errno)
	}
	reusedFD := int32(binary.LittleEndian.Uint32(m.Memory[fdOutPtr:]))
	if errno := h.Fd_fdflags_get(m, reusedFD, flagsPtr); errno != 0 {
		t.Fatalf("Fd_fdflags_get(reusedFD) errno = %d, want 0", errno)
	}
	if got := binary.LittleEndian.Uint16(m.Memory[flagsPtr:]); got != 0 {
		t.Fatalf("Fd_fdflags_get(reusedFD) = %d, want 0", got)
	}

	// Socket FDs opened via Sock_open must support Fd_fdflags_get and Fd_fdflags_set.
	if errno := h.Sock_open(m, 1, 1, 0, sockOutPtr); errno != 0 {
		t.Fatalf("Sock_open errno = %d, want 0", errno)
	}
	sockFD := int32(binary.LittleEndian.Uint32(m.Memory[sockOutPtr:]))
	if errno := h.Fd_fdflags_get(m, sockFD, flagsPtr); errno != 0 {
		t.Fatalf("Fd_fdflags_get(sockFD) errno = %d, want 0", errno)
	}
	if got := binary.LittleEndian.Uint16(m.Memory[flagsPtr:]); got != 0 {
		t.Fatalf("Fd_fdflags_get(sockFD initial) = %d, want 0", got)
	}
	if errno := h.Fd_fdflags_set(m, sockFD, 1); errno != 0 {
		t.Fatalf("Fd_fdflags_set(sockFD, 1) errno = %d, want 0", errno)
	}
	if errno := h.Fd_fdflags_get(m, sockFD, flagsPtr); errno != 0 || binary.LittleEndian.Uint16(m.Memory[flagsPtr:]) != 1 {
		t.Fatalf("Fd_fdflags_get(sockFD after set 1) errno=%d val=%d, want 0, 1", errno, binary.LittleEndian.Uint16(m.Memory[flagsPtr:]))
	}
	if errno := h.Fd_fdflags_set(m, sockFD, 0); errno != 0 {
		t.Fatalf("Fd_fdflags_set(sockFD, 0) errno = %d, want 0", errno)
	}
	if errno := h.Fd_fdflags_get(m, sockFD, flagsPtr); errno != 0 || binary.LittleEndian.Uint16(m.Memory[flagsPtr:]) != 0 {
		t.Fatalf("Fd_fdflags_get(sockFD after set 0) errno=%d val=%d, want 0, 0", errno, binary.LittleEndian.Uint16(m.Memory[flagsPtr:]))
	}
}

func TestWasixHostNoPanicOnUnsupportedFlagsDup2AndFutexOverflow(t *testing.T) {
	h, m := newTestWasixHost(t)

	// Unsupported Path_open2 extflags must return ENOSYS (52) instead of panicking.
	if errno := h.Path_open2(m, 3, 0, 64, 0, 0, 0, 0, 0, 2, 128); errno != 52 {
		t.Fatalf("Path_open2(extflags=2) errno = %d, want 52 (ENOSYS)", errno)
	}

	// Fd_dup2 must return ENOSYS (52) instead of panicking.
	if errno := h.Fd_dup2(m, 3, 4, 0, 128); errno != 52 {
		t.Fatalf("Fd_dup2 errno = %d, want 52 (ENOSYS)", errno)
	}

	// Futex_wait with ns > math.MaxInt64 must clamp instead of panicking.
	const (
		wordPtr    = 256
		timeoutPtr = 272
		resultPtr  = 304
	)
	binary.LittleEndian.PutUint32(m.Memory[wordPtr:], 42)
	m.Memory[timeoutPtr] = 1 // OptionTimestamp::Some
	binary.LittleEndian.PutUint64(m.Memory[timeoutPtr+8:], math.MaxUint64)
	if errno := h.Futex_wait(m, wordPtr, 99, timeoutPtr, resultPtr); errno != 0 {
		t.Fatalf("Futex_wait(MaxUint64) errno = %d, want 0", errno)
	}
	if got := m.Memory[resultPtr]; got != 1 {
		t.Fatalf("Futex_wait(not-equal) result = %d, want 1", got)
	}
}
