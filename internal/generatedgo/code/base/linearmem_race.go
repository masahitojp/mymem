//go:build (linux || darwin || windows) && race

package base

import "unsafe"

const (
	raceHeapStart = 0x00c000000000
	raceHeapEnd   = 0x00e000000000
)

func placedMapping(mmap func() ([]byte, error)) ([]byte, error) {
	var kept [][]byte
	defer func() {
		for _, mem := range kept {
			_ = unmapPages(mem)
		}
	}()
	for {
		mem, err := mmap()
		if err != nil {
			return nil, err
		}
		start := uintptr(unsafe.Pointer(unsafe.SliceData(mem)))
		if start >= raceHeapEnd || start+uintptr(len(mem)) <= raceHeapStart {
			return mem, nil
		}
		kept = append(kept, mem)
	}
}
