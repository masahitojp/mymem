//go:build darwin || (linux && !386 && !arm && !mips && !mipsle && !mips64 && !mips64le && !ppc64 && !ppc64le && !s390x)

package base

import (
	"os"
	"syscall"
	"unsafe"
)

const imageRangesSupported = true

func mapImageRange(f *os.File, mem []byte, off uint64) error {
	addr := uintptr(unsafe.Pointer(unsafe.SliceData(mem)))
	_, _, errno := syscall.Syscall6(syscall.SYS_MMAP, addr, uintptr(len(mem)),
		syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_FIXED|mapNoReserve, f.Fd(), uintptr(off))
	if errno != 0 {
		return errno
	}
	return nil
}
