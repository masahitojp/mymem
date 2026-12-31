//go:build darwin || linux

package base

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
)

const hostDescriptorsSupported = true

const hostDescriptorFloor = 1024

var hostTable struct {
	active atomic.Bool

	making sync.RWMutex

	mu sync.Mutex

	started bool

	adoptable bool

	given map[int]bool

	held map[int]*WasiStubs

	reserved map[int]hostIdentity

	standard [3]map[*WasiStubs]bool

	files map[int]*os.File

	placeholder int
}

func startHostNumbers(files map[int32]*os.File) error {
	hostTable.active.Store(true)
	hostTable.mu.Lock()
	defer hostTable.mu.Unlock()
	if hostTable.given == nil {
		hostTable.given = map[int]bool{}
	}
	given := hostTable.given
	for _, f := range files {
		if f == nil {
			continue
		}
		if err := withHostDescriptor(f, func(fd uintptr) error {
			given[int(fd)] = true
			return nil
		}); err != nil {
			hostTable.started = true
			return err
		}
	}
	if hostTable.started {
		for fd := range given {
			delete(hostTable.reserved, fd)
		}
		return nil
	}
	hostTable.started = true

	r, wr, err := os.Pipe()
	if err != nil {
		return err
	}
	if err := errors.Join(r.Close(), wr.Close()); err != nil {
		return err
	}
	open, err := openHostDescriptors()
	if err != nil {
		return err
	}
	hostTable.reserved = map[int]hostIdentity{}
	for _, fd := range open {
		if id, ok := hostIdentityOf(fd); ok && !given[fd] {
			hostTable.reserved[fd] = id
		}
	}
	hostTable.adoptable = true
	return nil
}

type hostIdentity struct {
	dev, ino uint64
	mode     uint32
}

func hostIdentityOf(fd int) (id hostIdentity, ok bool) {
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		return id, false
	}
	return hostIdentity{dev: uint64(st.Dev), ino: uint64(st.Ino), mode: uint32(st.Mode) & syscall.S_IFMT}, true
}

func reservedLocked(fd int) bool {
	if !hostTable.adoptable {
		_, open := hostIdentityOf(fd)
		return open && hostTable.held[fd] == nil && !hostTable.given[fd] && (fd > 2 || len(hostTable.standard[fd]) == 0)
	}
	id, ok := hostTable.reserved[fd]
	if !ok {
		return false
	}
	if now, open := hostIdentityOf(fd); open && now == id {
		return true
	}
	delete(hostTable.reserved, fd)
	return false
}

var hostDescriptorsDir = "/dev/fd"

func openHostDescriptors() ([]int, error) {
	dir, err := os.Open(hostDescriptorsDir)
	if err != nil {
		return nil, err
	}

	names, err := dir.Readdirnames(-1)
	if err := errors.Join(err, dir.Close()); err != nil {
		return nil, err
	}
	var open []int
	for _, name := range names {
		fd, err := strconv.Atoi(name)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", hostDescriptorsDir, err)
		}
		if _, err := descriptorFlags(fd, syscall.F_GETFD); err == nil {
			open = append(open, fd)
		}
	}
	slices.Sort(open)
	return open, nil
}

func runtimeFloor() int {
	if hostTable.active.Load() {
		return hostDescriptorFloor
	}
	return 0
}

func dupFrom(fd, min int) (int, error) {
	r, _, errno := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), syscall.F_DUPFD_CLOEXEC, uintptr(min))
	if errno == syscall.EINVAL && min > 0 {
		errno = syscall.EMFILE
	}
	if errno != 0 {
		return -1, os.NewSyscallError("fcntl", errno)
	}
	return int(r), nil
}

func descriptorBlocks(fd int) (bool, error) {
	flags, err := descriptorFlags(fd, syscall.F_GETFL)
	if err != nil {
		return false, os.NewSyscallError("fcntl", err)
	}
	return flags&syscall.O_NONBLOCK == 0, nil
}

func makeRuntimeDescriptors(make func() error) error {
	hostTable.making.RLock()
	defer hostTable.making.RUnlock()
	return make()
}

func keepRuntimeFD(fd int) (int, error) {
	if !hostTable.active.Load() || fd >= hostDescriptorFloor {
		return fd, nil
	}
	moved, err := dupFrom(fd, hostDescriptorFloor)
	return moved, errors.Join(err, hostCloseFD(fd))
}

func keepRuntimeFile(f *os.File) (*os.File, error) {
	if !hostTable.active.Load() {
		return f, nil
	}
	return moveFile(f, nil)
}

func (w *WasiStubs) guestFile(f *os.File, nonblock bool) (*os.File, error) {
	if !w.hostFamily() {
		return keepRuntimeFile(f)
	}
	return moveFile(f, func(fd int) error {
		return os.NewSyscallError("fcntl", syscall.SetNonblock(fd, nonblock))
	})
}

func (w *WasiStubs) acceptedMode(conn int, fdflags int32) error {
	if !w.hostFamily() {
		return nil
	}
	return os.NewSyscallError("fcntl", syscall.SetNonblock(conn, fdflags&wasiFdflagNonblock != 0))
}

func (w *WasiStubs) guestOpened(f File, nonblock bool) (File, error) {
	if file, ok := f.(*os.File); ok {
		return w.guestFile(file, nonblock)
	}
	return f, nil
}

func moveFile(f *os.File, setMode func(fd int) error) (*os.File, error) {
	moved := -1
	err := withHostDescriptor(f, func(fd uintptr) error {
		if setMode != nil {
			if err := setMode(int(fd)); err != nil {
				return err
			}
		} else if fd >= hostDescriptorFloor {
			return nil
		}
		var err error
		moved, err = dupFrom(int(fd), hostDescriptorFloor)
		return err
	})
	if err != nil {
		return nil, errors.Join(err, f.Close())
	}
	if moved < 0 {
		return f, nil
	}
	nf := os.NewFile(uintptr(moved), f.Name())
	if err := f.Close(); err != nil {
		return nil, errors.Join(err, nf.Close())
	}
	return nf, nil
}

func runtimeFile(make func() (*os.File, error)) (*os.File, error) {
	var f *os.File
	err := makeRuntimeDescriptors(func() error {
		var err error
		if f, err = make(); err != nil || f == nil {
			return err
		}
		f, err = keepRuntimeFile(f)
		return err
	})
	return f, err
}

func keepRuntimeOpened(f File) (File, error) {
	if file, ok := f.(*os.File); ok {
		return keepRuntimeFile(file)
	}
	return f, nil
}

func hostPlaceholder() (int, error) {
	if hostTable.placeholder != 0 {
		return hostTable.placeholder, nil
	}
	r, wr, err := hostWakePipe()
	if err != nil {
		return -1, err
	}
	if err := hostCloseFD(wr); err != nil {
		return -1, errors.Join(err, hostCloseFD(r))
	}
	if r, err = keepRuntimeFD(r); err != nil {
		return -1, err
	}
	hostTable.placeholder = r
	return r, nil
}

func (w *WasiStubs) withSlotSourceLocked(op *wasiOpen, use func(fd int) error) error {
	if conn := w.entryHostConnLocked(op); conn != nil {
		return withHostDescriptor(conn, func(fd uintptr) error { return use(int(fd)) })
	}
	fd, err := hostPlaceholder()
	if err != nil {
		return err
	}
	return use(fd)
}

func (w *WasiStubs) hostSlotLocked(op *wasiOpen, min int32) (int32, error) {
	fds := w.fdsLocked()

	hostTable.making.Lock()
	defer hostTable.making.Unlock()
	hostTable.mu.Lock()
	defer hostTable.mu.Unlock()
	for {
		fd := -1
		if err := w.withSlotSourceLocked(op, func(src int) error {
			var err error
			fd, err = dupFrom(src, int(min))
			return err
		}); err != nil {
			return -1, err
		}
		if fd >= hostDescriptorFloor {
			return -1, errors.Join(syscall.EMFILE, hostCloseFD(fd))
		}
		if fds[int32(fd)] == nil && fd <= 2 && w.entryHostConnLocked(op) != nil {
			w.shareStandardLocked(int32(fd))
			return int32(fd), nil
		}
		w.holdLocked(fd)
		if fds[int32(fd)] == nil {
			return int32(fd), nil
		}
		if err := w.withSlotSourceLocked(nil, func(src int) error { return hostDupTo(src, fd) }); err != nil {
			return -1, err
		}
		min = int32(fd) + 1
	}
}

func (w *WasiStubs) shareStandardLocked(fd int32) {
	if hostTable.standard[fd] == nil {
		hostTable.standard[fd] = map[*WasiStubs]bool{}
	}
	hostTable.standard[fd][w] = true
	delete(hostTable.reserved, int(fd))
}

type standardNumber int

func (n standardNumber) SyscallConn() (syscall.RawConn, error) { return n, nil }

func (n standardNumber) Control(f func(fd uintptr)) error {
	f(uintptr(n))
	return nil
}

func (n standardNumber) Read(f func(fd uintptr) bool) error  { return errors.ErrUnsupported }
func (n standardNumber) Write(f func(fd uintptr) bool) error { return errors.ErrUnsupported }

func (w *WasiStubs) standardNumberLocked(fd int32) syscall.Conn {
	if fd < 0 || fd > 2 || !w.hostFamily() {
		return nil
	}
	hostTable.mu.Lock()
	defer hostTable.mu.Unlock()
	if !hostTable.standard[fd][w] {
		return nil
	}
	return standardNumber(fd)
}

func (w *WasiStubs) hostSlotHeld(fd int32) bool {
	hostTable.mu.Lock()
	defer hostTable.mu.Unlock()
	return hostTable.held[int(fd)] == w || fd <= 2 && hostTable.standard[fd][w]
}

func (w *WasiStubs) holdLocked(fd int) {
	if hostTable.held == nil {
		hostTable.held = map[int]*WasiStubs{}
	}
	hostTable.held[fd] = w
}

func (w *WasiStubs) placeHostSlotLocked(to int32, src *wasiOpen) error {
	if to < 0 || to >= hostDescriptorFloor {
		return syscall.EBADF
	}

	hostTable.mu.Lock()
	owned := hostTable.held[int(to)] == w || to <= 2 && hostTable.standard[to][w]
	hostTable.mu.Unlock()
	if !owned {
		hostTable.making.Lock()
		defer hostTable.making.Unlock()
	}
	hostTable.mu.Lock()
	defer hostTable.mu.Unlock()
	if to <= 2 && w.ownStandard[to] && hostTable.held[int(to)] != w {
		return nil
	}
	if owner, held := hostTable.held[int(to)]; held && owner != w || reservedLocked(int(to)) {
		return syscall.EBUSY
	}
	if err := w.withSlotSourceLocked(src, func(fd int) error { return hostDupTo(fd, int(to)) }); err != nil {
		return err
	}
	if to <= 2 && w.entryHostConnLocked(src) != nil {
		delete(hostTable.held, int(to))
		w.shareStandardLocked(to)
		return nil
	}
	w.holdLocked(int(to))
	return nil
}

func (w *WasiStubs) releaseHostSlotLocked(fd int32) error {
	hostTable.mu.Lock()
	defer hostTable.mu.Unlock()
	if made, adopted := w.adopted[fd]; adopted {
		delete(w.adopted, fd)
		if now, open := hostIdentityOf(int(fd)); !open || now != made {
			delete(hostTable.held, int(fd))
			return nil
		}
	}
	if fd <= 2 && hostTable.standard[fd][w] {
		delete(hostTable.standard[fd], w)
		if len(hostTable.standard[fd]) > 0 {
			return nil
		}
		return closeHostSlotLocked(int(fd))
	}
	if hostTable.held[int(fd)] != w {
		return nil
	}
	delete(hostTable.held, int(fd))
	return closeHostSlotLocked(int(fd))
}

func closeHostSlotLocked(fd int) error {
	if f := hostTable.files[fd]; f != nil {
		delete(hostTable.files, fd)
		return f.Close()
	}
	return hostCloseFD(fd)
}

func (w *WasiStubs) leaveStandardNumbersLocked() {
	hostTable.mu.Lock()
	defer hostTable.mu.Unlock()
	for fd := range hostTable.standard {
		delete(hostTable.standard[fd], w)
	}
}

func (w *WasiStubs) adoptHostLocked(fd int32) *wasiOpen {
	if fd <= 2 || fd >= hostDescriptorFloor {
		return nil
	}
	hostTable.making.Lock()
	defer hostTable.making.Unlock()
	hostTable.mu.Lock()
	defer hostTable.mu.Unlock()
	if !hostTable.adoptable || hostTable.held[int(fd)] != nil || reservedLocked(int(fd)) {
		return nil
	}
	made, open := hostIdentityOf(int(fd))
	if !open {
		return nil
	}
	op, err := hostDescriptorEntry(int(fd), "/dev/fd/"+strconv.Itoa(int(fd)), false)
	if err != nil {
		w.reportLater("host_descriptors", err)
		return nil
	}
	w.holdLocked(int(fd))
	w.setSlotLocked(fd, op)
	if w.adopted == nil {
		w.adopted = map[int32]hostIdentity{}
	}
	w.adopted[fd] = made
	return op
}

func hostCloseOnExec(fd int) bool {
	flags, err := descriptorFlags(fd, syscall.F_GETFD)
	return err != nil || flags&syscall.FD_CLOEXEC != 0
}

func hostCloseOnExecMark(fd int, set, value bool) (uint32, error) {
	flags, err := descriptorFlags(fd, syscall.F_GETFD)
	if err != nil {
		return 0, os.NewSyscallError("fcntl", err)
	}
	old := uint32(flags & syscall.FD_CLOEXEC)
	if set {
		flags &^= syscall.FD_CLOEXEC
		if value {
			flags |= syscall.FD_CLOEXEC
		}
		if _, _, errno := syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), syscall.F_SETFD, uintptr(flags)); errno != 0 {
			return 0, os.NewSyscallError("fcntl", errno)
		}
	}
	return old, nil
}

func (w *WasiStubs) inheritedOutside() []commandDescriptor {
	if !w.hostNumbered() {
		return nil
	}
	open, err := openHostDescriptors()
	if err != nil {
		w.reportError("proc_spawn", err)
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	hostTable.mu.Lock()
	defer hostTable.mu.Unlock()
	var out []commandDescriptor
	for _, fd := range open {
		if fd <= 2 || fd >= hostDescriptorFloor {
			continue
		}
		n := int32(fd)
		if w.fdTable[n] != nil || hostTable.held[fd] != nil || reservedLocked(fd) {
			continue
		}
		if hostCloseOnExec(fd) {
			continue
		}
		out = append(out, commandDescriptor{at: n})
	}
	return out
}

func (w *WasiStubs) currentLocked(fd int32) bool {
	made, adopted := w.adopted[fd]
	if !adopted {
		return true
	}
	if now, open := hostIdentityOf(int(fd)); open && now == made {
		return true
	}
	hostTable.mu.Lock()
	delete(hostTable.held, int(fd))
	hostTable.mu.Unlock()
	delete(w.adopted, fd)
	w.replaceSlotLocked("host_descriptors", fd, nil)
	return false
}

func (w *WasiStubs) takeStandardLocked(fd int32) bool {
	f, ok := [...]any{w.cfg.Stdin, w.cfg.Stdout, w.cfg.Stderr}[fd].(*os.File)
	if !ok || f == nil {
		return false
	}
	at := -1
	if err := withHostDescriptor(f, func(d uintptr) error {
		at = int(d)
		return nil
	}); err != nil || at != int(fd) {
		w.reportLater("host_descriptors", err)
		return false
	}
	hostTable.mu.Lock()
	defer hostTable.mu.Unlock()
	if hostTable.held[at] != nil {

		return false
	}
	op, err := hostDescriptorEntry(at, f.Name(), false)
	if err != nil {
		w.reportLater("host_descriptors", err)
		return false
	}
	w.shareStandardLocked(fd)
	w.setSlotLocked(fd, op)
	return true
}

func fileEntry(f *os.File, nonblock bool) (*wasiOpen, error) {
	var op *wasiOpen
	err := withHostDescriptor(f, func(fd uintptr) error {
		var err error
		op, err = hostDescriptorEntry(int(fd), f.Name(), nonblock)
		return err
	})
	if err = errors.Join(err, f.Close()); err != nil {
		if op != nil {
			err = errors.Join(err, closeWasiOpen(op))
		}
		return nil, err
	}
	return op, nil
}

func (w *WasiStubs) placeFileLocked(fd int32, f *os.File) error {
	if fd <= 2 {
		w.ownStandard[fd] = false
	}
	at := -1
	var op *wasiOpen
	if err := withHostDescriptor(f, func(d uintptr) error {
		at = int(d)
		var err error

		op, err = hostDescriptorEntry(at, f.Name(), false)
		return err
	}); err != nil {
		forgetGiven(at)
		return errors.Join(err, f.Close())
	}
	placed := w.placeHostSlotLocked(fd, op)
	forgetGiven(at)
	if placed != nil {
		return errors.Join(fmt.Errorf("descriptor %d: %w", fd, placed), closeWasiOpen(op), f.Close())
	}
	var err error
	if at == int(fd) {
		hostTable.mu.Lock()
		if hostTable.files == nil {
			hostTable.files = map[int]*os.File{}
		}
		hostTable.files[at] = f
		hostTable.mu.Unlock()
	} else {
		err = f.Close()
	}
	w.replaceSlotLocked("files", fd, op)
	return err
}

func forgetGiven(at int) {
	hostTable.mu.Lock()
	defer hostTable.mu.Unlock()
	delete(hostTable.given, at)
}

func hostDescriptorEntry(fd int, name string, nonblock bool) (*wasiOpen, error) {
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		return nil, os.NewSyscallError("fstat", err)
	}
	flags, err := descriptorFlags(fd, syscall.F_GETFL)
	if err != nil {
		return nil, os.NewSyscallError("fcntl", err)
	}
	dup, err := dupFrom(fd, runtimeFloor())
	if err != nil {
		return nil, err
	}
	var fdflags int32
	if flags&syscall.O_APPEND != 0 {
		fdflags |= 0x1
	}
	socket := st.Mode&syscall.S_IFMT == syscall.S_IFSOCK
	if flags&syscall.O_NONBLOCK != 0 || nonblock && socket {
		fdflags |= 0x4
	}
	if socket {
		op, err := hostSocketEntry(dup, nonblock)
		if err != nil {
			return nil, errors.Join(err, hostCloseFD(dup))
		}
		op.fdflags = fdflags
		return op, nil
	}
	mode := st.Mode & syscall.S_IFMT
	return &wasiOpen{
		f:       os.NewFile(uintptr(dup), name),
		isDir:   mode == syscall.S_IFDIR,
		regular: mode == syscall.S_IFREG,
		fdflags: fdflags,
		noRead:  flags&syscall.O_ACCMODE == syscall.O_WRONLY,
		noWrite: flags&syscall.O_ACCMODE == syscall.O_RDONLY,
	}, nil
}

func hostSocketEntry(fd int, nonblock bool) (*wasiOpen, error) {
	if nonblock {
		if err := syscall.SetNonblock(fd, true); err != nil {
			return nil, os.NewSyscallError("fcntl", err)
		}
	}
	sa, err := syscall.Getsockname(fd)
	if err != nil {
		return nil, os.NewSyscallError("getsockname", err)
	}
	var family int32
	switch sa.(type) {
	case *syscall.SockaddrInet4:
		family = wasiSockFamilyIPv4
	case *syscall.SockaddrInet6:
		family = wasiSockFamilyIPv6
	case *syscall.SockaddrUnix:
		family = wasiSockFamilyUnix
	default:
		return nil, syscall.EAFNOSUPPORT
	}
	typ, err := syscall.GetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_TYPE)
	if err != nil {
		return nil, os.NewSyscallError("getsockopt", err)
	}
	if typ != syscall.SOCK_STREAM && typ != syscall.SOCK_DGRAM {
		return nil, syscall.EPROTOTYPE
	}
	return &wasiOpen{isSocket: true, family: family, dgram: typ == syscall.SOCK_DGRAM, sock: &wasiSocket{
		host:      os.NewFile(uintptr(fd), "socket"),
		reachable: true,
	}}, nil
}
