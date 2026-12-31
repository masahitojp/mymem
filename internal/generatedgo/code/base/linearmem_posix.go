//go:build linux || darwin

package base

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

func reservePages(length int) ([]byte, error) {
	return syscall.Mmap(-1, 0, length, syscall.PROT_NONE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
}

func openPages(mem []byte) error {
	return syscall.Mprotect(mem, syscall.PROT_READ|syscall.PROT_WRITE)
}

func closePages(mem []byte) error { return syscall.Mprotect(mem, syscall.PROT_NONE) }

func unmapPages(mem []byte) error { return syscall.Munmap(mem) }

func mapLinearMemory(fd, length, flags int) ([]byte, error) {
	if length <= 0 {

		return nil, fmt.Errorf("linear memory of %d bytes cannot be mapped", length)
	}
	if !guardedLinearMemory {
		return recordedMapping(func() ([]byte, error) {
			return syscall.Mmap(fd, 0, length, syscall.PROT_READ|syscall.PROT_WRITE, flags)
		})
	}
	if limit := linearMemoryLimit; uint64(length) > limit {
		length = int(limit)
	}
	size := linearMemoryReserve
	if linearMemoryInstanceLimit {
		size = uint64(length) + linearMemoryGuard
	}
	mem, err := recordedMapping(func() ([]byte, error) {
		return syscall.Mmap(fd, 0, int(size), syscall.PROT_NONE, flags)
	})
	if err != nil {
		return nil, err
	}
	if err := commitLinearMemory(mem, 0, uint64(length)); err != nil {
		return nil, errors.Join(err, unmapLinearMemory(mem))
	}
	return mem[:length:length], nil
}

func zeroLinearPages(b []byte) bool {
	if !guardedLinearMemory {

		return false
	}
	page := uintptr(syscall.Getpagesize())
	start := uintptr(unsafe.Pointer(unsafe.SliceData(b)))
	lo := (start+page-1)&^(page-1) - start
	hi := (start+uintptr(len(b)))&^(page-1) - start
	if hi <= lo {
		return false
	}
	if runtime.GOOS == "linux" {
		if _, _, errno := syscall.Syscall(syscall.SYS_MADVISE, start+lo, hi-lo, syscall.MADV_DONTNEED); errno != 0 {
			return false
		}
	} else {
		_, _, errno := syscall.Syscall6(syscall.SYS_MMAP, start+lo, hi-lo, syscall.PROT_READ|syscall.PROT_WRITE,
			syscall.MAP_PRIVATE|syscall.MAP_ANON|syscall.MAP_FIXED, ^uintptr(0), 0)
		if errno != 0 {
			return false
		}
	}
	clear(b[:lo])
	clear(b[hi:])
	return true
}
