//go:build linux && !386 && !arm && !mips && !mipsle && !mips64 && !mips64le && !ppc64 && !ppc64le && !s390x

package base

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

const (
	ipcShmRdonly = 0o10000
	ipcShmRemap  = 0o40000
)

const (
	ipcSemSizeAMD64  = 104
	ipcSemNsemsAMD64 = 80
)

func ipcStat(kind IPCKind, id int32) ([]byte, error) {
	size := ipcStructSize(kind)
	if kind == IPCSemaphoreSet && runtime.GOARCH == "amd64" {
		size = ipcSemSizeAMD64
	}
	st := make([]byte, size)
	if _, err := ipcCtl(kind, id, 0, ipcCmdStat, unsafe.Pointer(&st[0]), 0); err != nil {
		return nil, err
	}
	if kind == IPCSemaphoreSet && runtime.GOARCH == "amd64" {

		guest := make([]byte, ipcStructSize(kind))
		copy(guest, st[:56])
		copy(guest[56:64], st[64:72])
		copy(guest[ipcSemNsems:], st[ipcSemNsemsAMD64:ipcSemNsemsAMD64+8])
		st = guest
	}
	return st, nil
}

func ipcHostStruct(kind IPCKind, guest []byte) []byte {
	if kind != IPCSemaphoreSet || runtime.GOARCH != "amd64" {
		return guest
	}
	st := make([]byte, ipcSemSizeAMD64)
	copy(st, guest[:56])
	copy(st[64:72], guest[56:64])
	copy(st[ipcSemNsemsAMD64:], guest[ipcSemNsems:ipcSemNsems+8])
	return st
}

func ipcHostCommand(kind IPCKind, cmd int32) (int32, bool) { return cmd, true }

const ipcMsgrcvUnsupported = 0

func (hostIPC) ShmAttach(id int32, at []byte, flags int32) error {
	if flags&^ipcShmRdonly != 0 {
		return syscall.EINVAL
	}
	st, err := ipcStat(IPCSharedMemory, id)
	if err != nil {
		return err
	}

	pages, ok := ipcShmPages(binary.LittleEndian.Uint64(st[ipcShmSegsz:]), len(at))
	if !ok {
		return syscall.EINVAL
	}
	probe, err := ipcCall(func() (uintptr, uintptr, syscall.Errno) {
		return syscall.Syscall(syscall.SYS_SHMAT, uintptr(id), 0, uintptr(flags))
	})
	if err != nil {
		return err
	}
	maps, readErr := os.ReadFile("/proc/self/maps")
	_, detachErr := ipcCall(func() (uintptr, uintptr, syscall.Errno) {
		return syscall.Syscall(syscall.SYS_SHMDT, probe, 0, 0)
	})
	if err := errors.Join(readErr, detachErr); err != nil {
		return err
	}
	if err := validateShmMapping(maps, probe, pages); err != nil {
		return err
	}
	_, err = ipcCall(func() (uintptr, uintptr, syscall.Errno) {
		return syscall.Syscall(syscall.SYS_SHMAT, uintptr(id), uintptr(unsafe.Pointer(unsafe.SliceData(at))), uintptr(flags|ipcShmRemap))
	})
	return err
}

func validateShmMapping(maps []byte, addr uintptr, length uint64) error {
	for line := range strings.Lines(string(maps)) {
		span, _, _ := strings.Cut(line, " ")
		startText, endText, ok := strings.Cut(span, "-")
		if !ok {
			return fmt.Errorf("wasi: a line of /proc/self/maps without its range: %q", line)
		}
		start, err := strconv.ParseUint(startText, 16, 64)
		if err != nil {
			return err
		}
		if start != uint64(addr) {
			continue
		}
		end, err := strconv.ParseUint(endText, 16, 64)
		if err != nil {
			return err
		}
		if end-start != length {
			return syscall.EINVAL
		}
		return nil
	}
	return fmt.Errorf("wasi: no mapping at %#x in /proc/self/maps", addr)
}

func (hostIPC) ShmDetach(at []byte) error {
	_, _, errno := syscall.Syscall6(syscall.SYS_MMAP, uintptr(unsafe.Pointer(unsafe.SliceData(at))), uintptr(len(at)),
		syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON|syscall.MAP_FIXED, ^uintptr(0), 0)
	if errno != 0 {
		return errno
	}
	return nil
}
