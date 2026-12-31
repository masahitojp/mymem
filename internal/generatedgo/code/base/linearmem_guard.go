//go:build linux || darwin || windows

package base

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"
)

const linearMemoryReserve = linearMemoryLimit + linearMemoryGuard

const guardedLinearMemory = unsafe.Sizeof(uintptr(0)) == 8

func newLinearMemory(minBytes, limit uint64) (mem, reserve []byte, err error) {

	minBytes = min(minBytes, limit)
	reserve, err = recordedMapping(func() ([]byte, error) { return reservePages(int(limit + linearMemoryGuard)) })
	if err != nil {
		return nil, nil, fmt.Errorf("reserving linear memory: %w", err)
	}
	if err := commitLinearMemory(reserve, 0, minBytes); err != nil {
		return nil, nil, errors.Join(err, unmapLinearMemory(reserve))
	}
	return reserve[:minBytes:minBytes], reserve, nil
}

func commitLinearMemory(reserve []byte, from, to uint64) error {
	if from == to {
		return nil
	}
	if err := openPages(reserve[from:to]); err != nil {
		return fmt.Errorf("committing linear memory: %w", err)
	}
	return nil
}

func decommitLinearMemory(reserve []byte, from, to uint64) error {
	if from >= to {
		return nil
	}
	if err := closePages(reserve[from:to]); err != nil {
		return fmt.Errorf("closing linear memory: %w", err)
	}
	return nil
}

var linearMappings = struct {
	sync.Mutex
	length map[uintptr]int
}{length: map[uintptr]int{}}

func recordedMapping(mmap func() ([]byte, error)) ([]byte, error) {
	mem, err := placedMapping(mmap)
	if err != nil {
		return nil, err
	}
	linearMappings.Lock()
	linearMappings.length[uintptr(unsafe.Pointer(unsafe.SliceData(mem)))] = len(mem)
	linearMappings.Unlock()
	return mem, nil
}

func linearMappingReservation(mem []byte) ([]byte, bool) {
	if len(mem) == 0 {
		return nil, false
	}
	base := unsafe.SliceData(mem)
	linearMappings.Lock()
	length, ok := linearMappings.length[uintptr(unsafe.Pointer(base))]
	linearMappings.Unlock()
	if !ok {
		return nil, false
	}
	return unsafe.Slice(base, length), true
}

func releaseLinearMemory(mem []byte) {
	if err := unmapLinearMemory(mem); err != nil {
		panic("wasm2go: " + err.Error())
	}
}

func unmapLinearMemory(mem []byte) error {
	base := unsafe.SliceData(mem)
	linearMappings.Lock()
	length, ok := linearMappings.length[uintptr(unsafe.Pointer(base))]
	delete(linearMappings.length, uintptr(unsafe.Pointer(base)))
	linearMappings.Unlock()
	if !ok {
		return fmt.Errorf("releasing linear memory: %p is not the start of a linear memory mapping", base)
	}
	if err := unmapPages(unsafe.Slice(base, length)); err != nil {
		return fmt.Errorf("releasing linear memory: %w", err)
	}
	return nil
}
