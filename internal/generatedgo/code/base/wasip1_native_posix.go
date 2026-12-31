//go:build darwin || linux

package base

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"net"
	"os"
	"runtime"
	"slices"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

func osFileStat(sys any) (fileStat, bool) {
	st, ok := sys.(*syscall.Stat_t)
	if !ok {
		return fileStat{}, false
	}
	atime, ctime := statTimes(st)
	return fileStat{
		dev:   uint64(st.Dev),
		ino:   uint64(st.Ino),
		nlink: uint64(st.Nlink),
		uid:   st.Uid,
		gid:   st.Gid,
		atime: atime,
		ctime: ctime,

		rdev:    uint64(st.Rdev),
		blksize: uint32(st.Blksize),
		blocks:  uint64(st.Blocks),
	}, true
}

func hostRename(from, to string) error {
	for {
		err := syscall.Rename(from, to)
		if err == syscall.EINTR {
			continue
		}
		if err != nil {
			return &os.LinkError{Op: "rename", Old: from, New: to, Err: err}
		}
		return nil
	}
}

var hostSignals = map[int32]syscall.Signal{
	wasiSIGHUP:    syscall.SIGHUP,
	wasiSIGINT:    syscall.SIGINT,
	wasiSIGQUIT:   syscall.SIGQUIT,
	wasiSIGILL:    syscall.SIGILL,
	wasiSIGTRAP:   syscall.SIGTRAP,
	wasiSIGABRT:   syscall.SIGABRT,
	wasiSIGBUS:    syscall.SIGBUS,
	wasiSIGFPE:    syscall.SIGFPE,
	wasiSIGKILL:   syscall.SIGKILL,
	wasiSIGUSR1:   syscall.SIGUSR1,
	wasiSIGSEGV:   syscall.SIGSEGV,
	wasiSIGUSR2:   syscall.SIGUSR2,
	wasiSIGPIPE:   syscall.SIGPIPE,
	wasiSIGALRM:   syscall.SIGALRM,
	wasiSIGTERM:   syscall.SIGTERM,
	wasiSIGCHLD:   syscall.SIGCHLD,
	wasiSIGCONT:   syscall.SIGCONT,
	wasiSIGSTOP:   syscall.SIGSTOP,
	wasiSIGTSTP:   syscall.SIGTSTP,
	wasiSIGTTIN:   syscall.SIGTTIN,
	wasiSIGTTOU:   syscall.SIGTTOU,
	wasiSIGURG:    syscall.SIGURG,
	wasiSIGXCPU:   syscall.SIGXCPU,
	wasiSIGXFSZ:   syscall.SIGXFSZ,
	wasiSIGVTALRM: syscall.SIGVTALRM,
	wasiSIGPROF:   syscall.SIGPROF,
	wasiSIGWINCH:  syscall.SIGWINCH,
	wasiSIGIO:     syscall.SIGIO,
	wasiSIGSYS:    syscall.SIGSYS,
}

func hostSignalOf(sig int32) (hostSig syscall.Signal, known bool) {
	if sig == 0 {
		return 0, true
	}
	if hostSig, known = hostSignals[sig]; known {
		return hostSig, true
	}
	return hostSignalByNumber(sig)
}

func guestSignalOf(hostSig syscall.Signal) int32 {
	for sig, candidate := range hostSignals {
		if candidate == hostSig {
			return sig
		}
	}
	return 0
}

func hostSetUmask(mask os.FileMode) (os.FileMode, error) {
	s := &hostUmaskState
	s.read.Do(func() {})
	s.mu.Lock()
	defer s.mu.Unlock()
	prev := os.FileMode(syscall.Umask(int(mask.Perm()))).Perm()
	s.known, s.mask = true, mask.Perm()
	return prev, nil
}

const hostHasUmask = true

func hostSetThreadUmask(mask os.FileMode) { syscall.Umask(int(mask.Perm())) }

func hostProcessTimes() (ProcessTimes, error) {
	var self, children syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &self); err != nil {
		return ProcessTimes{}, err
	}
	if err := syscall.Getrusage(syscall.RUSAGE_CHILDREN, &children); err != nil {
		return ProcessTimes{}, err
	}
	return ProcessTimes{
		User:           time.Duration(self.Utime.Nano()),
		System:         time.Duration(self.Stime.Nano()),
		ChildrenUser:   time.Duration(children.Utime.Nano()),
		ChildrenSystem: time.Duration(children.Stime.Nano()),
	}, nil
}

func hostMayBlock(fd uintptr) bool {
	flags, err := descriptorFlags(int(fd), syscall.F_GETFL)
	return err != nil || flags&syscall.O_NONBLOCK == 0
}

func hostIovecs(bufs [][]byte) (iov []syscall.Iovec, tooMany bool) {
	left := math.MaxInt32
	for _, buf := range bufs {
		if len(buf) == 0 {
			continue
		}
		if len(iov) == 1024 {
			return iov, true
		}
		if left > 0 {
			v := syscall.Iovec{Base: &buf[0]}
			v.SetLen(min(len(buf), left))
			iov, left = append(iov, v), left-min(len(buf), left)
		}
	}
	return iov, false
}

func writeIovecs(fd uintptr, bufs [][]byte) ([]syscall.Iovec, error) {
	iov, tooMany := hostIovecs(bufs)
	if tooMany {
		typ, err := syscall.GetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_TYPE)
		switch {
		case err == syscall.ENOTSOCK:
		case err != nil:
			return nil, os.NewSyscallError("getsockopt", err)
		case typ != syscall.SOCK_STREAM:
			return nil, syscall.EINVAL
		}
	}
	return iov, nil
}

func hostStreamSendLowat(fd uintptr) (int, error) {
	typ, err := syscall.GetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_TYPE)
	if err != nil {
		return 0, os.NewSyscallError("getsockopt", err)
	}
	if typ != syscall.SOCK_STREAM {
		return 0, nil
	}
	lowat, err := syscall.GetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_SNDLOWAT)
	if err != nil {
		return 0, os.NewSyscallError("getsockopt", err)
	}
	return lowat, nil
}

func hostIO(call func() (uintptr, syscall.Errno)) (n int, again bool, err error) {
	for {
		r, errno := call()
		switch errno {
		case 0:
			return int(r), false, nil
		case syscall.EINTR:
			continue
		case syscall.EAGAIN:
			return 0, true, nil
		}
		return 0, false, errno
	}
}

func readvRaw(fd uintptr, bufs [][]byte) (n int, again bool, err error) {
	iov, _ := hostIovecs(bufs)
	if len(iov) == 0 {
		return 0, false, nil
	}
	return hostIO(func() (uintptr, syscall.Errno) {
		r, _, errno := syscall.Syscall(syscall.SYS_READV, fd, uintptr(unsafe.Pointer(&iov[0])), uintptr(len(iov)))
		runtime.KeepAlive(iov)
		return r, errno
	})
}

func writevRaw(fd uintptr, bufs [][]byte) (n int, again bool, err error) {
	iov, err := writeIovecs(fd, bufs)
	if err != nil || len(iov) == 0 {
		return 0, false, err
	}
	return hostIO(func() (uintptr, syscall.Errno) {
		r, _, errno := syscall.Syscall(syscall.SYS_WRITEV, fd, uintptr(unsafe.Pointer(&iov[0])), uintptr(len(iov)))
		runtime.KeepAlive(iov)
		return r, errno
	})
}

func hostNowaitTerminal(fd uintptr, name string) (*os.File, error) {
	reopens, err := hostReopensTerminal(fd)
	if err != nil || !reopens {
		return nil, err
	}
	flags, err := descriptorFlags(int(fd), syscall.F_GETFL)
	if err != nil {
		return nil, os.NewSyscallError("fcntl", err)
	}
	own := -1
	err = makeRuntimeDescriptors(func() error {
		var err error
		if own, err = hostReopen(fd, flags&syscall.O_ACCMODE|syscall.O_NONBLOCK|syscall.O_NOCTTY); err != nil {
			return err
		}
		own, err = keepRuntimeFD(own)
		return err
	})
	switch {
	case err == nil:
		return os.NewFile(uintptr(own), name), nil
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, fs.ErrPermission), errors.Is(err, syscall.EBUSY):
		return nil, nil
	}
	return nil, err
}

func messageIO(trap, fd uintptr, iov []syscall.Iovec, flags int) (n int, msgFlags int32, again bool, err error) {
	var h syscall.Msghdr
	if len(iov) > 0 {
		h.Iov = &iov[0]
		for range iov {
			h.Iovlen++
		}
	}
	n, again, err = hostIO(func() (uintptr, syscall.Errno) {
		r, _, errno := syscall.Syscall(trap, fd, uintptr(unsafe.Pointer(&h)), uintptr(flags))
		runtime.KeepAlive(&h)
		runtime.KeepAlive(iov)
		return r, errno
	})
	return n, h.Flags, again, err
}

func recvNow(fd uintptr, bufs [][]byte) (n int, again bool, err error) {
	iov, _ := hostIovecs(bufs)
	n, _, again, err = messageIO(hostSysRecvmsg, fd, iov, syscall.MSG_DONTWAIT)
	return n, again, err
}

func sendNow(fd uintptr, bufs [][]byte) (n int, again bool, err error) {
	iov, err := writeIovecs(fd, bufs)
	if err != nil {
		return 0, false, err
	}
	n, _, again, err = messageIO(hostSysSendmsg, fd, iov, syscall.MSG_DONTWAIT)
	return n, again, err
}

func hostCloseFD(fd int) error {
	if err := syscall.Close(fd); err != nil {
		return os.NewSyscallError("close", err)
	}
	return nil
}

const hostStreamWrites = true

func openForWriting(fd uintptr) bool {
	flags, err := descriptorFlags(int(fd), syscall.F_GETFL)
	if err != nil {
		return true
	}
	return flags&syscall.O_ACCMODE != syscall.O_RDONLY
}

func descriptorFlags(fd int, get int) (int, error) {
	flags, _, errno := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), uintptr(get), 0)
	if errno != 0 {
		return 0, errno
	}
	return int(flags), nil
}

const hostNumberFamilyErrno int32 = 1

var hostNumberTables = sync.OnceValue(func() map[int32][]hostNumber {
	tables := make(map[int32][]hostNumber, len(hostNumbers))
	for family, numbers := range hostNumbers {
		tables[family] = append(tables[family], numbers...)
	}
	for family, numbers := range hostNumbersFromHeaders {
		tables[family] = append(tables[family], numbers...)
	}
	return tables
})

func hostNumberTable(family int32) []hostNumber {
	return hostNumberTables()[family]
}

var wasiErrnoNames = [...]string{
	1: "E2BIG", 2: "EACCES", 3: "EADDRINUSE", 4: "EADDRNOTAVAIL", 5: "EAFNOSUPPORT",
	6: "EAGAIN", 7: "EALREADY", 8: "EBADF", 9: "EBADMSG", 10: "EBUSY",
	11: "ECANCELED", 12: "ECHILD", 13: "ECONNABORTED", 14: "ECONNREFUSED", 15: "ECONNRESET",
	16: "EDEADLK", 17: "EDESTADDRREQ", 18: "EDOM", 19: "EDQUOT", 20: "EEXIST",
	21: "EFAULT", 22: "EFBIG", 23: "EHOSTUNREACH", 24: "EIDRM", 25: "EILSEQ",
	26: "EINPROGRESS", 27: "EINTR", 28: "EINVAL", 29: "EIO", 30: "EISCONN",
	31: "EISDIR", 32: "ELOOP", 33: "EMFILE", 34: "EMLINK", 35: "EMSGSIZE",
	36: "EMULTIHOP", 37: "ENAMETOOLONG", 38: "ENETDOWN", 39: "ENETRESET", 40: "ENETUNREACH",
	41: "ENFILE", 42: "ENOBUFS", 43: "ENODEV", 44: "ENOENT", 45: "ENOEXEC",
	46: "ENOLCK", 47: "ENOLINK", 48: "ENOMEM", 49: "ENOMSG", 50: "ENOPROTOOPT",
	51: "ENOSPC", 52: "ENOSYS", 53: "ENOTCONN", 54: "ENOTDIR", 55: "ENOTEMPTY",
	56: "ENOTRECOVERABLE", 57: "ENOTSOCK", 58: "ENOTSUP", 59: "ENOTTY", 60: "ENXIO",
	61: "EOVERFLOW", 62: "EOWNERDEAD", 63: "EPERM", 64: "EPIPE", 65: "EPROTO",
	66: "EPROTONOSUPPORT", 67: "EPROTOTYPE", 68: "ERANGE", 69: "EROFS", 70: "ESPIPE",
	71: "ESRCH", 72: "ESTALE", 73: "ETIMEDOUT", 74: "ETXTBSY", 75: "EXDEV",
	76: "ENOTCAPABLE",
}

var wasiErrnoOfHost = sync.OnceValue(func() map[syscall.Errno]int32 {
	host := make(map[string]int64)
	for _, n := range hostNumberTable(hostNumberFamilyErrno) {
		host[n.name] = n.value
	}
	byHost := make(map[syscall.Errno]int32)
	for wasi, name := range wasiErrnoNames {
		if value, ok := host[name]; ok && name != "" {
			byHost[syscall.Errno(value)] = int32(wasi)
		}
	}
	for alias, wasi := range map[string]int32{"EWOULDBLOCK": _wasiEAGAIN, "EOPNOTSUPP": _wasiENOTSUP} {
		if value, ok := host[alias]; ok {
			if _, known := byHost[syscall.Errno(value)]; !known {
				byHost[syscall.Errno(value)] = wasi
			}
		}
	}
	return byHost
})

func hostErrnoOf(n int32) error {
	for _, h := range hostNumberTable(hostNumberFamilyErrno) {
		if int(n) < len(wasiErrnoNames) && h.name == wasiErrnoNames[n] {
			return syscall.Errno(h.value)
		}
	}
	return fmt.Errorf("wasi errno %d, which this host has no number of", n)
}

func wasiErrno(e syscall.Errno) (int32, bool) {
	n, ok := wasiErrnoOfHost()[e]
	return n, ok
}

func setHostIDs(change IDChange) error {
	a, b, c := int(change.IDs[0]), int(change.IDs[1]), int(change.IDs[2])
	switch change.Call {
	case IDSetuid:
		return syscall.Setuid(a)
	case IDSeteuid:
		return syscall.Seteuid(a)
	case IDSetreuid:
		return syscall.Setreuid(a, b)
	case IDSetresuid:
		return setHostRESUID(a, b, c)
	case IDSetgid:
		return syscall.Setgid(a)
	case IDSetegid:
		return syscall.Setegid(a)
	case IDSetregid:
		return syscall.Setregid(a, b)
	case IDSetresgid:
		return setHostRESGID(a, b, c)
	}
	return syscall.EINVAL
}

func setHostGroups(gids []int) error { return syscall.Setgroups(gids) }

func hostGetpgid(pid int32) (int32, error) {
	pgid, err := syscall.Getpgid(int(pid))
	return int32(pgid), err
}

func hostSetpgid(pid, pgid int32) error { return syscall.Setpgid(int(pid), int(pgid)) }

func hostSetsid() (int32, error) {
	sid, err := syscall.Setsid()
	return int32(sid), err
}

const hostJobControl = true

func hostJobAttr(job hostJob, files []uintptr) (*syscall.SysProcAttr, error) {
	if !job.setsid && !job.setpgid {
		return nil, nil
	}
	attr := &syscall.SysProcAttr{Setsid: job.setsid, Setpgid: job.setpgid, Pgid: job.pgid, Foreground: job.foreground, Ctty: job.ctty}
	if job.terminal == 0 {
		return attr, nil
	}
	for i, fd := range files {
		if fd == ^uintptr(0) {
			continue
		}
		device, err := hostDevice(int(fd))
		if err != nil {
			return nil, err
		}
		if device == job.terminal {
			attr.Setctty, attr.Ctty = true, i
			break
		}
	}
	return attr, nil
}

func hostDevice(fd int) (uint64, error) {
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		return 0, os.NewSyscallError("fstat", err)
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFCHR {
		return 0, nil
	}
	return uint64(st.Rdev), nil
}

func hostProcessGroup() int { return syscall.Getpgrp() }

func hostForeground(fd int) (int, error) {
	var pgid int32
	if _, err := hostIoctlPointer(fd, syscall.TIOCGPGRP, unsafe.Pointer(&pgid)); err != nil {
		return 0, err
	}
	return int(pgid), nil
}

func hostSetForeground(fd, pgid int) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	restore, err := blockThreadSignal(syscall.SIGTTOU)
	if err != nil {
		return err
	}
	value := int32(pgid)
	_, err = hostIoctlPointer(fd, syscall.TIOCSPGRP, unsafe.Pointer(&value))
	return errors.Join(err, restore())
}

func killHostGroup(pgid int, sig int32) error {
	hostSig, known := hostSignalOf(sig)
	if !known {
		return syscall.EINVAL
	}
	return syscall.Kill(-pgid, hostSig)
}

func hostWaitExited(pid int) (int32, error) {
	const pPID = 1
	var info hostSiginfo
	for {
		_, _, errno := syscall.Syscall6(syscall.SYS_WAITID, pPID, uintptr(pid), uintptr(unsafe.Pointer(&info)), syscall.WEXITED|syscall.WNOWAIT, 0, 0)
		switch errno {
		case 0:
			return encodeHostWaitStatus(info.waitStatus()), nil
		case syscall.EINTR:
			continue
		}
		return 0, os.NewSyscallError("waitid", errno)
	}
}

func (info *hostSiginfo) waitStatus() syscall.WaitStatus {
	const cldExited, cldDumped = 1, 3
	switch info.code {
	case cldExited:
		return syscall.WaitStatus(info.status&0xff) << 8
	case cldDumped:
		return syscall.WaitStatus(info.status&0x7f | 0x80)
	}
	return syscall.WaitStatus(info.status & 0x7f)
}

func makeHostFIFO(path string, perm os.FileMode) error {
	return syscall.Mkfifo(path, uint32(perm.Perm()))
}

func withHostDescriptor(f syscall.Conn, use func(fd uintptr) error) error {
	conn, err := f.SyscallConn()
	if err != nil {
		return err
	}
	var useErr error
	if err := conn.Control(func(fd uintptr) { useErr = use(fd) }); err != nil {

		return fmt.Errorf("%w: %w", fs.ErrClosed, err)
	}
	return useErr
}

func withDuplicateDescriptor(f syscall.Conn, use func(fd uintptr) error) error {
	dup, err := duplicateDescriptor(f)
	if err != nil {
		return err
	}
	return errors.Join(use(uintptr(dup)), syscall.Close(dup))
}

func duplicateDescriptor(f syscall.Conn) (int, error) {
	var dup int
	err := withHostDescriptor(f, func(fd uintptr) error {
		var err error
		dup, err = dupHostFD(fd)
		return err
	})
	return dup, err
}

func dupHostFD(fd uintptr) (int, error) {
	return dupFrom(int(fd), runtimeFloor())
}

func withHostTerminal(f *os.File, use func(fd int) error) error {
	return withDuplicateDescriptor(f, func(fd uintptr) error {
		if !hostTerminal(int(fd)) {
			return syscall.ENOTTY
		}
		return use(int(fd))
	})
}

func hostFileTerminal(f *os.File) (bool, error) {
	var terminal bool
	err := withHostDescriptor(f, func(fd uintptr) error {
		terminal = hostTerminal(int(fd))
		return nil
	})
	return terminal, err
}

func hostIoctlPointer(fd int, request uint32, arg unsafe.Pointer) (int, error) {
	for {
		r, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), uintptr(request), uintptr(arg))
		if errno == 0 {
			return int(r), nil
		}
		if errno != syscall.EINTR {
			return 0, errno
		}
	}
}

func hostIoctlValue(fd int, request uint32, arg uintptr) (int, error) {
	for {
		r, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), uintptr(request), arg)
		if errno == 0 {
			return int(r), nil
		}
		if errno != syscall.EINTR {
			return 0, errno
		}
	}
}

func flockOSFile(f *os.File, how int) error {
	on := withHostDescriptor
	if how&(syscall.LOCK_NB|syscall.LOCK_UN) == 0 {
		on = withDuplicateDescriptor
	}
	return on(f, func(fd uintptr) error {
		for {
			if err := syscall.Flock(int(fd), how); !errors.Is(err, syscall.EINTR) {
				return err
			}
		}
	})
}

const hostRecordLocks = true

func hostRecordLock(f *os.File, cmd int32, lk *recordLock) error {
	return withHostDescriptor(f, func(fd uintptr) error { return hostRecordLockFD(fd, cmd, lk) })
}

func hostRecordLockFD(fd uintptr, cmd int32, lk *recordLock) error {
	types := [3]int16{syscall.F_RDLCK, syscall.F_WRLCK, syscall.F_UNLCK}
	fl := syscall.Flock_t{Type: types[lk.typ], Whence: int16(lk.whence), Start: lk.start, Len: lk.len}
	for {
		err := syscall.FcntlFlock(fd, hostRecordLockCommands[cmd], &fl)
		if errors.Is(err, syscall.EINTR) {
			continue
		}
		if err != nil || cmd != recordLockGet {
			return err
		}
		break
	}
	for i, t := range types {
		if fl.Type == t {
			lk.typ = int32(i)
		}
	}
	lk.whence, lk.start, lk.len, lk.pid = int32(fl.Whence), fl.Start, fl.Len, int32(fl.Pid)
	return nil
}

func (file *lockedFile) hostLockLocked(via *os.File, cmd int32, lk *recordLock) error {
	if hostRecordLocksOfDescription {
		if file.host >= 0 {
			return hostRecordLockFD(uintptr(file.host), cmd, lk)
		}
		if cmd != recordLockGet {
			return nil
		}
	}
	return hostRecordLock(via, cmd, lk)
}

func (file *lockedFile) prepareHostLocked(f *os.File, regular, read, write, forWrite bool) (passed, err error) {
	if !hostRecordLocksOfDescription || file.host >= 0 && (forWrite && file.hostWrite || !forWrite && file.hostRead) {
		return nil, nil
	}
	if file.host >= 0 && (len(file.waits) > 0 || slices.ContainsFunc(file.rows, func(r lockRow) bool { return r.write })) {
		return nil, syscall.ENOLCK
	}
	fd, hostRead, hostWrite, passed, err := openRecordLockHost(f, regular, read, write)
	if err != nil {
		return nil, err
	}
	if file.host >= 0 {
		for _, r := range file.rows {
			lk := r.hostLock()
			if err := hostRecordLockFD(uintptr(fd), recordLockSet, &lk); err != nil {
				return passed, errors.Join(err, syscall.Close(fd))
			}
		}

		err = syscall.Close(file.host)
	}
	file.host, file.hostRead, file.hostWrite = fd, hostRead, hostWrite
	return passed, err
}

func openRecordLockHost(f *os.File, regular, read, write bool) (fd int, canRead, canWrite bool, passed, err error) {
	if regular {
		err = withHostDescriptor(f, func(guest uintptr) error {
			const flags = syscall.O_NONBLOCK | syscall.O_NOCTTY
			var openErr error
			if fd, openErr = hostReopen(guest, syscall.O_RDWR|flags); openErr == nil {
				canRead, canWrite = true, true
				return nil
			}

			mode := syscall.O_RDONLY
			switch {
			case read && write:
				mode = syscall.O_RDWR
			case write:
				mode = syscall.O_WRONLY
			}
			canRead, canWrite = read, write
			fd, openErr = hostReopen(guest, mode|flags)
			return openErr
		})
		if err == nil {
			return fd, canRead, canWrite, nil, nil
		}

	}
	passed = err
	if fd, err = duplicateDescriptor(f); err != nil {
		return -1, false, false, nil, errors.Join(passed, err)
	}
	return fd, read, write, passed, nil
}

func (file *lockedFile) closeHostLocked() error {
	if file.host < 0 {
		return nil
	}
	fd := file.host
	file.host = -1
	return syscall.Close(fd)
}

func (file *lockedFile) waitDescriptorLocked() (int, error) {
	if !hostRecordLocksOfDescription {
		return -1, nil
	}
	return dupHostFD(uintptr(file.host))
}

func hostWaitRecordLock(waitFD int, via *os.File, lk *recordLock) error {
	if waitFD >= 0 {
		return errors.Join(hostRecordLockFD(uintptr(waitFD), recordLockWait, lk), syscall.Close(waitFD))
	}
	return hostRecordLock(via, recordLockWait, lk)
}

func dialHostSyslog() (net.Conn, error) {
	var errs error
	for _, network := range []string{"unixgram", "unix"} {
		for _, path := range []string{"/dev/log", "/var/run/syslog", "/var/run/log"} {
			conn, err := net.Dial(network, path)
			if err == nil {
				return conn, nil
			}
			errs = errors.Join(errs, err)
		}
	}
	return nil, errs
}

func setHostNonblock(f File, nonblock bool) error {
	file, isHost := f.(*os.File)
	if !isHost {
		return nil
	}
	return withHostDescriptor(file, func(fd uintptr) error {
		return os.NewSyscallError("fcntl", syscall.SetNonblock(int(fd), nonblock))
	})
}

const hostONonblock = syscall.O_NONBLOCK

const hostONofollow = syscall.O_NOFOLLOW

func (o osFS) Unlink(name string) error {
	path := o.join(name)
	err := syscall.Unlink(path)
	if err == nil {
		return nil
	}
	if errors.Is(err, syscall.EPERM) {
		fi, statErr := os.Lstat(path)
		switch {
		case statErr != nil:
			return errors.Join(&fs.PathError{Op: "unlink", Path: path, Err: err}, statErr)
		case fi.IsDir():
			err = syscall.EISDIR
		}
	}
	return &fs.PathError{Op: "unlink", Path: path, Err: err}
}

func (o osFS) Rmdir(name string) error {
	path := o.join(name)
	if err := syscall.Rmdir(path); err != nil {
		return &fs.PathError{Op: "rmdir", Path: path, Err: err}
	}
	return nil
}

const hostOpensSockets = true

func hostDomain(family int32) int {
	switch family {
	case wasiSockFamilyIPv6:
		return syscall.AF_INET6
	case wasiSockFamilyUnix:
		return syscall.AF_UNIX
	}
	return syscall.AF_INET
}

func hostSocketType(dgram bool) int {
	if dgram {
		return syscall.SOCK_DGRAM
	}
	return syscall.SOCK_STREAM
}

func openHostSocket(family int32, dgram bool) (*os.File, error) {
	fd, err := hostSocketFD(hostDomain(family), hostSocketType(dgram))
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), "socket"), nil
}

func hostSocketPair(dgram bool) (a, b *os.File, err error) {
	fds, err := hostSocketPairFDs(hostSocketType(dgram))
	if err != nil {
		return nil, nil, err
	}
	return os.NewFile(uintptr(fds[0]), "socket"), os.NewFile(uintptr(fds[1]), "socket"), nil
}

func hostSockaddr(a wasiSockAddr, hostPath string) syscall.Sockaddr {
	switch a.family {
	case wasiSockFamilyIPv4:
		sa := &syscall.SockaddrInet4{Port: a.port}
		copy(sa.Addr[:], a.ip.To4())
		return sa
	case wasiSockFamilyIPv6:
		sa := &syscall.SockaddrInet6{Port: a.port, ZoneId: a.scope}
		copy(sa.Addr[:], a.ip.To16())
		return sa
	}
	return &syscall.SockaddrUnix{Name: hostPath}
}

func guestSockAddr(sa syscall.Sockaddr) wasiSockAddr {
	switch sa := sa.(type) {
	case *syscall.SockaddrInet4:
		return wasiSockAddr{family: wasiSockFamilyIPv4, ip: append(net.IP(nil), sa.Addr[:]...), port: sa.Port}
	case *syscall.SockaddrInet6:
		return wasiSockAddr{family: wasiSockFamilyIPv6, ip: append(net.IP(nil), sa.Addr[:]...), port: sa.Port, scope: sa.ZoneId}
	case *syscall.SockaddrUnix:
		return wasiSockAddr{family: wasiSockFamilyUnix, name: unixGuestName(sa.Name)}
	}
	return wasiSockAddr{}
}

func hostBind(fd int, a wasiSockAddr, hostPath string) error {
	return os.NewSyscallError("bind", syscall.Bind(fd, hostSockaddr(a, hostPath)))
}

func hostListen(fd, backlog int) error {
	return os.NewSyscallError("listen", syscall.Listen(fd, backlog))
}

func hostAccept(fd int) (conn int, again bool, err error) {

	blocking, err := descriptorBlocks(fd)
	if err != nil {
		return -1, false, err
	}
	if !blocking {
		hostTable.making.RLock()
		defer hostTable.making.RUnlock()
	}
	for {
		conn, err := hostAcceptFD(fd)
		switch {
		case err == nil && blocking:
			err = makeRuntimeDescriptors(func() error {
				var err error
				conn, err = keepRuntimeFD(conn)
				return err
			})
			return conn, false, err
		case err == nil:
			conn, err = keepRuntimeFD(conn)
			return conn, false, err
		case errors.Is(err, syscall.EINTR), errors.Is(err, syscall.ECONNABORTED):
			continue
		case errors.Is(err, syscall.EAGAIN):
			return -1, true, nil
		}
		return -1, false, err
	}
}

func hostConnect(fd int, a wasiSockAddr, hostPath string) error {
	if a.family != 0 {
		return os.NewSyscallError("connect", syscall.Connect(fd, hostSockaddr(a, hostPath)))
	}
	unspec := syscall.RawSockaddr{Family: syscall.AF_UNSPEC}
	_, _, errno := syscall.Syscall(hostSysConnect, uintptr(fd), uintptr(unsafe.Pointer(&unspec)), unsafe.Sizeof(unspec))
	if errno != 0 {
		return os.NewSyscallError("connect", errno)
	}
	return nil
}

func hostConnectDone(fd int) (again bool, err error) {
	failure, err := syscall.GetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_ERROR)
	if err != nil {
		return false, os.NewSyscallError("getsockopt", err)
	}
	switch e := syscall.Errno(failure); e {
	case syscall.EINPROGRESS, syscall.EALREADY, syscall.EINTR:
		return true, nil
	case 0:

		switch _, err := syscall.Getpeername(fd); err {
		case nil:
			return false, nil
		case syscall.ENOTCONN:
			return true, nil
		default:
			return false, os.NewSyscallError("getpeername", err)
		}
	default:
		return false, os.NewSyscallError("connect", e)
	}
}

func hostSocketName(fd int, peer bool) (wasiSockAddr, error) {
	if peer {
		sa, err := syscall.Getpeername(fd)
		return guestSockAddr(sa), os.NewSyscallError("getpeername", err)
	}
	sa, err := syscall.Getsockname(fd)
	return guestSockAddr(sa), os.NewSyscallError("getsockname", err)
}

func hostReceive(fd int, bufs [][]byte, peek bool) (n int, truncated, again bool, err error) {
	flags := syscall.MSG_DONTWAIT
	if peek {
		flags |= syscall.MSG_PEEK
	}
	iov, _ := hostIovecs(bufs)
	n, msgFlags, again, err := messageIO(hostSysRecvmsg, uintptr(fd), iov, flags)
	return n, msgFlags&syscall.MSG_TRUNC != 0, again, os.NewSyscallError("recvmsg", err)
}

func hostReceiveFrom(fd int, buf []byte, peek bool) (n int, from wasiSockAddr, again bool, err error) {
	flags := syscall.MSG_DONTWAIT
	if peek {
		flags |= syscall.MSG_PEEK
	}
	var sa syscall.Sockaddr
	n, again, err = hostIO(func() (uintptr, syscall.Errno) {
		k, _, _, got, err := syscall.Recvmsg(fd, buf, nil, flags)
		sa = got
		return uintptr(k), errnoOf(err)
	})
	from = guestSockAddr(sa)
	if from.family == wasiSockFamilyUnix && from.name == "" {
		from = wasiSockAddr{}
	}
	return n, from, again, os.NewSyscallError("recvmsg", err)
}

func hostSend(fd int, bufs [][]byte, to *wasiSockAddr, hostPath string) (n int, again bool, err error) {
	if to == nil && firstBuffer(bufs) != nil {
		n, again, err = sendNow(uintptr(fd), bufs)
		return n, again, os.NewSyscallError("sendmsg", err)
	}

	var sa syscall.Sockaddr
	if to != nil {
		sa = hostSockaddr(*to, hostPath)
	}
	buf := slices.Concat(bufs...)
	n, again, err = hostIO(func() (uintptr, syscall.Errno) {
		k, err := syscall.SendmsgN(fd, buf, nil, sa, syscall.MSG_DONTWAIT)
		return uintptr(k), errnoOf(err)
	})
	return n, again, os.NewSyscallError("sendmsg", err)
}

func errnoOf(err error) syscall.Errno {
	var errno syscall.Errno
	errors.As(err, &errno)
	return errno
}

func hostSockOpt(option int32) (level, name int, held bool) {
	switch option {
	case wasiSockOptReuseAddr:
		return syscall.SOL_SOCKET, syscall.SO_REUSEADDR, true
	case wasiSockOptReusePort:
		return syscall.SOL_SOCKET, hostSOReusePort, true
	case wasiSockOptKeepAlive:
		return syscall.SOL_SOCKET, syscall.SO_KEEPALIVE, true
	case wasiSockOptNoDelay:
		return syscall.IPPROTO_TCP, syscall.TCP_NODELAY, true
	case wasiSockOptRcvBuf:
		return syscall.SOL_SOCKET, syscall.SO_RCVBUF, true
	case wasiSockOptSndBuf:
		return syscall.SOL_SOCKET, syscall.SO_SNDBUF, true
	case wasiSockOptLinger:
		return syscall.SOL_SOCKET, hostSOLinger, true
	case wasiSockOptError:
		return syscall.SOL_SOCKET, syscall.SO_ERROR, true
	case wasiSockOptType:
		return syscall.SOL_SOCKET, syscall.SO_TYPE, true
	case wasiSockOptAccepting:
		return syscall.SOL_SOCKET, syscall.SO_ACCEPTCONN, true
	case wasiSockOptV6Only:
		return syscall.IPPROTO_IPV6, syscall.IPV6_V6ONLY, true
	case wasiSockOptBroadcast:
		return syscall.SOL_SOCKET, syscall.SO_BROADCAST, true
	case wasiSockOptDefer:
		return syscall.IPPROTO_TCP, hostTCPDeferAccept, hostTCPDeferAccept >= 0
	}
	return 0, 0, false
}

func setHostSockOpt(fd int, option, value int32) error {
	level, name, held := hostSockOpt(option)
	switch {
	case !held:
		return os.NewSyscallError("setsockopt", syscall.ENOPROTOOPT)
	case option == wasiSockOptLinger:
		linger := &syscall.Linger{Linger: max(value, 0)}
		if value >= 0 {
			linger.Onoff = 1
		}
		return os.NewSyscallError("setsockopt", syscall.SetsockoptLinger(fd, level, name, linger))
	}
	return os.NewSyscallError("setsockopt", syscall.SetsockoptInt(fd, level, name, int(value)))
}

func getHostSockOpt(fd int, option int32) (int32, error) {
	level, name, held := hostSockOpt(option)
	switch {
	case !held:
		return 0, os.NewSyscallError("getsockopt", syscall.ENOPROTOOPT)
	case option == wasiSockOptLinger:
		var linger syscall.Linger
		if err := hostGetsockopt(fd, level, name, unsafe.Pointer(&linger), unsafe.Sizeof(linger)); err != nil {
			return 0, err
		}
		if linger.Onoff == 0 {
			return -1, nil
		}
		return linger.Linger, nil
	}
	v, err := syscall.GetsockoptInt(fd, level, name)
	if err != nil {
		return 0, os.NewSyscallError("getsockopt", err)
	}
	switch option {
	case wasiSockOptType:
		if v == syscall.SOCK_DGRAM {
			return wasiSockTypeDgram, nil
		}
		return wasiSockTypeStream, nil
	}
	return int32(v), nil
}

func hostGetsockopt(fd, level, name int, val unsafe.Pointer, size uintptr) error {
	n := uint32(size)
	if _, _, errno := syscall.Syscall6(hostSysGetsockopt, uintptr(fd), uintptr(level), uintptr(name), uintptr(val), uintptr(unsafe.Pointer(&n)), 0); errno != 0 {
		return os.NewSyscallError("getsockopt", errno)
	}
	return nil
}

func hostTimeoutName(send bool) int {
	if send {
		return syscall.SO_SNDTIMEO
	}
	return syscall.SO_RCVTIMEO
}

func hostSocketTimeout(fd int, send bool) (time.Duration, error) {
	var tv syscall.Timeval
	if err := hostGetsockopt(fd, syscall.SOL_SOCKET, hostTimeoutName(send), unsafe.Pointer(&tv), unsafe.Sizeof(tv)); err != nil {
		return 0, err
	}
	return time.Duration(tv.Nano()), nil
}

func setHostSocketTimeout(fd int, send bool, d time.Duration) error {
	var tv syscall.Timeval
	if d <= math.MaxInt64-time.Microsecond {

		tv = syscall.NsecToTimeval(int64(d))
	}
	if tv.Nano() < int64(d) {

		tv.Sec, tv.Usec = math.MaxInt32, 999999
	}
	return os.NewSyscallError("setsockopt", syscall.SetsockoptTimeval(fd, syscall.SOL_SOCKET, hostTimeoutName(send), &tv))
}

func hostShutdown(fd int, how int32) error {
	halves := syscall.SHUT_RDWR
	switch how {
	case 0x1:
		halves = syscall.SHUT_RD
	case 0x2:
		halves = syscall.SHUT_WR
	}
	return os.NewSyscallError("shutdown", syscall.Shutdown(fd, halves))
}

func hostRawSyscall(number uintptr, args [6]uint64, ptrs uint32, mem []byte) (int64, error) {
	var a [6]uintptr
	for i, v := range args {
		if ptrs&(1<<i) != 0 {
			a[i] = uintptr(unsafe.Pointer(unsafe.SliceData(mem[v:])))
		} else {
			a[i] = uintptr(v)
		}
	}
	r, _, errno := syscall.Syscall6(number, a[0], a[1], a[2], a[3], a[4], a[5])
	runtime.KeepAlive(mem)
	if errno != 0 {
		return 0, errno
	}
	return int64(r), nil
}

func (w *WasiStubs) startCommand(op, path string, argv, env []string, dir string, job hostJob, streams *[3]commandStream, inherit []commandDescriptor, share *familyStreams) (*hostCommand, error) {
	report := func(err error) { w.reportError(op, err) }
	var setup commandSetup
	var pid int

	err := makeRuntimeDescriptors(func() error {
		for i := range streams {
			if i == 2 && sameDestination(&streams[1], &streams[2]) {
				setup.conns[2] = setup.conns[1]
				continue
			}
			if err := setup.add(i, &streams[i], share, report); err != nil {
				return err
			}
		}
		return withHostDescriptors(setup.conns[:], func(fds []uintptr) error {
			return withCommandFiles(fds, inherit, func(files []uintptr) error {
				sys, err := hostJobAttr(job, files)
				if err != nil {
					return err
				}
				pid, _, err = syscall.StartProcess(path, argv, &syscall.ProcAttr{Dir: dir, Env: env, Files: files, Sys: sys})
				return err
			})
		})
	})
	if err != nil {
		return nil, errors.Join(err, setup.abandon())
	}
	p := &commandProcess{Pid: pid}
	for _, f := range setup.owned {
		report(f.Close())
	}
	for _, c := range setup.outputs {
		go c.run()
	}
	if setup.input != nil {
		go setup.input.run()
	}
	finish := func() {
		for _, c := range setup.outputs {
			c.finish()
		}
		if setup.input != nil {
			setup.input.finish()
		}
	}
	return &hostCommand{process: p, finish: finish, wait: func() int32 {
		status, err := p.Wait()
		finish()
		if err != nil {
			w.reportError("proc_spawn", err)
			return 127 << 8
		}
		return encodeHostWaitStatus(status)
	}}, nil
}

type commandProcess struct {
	Pid int

	mu     sync.RWMutex
	reaped bool
}

func (p *commandProcess) Signal(sig os.Signal) error {
	hostSig, ok := sig.(syscall.Signal)
	if !ok {
		return syscall.EINVAL
	}
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.reaped {
		return os.ErrProcessDone
	}
	err := syscall.Kill(p.Pid, hostSig)
	if err == syscall.ESRCH {
		return os.ErrProcessDone
	}
	return os.NewSyscallError("kill", err)
}

func (p *commandProcess) Kill() error { return p.Signal(syscall.SIGKILL) }

func (p *commandProcess) Wait() (syscall.WaitStatus, error) {
	if _, err := hostWaitExited(p.Pid); err != nil {
		if errors.Is(err, syscall.ECHILD) {
			p.mu.Lock()
			p.reaped = true
			p.mu.Unlock()
		}
		return 0, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	var status syscall.WaitStatus
	for {
		_, err := syscall.Wait4(p.Pid, &status, 0, nil)
		if err == nil || err == syscall.ECHILD {
			p.reaped = true
		}
		if err == nil {
			return status, nil
		}
		if err != syscall.EINTR {
			return 0, os.NewSyscallError("wait4", err)
		}
	}
}

func sameDestination(a, b *commandStream) bool {
	switch {
	case a.op != nil && a.op == b.op:
		return true
	case a.host != nil || b.host != nil:
		return interfaceEqual(a.host, b.host)
	case a.writer != nil:
		return interfaceEqual(a.writer, b.writer)
	}
	return false
}

type commandSetup struct {
	conns   [3]syscall.Conn
	owned   []*os.File
	outputs []*outputCopy
	input   *inputCopy
}

func (c *commandSetup) add(i int, s *commandStream, share *familyStreams, report func(error)) error {
	switch {
	case s.closed:
		return nil
	case s.socket:
		return c.copyHost(i, s.host, "socket", s, report)
	case s.host != nil:
		f := s.host.(*os.File)
		child, copied, err := commandFile(f, s.nonblock)
		switch {
		case err != nil:
			return err
		case child != nil:
			c.give(i, child)
			return nil
		case !copied:

			if s.op != nil {
				s.op.shared.Store(true)
			}
			c.conns[i] = f
			return nil
		}

		return c.copyHost(i, f, f.Name(), s, report)
	case s.input != nil:

		in := newReaderInput(s.input)
		copied, err := c.copyInput(in, nil, s, s.input.unread, report)
		if err != nil {
			in.stop()
			return err
		}
		copied.cancel = in.stop
		return nil
	case s.reader != nil:

		_, err := c.copyInput(s.reader, nil, s, nil, report)
		return err
	case s.writer != nil:
		var turn *streamTurn
		if s.stdio >= 2 {
			turn = share.turn(s.stdio)
		}
		return c.copyOutput(i, s.writer, nil, s, turn, report)
	}
	flag := os.O_WRONLY
	if i == 0 {
		flag = os.O_RDONLY
	}
	null, err := os.OpenFile(os.DevNull, flag, 0)
	if err != nil {
		return err
	}
	if null, err = keepRuntimeFile(null); err != nil {
		return err
	}
	c.give(i, null)
	return nil
}

func runtimePipe() (r, wr *os.File, err error) {
	if r, wr, err = os.Pipe(); err != nil {
		return nil, nil, err
	}
	if r, err = keepRuntimeFile(r); err != nil {
		return nil, nil, errors.Join(err, wr.Close())
	}
	if wr, err = keepRuntimeFile(wr); err != nil {
		return nil, nil, errors.Join(err, r.Close())
	}
	return r, wr, nil
}

func (c *commandSetup) copyHost(i int, conn syscall.Conn, name string, s *commandStream, report func(error)) error {
	dup, err := duplicateFile(conn, name)
	if err != nil {
		return err
	}
	if i > 0 {
		return c.copyOutput(i, dup, dup, s, nil, report)
	}
	var back func([]byte) error
	if s.op != nil && !s.op.dgram {
		back = s.op.giveAhead
	}
	in, err := c.copyInput(dup, dup, s, back, report)
	if err != nil {
		return err
	}
	in.srcFile = dup
	return nil
}

func (c *commandSetup) give(i int, f *os.File) {
	c.conns[i] = f
	c.owned = append(c.owned, f)
}

func (c *commandSetup) copyOutput(i int, dst io.Writer, owned io.Closer, s *commandStream, turn *streamTurn, report func(error)) error {
	r, wr, err := runtimePipe()
	if err != nil {
		return errors.Join(err, closeIfAny(owned))
	}
	c.give(i, wr)
	c.outputs = append(c.outputs, &outputCopy{src: r, dst: dst, owned: owned, turn: turn, wake: newChannelWake(), report: report, done: make(chan struct{})})
	return setHostNonblock(wr, s.nonblock)
}

func (c *commandSetup) copyInput(src io.Reader, owned io.Closer, s *commandStream, back func([]byte) error, report func(error)) (*inputCopy, error) {
	r, wr, err := runtimePipe()
	if err != nil {
		return nil, errors.Join(err, closeIfAny(owned))
	}
	in := &inputCopy{src: src, dst: wr, owned: owned, back: back, report: report, done: make(chan struct{})}
	c.input = in

	child, _, err := commandFile(r, s.nonblock)
	switch {
	case err != nil:
		c.owned = append(c.owned, r)
		return nil, err
	case child != nil && back != nil:
		c.give(0, child)
		in.keep = r
		return in, nil
	case child != nil:
		c.give(0, child)
		c.owned = append(c.owned, r)
		return in, nil
	}
	c.give(0, r)
	if back != nil {
		if in.keep, err = duplicateFile(r, r.Name()); err != nil {
			return nil, err
		}
	}
	return in, setHostNonblock(r, s.nonblock)
}

func (c *commandSetup) abandon() error {
	var err error
	for _, f := range c.owned {
		err = errors.Join(err, f.Close())
	}
	for _, o := range c.outputs {
		err = errors.Join(err, o.src.Close(), closeIfAny(o.owned))
	}
	if in := c.input; in != nil {
		if in.cancel != nil {
			in.cancel()
		}
		err = errors.Join(err, in.dst.Close(), closeIfAny(in.owned))
		if in.keep != nil {
			err = errors.Join(err, in.keep.Close())
		}
	}
	return err
}

func closeIfAny(c io.Closer) error {
	if c == nil {
		return nil
	}
	return c.Close()
}

func withCommandFiles(std []uintptr, inherit []commandDescriptor, use func(files []uintptr) error) error {
	if len(inherit) == 0 {
		return use(std)
	}
	files := slices.Repeat([]uintptr{^uintptr(0)}, int(inherit[len(inherit)-1].at)+1)
	copy(files, std)
	var from func(i int) error
	from = func(i int) error {
		if i == len(inherit) {
			return use(files)
		}
		d := inherit[i]
		if d.conn == nil {
			files[d.at] = uintptr(d.at)
			return from(i + 1)
		}
		rc, err := d.conn.SyscallConn()
		if err != nil {
			return err
		}
		called := false
		var inner error
		if err := rc.Control(func(fd uintptr) {
			called = true
			files[d.at] = fd
			inner = from(i + 1)
		}); err != nil && !called {

			return from(i + 1)
		}
		return inner
	}
	return from(0)
}

func withHostDescriptors(conns []syscall.Conn, use func(fds []uintptr) error) error {
	fds := make([]uintptr, 0, len(conns))
	var from func(i int) error
	from = func(i int) error {
		if i == len(conns) {
			return use(fds)
		}
		if conns[i] == nil {
			fds = append(fds, ^uintptr(0))
			return from(i + 1)
		}
		return withHostDescriptor(conns[i], func(fd uintptr) error {
			fds = append(fds, fd)
			return from(i + 1)
		})
	}
	return from(0)
}

func duplicateFile(f syscall.Conn, name string) (*os.File, error) {
	dup, err := duplicateDescriptor(f)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(dup), name), nil
}

func commandFile(f *os.File, nonblock bool) (child *os.File, copied bool, err error) {
	reopened := -1
	if err := withHostDescriptor(f, func(fd uintptr) error {
		flags, err := descriptorFlags(int(fd), syscall.F_GETFL)
		if err != nil {
			return os.NewSyscallError("fcntl", err)
		}
		if (flags&syscall.O_NONBLOCK != 0) == nonblock {
			return nil
		}
		var st syscall.Stat_t
		if err := syscall.Fstat(int(fd), &st); err != nil {
			return os.NewSyscallError("fstat", err)
		}
		fifo := st.Mode&syscall.S_IFMT == syscall.S_IFIFO
		if !fifo {
			if st.Mode&syscall.S_IFMT != syscall.S_IFCHR {
				return nil
			}
			if reopens, err := hostReopensTerminal(fd); err != nil || !reopens {
				return err
			}
		}
		reopened, err = hostReopen(fd, flags&syscall.O_ACCMODE|syscall.O_NONBLOCK|syscall.O_NOCTTY)
		switch {
		case err == nil, fifo && errors.Is(err, syscall.ENXIO):
			return nil
		case errors.Is(err, errors.ErrUnsupported), errors.Is(err, fs.ErrNotExist):
			copied = fifo
			return nil
		}
		return err
	}); err != nil || reopened < 0 {
		return nil, copied, err
	}
	if reopened, err = keepRuntimeFD(reopened); err != nil {
		return nil, false, err
	}
	child = os.NewFile(uintptr(reopened), f.Name())
	if err := setHostNonblock(child, nonblock); err != nil {
		return nil, false, errors.Join(err, child.Close())
	}
	return child, false, nil
}

func hostIoctl(fd, req uintptr, arg unsafe.Pointer) error {
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(arg)); errno != 0 {
		return os.NewSyscallError("ioctl", errno)
	}
	return nil
}

type outputCopy struct {
	src   *os.File
	dst   io.Writer
	owned io.Closer
	turn  *streamTurn

	wake   *wasiWake
	report func(error)

	mu    sync.Mutex
	ended bool
	done  chan struct{}
}

func (c *outputCopy) run() {
	defer close(c.done)
	buf := make([]byte, 32<<10)
	for {
		n, err := c.src.Read(buf)
		if n > 0 && !c.deliver(buf[:n]) {
			break
		}
		if errors.Is(err, os.ErrDeadlineExceeded) {
			c.drain()
			break
		}
		if err != nil {
			if !errors.Is(err, io.EOF) {
				c.report(err)
			}
			break
		}
	}
	c.mu.Lock()
	c.ended = true
	c.mu.Unlock()
	c.report(errors.Join(c.src.Close(), closeIfAny(c.owned)))
}

func (c *outputCopy) deliver(b []byte) bool {
	if len(b) == 0 {
		return true
	}
	if c.turn != nil {
		c.turn.take(c.wake)
		defer func() { c.report(c.turn.give()) }()
	}
	if _, err := c.dst.Write(b); err != nil {
		c.report(err)
		return false
	}
	return true
}

func (c *outputCopy) drain() {
	data, err := readAvailable(c.src)
	c.report(err)
	c.deliver(data)
}

func unlessOtherKind(err error) error {
	if errors.Is(err, syscall.ENOTTY) || errors.Is(err, syscall.EINVAL) {
		return nil
	}
	return err
}

func hostPending(fd uintptr, hungUp bool) (uint64, error) {
	n, err := hostReadable(fd)
	switch {
	case err == nil:
		return uint64(n), nil
	case errors.Is(err, syscall.ENODEV), hungUp && errors.Is(err, syscall.EIO):
		return 0, nil
	}
	return 0, unlessOtherKind(err)
}

func readAvailable(f *os.File) ([]byte, error) {
	var data []byte
	err := withHostDescriptor(f, func(fd uintptr) error {
		n, err := hostReadable(fd)
		if err != nil {
			return err
		}
		data = make([]byte, n)
		got := 0
		for got < n {
			k, again, err := readvRaw(fd, [][]byte{data[got:]})
			if err != nil {
				return os.NewSyscallError("readv", err)
			}
			if again || k == 0 {
				break
			}
			got += k
		}
		data = data[:got]
		return nil
	})
	return data, err
}

func (c *outputCopy) finish() {
	c.mu.Lock()
	if !c.ended {
		if err := c.src.SetReadDeadline(time.Unix(0, 1)); err != nil {
			c.report(err)
		}
	}
	c.mu.Unlock()
	<-c.done
}

type inputCopy struct {
	src     io.Reader
	srcFile *os.File
	dst     *os.File
	keep    *os.File
	owned   io.Closer
	back    func([]byte) error
	report  func(error)

	cancel func()

	mu                         sync.Mutex
	reading, stopping, settled bool
	rest                       []byte
	done                       chan struct{}
}

func (c *inputCopy) run() {
	defer close(c.done)
	buf := make([]byte, 32<<10)
	for {
		c.mu.Lock()
		if c.stopping {
			c.mu.Unlock()
			break
		}
		c.reading = true
		c.mu.Unlock()
		n, rerr := c.src.Read(buf)
		c.mu.Lock()
		c.reading = false
		stopping := c.stopping
		c.mu.Unlock()
		if stopping {
			c.giveBack(buf[:n])
			if rerr != nil && !errors.Is(rerr, io.EOF) && !errors.Is(rerr, os.ErrDeadlineExceeded) {
				c.report(rerr)
			}
			break
		}
		if k, err := c.dst.Write(buf[:n]); err != nil {

			c.giveBack(buf[k:n])
			if !errors.Is(err, os.ErrDeadlineExceeded) && !errors.Is(err, syscall.EPIPE) {
				c.report(err)
			}
			break
		}
		if rerr != nil {
			if !errors.Is(rerr, io.EOF) {
				c.report(rerr)
			}
			break
		}
	}
	c.report(errors.Join(c.dst.Close(), closeIfAny(c.owned)))
}

func (c *inputCopy) giveBack(b []byte) {
	if len(b) == 0 || c.back == nil {
		return
	}
	c.mu.Lock()
	if !c.settled {
		c.rest = append(c.rest, b...)
		c.mu.Unlock()
		return
	}
	err := c.back(slices.Clone(b))
	c.mu.Unlock()
	c.report(err)
}

func (c *inputCopy) finish() {
	c.mu.Lock()
	c.stopping = true
	reading := c.reading
	c.mu.Unlock()

	if err := deadlineErr(c.dst, c.dst.SetWriteDeadline(time.Unix(0, 1))); err != nil && !errors.Is(err, os.ErrClosed) {
		c.report(err)
	}
	if c.srcFile != nil {
		switch err := deadlineErr(c.srcFile, c.srcFile.SetReadDeadline(time.Unix(0, 1))); {
		case err == nil:
			reading = false
		case !errors.Is(err, os.ErrClosed) && !errors.Is(err, os.ErrNoDeadline):
			c.report(err)
		}
	}
	if c.cancel != nil {
		c.cancel()
		reading = false
	}
	if !reading {
		<-c.done
	}
	if c.keep == nil {
		return
	}
	left, err := readAvailable(c.keep)
	c.report(errors.Join(err, c.keep.Close()))
	c.mu.Lock()
	c.settled = true
	left = append(left, c.rest...)
	c.rest = nil
	var backErr error
	if len(left) > 0 {
		backErr = c.back(left)
	}
	c.mu.Unlock()
	c.report(backErr)
}

func (op *wasiOpen) giveAhead(b []byte) error {
	op.mu.Lock()
	defer op.mu.Unlock()
	op.ahead = append(op.ahead, b...)
	if op.inputWake != nil {
		op.inputWake()
	}
	return op.wakeWaitersLocked()
}
