//go:build darwin

package base

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"syscall"
	"time"
	"unsafe"
)

func statTimes(st *syscall.Stat_t) (atime, ctime time.Time) {
	return time.Unix(st.Atimespec.Unix()), time.Unix(st.Ctimespec.Unix())
}

func hostSignalByNumber(sig int32) (hostSig syscall.Signal, known bool) {
	return 0, false
}

func lstatAt(dir *os.File, name string) (os.FileInfo, error) {
	return nil, &fs.PathError{Op: "lstatat", Path: name, Err: errors.ErrUnsupported}
}

const hostThreadUmask = false

func hostOnMainThread() bool { return false }

func hostUnshareFS() error { return errors.ErrUnsupported }

func chmodRefused(err error) bool {
	return errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EFTYPE)
}

func hostFDLink(fd uintptr) (string, bool, error) {
	var st syscall.Stat_t
	if err := syscall.Fstat(int(fd), &st); err != nil {
		return "", false, os.NewSyscallError("fstat", err)
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFCHR {
		return "", false, nil
	}
	name, errno := hostDescriptorPath(fd)
	if errno != 0 {
		return "", false, os.NewSyscallError("fcntl", errno)
	}
	return name, true, nil
}

func hostReopen(fd uintptr, flags int) (int, error) { return -1, errors.ErrUnsupported }

func hostReopensTerminal(fd uintptr) (bool, error) { return false, nil }

func (w *WasiStubs) openFIFOWatched(m *Module, openFile func(name string, flag int, perm os.FileMode) (File, error), name string, flag int, perm os.FileMode) (File, int32, bool) {
	return nil, _wasiESUCCESS, false
}

const hostFIONREAD = 0x4004667f

func hostReadable(fd uintptr) (int, error) {
	var n int32
	err := hostIoctl(fd, hostFIONREAD, unsafe.Pointer(&n))
	return int(n), err
}

func readHostUmask() (os.FileMode, error) {
	return 0, fmt.Errorf("the umask of the host process cannot be read without changing it: %w", errors.ErrUnsupported)
}

func osFileDirents(d *os.File) ([]hostName, error) {
	if _, err := d.Seek(0, 0); err != nil {
		return nil, err
	}
	entries, err := d.ReadDir(-1)
	if err != nil {
		return nil, err
	}
	names := make([]hostName, 0, len(entries)+2)
	names = append(names, hostName{name: ".", typ: syscall.DT_DIR}, hostName{name: "..", typ: syscall.DT_DIR})
	for _, e := range entries {

		names = append(names, hostName{name: e.Name(), typ: uint8(unixTypeBits(e.Type()) >> 12)})
	}
	return names, nil
}

const hostPollReportsFIFOEnd = false

const hostSendsWithoutWaiting = false

const hostPipeBuf = 512

const hostWritesWithoutWaiting = false

const hostPipeMaxSize = 65536

func hostPipeWriteNow(fd uintptr, bufs [][]byte) (n int, again, done bool, err error) {
	var st syscall.Stat_t
	if err := syscall.Fstat(int(fd), &st); err != nil {
		return 0, false, true, os.NewSyscallError("fstat", err)
	}
	if st.Nlink > 0 {
		return 0, false, false, nil
	}
	total := 0
	for _, buf := range bufs {
		total += len(buf)
	}
	room := hostPipeMaxSize - int(st.Size)
	if room <= 0 || total <= hostPipeBuf && room < total {
		ready := []bool{false}
		if err := hostWaitReady([]uintptr{fd}, []int{hostWantRoom}, ready, nil, time.Now(), -1); err != nil {
			return 0, false, true, err
		}
		if !ready[0] {
			return 0, true, true, nil
		}
		room = total
	}
	n, again, err = writevRaw(fd, leadingBytes(bufs, room))
	return n, again, true, err
}

const (
	hostSysRecvmsg = syscall.SYS_RECVMSG
	hostSysSendmsg = syscall.SYS_SENDMSG
	hostSysConnect = syscall.SYS_CONNECT

	hostSysGetsockopt = syscall.SYS_GETSOCKOPT
)

func hostWakePipe() (r, w int, err error) {
	var p [2]int
	syscall.ForkLock.RLock()
	err = syscall.Pipe(p[:])
	if err == nil {
		syscall.CloseOnExec(p[0])
		syscall.CloseOnExec(p[1])
	}
	syscall.ForkLock.RUnlock()
	if err != nil {
		return -1, -1, os.NewSyscallError("pipe", err)
	}
	for _, fd := range p {
		if err := syscall.SetNonblock(fd, true); err != nil {
			return -1, -1, errors.Join(os.NewSyscallError("fcntl", err), hostCloseFD(p[0]), hostCloseFD(p[1]))
		}
	}
	return p[0], p[1], nil
}

func hostDupTo(fd, to int) error {
	syscall.ForkLock.RLock()
	defer syscall.ForkLock.RUnlock()
	if err := syscall.Dup2(fd, to); err != nil {
		return os.NewSyscallError("dup2", err)
	}
	syscall.CloseOnExec(to)
	return nil
}

func hostPollCall(fds []hostPoll, timeout time.Duration) (int, syscall.Errno) {
	ms := -1
	if timeout >= 0 {

		ms = int((min(timeout, math.MaxInt32*time.Millisecond) + time.Millisecond - 1) / time.Millisecond)
	}
	var first *hostPoll
	if len(fds) > 0 {
		first = &fds[0]
	}
	n, _, errno := syscall.Syscall(syscall.SYS_POLL, uintptr(unsafe.Pointer(first)), uintptr(len(fds)), uintptr(ms))
	return int(n), errno
}

func hostPriority(which, who int) (int, error) {
	return syscall.Getpriority(which, who)
}

func setHostPriority(which, who, nice int) error {
	return syscall.Setpriority(which, who, nice)
}

func setHostRESUID(ruid, euid, suid int) error {
	if suid != -1 && suid != euid {
		return syscall.EINVAL
	}
	return syscall.Setreuid(ruid, euid)
}

func setHostRESGID(rgid, egid, sgid int) error {
	if sgid != -1 && sgid != egid {
		return syscall.EINVAL
	}
	return syscall.Setregid(rgid, egid)
}

func hostUname() (Uname, error) {
	var fields [5]string
	for i, key := range [...]string{"kern.ostype", "kern.hostname", "kern.osrelease", "kern.version", "hw.machine"} {
		value, err := syscall.Sysctl(key)
		if err != nil {
			return Uname{}, err
		}
		fields[i] = value
	}
	return Uname{Sysname: fields[0], Nodename: fields[1], Release: fields[2], Version: fields[3], Machine: fields[4]}, nil
}

func hostAccess(path string, amode uint32, effective bool) (asked bool, err error) {
	if effective && (os.Geteuid() != os.Getuid() || os.Getegid() != os.Getgid()) {
		return false, nil
	}
	return true, syscall.Access(path, amode)
}

func rootAccess(r *os.Root, name string, amode uint32, effective bool) error {
	return errors.ErrUnsupported
}

func (r rootFS) unlinkAt(name string) error {
	return lstatRemove(r.root.Lstat, r.root.Remove, name, false)
}
func (r rootFS) rmdirAt(name string) error {
	return lstatRemove(r.root.Lstat, r.root.Remove, name, true)
}

func (r rootFS) lchtimesAt(name string, atime, mtime time.Time) error {
	return lstatChtimes(r.root.Lstat, r.root.Chtimes, name, atime, mtime)
}

func (r rootFS) openNoFollow(name string, flag int, perm os.FileMode) (File, error) {
	return lstatOpen(r.root.Lstat, r.OpenFile, name, flag, perm)
}

func hostLchtimes(path string, atime, mtime time.Time) error {
	return lstatChtimes(os.Lstat, os.Chtimes, path, atime, mtime)
}

func hostFutimens(fsys FS, f *os.File, atime, mtime time.Time) error {
	switch fsys := fsys.(type) {
	case osFS:
		name, err := hostFDName(f)
		if err != nil {
			return err
		}
		return os.Chtimes(name, atime, mtime)
	case rootFS:
		name, err := rootRelName(fsys, f)
		if err != nil {
			return err
		}
		return fsys.Chtimes(name, atime, mtime)
	}
	return errors.ErrUnsupported
}

const hostDirOpen = syscall.O_RDONLY | syscall.O_DIRECTORY

func hostDirAt(f *os.File) (string, error) {
	_, err := hostFDName(f)
	return "", err
}

const hostMaxPathLen = 1024

func hostFDName(f *os.File) (string, error) {
	var (
		name  string
		errno syscall.Errno
	)
	if !hostDescriptor(f, func(fd uintptr) { name, errno = hostDescriptorPath(fd) }) {
		return "", &fs.PathError{Op: "fcntl", Path: f.Name(), Err: errors.ErrUnsupported}
	}
	if errno != 0 {
		return "", &fs.PathError{Op: "fcntl", Path: f.Name(), Err: errno}
	}
	return name, sameFileAt(f, name)
}

func hostDescriptorPath(fd uintptr) (string, syscall.Errno) {
	var buf [hostMaxPathLen]byte
	if _, _, errno := syscall.Syscall(syscall.SYS_FCNTL, fd, syscall.F_GETPATH, uintptr(unsafe.Pointer(&buf[0]))); errno != 0 {
		return "", errno
	}
	end := bytes.IndexByte(buf[:], 0)
	if end < 0 {
		return "", syscall.ENAMETOOLONG
	}
	return string(buf[:end]), 0
}

var hostRecordLockCommands = [...]int{recordLockGet: syscall.F_GETLK, recordLockSet: syscall.F_SETLK, recordLockWait: syscall.F_SETLKW}

const hostRecordLocksOfDescription = false

const hostAbstractSockets = false

const hostSOLinger = syscall.SO_LINGER_SEC

const hostSOReusePort = syscall.SO_REUSEPORT

const hostTCPDeferAccept = -1

func hostSocketFD(domain, typ int) (int, error) {
	syscall.ForkLock.RLock()
	defer syscall.ForkLock.RUnlock()
	fd, err := syscall.Socket(domain, typ, 0)
	if err != nil {
		return -1, os.NewSyscallError("socket", err)
	}
	return fd, socketFDMade(fd)
}

func hostSocketPairFDs(typ int) ([2]int, error) {
	syscall.ForkLock.RLock()
	defer syscall.ForkLock.RUnlock()
	fds, err := syscall.Socketpair(syscall.AF_UNIX, typ, 0)
	if err != nil {
		return fds, os.NewSyscallError("socketpair", err)
	}
	if err := socketFDMade(fds[0]); err != nil {
		return fds, errors.Join(err, hostCloseFD(fds[1]))
	}
	if err := socketFDMade(fds[1]); err != nil {
		return fds, errors.Join(err, hostCloseFD(fds[0]))
	}
	return fds, nil
}

func hostAcceptFD(fd int) (int, error) {

	blocking, err := descriptorBlocks(fd)
	if err != nil {
		return -1, err
	}
	if !blocking {
		syscall.ForkLock.RLock()
		defer syscall.ForkLock.RUnlock()
	}
	conn, _, err := syscall.Accept(fd)
	if err != nil {
		return -1, os.NewSyscallError("accept", err)
	}
	return conn, socketFDMade(conn)
}

func blockThreadSignal(sig syscall.Signal) (restore func() error, err error) {
	const sigBlock, sigSetmask = 1, 3
	set, old := uint32(1)<<(sig-1), uint32(0)
	if _, _, errno := syscall.RawSyscall(syscall.SYS___PTHREAD_SIGMASK, sigBlock, uintptr(unsafe.Pointer(&set)), uintptr(unsafe.Pointer(&old))); errno != 0 {
		return nil, os.NewSyscallError("pthread_sigmask", errno)
	}
	return func() error {
		if _, _, errno := syscall.RawSyscall(syscall.SYS___PTHREAD_SIGMASK, sigSetmask, uintptr(unsafe.Pointer(&old)), 0); errno != 0 {
			return os.NewSyscallError("pthread_sigmask", errno)
		}
		return nil
	}, nil
}

type hostSiginfo struct {
	signo, errno, code, pid, uid, status int32
	_                                    [104 - 24]byte
}

func socketFDMade(fd int) error {
	syscall.CloseOnExec(fd)
	if err := syscall.SetNonblock(fd, true); err != nil {
		return errors.Join(os.NewSyscallError("fcntl", err), hostCloseFD(fd))
	}
	return nil
}

func hostSyscall(number int64, args [6]uint64, ptrs uint32, mem []byte) (int64, error) {
	switch number {
	case linuxSysGettimeofday:
		return hostRawSyscall(syscall.SYS_GETTIMEOFDAY, [6]uint64{args[0], args[1]}, ptrs&0b11, mem)
	case linuxSysGetrandom:
		return hostGetrandom(args, ptrs, mem)
	}
	return 0, syscall.ENOSYS
}

const (
	linuxGrndNonblock = 0x1
	linuxGrndRandom   = 0x2
	linuxGrndInsecure = 0x4
)

const (
	hostSysGetentropy = 500
	hostGetentropyMax = 256
)

func hostGetrandom(args [6]uint64, ptrs uint32, mem []byte) (int64, error) {
	buf, n, flags := args[0], args[1], args[2]
	if flags&^(linuxGrndNonblock|linuxGrndRandom|linuxGrndInsecure) != 0 ||
		flags&(linuxGrndRandom|linuxGrndInsecure) == linuxGrndRandom|linuxGrndInsecure {
		return 0, syscall.EINVAL
	}
	if n == 0 {
		return 0, nil
	}
	if ptrs&1 == 0 || buf > uint64(len(mem)) || n > uint64(len(mem))-buf {
		return 0, syscall.EFAULT
	}
	for done := uint64(0); done < n; {
		chunk := min(n-done, hostGetentropyMax)
		if _, err := hostRawSyscall(hostSysGetentropy, [6]uint64{buf + done, chunk}, 0b1, mem); err != nil {
			return 0, err
		}
		done += chunk
	}
	return int64(n), nil
}
