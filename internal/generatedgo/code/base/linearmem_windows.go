package base

import (
	"syscall"
	"unsafe"
)

var linearMemoryDLL = syscall.NewLazyDLL("kernel32.dll")

//go:uintptrescapes
func callVirtual(name string, args ...uintptr) (uintptr, error) {
	r, _, err := linearMemoryDLL.NewProc(name).Call(args...)
	if r == 0 {
		return 0, err
	}
	return r, nil
}

func reservePages(length int) ([]byte, error) {
	const reserve, noAccess = 0x2000, 0x01
	addr, err := callVirtual("VirtualAlloc", 0, uintptr(length), reserve, noAccess)
	if err != nil {
		return nil, err
	}

	return unsafe.Slice(*(**byte)(unsafe.Pointer(&addr)), length), nil
}

func openPages(mem []byte) error {
	const commit = 0x1000
	_, err := callVirtual("VirtualAlloc", uintptr(unsafe.Pointer(&mem[0])), uintptr(len(mem)), commit, syscall.PAGE_READWRITE)
	return err
}

func closePages(mem []byte) error {
	const noAccess = 0x01
	var old uint32
	_, err := callVirtual("VirtualProtect", uintptr(unsafe.Pointer(&mem[0])), uintptr(len(mem)), noAccess, uintptr(unsafe.Pointer(&old)))
	return err
}

func unmapPages(mem []byte) error {
	const release = 0x8000
	_, err := callVirtual("VirtualFree", uintptr(unsafe.Pointer(&mem[0])), 0, release)
	return err
}

func zeroLinearPages([]byte) bool { return false }
