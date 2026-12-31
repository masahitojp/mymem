//go:build darwin

package base

import (
	"slices"
	"syscall"
	"time"
	"unsafe"
)

func hostTerminal(fd int) bool {
	const (
		deviceType     = 0x4004667a
		deviceTerminal = 3
	)
	var kind int32
	_, err := hostIoctlPointer(fd, deviceType, unsafe.Pointer(&kind))
	return err == nil && kind == deviceTerminal
}

type terminalFlag struct {
	guestMask, guestBits uint32
	hostMask, hostBits   uint64
}

var (
	hostInputFlags = []terminalFlag{
		{0x1, 0x1, 0x1, 0x1},
		{0x2, 0x2, 0x2, 0x2},
		{0x4, 0x4, 0x4, 0x4},
		{0x8, 0x8, 0x8, 0x8},
		{0x10, 0x10, 0x10, 0x10},
		{0x20, 0x20, 0x20, 0x20},
		{0x40, 0x40, 0x40, 0x40},
		{0x80, 0x80, 0x80, 0x80},
		{0x100, 0x100, 0x100, 0x100},
		{0x400, 0x400, 0x200, 0x200},
		{0x800, 0x800, 0x800, 0x800},
		{0x1000, 0x1000, 0x400, 0x400},
		{0x2000, 0x2000, 0x2000, 0x2000},
		{0x4000, 0x4000, 0x4000, 0x4000},
	}
	hostOutputFlags = []terminalFlag{
		{0x1, 0x1, 0x1, 0x1},
		{0x4, 0x4, 0x2, 0x2},
		{0x8, 0x8, 0x10, 0x10},
		{0x10, 0x10, 0x20, 0x20},
		{0x20, 0x20, 0x40, 0x40},
		{0x40, 0x40, 0x80, 0x80},
		{0x80, 0x80, 0x20000, 0x20000},
		{0x100, 0x0, 0x300, 0x0},
		{0x100, 0x100, 0x300, 0x100},
		{0x600, 0x0, 0x3000, 0x0},
		{0x600, 0x200, 0x3000, 0x1000},
		{0x600, 0x400, 0x3000, 0x2000},
		{0x600, 0x600, 0x3000, 0x3000},
		{0x1800, 0x0, 0xc04, 0x0},
		{0x1800, 0x800, 0xc04, 0x400},
		{0x1800, 0x1000, 0xc04, 0x800},
		{0x1800, 0x1800, 0xc04, 0x4},
		{0x2000, 0x2000, 0x8000, 0x8000},
		{0x4000, 0x4000, 0x10000, 0x10000},
		{0x8000, 0x8000, 0x4000, 0x4000},
	}
	hostControlFlags = []terminalFlag{
		{0x30, 0x0, 0x300, 0x0},
		{0x30, 0x10, 0x300, 0x100},
		{0x30, 0x20, 0x300, 0x200},
		{0x30, 0x30, 0x300, 0x300},
		{0x40, 0x40, 0x400, 0x400},
		{0x80, 0x80, 0x800, 0x800},
		{0x100, 0x100, 0x1000, 0x1000},
		{0x200, 0x200, 0x2000, 0x2000},
		{0x400, 0x400, 0x4000, 0x4000},
		{0x800, 0x800, 0x8000, 0x8000},
		{0x80000000, 0x80000000, 0x30000, 0x30000},
	}
	hostLocalFlags = []terminalFlag{
		{0x1, 0x1, 0x80, 0x80},
		{0x2, 0x2, 0x100, 0x100},
		{0x8, 0x8, 0x8, 0x8},
		{0x10, 0x10, 0x2, 0x2},
		{0x20, 0x20, 0x4, 0x4},
		{0x40, 0x40, 0x10, 0x10},
		{0x80, 0x80, 0x80000000, 0x80000000},
		{0x100, 0x100, 0x400000, 0x400000},
		{0x200, 0x200, 0x40, 0x40},
		{0x400, 0x400, 0x20, 0x20},
		{0x800, 0x800, 0x1, 0x1},
		{0x1000, 0x1000, 0x800000, 0x800000},
		{0x4000, 0x4000, 0x20000000, 0x20000000},
		{0x8000, 0x8000, 0x400, 0x400},
		{0x10000, 0x10000, 0x800, 0x800},
	}
)

var hostControlChars = [linuxNCCS]int{8, 9, 3, 5, 0, 17, 16, -1, 12, 13, 10, 1, 6, 15, 4, 14, 2, -1, -1}

const (
	hostVTIME         = 17
	hostVMIN          = 16
	hostVDISABLE byte = 0xff
)

const (
	linuxCBAUD   = 0x100f
	linuxIBSHIFT = 16
	linuxBOTHER  = 0x1000
)

var linuxSpeeds = []struct {
	code  uint32
	speed uint64
}{
	{0x0, 0}, {0x1, 50}, {0x2, 75}, {0x3, 110}, {0x4, 134}, {0x5, 150},
	{0x6, 200}, {0x7, 300}, {0x8, 600}, {0x9, 1200}, {0xa, 1800},
	{0xb, 2400}, {0xc, 4800}, {0xd, 9600}, {0xe, 19200}, {0xf, 38400},
	{0x1001, 57600}, {0x1002, 115200}, {0x1003, 230400}, {0x1004, 460800},
	{0x1005, 500000}, {0x1006, 576000}, {0x1007, 921600},
	{0x1008, 1000000}, {0x1009, 1152000}, {0x100a, 1500000},
	{0x100b, 2000000}, {0x100c, 2500000}, {0x100d, 3000000},
	{0x100e, 3500000}, {0x100f, 4000000},
}

func linuxSpeedCode(speed uint64) uint32 {
	i := slices.IndexFunc(linuxSpeeds, func(s struct {
		code  uint32
		speed uint64
	}) bool {
		return s.speed == speed
	})
	if i < 0 {
		return linuxBOTHER
	}
	return linuxSpeeds[i].code
}

func linuxSpeedOf(code uint32) (uint64, bool) {
	i := slices.IndexFunc(linuxSpeeds, func(s struct {
		code  uint32
		speed uint64
	}) bool {
		return s.code == code
	})
	if i < 0 {
		return 0, false
	}
	return linuxSpeeds[i].speed, true
}

func guestFlags(table []terminalFlag, flags uint64) uint32 {
	var guest uint32
	for _, f := range table {
		if flags&f.hostMask == f.hostBits {
			guest |= f.guestBits
		}
	}
	return guest
}

func hostFlags(table []terminalFlag, flags uint64, guest uint32) uint64 {
	for _, f := range table {
		flags &^= f.hostMask
	}
	for _, f := range table {
		if guest&f.guestMask == f.guestBits {
			flags |= f.hostBits
		}
	}
	return flags
}

func guestTermios(h *syscall.Termios) linuxTermios {
	t := linuxTermios{
		Iflag:  guestFlags(hostInputFlags, h.Iflag),
		Oflag:  guestFlags(hostOutputFlags, h.Oflag),
		Cflag:  guestFlags(hostControlFlags, h.Cflag) | linuxSpeedCode(h.Ospeed),
		Lflag:  guestFlags(hostLocalFlags, h.Lflag),
		Ispeed: uint32(h.Ispeed),
		Ospeed: uint32(h.Ospeed),
	}
	if h.Ispeed != h.Ospeed {
		t.Cflag |= linuxSpeedCode(h.Ispeed) << linuxIBSHIFT
	}
	for guest, host := range hostControlChars {
		if host < 0 {
			continue
		}
		c := h.Cc[host]
		if c == hostVDISABLE && host != hostVTIME && host != hostVMIN {
			c = 0
		}
		t.Cc[guest] = c
	}
	return t
}

func setHostTermios(h *syscall.Termios, t *linuxTermios, exact bool) {
	h.Iflag = hostFlags(hostInputFlags, h.Iflag, t.Iflag)
	h.Oflag = hostFlags(hostOutputFlags, h.Oflag, t.Oflag)
	h.Cflag = hostFlags(hostControlFlags, h.Cflag, t.Cflag)
	h.Lflag = hostFlags(hostLocalFlags, h.Lflag, t.Lflag)
	if speed, ok := linuxSpeedOf(t.Cflag & linuxCBAUD); ok {
		h.Ospeed = speed
	} else if exact {
		h.Ospeed = uint64(t.Ospeed)
	}
	if code := t.Cflag >> linuxIBSHIFT & linuxCBAUD; code == 0 {
		h.Ispeed = h.Ospeed
	} else if speed, ok := linuxSpeedOf(code); ok {
		h.Ispeed = speed
	} else if exact {
		h.Ispeed = uint64(t.Ispeed)
	}
	for guest, host := range hostControlChars {
		if host < 0 {
			continue
		}
		c := t.Cc[guest]
		if c == 0 && host != hostVTIME && host != hostVMIN {
			c = hostVDISABLE
		}
		h.Cc[host] = c
	}
}

func hostTerminalIoctl(fd int, request uint32, arg *terminalArg) (int, error) {
	switch request {
	case linuxTCGETS, linuxTCGETS2:
		var h syscall.Termios
		if _, err := hostIoctlPointer(fd, syscall.TIOCGETA, unsafe.Pointer(&h)); err != nil {
			return 0, err
		}
		arg.termios = guestTermios(&h)
		return 0, nil
	case linuxTCSETS, linuxTCSETS2:
		return hostTerminalSettings(fd, syscall.TIOCSETA, arg)
	case linuxTCSETSW, linuxTCSETSW2:
		return hostTerminalSettings(fd, syscall.TIOCSETAW, arg)
	case linuxTCSETSF, linuxTCSETSF2:
		return hostTerminalSettings(fd, syscall.TIOCSETAF, arg)
	case linuxTCSBRK:
		return 0, hostTerminalBreak(fd, arg.value)
	case linuxTCXONC:
		return 0, hostTerminalFlow(fd, arg.value)
	case linuxTCFLSH:
		return 0, hostTerminalFlush(fd, arg.value)
	case linuxTIOCEXCL:
		return hostIoctlValue(fd, syscall.TIOCEXCL, 0)
	case linuxTIOCNXCL:
		return hostIoctlValue(fd, syscall.TIOCNXCL, 0)
	case linuxTIOCOUTQ:
		return hostIoctlPointer(fd, syscall.TIOCOUTQ, unsafe.Pointer(&arg.value))
	case linuxTIOCGPGRP:
		return hostIoctlPointer(fd, syscall.TIOCGPGRP, unsafe.Pointer(&arg.value))
	case linuxTIOCGSID:
		return 0, hostTerminalSession(fd, &arg.value)
	case linuxTIOCGWINSZ:

		return hostIoctlPointer(fd, syscall.TIOCGWINSZ, unsafe.Pointer(&arg.winsize))
	case linuxTIOCSWINSZ:
		return hostIoctlPointer(fd, syscall.TIOCSWINSZ, unsafe.Pointer(&arg.winsize))
	case darwinTIOCPTYGRANT, darwinTIOCPTYUNLK:
		return hostIoctlValue(fd, request, 0)
	case darwinTIOCPTYGNAME:
		return hostIoctlPointer(fd, request, unsafe.Pointer(&arg.name))
	}

	return 0, syscall.ENOTTY
}

func hostTerminalSettings(fd int, set uint32, arg *terminalArg) (int, error) {
	var h syscall.Termios
	if _, err := hostIoctlPointer(fd, syscall.TIOCGETA, unsafe.Pointer(&h)); err != nil {
		return 0, err
	}
	setHostTermios(&h, &arg.termios, arg.what == terminalTakesTermios2)
	return hostIoctlPointer(fd, set, unsafe.Pointer(&h))
}

func hostTerminalFlush(fd int, queue int32) error {
	const read, write = 0x1, 0x2
	var which int32
	switch queue {
	case 0:
		which = read
	case 1:
		which = write
	case 2:
		which = read | write
	default:
		return syscall.EINVAL
	}
	_, err := hostIoctlPointer(fd, syscall.TIOCFLUSH, unsafe.Pointer(&which))
	return err
}

func hostTerminalBreak(fd int, duration int32) error {
	if duration != 0 {
		_, err := hostIoctlValue(fd, syscall.TIOCDRAIN, 0)
		return err
	}
	if _, err := hostIoctlValue(fd, syscall.TIOCSBRK, 0); err != nil {
		return err
	}
	time.Sleep(400 * time.Millisecond)
	_, err := hostIoctlValue(fd, syscall.TIOCCBRK, 0)
	return err
}

func hostTerminalFlow(fd int, action int32) error {
	switch action {
	case 0:
		_, err := hostIoctlValue(fd, syscall.TIOCSTOP, 0)
		return err
	case 1:
		_, err := hostIoctlValue(fd, syscall.TIOCSTART, 0)
		return err
	case 2, 3:
		var h syscall.Termios
		if _, err := hostIoctlPointer(fd, syscall.TIOCGETA, unsafe.Pointer(&h)); err != nil {
			return err
		}
		c := h.Cc[syscall.VSTOP]
		if action == 3 {
			c = h.Cc[syscall.VSTART]
		}
		if c == hostVDISABLE {
			return nil
		}
		for {
			_, err := syscall.Write(fd, []byte{c})
			if err != syscall.EINTR {
				return err
			}
		}
	}
	return syscall.EINVAL
}

func hostTerminalSession(fd int, sid *int32) error {
	var pgrp int32
	if _, err := hostIoctlPointer(fd, syscall.TIOCGPGRP, unsafe.Pointer(&pgrp)); err != nil {
		return err
	}
	s, err := syscall.Getsid(0)
	*sid = int32(s)
	return err
}
