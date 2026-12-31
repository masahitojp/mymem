//go:build linux

package base

import (
	"syscall"
	"unsafe"
)

const hostGenericTerminal = syscall.TCGETS == linuxTCGETS

func hostTerminal(fd int) bool {
	if !hostGenericTerminal {
		return false
	}
	var settings linuxTermios
	_, err := hostIoctlPointer(fd, linuxTCGETS, unsafe.Pointer(&settings))
	return err == nil
}

func hostTerminalIoctl(fd int, request uint32, arg *terminalArg) (int, error) {
	switch request {
	case darwinTIOCPTYGRANT, darwinTIOCPTYUNLK, darwinTIOCPTYGNAME:
		return 0, syscall.ENOTTY
	}
	switch arg.what {
	case terminalTakesValue:
		return hostIoctlValue(fd, request, uintptr(arg.value))
	case terminalTakesInt:
		return hostIoctlPointer(fd, request, unsafe.Pointer(&arg.value))
	case terminalTakesTermios, terminalTakesTermios2:
		return hostIoctlPointer(fd, request, unsafe.Pointer(&arg.termios))
	case terminalTakesWinsize:
		return hostIoctlPointer(fd, request, unsafe.Pointer(&arg.winsize))
	}
	return hostIoctlValue(fd, request, 0)
}
