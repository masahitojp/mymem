//go:build !darwin && !linux

package base

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"time"
)

func hostSetUmask(mask os.FileMode) (os.FileMode, error) { return 0, errors.ErrUnsupported }

const hostThreadUmask = false

const hostHasUmask = false

func hostOnMainThread() bool { return false }

func hostUnshareFS() error { return errors.ErrUnsupported }

func withHostTerminal(f *os.File, use func(fd int) error) error { return syscall.ENOTTY }

func hostFileTerminal(f *os.File) (bool, error) { return false, nil }

func hostTerminalIoctl(fd int, request uint32, arg *terminalArg) (int, error) {
	return 0, syscall.ENOTTY
}

func hostSetThreadUmask(mask os.FileMode) {}

func hostProcessTimes() (ProcessTimes, error) {
	return ProcessTimes{}, errors.ErrUnsupported
}

func chmodRefused(err error) bool { return errors.Is(err, syscall.EPERM) }

func hostFDLink(fd uintptr) (string, bool, error) { return "", false, nil }

func (w *WasiStubs) openFIFOWatched(m *Module, openFile func(name string, flag int, perm os.FileMode) (File, error), name string, flag int, perm os.FileMode) (File, int32, bool) {
	return nil, _wasiESUCCESS, false
}

func readHostUmask() (os.FileMode, error) {
	return 0, fmt.Errorf("the umask of the host process cannot be read without changing it: %w", errors.ErrUnsupported)
}

func setHostNonblock(f File, nonblock bool) error { return nil }

const hostONonblock = 0

const hostONofollow = 0

func (o osFS) Unlink(name string) error { return lstatRemove(os.Lstat, os.Remove, o.join(name), false) }
func (o osFS) Rmdir(name string) error  { return lstatRemove(os.Lstat, os.Remove, o.join(name), true) }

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

func osFileStat(sys any) (fileStat, bool) {
	return fileStat{}, false
}

func hostRename(from, to string) error { return os.Rename(from, to) }

func hostSignalOf(sig int32) (hostSig syscall.Signal, known bool) {
	return 0, sig == 0
}

func guestSignalOf(hostSig syscall.Signal) int32 {
	return 0
}

func hostMayBlock(fd uintptr) bool { return true }

func duplicateDescriptor(f syscall.Conn) (int, error) { return -1, errors.ErrUnsupported }

func readvRaw(fd uintptr, bufs [][]byte) (n int, again bool, err error) {
	return 0, false, errors.ErrUnsupported
}

func recvNow(fd uintptr, bufs [][]byte) (n int, again bool, err error) {
	return 0, false, errors.ErrUnsupported
}

func sendNow(fd uintptr, bufs [][]byte) (n int, again bool, err error) {
	return 0, false, errors.ErrUnsupported
}

const hostSendsWithoutWaiting = false

const hostWritesWithoutWaiting = false

func hostPipeWriteNow(fd uintptr, bufs [][]byte) (n int, again, done bool, err error) {
	return 0, false, false, nil
}

func hostNowaitTerminal(fd uintptr, name string) (*os.File, error) { return nil, nil }

func hostStreamSendLowat(fd uintptr) (int, error) { return 0, errors.ErrUnsupported }

const hostPipeBuf = 512

const hostStreamWrites = false

func writevRaw(fd uintptr, bufs [][]byte) (n int, again bool, err error) {
	return 0, false, errors.ErrUnsupported
}

func openForWriting(fd uintptr) bool { return true }

const hostPolls = false

const hostPollReportsFIFOEnd = false

func hostWaitReady(fds []uintptr, wants []int, ready, hungUp []bool, until time.Time, wake int) error {
	return errors.ErrUnsupported
}

func hostWakePipe() (r, w int, err error) { return -1, -1, errors.ErrUnsupported }

func hostWakeWrite(w int) error { return errors.ErrUnsupported }

func hostWakeDrain(r int) error { return errors.ErrUnsupported }

func hostCloseFD(fd int) error { return errors.ErrUnsupported }

func hostErrnoOf(n int32) error {
	return fmt.Errorf("wasi errno %d, which this host has no number of", n)
}

func hostNumberTable(family int32) []hostNumber { return nil }

func wasiErrno(e syscall.Errno) (int32, bool) {
	if runtime.GOOS != "windows" {
		return 0, false
	}

	switch e {
	case 39, 112:
		return _wasiENOSPC, true
	case 120:
		return _wasiENOSYS, true
	case 131:
		return _wasiEINVAL, true
	case 10051:
		return _wasiENETUNREACH, true
	case 10060:
		return _wasiETIMEDOUT, true
	case 10061:
		return _wasiECONNREFUSED, true
	case 10065:
		return _wasiEHOSTUNREACH, true
	}
	return 0, false
}

func hostHungUp(fd uintptr) bool { return false }

func hostPending(fd uintptr, hungUp bool) (uint64, error) { return 0, nil }

func hostDirListing(f File) ([]os.DirEntry, bool, error) {
	d, isHost := f.(*os.File)
	if !isHost {
		return nil, false, nil
	}
	if _, err := d.Seek(0, 0); err != nil {
		return nil, true, err
	}
	entries, err := d.ReadDir(-1)
	if err != nil {
		return nil, true, err
	}
	out := make([]os.DirEntry, 0, len(entries)+2)
	out = append(out, dotEntry(d.Name(), "."), dotEntry(d.Name(), ".."))
	return append(out, entries...), true, nil
}

func hostPriority(which, who int) (int, error) { return 0, errors.ErrUnsupported }

func setHostPriority(which, who, nice int) error { return errors.ErrUnsupported }

func setHostIDs(change IDChange) error { return errors.ErrUnsupported }

func setHostGroups(gids []int) error { return errors.ErrUnsupported }

func makeHostFIFO(path string, perm os.FileMode) error { return errors.ErrUnsupported }

func hostUname() (Uname, error) { return Uname{}, errors.ErrUnsupported }

func hostAccess(path string, amode uint32, effective bool) (asked bool, err error) {
	return false, nil
}

func rootAccess(r *os.Root, name string, amode uint32, effective bool) error {
	return errors.ErrUnsupported
}

const hostDirOpen = os.O_RDONLY

func hostDirAt(f *os.File) (string, error) { return "", errors.ErrUnsupported }
func hostFDName(f *os.File) (string, error) {
	return "", &fs.PathError{Op: "fdname", Path: f.Name(), Err: errors.ErrUnsupported}
}

func hostFutimens(FS, *os.File, time.Time, time.Time) error { return errors.ErrUnsupported }

func flockOSFile(f *os.File, how int) error { return errors.ErrUnsupported }

const hostRecordLocks = false

func (file *lockedFile) hostLockLocked(via *os.File, cmd int32, lk *recordLock) error {
	return errors.ErrUnsupported
}
func (file *lockedFile) prepareHostLocked(f *os.File, regular, read, write, forWrite bool) (passed, err error) {
	return nil, errors.ErrUnsupported
}
func (file *lockedFile) closeHostLocked() error                         { return nil }
func (file *lockedFile) waitDescriptorLocked() (int, error)             { return -1, errors.ErrUnsupported }
func hostWaitRecordLock(waitFD int, via *os.File, lk *recordLock) error { return errors.ErrUnsupported }

func dialHostSyslog() (net.Conn, error) { return nil, errors.ErrUnsupported }

const hostOpensSockets = false

const hostAbstractSockets = false

func openHostSocket(family int32, dgram bool) (*os.File, error) { return nil, errors.ErrUnsupported }

func hostSocketPair(dgram bool) (a, b *os.File, err error) { return nil, nil, errors.ErrUnsupported }

func hostBind(fd int, a wasiSockAddr, hostPath string) error { return errors.ErrUnsupported }

func hostListen(fd, backlog int) error { return errors.ErrUnsupported }

func hostAccept(fd int) (conn int, again bool, err error) { return -1, false, errors.ErrUnsupported }

func hostConnect(fd int, a wasiSockAddr, hostPath string) error { return errors.ErrUnsupported }

func hostConnectDone(fd int) (again bool, err error) { return false, errors.ErrUnsupported }

func hostSocketName(fd int, peer bool) (wasiSockAddr, error) {
	return wasiSockAddr{}, errors.ErrUnsupported
}

func hostReceive(fd int, bufs [][]byte, peek bool) (n int, truncated, again bool, err error) {
	return 0, false, false, errors.ErrUnsupported
}

func hostReceiveFrom(fd int, buf []byte, peek bool) (n int, from wasiSockAddr, again bool, err error) {
	return 0, wasiSockAddr{}, false, errors.ErrUnsupported
}

func hostSend(fd int, bufs [][]byte, to *wasiSockAddr, hostPath string) (n int, again bool, err error) {
	return 0, false, errors.ErrUnsupported
}

func hostShutdown(fd int, how int32) error { return errors.ErrUnsupported }

func setHostSockOpt(fd int, option, value int32) error { return errors.ErrUnsupported }

func getHostSockOpt(fd int, option int32) (int32, error) { return 0, errors.ErrUnsupported }

func hostSocketTimeout(fd int, send bool) (time.Duration, error) { return 0, errors.ErrUnsupported }

func setHostSocketTimeout(fd int, send bool, d time.Duration) error { return errors.ErrUnsupported }

func hostSyscall(number int64, args [6]uint64, ptrs uint32, mem []byte) (int64, error) {
	return 0, errors.ErrUnsupported
}

func (w *WasiStubs) startCommand(op, path string, argv, env []string, dir string, job hostJob, streams *[3]commandStream, inherit []commandDescriptor, share *familyStreams) (*hostCommand, error) {
	cmd := &exec.Cmd{Path: path, Args: argv, Env: env, Dir: dir}
	if s := streams[0]; s.host != nil {
		cmd.Stdin = s.host.(io.Reader)
	} else if s.reader != nil {
		cmd.Stdin = s.reader
	}
	out := [2]*io.Writer{&cmd.Stdout, &cmd.Stderr}
	for i, s := range streams[1:] {
		switch {
		case s.host != nil:
			*out[i] = s.host.(io.Writer)
		case s.writer != nil && s.stdio >= 2:
			*out[i] = turnWriter{share.turn(s.stdio), s.writer}
		case s.writer != nil:
			*out[i] = s.writer
		}
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &hostCommand{process: cmd.Process, wait: func() int32 {
		err := cmd.Wait()
		return w.waitStatusOf(cmd.ProcessState, err)
	}}, nil
}

type turnWriter struct {
	t *streamTurn
	w io.Writer
}

func (l turnWriter) Write(p []byte) (int, error) {
	l.t.take(newChannelWake())
	n, err := l.w.Write(p)
	return n, errors.Join(err, l.t.give())
}

func hostGetpgid(pid int32) (int32, error)    { return 0, errors.ErrUnsupported }
func hostSetpgid(pid, pgid int32) error       { return errors.ErrUnsupported }
func hostSetsid() (int32, error)              { return 0, errors.ErrUnsupported }
func killHostGroup(pgid int, sig int32) error { return errors.ErrUnsupported }
func hostWaitExited(pid int) (int32, error)   { return 0, errors.ErrUnsupported }

const hostJobControl = false

func hostProcessGroup() int                { return 0 }
func hostForeground(fd int) (int, error)   { return 0, syscall.ENOTTY }
func hostSetForeground(fd, pgid int) error { return syscall.ENOTTY }
func dupHostFD(fd uintptr) (int, error)    { return -1, errors.ErrUnsupported }
func hostDevice(fd int) (uint64, error)    { return 0, errors.ErrUnsupported }

type commandProcess = os.Process

const hostDescriptorsSupported = false

func startHostNumbers(files map[int32]*os.File) error { return nil }

type hostIdentity struct{}

func makeRuntimeDescriptors(make func() error) error { return make() }

func runtimeFloor() int { return 0 }

func runtimeFile(make func() (*os.File, error)) (*os.File, error) { return make() }

func runtimePipe() (r, wr *os.File, err error) { return os.Pipe() }

func keepRuntimeFile(f *os.File) (*os.File, error) { return f, nil }

func keepRuntimeOpened(f File) (File, error) { return f, nil }

func (w *WasiStubs) guestFile(f *os.File, nonblock bool) (*os.File, error) { return f, nil }

func (w *WasiStubs) acceptedMode(conn int, fdflags int32) error { return nil }

func (w *WasiStubs) guestOpened(f File, nonblock bool) (File, error) { return f, nil }

func hostCloseOnExec(fd int) bool { return true }

func hostCloseOnExecMark(fd int, set, value bool) (uint32, error) { return 0, errors.ErrUnsupported }

func (w *WasiStubs) inheritedOutside() []commandDescriptor { return nil }

func (w *WasiStubs) currentLocked(fd int32) bool { return true }

func keepRuntimeFD(fd int) (int, error) { return fd, nil }

func (w *WasiStubs) hostSlotLocked(op *wasiOpen, min int32) (int32, error) {
	return -1, errors.ErrUnsupported
}

func (w *WasiStubs) placeHostSlotLocked(to int32, src *wasiOpen) error {
	return errors.ErrUnsupported
}

func (w *WasiStubs) placeFileLocked(fd int32, f *os.File) error {
	return errors.Join(errors.ErrUnsupported, f.Close())
}

func (w *WasiStubs) standardNumberLocked(fd int32) syscall.Conn { return nil }

func (w *WasiStubs) hostSlotHeld(fd int32) bool { return false }

func (w *WasiStubs) releaseHostSlotLocked(fd int32) error { return nil }

func (w *WasiStubs) leaveStandardNumbersLocked() {}

func (w *WasiStubs) adoptHostLocked(fd int32) *wasiOpen { return nil }

func (w *WasiStubs) takeStandardLocked(fd int32) bool { return false }

func fileEntry(f *os.File, nonblock bool) (*wasiOpen, error) {
	st, err := f.Stat()
	if err != nil {
		return nil, errors.Join(err, f.Close())
	}
	return &wasiOpen{f: f, isDir: st.IsDir(), regular: st.Mode().IsRegular()}, nil
}
