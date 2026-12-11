package base

import (
	"encoding/binary"
	"sync/atomic"
	"testing"
)

func allocationModule() *Module {
	mem := make([]byte, 65536)
	var size atomic.Uint64
	size.Store(uint64(len(mem)))
	return &Module{Memory: mem, MemSize: &size}
}

func openTestFD(t *testing.T, w *WasiStubs, name string, rights int64) int32 {
	t.Helper()
	m := allocationModule()
	copy(m.Memory[16:], name)
	const outPtr = 256
	rc := w.Path_open(m, 3, 0, 16, int32(len(name)), 0, rights, rights, 0, outPtr)
	if rc != 0 {
		t.Fatalf("Path_open(%q) failed: rc=%d", name, rc)
	}
	return int32(binary.LittleEndian.Uint32(m.Memory[outPtr : outPtr+4]))
}
