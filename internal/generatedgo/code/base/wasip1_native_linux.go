//go:build linux

package base

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

func statTimes(st *syscall.Stat_t) (atime, ctime time.Time) {
	return time.Unix(st.Atim.Unix()), time.Unix(st.Ctim.Unix())
}

func hostSignalByNumber(sig int32) (hostSig syscall.Signal, known bool) {
	return syscall.Signal(sig), sig == 16 || sig == 30 || sig >= 32 && sig <= 64
}

const hostPollReportsFIFOEnd = true

const hostSendsWithoutWaiting = true

const hostPipeBuf = 4096

const hostWritesWithoutWaiting = true

var hostPipeNowaitRefused atomic.Bool

func hostSysPwritev2() (nr uintptr, ok bool) {
	switch runtime.GOARCH {
	case "amd64":
		return 328, true
	case "386":
		return 379, true
	case "arm":
		return 393, true
	case "arm64", "riscv64", "loong64":
		return 287, true
	}
	return 0, false
}

func hostPipeWriteNow(fd uintptr, bufs [][]byte) (n int, again, done bool, err error) {
	nr, known := hostSysPwritev2()
	if !known || hostPipeNowaitRefused.Load() {
		return 0, false, false, nil
	}
	iov, _ := hostIovecs(bufs)
	if len(iov) == 0 {
		return 0, false, true, nil
	}
	const rwfNowait = 0x8

	n, again, err = hostIO(func() (uintptr, syscall.Errno) {
		r, _, errno := syscall.Syscall6(nr, fd, uintptr(unsafe.Pointer(&iov[0])), uintptr(len(iov)), ^uintptr(0), ^uintptr(0), rwfNowait)
		runtime.KeepAlive(iov)
		return r, errno
	})
	if errors.Is(err, syscall.ENOSYS) || errors.Is(err, syscall.EINVAL) || errors.Is(err, syscall.EOPNOTSUPP) {
		hostPipeNowaitRefused.Store(true)
		return 0, false, false, nil
	}
	return n, again, true, err
}

func hostWakePipe() (r, w int, err error) {
	var p [2]int
	if err := syscall.Pipe2(p[:], syscall.O_CLOEXEC|syscall.O_NONBLOCK); err != nil {
		return -1, -1, os.NewSyscallError("pipe2", err)
	}
	return p[0], p[1], nil
}

func hostDupTo(fd, to int) error {
	return os.NewSyscallError("dup3", syscall.Dup3(fd, to, syscall.O_CLOEXEC))
}

func hostPollCall(fds []hostPoll, timeout time.Duration) (int, syscall.Errno) {
	var limit *syscall.Timespec
	if timeout >= 0 {
		ts := syscall.NsecToTimespec(int64(timeout))
		limit = &ts
	}
	var first *hostPoll
	if len(fds) > 0 {
		first = &fds[0]
	}
	n, _, errno := syscall.Syscall6(syscall.SYS_PPOLL, uintptr(unsafe.Pointer(first)), uintptr(len(fds)),
		uintptr(unsafe.Pointer(limit)), 0, 0, 0)
	return int(n), errno
}

const openPath = 0x200000

func lstatAt(dir *os.File, name string) (os.FileInfo, error) {
	rc, err := dir.SyscallConn()
	if err != nil {
		return nil, err
	}
	var fd int
	var openErr error
	if err := rc.Control(func(dirFd uintptr) {
		fd, openErr = syscall.Openat(int(dirFd), name, openPath|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	}); err != nil {
		return nil, err
	}
	if openErr != nil {
		return nil, &fs.PathError{Op: "openat", Path: name, Err: openErr}
	}
	f := os.NewFile(uintptr(fd), name)
	fi, err := f.Stat()
	if err = errors.Join(err, f.Close()); err != nil {
		return nil, err
	}
	return fi, nil
}

const hostThreadUmask = true

func hostOnMainThread() bool { return syscall.Gettid() == syscall.Getpid() }

func hostUnshareFS() error {
	if err := syscall.Unshare(syscall.CLONE_FS); err != nil {
		return os.NewSyscallError("unshare", err)
	}
	return nil
}

func chmodRefused(err error) bool { return errors.Is(err, syscall.EPERM) }

func hostFDLink(fd uintptr) (string, bool, error) {
	target, err := os.Readlink(hostFDPath(fd))
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return target, true, nil
}

func hostFDPath(fd uintptr) string { return "/proc/self/fd/" + strconv.FormatUint(uint64(fd), 10) }

func hostReopen(fd uintptr, flags int) (int, error) {
	path := hostFDPath(fd)
	reopened, err := syscall.Open(path, flags|syscall.O_CLOEXEC, 0)
	if err != nil {
		return -1, &os.PathError{Op: "open", Path: path, Err: err}
	}
	return reopened, nil
}

func hostReopensTerminal(fd uintptr) (bool, error) {
	var termios syscall.Termios
	if err := hostIoctl(fd, syscall.TCGETS, unsafe.Pointer(&termios)); err != nil {
		return false, unlessOtherKind(err)
	}
	var n uint32
	if err := hostIoctl(fd, syscall.TIOCGPTN, unsafe.Pointer(&n)); err != nil {
		return true, unlessOtherKind(err)
	}
	return false, nil
}

func hostReadable(fd uintptr) (int, error) {
	var n int32
	err := hostIoctl(fd, syscall.TIOCINQ, unsafe.Pointer(&n))
	return int(n), err
}

func readHostUmask() (os.FileMode, error) {

	mask, err := statusUmask("/proc/thread-self/status")
	if errors.Is(err, fs.ErrNotExist) {
		return statusUmask("/proc/self/status")
	}
	return mask, err
}

func statusUmask(path string) (os.FileMode, error) {
	status, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	_, rest, found := strings.Cut("\n"+string(status), "\nUmask:")
	if !found {
		return 0, fmt.Errorf("%s has no umask: %w", path, errors.ErrUnsupported)
	}
	value, _, _ := strings.Cut(rest, "\n")
	mask, err := strconv.ParseUint(strings.TrimSpace(value), 8, 32)
	if err != nil {
		return 0, fmt.Errorf("the umask in %s: %w", path, err)
	}
	return os.FileMode(mask).Perm(), nil
}

func osFileDirents(d *os.File) (names []hostName, err error) {
	rc, err := d.SyscallConn()
	if err != nil {
		return nil, err
	}
	if readErr := rc.Read(func(fd uintptr) bool {
		names, err = readHostDirents(int(fd))
		return true
	}); readErr != nil {
		return nil, readErr
	}
	return names, err
}

func readHostDirents(fd int) ([]hostName, error) {
	if _, err := syscall.Seek(fd, 0, 0); err != nil {
		return nil, os.NewSyscallError("lseek", err)
	}
	var entry syscall.Dirent
	const (
		reclenAt = unsafe.Offsetof(entry.Reclen)
		typeAt   = unsafe.Offsetof(entry.Type)
		nameAt   = unsafe.Offsetof(entry.Name)
	)
	var out []hostName
	buf := make([]byte, 32<<10)
	for {
		n, err := syscall.ReadDirent(fd, buf)
		if err == syscall.EINTR {
			continue
		}
		if err != nil {
			return nil, os.NewSyscallError("getdents", err)
		}
		if n <= 0 {
			return out, nil
		}
		for rest := buf[:n]; len(rest) > int(nameAt); {
			reclen := int(binary.NativeEndian.Uint16(rest[reclenAt:]))
			if reclen <= int(nameAt) || reclen > len(rest) {
				break
			}
			rec := rest[:reclen]
			rest = rest[reclen:]
			ino := binary.NativeEndian.Uint64(rec)
			if ino == 0 {
				continue
			}
			name := rec[nameAt:]
			for i, c := range name {
				if c == 0 {
					name = name[:i]
					break
				}
			}
			out = append(out, hostName{name: string(name), typ: rec[typeAt], ino: ino})
		}
	}
}

func hostPriority(which, who int) (int, error) {
	if which == hostPrioProcess && who == 0 {
		who = os.Getpid()
	}
	raw, err := syscall.Getpriority(which, who)
	if err != nil {
		return 0, err
	}
	return 20 - raw, nil
}

func setHostRESUID(ruid, euid, suid int) error { return syscall.Setresuid(ruid, euid, suid) }

func setHostRESGID(rgid, egid, sgid int) error { return syscall.Setresgid(rgid, egid, sgid) }

func hostUname() (Uname, error) {
	var name syscall.Utsname
	if err := syscall.Uname(&name); err != nil {
		return Uname{}, err
	}
	return Uname{
		Sysname:  utsnameField(name.Sysname[:]),
		Nodename: utsnameField(name.Nodename[:]),
		Release:  utsnameField(name.Release[:]),
		Version:  utsnameField(name.Version[:]),
		Machine:  utsnameField(name.Machine[:]),
	}, nil
}

func utsnameField[T int8 | uint8](raw []T) string {
	text := make([]byte, 0, len(raw))
	for _, c := range raw {
		if c == 0 {
			break
		}
		text = append(text, byte(c))
	}
	return string(text)
}

func hostAccess(path string, amode uint32, effective bool) (asked bool, err error) {
	return true, syscall.Faccessat(hostAtFDCWD, path, amode, hostAccessFlags(effective))
}

const hostAtFDCWD, hostAtEAccess, hostAtSymlinkNofollow = -100, 0x200, 0x100

func hostAccessFlags(effective bool) int {
	if effective {
		return hostAtEAccess
	}
	return 0
}

func atDirFile(dir *os.File, name, op string, call func(dirFd int) error) error {
	rc, err := dir.SyscallConn()
	if err != nil {
		return err
	}
	var callErr error
	if err := rc.Control(func(fd uintptr) { callErr = call(int(fd)) }); err != nil {
		return err
	}
	if callErr != nil {
		return &fs.PathError{Op: op, Path: name, Err: callErr}
	}
	return nil
}

func inRootDir(r *os.Root, name, op string, call func(dirFd int, elem string) error) error {
	trimmed := strings.TrimSuffix(name, "/")
	dirName, elem := path.Split(trimmed)
	if dirName == "" {
		dirName = "."
	}
	dir, err := r.OpenFile(dirName, openPath|syscall.O_DIRECTORY, 0)
	if err != nil {
		return err
	}
	return errors.Join(atDirFile(dir, name, op, func(dirFd int) error { return call(dirFd, elem+name[len(trimmed):]) }), dir.Close())
}

func rootAccess(r *os.Root, name string, amode uint32, effective bool) error {
	if strings.HasSuffix(name, "/") {
		dir, err := r.OpenFile(name, openPath|syscall.O_DIRECTORY, 0)
		if err != nil {
			return err
		}
		return errors.Join(atDirFile(dir, name, "faccessat", func(dirFd int) error {
			return syscall.Faccessat(dirFd, ".", amode, hostAccessFlags(effective))
		}), dir.Close())
	}
	return inRootDir(r, name, "faccessat", func(dirFd int, elem string) error {
		fd, err := syscall.Openat(dirFd, elem, openPath|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
		if err != nil {
			return err
		}
		var st syscall.Stat_t
		if err := errors.Join(syscall.Fstat(fd, &st), syscall.Close(fd)); err != nil {
			return err
		}
		if st.Mode&syscall.S_IFMT == syscall.S_IFLNK {
			return errors.ErrUnsupported
		}
		return syscall.Faccessat(dirFd, elem, amode, hostAccessFlags(effective)|hostAtSymlinkNofollow)
	})
}

const atRemoveDir = 0x200

func unlinkDirAt(dirFd int, elem string) error {
	p, err := syscall.BytePtrFromString(elem)
	if err != nil {
		return err
	}
	if _, _, errno := syscall.Syscall(syscall.SYS_UNLINKAT, uintptr(dirFd), uintptr(unsafe.Pointer(p)), atRemoveDir); errno != 0 {
		return errno
	}
	return nil
}

func (r rootFS) unlinkAt(name string) error {
	return inRootDir(r.root, name, "unlinkat", func(dirFd int, elem string) error {
		return syscall.Unlinkat(dirFd, elem)
	})
}

func (r rootFS) rmdirAt(name string) error {
	return inRootDir(r.root, name, "unlinkat", unlinkDirAt)
}

func (r rootFS) lchtimesAt(name string, atime, mtime time.Time) error {
	if strings.HasSuffix(name, "/") {
		return r.root.Chtimes(name, atime, mtime)
	}
	return inRootDir(r.root, name, "utimensat", func(dirFd int, elem string) error {
		return utimensatNoFollow(dirFd, elem, atime, mtime)
	})
}

func hostLchtimes(path string, atime, mtime time.Time) error {
	if err := utimensatNoFollow(hostAtFDCWD, path, atime, mtime); err != nil {
		return &fs.PathError{Op: "utimensat", Path: path, Err: err}
	}
	return nil
}

func utimensatNoFollow(dirFd int, name string, atime, mtime time.Time) error {
	p, err := syscall.BytePtrFromString(name)
	if err != nil {
		return err
	}
	times := [2]syscall.Timespec{utimensatTime(atime), utimensatTime(mtime)}
	if _, _, errno := syscall.Syscall6(syscall.SYS_UTIMENSAT, uintptr(dirFd), uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&times[0])), hostAtSymlinkNofollow, 0, 0); errno != 0 {
		return errno
	}
	return nil
}

func utimensatTime(t time.Time) syscall.Timespec {
	if t.IsZero() {
		return syscall.Timespec{Nsec: hostUtimeOmit}
	}
	return syscall.NsecToTimespec(t.UnixNano())
}

const hostUtimeOmit = (1 << 30) - 2

const hostDirOpen = openPath | syscall.O_DIRECTORY

func hostDirAt(f *os.File) (string, error) {
	var at string
	if !hostDescriptor(f, func(fd uintptr) { at = hostFDPath(fd) }) {
		return "", &fs.PathError{Op: "openroot", Path: f.Name(), Err: errors.ErrUnsupported}
	}
	if err := sameFileAt(f, at); err != nil {
		return "", &fs.PathError{Op: "openroot", Path: f.Name(), Err: errors.Join(errors.ErrUnsupported, err)}
	}
	return at, nil
}

func hostFDName(f *os.File) (string, error) {
	var name string
	var err error
	if !hostDescriptor(f, func(fd uintptr) { name, err = os.Readlink(hostFDPath(fd)) }) {
		return "", &fs.PathError{Op: "readlink", Path: f.Name(), Err: errors.ErrUnsupported}
	}
	if err != nil {
		return "", err
	}
	return name, sameFileAt(f, name)
}

func (r rootFS) openNoFollow(name string, flag int, perm os.FileMode) (File, error) {
	if strings.HasSuffix(name, "/") {
		return r.OpenFile(name, flag, perm)
	}
	var f *os.File
	err := inRootDir(r.root, name, "openat", func(dirFd int, elem string) error {
		fd, err := syscall.Openat(dirFd, elem, flag|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, unixModeBits(perm))
		if err != nil {
			return err
		}
		f = os.NewFile(uintptr(fd), r.root.Name()+"/"+name)
		return nil
	})
	switch {
	case err != nil && f != nil:

		return nil, errors.Join(err, f.Close())
	case err != nil:
		return nil, r.refused(err)
	}
	return f, nil
}

func hostFutimens(_ FS, f *os.File, atime, mtime time.Time) error {
	times := [2]syscall.Timespec{syscall.NsecToTimespec(atime.UnixNano()), syscall.NsecToTimespec(mtime.UnixNano())}
	return atDirFile(f, f.Name(), "futimens", func(fd int) error {
		if _, _, errno := syscall.Syscall6(syscall.SYS_UTIMENSAT, uintptr(fd), 0, uintptr(unsafe.Pointer(&times[0])), 0, 0, 0); errno != 0 {
			return errno
		}
		return nil
	})
}

var hostRecordLockCommands = [...]int{recordLockGet: 36, recordLockSet: 37, recordLockWait: 38}

const hostRecordLocksOfDescription = true

const hostPrioProcess = 0

func setHostPriority(which, who, nice int) error {
	if which != hostPrioProcess || who != 0 {
		return syscall.Setpriority(which, who, nice)
	}
	tasks, err := os.ReadDir("/proc/self/task")
	if err != nil {
		return err
	}
	for _, task := range tasks {
		tid, err := strconv.Atoi(task.Name())
		if err != nil {
			return fmt.Errorf("the thread /proc/self/task/%s: %w", task.Name(), err)
		}
		if err := syscall.Setpriority(which, tid, nice); err != nil && !errors.Is(err, syscall.ESRCH) {
			return err
		}
	}
	return nil
}

const hostAbstractSockets = true

const hostSOLinger = syscall.SO_LINGER

const hostTCPDeferAccept = syscall.TCP_DEFER_ACCEPT

func hostSocketFD(domain, typ int) (int, error) {
	fd, err := syscall.Socket(domain, typ|syscall.SOCK_NONBLOCK|syscall.SOCK_CLOEXEC, 0)
	return fd, os.NewSyscallError("socket", err)
}

func hostSocketPairFDs(typ int) ([2]int, error) {
	fds, err := syscall.Socketpair(syscall.AF_UNIX, typ|syscall.SOCK_NONBLOCK|syscall.SOCK_CLOEXEC, 0)
	return fds, os.NewSyscallError("socketpair", err)
}

func hostAcceptFD(fd int) (int, error) {
	conn, _, err := syscall.Accept4(fd, syscall.SOCK_NONBLOCK|syscall.SOCK_CLOEXEC)
	return conn, os.NewSyscallError("accept4", err)
}

func hostSyscall(number int64, args [6]uint64, ptrs uint32, mem []byte) (int64, error) {
	n, ok := hostSyscallNumber(number)
	if !ok {
		return 0, syscall.ENOSYS
	}
	return hostRawSyscall(n, args, ptrs, mem)
}

func (w *WasiStubs) openFIFOWatched(m *Module, openFile func(name string, flag int, perm os.FileMode) (File, error), name string, flag int, perm os.FileMode) (File, int32, bool) {

	if _, err := os.Stat("/proc/self/fd"); errors.Is(err, fs.ErrNotExist) {
		return nil, _wasiESUCCESS, false
	} else if err != nil {
		return nil, w.guestErrno("path_open", err), true
	}
	fw, err := newFIFOWatch()
	if err != nil {

		w.reportError("path_open", err)
		return nil, _wasiESUCCESS, false
	}
	var f File
	if err := makeRuntimeDescriptors(func() error {
		var err error
		if f, err = openFile(name, flag|syscall.O_NONBLOCK, perm); err != nil {
			return err
		}
		f, err = keepRuntimeOpened(f)
		return err
	}); err != nil {
		return nil, w.guestErrno("path_open", errors.Join(err, fw.Close())), true
	}
	ended := false
	defer func() {
		if !ended {

			w.reportError("path_open", errors.Join(fw.Close(), f.Close()))
		}
	}()
	opened, err := w.awaitFIFOWriter(m, fw, f)
	ended = true
	err = errors.Join(err, fw.Close())
	if err == nil && opened {
		return f, _wasiESUCCESS, true
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return nil, w.guestErrno("path_open", err), true
	}
	return nil, _wasiEINTR, true
}

func (w *WasiStubs) awaitFIFOWriter(m *Module, fw *fifoWatch, f File) (bool, error) {
	st, err := f.Stat()
	if err != nil {
		return false, err
	}
	if st.Mode()&os.ModeNamedPipe == 0 {
		return true, nil
	}
	if err := fw.watch(f); err != nil {
		return false, err
	}
	interrupted := false
	for {
		if err := fw.drain(); err != nil {
			return false, err
		}
		found, err := fw.hasWriter(f)
		switch {
		case err != nil:
			return false, err
		case found:
			if interrupted {

				w.keepInterrupt(m)
			}
			return true, nil
		case interrupted:
			return false, nil
		}
		set := []hostWaitFD{{stream: fw.events, want: hostWantInput}, {stream: f, want: hostWantInput}}
		if interrupted, err = w.waitHostInterruptibly(m, "path_open", set, time.Time{}); err != nil {
			return false, err
		}
	}
}

const spliceFNonblock = 0x02

type fifoWatch struct {
	events *os.File
	fd     int
	tee    [2]int
}

func newFIFOWatch() (fw *fifoWatch, err error) {
	err = makeRuntimeDescriptors(func() error {
		fd, err := syscall.InotifyInit1(syscall.IN_NONBLOCK | syscall.IN_CLOEXEC)
		if err != nil {
			return os.NewSyscallError("inotify_init1", err)
		}
		if fd, err = keepRuntimeFD(fd); err != nil {
			return err
		}
		fw = &fifoWatch{events: os.NewFile(uintptr(fd), "inotify"), fd: fd}
		if err := syscall.Pipe2(fw.tee[:], syscall.O_NONBLOCK|syscall.O_CLOEXEC); err != nil {
			return errors.Join(os.NewSyscallError("pipe2", err), fw.events.Close())
		}
		if fw.tee[0], err = keepRuntimeFD(fw.tee[0]); err != nil {
			return errors.Join(err, hostCloseFD(fw.tee[1]), fw.events.Close())
		}
		if fw.tee[1], err = keepRuntimeFD(fw.tee[1]); err != nil {
			return errors.Join(err, hostCloseFD(fw.tee[0]), fw.events.Close())
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return fw, nil
}

func (fw *fifoWatch) Close() error {
	return errors.Join(fw.events.Close(), hostCloseFD(fw.tee[0]), hostCloseFD(fw.tee[1]))
}

func (fw *fifoWatch) watch(f File) error {
	var err error
	if !hostDescriptor(f, func(fd uintptr) { _, err = syscall.InotifyAddWatch(fw.fd, hostFDPath(fd), syscall.IN_OPEN) }) {
		return fmt.Errorf("%s has no descriptor of the host's", f.Name())
	}
	return os.NewSyscallError("inotify_add_watch", err)
}

func (fw *fifoWatch) drain() error {

	buf := make([]byte, syscall.SizeofInotifyEvent+syscall.NAME_MAX+1)
	for {
		_, err := syscall.Read(fw.fd, buf)
		switch {
		case err == nil, errors.Is(err, syscall.EINTR):
			continue
		case errors.Is(err, syscall.EAGAIN):
			return nil
		}
		return os.NewSyscallError("read", err)
	}
}

func (fw *fifoWatch) hasWriter(f File) (bool, error) {
	var n int64
	var err error
	if !hostDescriptor(f, func(fd uintptr) {
		for {
			if n, err = syscall.Tee(int(fd), fw.tee[1], 1, spliceFNonblock); !errors.Is(err, syscall.EINTR) {
				return
			}
		}
	}) {
		return false, fmt.Errorf("%s has no descriptor of the host's", f.Name())
	}
	switch {
	case errors.Is(err, syscall.EAGAIN), err == nil && n > 0:
		return true, nil
	case err != nil:
		return false, os.NewSyscallError("tee", err)
	}
	set := []hostWaitFD{{stream: f, want: hostWantInput}}
	if err := waitHostReady(set, time.Now(), nil); err != nil {
		return false, err
	}
	return set[0].ready, nil
}

func blockThreadSignal(sig syscall.Signal) (restore func() error, err error) {
	const sigBlock, sigSetmask = 0, 2
	set, old := uint64(1)<<(sig-1), uint64(0)
	if _, _, errno := syscall.RawSyscall6(syscall.SYS_RT_SIGPROCMASK, sigBlock, uintptr(unsafe.Pointer(&set)), uintptr(unsafe.Pointer(&old)), 8, 0, 0); errno != 0 {
		return nil, os.NewSyscallError("rt_sigprocmask", errno)
	}
	return func() error {
		if _, _, errno := syscall.RawSyscall6(syscall.SYS_RT_SIGPROCMASK, sigSetmask, uintptr(unsafe.Pointer(&old)), 0, 8, 0, 0); errno != 0 {
			return os.NewSyscallError("rt_sigprocmask", errno)
		}
		return nil
	}, nil
}

type hostSiginfo struct {
	signo, errno, code int32
	_                  [unsafe.Sizeof(uintptr(0))/4 - 1]int32
	pid, uid, status   int32
	_                  [128 - 24]byte
}
