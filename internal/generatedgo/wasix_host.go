package generatedgo

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"

	"github.com/masahitojp/mymem/internal/entropyfs"
	"github.com/masahitojp/mymem/internal/generatedgo/code/base"
)

type wasixHost struct {
	*base.WasiStubs
	signalCallback string
	fsys           *base.BlockMemFS
	cwdMu          sync.Mutex
	cwd            string
}

// Private BlockMemFS with explicit read-only OS entropy devices only.
type entropyFS struct{ *base.BlockMemFS }

func entropyPath(name string) bool {
	name = strings.TrimPrefix(name, "/")
	return name == "dev/urandom" || name == "dev/random"
}

func (f entropyFS) OpenFile(name string, flags int, mode os.FileMode) (base.File, error) {
	if entropyPath(name) {
		if flags != os.O_RDONLY {
			return nil, os.ErrPermission
		}
		return entropyfs.Open("/" + strings.TrimPrefix(name, "/"))
	}
	return f.BlockMemFS.OpenFile(name, flags, mode)
}

func (f entropyFS) Stat(name string) (os.FileInfo, error) {
	if entropyPath(name) {
		return entropyfs.Stat("/" + strings.TrimPrefix(name, "/"))
	}
	return f.BlockMemFS.Stat(name)
}

func (f entropyFS) Lstat(name string) (os.FileInfo, error) { return f.Stat(name) }

func (h *wasixHost) Proc_exit2(m *base.Module, code int32) {
	h.WasiStubs.Proc_exit(m, code)
}

func (h *wasixHost) Proc_signals_sizes_get(m *base.Module, out int32) int32 {
	if out < 0 || uint64(out)+4 > m.MemSize.Load() {
		return 21
	}
	binary.LittleEndian.PutUint32(m.Memory[out:], 0)
	return 0
}

func (h *wasixHost) Proc_signals_get(_ *base.Module, _ int32) int32 { return 0 }

func (h *wasixHost) Callback_signal(m *base.Module, ptr, length int32) {
	if ptr < 0 || length < 0 || uint64(ptr)+uint64(length) > m.MemSize.Load() {
		panic("signal callback bounds")
	}
	h.signalCallback = string(m.Memory[uint64(ptr) : uint64(ptr)+uint64(length)])
	if h.signalCallback != "__wasm_signal" {
		panic("unknown signal callback: " + h.signalCallback)
	}
}

func (h *wasixHost) Proc_id(m *base.Module, out int32) int32 {
	if out < 0 || uint64(out)+4 > m.MemSize.Load() {
		return 21
	}
	binary.LittleEndian.PutUint32(m.Memory[out:], uint32(os.Getpid()))
	return 0
}

func (h *wasixHost) Thread_parallelism(m *base.Module, out int32) int32 {
	if out < 0 || uint64(out)+4 > m.MemSize.Load() {
		return 21
	}
	binary.LittleEndian.PutUint32(m.Memory[out:], uint32(runtime.NumCPU()))
	return 0
}

func (h *wasixHost) Thread_exit(_ *base.Module, code int32) {
	if code != 0 {
		panic(fmt.Sprintf("unsupported worker exit code=%d", code))
	}
	runtime.Goexit()
}

func (h *wasixHost) Futex_wait(m *base.Module, addr, expected, timeout, result int32) int32 {
	a := uint64(uint32(addr))
	t := uint64(uint32(timeout))
	r := uint64(uint32(result))
	memSize := m.MemSize.Load()
	if a+4 > memSize || a%4 != 0 ||
		t+16 > memSize ||
		r+1 > memSize {
		return 21
	}
	duration := int64(-1)
	switch m.Memory[t] {
	case 0:
	case 1:
		ns := binary.LittleEndian.Uint64(m.Memory[t+8:])
		if ns > math.MaxInt64 {
			duration = math.MaxInt64
		} else {
			duration = int64(ns)
		}
	default:
		panic("invalid futex OptionTimestamp tag")
	}
	rc := base.AtomicWait32At(m, a, expected, duration)
	m.Memory[r] = 1
	if rc == 2 {
		m.Memory[r] = 0
	}
	return 0
}

func (h *wasixHost) futexWake(m *base.Module, addr, out, count int32) int32 {
	a := uint64(uint32(addr))
	o := uint64(uint32(out))
	memSize := m.MemSize.Load()
	if a+4 > memSize || a%4 != 0 ||
		o+1 > memSize {
		return 21
	}
	woken := base.AtomicNotify(m, addr, 0, count)
	if woken > 0 {
		m.Memory[o] = 1
	} else {
		m.Memory[o] = 0
	}
	return 0
}

func (h *wasixHost) Futex_wake(m *base.Module, addr, out int32) int32 {
	return h.futexWake(m, addr, out, 1)
}

func (h *wasixHost) Futex_wake_all(m *base.Module, addr, out int32) int32 {
	return h.futexWake(m, addr, out, 1<<31-1)
}

func (h *wasixHost) cloexec(fd int32, set bool, value uint16) (uint16, int32) {
	var buf [4]byte
	var sz atomic.Uint64
	sz.Store(uint64(len(buf)))
	scratch := base.Module{
		Memory:  buf[:],
		MemSize: &sz,
	}
	setFlag := int32(0)
	if set {
		setFlag = 1
	}
	rc := h.WasiStubs.Fd_cloexec(&scratch, fd, setFlag, int32(value), 0)
	if rc < 0 {
		return 0, -rc
	}
	return uint16(binary.LittleEndian.Uint32(buf[:])), 0
}

func (h *wasixHost) Path_open2(m *base.Module, fd, flags, p, length, oflags int32, rights, inherited int64, fdflags, extflags, out int32) int32 {
	if extflags & ^int32(1) != 0 {
		return 52 // ENOSYS
	}
	errno := h.WasiStubs.Path_open(m, fd, flags, p, length, oflags, rights, inherited, fdflags, out)
	if errno == 0 && extflags&1 != 0 {
		newFD := int32(binary.LittleEndian.Uint32(m.Memory[uint32(out):]))
		_, _ = h.cloexec(newFD, true, 1)
	}
	return errno
}

func (h *wasixHost) Fd_fdflags_set(_ *base.Module, fd, flags int32) int32 {
	if flags & ^int32(1) != 0 {
		return 52
	}
	_, errno := h.cloexec(fd, true, uint16(flags))
	return errno
}

func (h *wasixHost) Fd_fdflags_get(m *base.Module, fd, out int32) int32 {
	if out < 0 || uint64(out)+2 > m.MemSize.Load() {
		return 21
	}
	flags, errno := h.cloexec(fd, false, 0)
	if errno != 0 {
		return errno
	}
	binary.LittleEndian.PutUint16(m.Memory[uint32(out):], flags)
	return 0
}

func (h *wasixHost) Fd_dup(m *base.Module, l0, l1 int32) int32 {
	return h.WasiStubs.Fd_dup(m, l0, l1)
}

func (h *wasixHost) Fd_dup2(_ *base.Module, _, _, _, _ int32) int32 {
	return 52 // ENOSYS
}

func (h *wasixHost) Thread_signal(m *base.Module, tid, sig int32) int32 {
	h.WasiStubs.Terminate(m)
	panic(fmt.Sprintf("unimplemented WASIX: Thread_signal(tid=%d, sig=%d)", tid, sig))
}

func (h *wasixHost) Getcwd(m *base.Module, out, lengthPtr int32) int32 {
	if uint64(uint32(lengthPtr))+4 > m.MemSize.Load() {
		return 21 // EFAULT
	}
	h.cwdMu.Lock()
	dir := h.cwd
	h.cwdMu.Unlock()
	size := binary.LittleEndian.Uint32(m.Memory[uint32(lengthPtr):])
	binary.LittleEndian.PutUint32(m.Memory[uint32(lengthPtr):], uint32(len(dir)))
	if uint32(len(dir)) > size {
		return 68 // ERANGE
	}
	if out == 0 || size == 0 {
		return 28 // EINVAL
	}
	written := uint64(len(dir))
	if uint32(len(dir)) < size {
		written++
	}
	start := uint64(uint32(out))
	if start+written > m.MemSize.Load() {
		return 21
	}
	data := m.Memory[start : start+written]
	copy(data, dir)
	if uint32(len(dir)) < size {
		data[len(dir)] = 0
	}
	return 0
}

func (h *wasixHost) Chdir(m *base.Module, ptr, length int32) int32 {
	start := uint64(uint32(ptr))
	end := start + uint64(uint32(length))
	if end > m.MemSize.Load() {
		return 21 // EFAULT
	}
	name := string(m.Memory[start:end])
	if name == "" {
		return 44 // ENOENT
	}
	if strings.ContainsRune(name, 0) || !utf8.ValidString(name) {
		return 28 // EINVAL
	}
	h.cwdMu.Lock()
	defer h.cwdMu.Unlock()
	if !path.IsAbs(name) {
		name = path.Join(h.cwd, name)
	}
	name = path.Clean(name)
	info, err := h.fsys.Stat(strings.TrimPrefix(name, "/"))
	if errors.Is(err, fs.ErrNotExist) {
		return 44
	}
	if err != nil {
		return 29 // EIO
	}
	if !info.IsDir() {
		return 54 // ENOTDIR
	}
	h.cwd = name
	return 0
}

// WASIX32 socket & DNS methods delegated to WasiStubs native socket engine.
func (h *wasixHost) Sock_open(m *base.Module, af, stype, proto, out int32) int32 {
	return h.WasiStubs.WasixSockOpen(m, af, stype, proto, out)
}
func (h *wasixHost) Sock_bind(m *base.Module, fd, addr int32) int32 {
	return h.WasiStubs.WasixSockBind(m, fd, addr)
}
func (h *wasixHost) Sock_listen(m *base.Module, fd, backlog int32) int32 {
	return h.WasiStubs.WasixSockListen(m, fd, backlog)
}
func (h *wasixHost) Sock_accept_v2(m *base.Module, fd, flags, fdOut, addrOut int32) int32 {
	return h.WasiStubs.WasixSockAcceptV2(m, fd, flags, fdOut, addrOut)
}
func (h *wasixHost) Sock_connect(m *base.Module, fd, addr int32) int32 {
	return h.WasiStubs.WasixSockConnect(m, fd, addr)
}
func (h *wasixHost) Sock_addr_local(m *base.Module, fd, addr int32) int32 {
	return h.WasiStubs.WasixSockAddrLocal(m, fd, addr)
}
func (h *wasixHost) Sock_addr_peer(m *base.Module, fd, addr int32) int32 {
	return h.WasiStubs.WasixSockAddrPeer(m, fd, addr)
}
func (h *wasixHost) Sock_set_opt_flag(m *base.Module, fd, opt, flag int32) int32 {
	return h.WasiStubs.WasixSockSetOptFlag(m, fd, opt, flag)
}
func (h *wasixHost) Sock_get_opt_flag(m *base.Module, fd, opt, out int32) int32 {
	return h.WasiStubs.WasixSockGetOptFlag(m, fd, opt, out)
}
func (h *wasixHost) Sock_set_opt_time(m *base.Module, fd, opt, t int32) int32 {
	return h.WasiStubs.WasixSockSetOptTime(m, fd, opt, t)
}
func (h *wasixHost) Sock_get_opt_time(m *base.Module, fd, opt, out int32) int32 {
	return h.WasiStubs.WasixSockGetOptTime(m, fd, opt, out)
}
func (h *wasixHost) Sock_set_opt_size(m *base.Module, fd, opt int32, size int64) int32 {
	return h.WasiStubs.WasixSockSetOptSize(m, fd, opt, size)
}
func (h *wasixHost) Sock_get_opt_size(m *base.Module, fd, opt, out int32) int32 {
	return h.WasiStubs.WasixSockGetOptSize(m, fd, opt, out)
}
func (h *wasixHost) Sock_send_to(m *base.Module, fd, siData, siDataLen, siFlags, addrPtr, outLen int32) int32 {
	return h.WasiStubs.WasixSockSendTo(m, fd, siData, siDataLen, siFlags, addrPtr, outLen)
}
func (h *wasixHost) Resolve(m *base.Module, hostPtr, hostLen, port, addrsPtr, naddrs, retCount int32) int32 {
	return h.WasiStubs.WasixResolve(m, hostPtr, hostLen, port, addrsPtr, naddrs, retCount)
}

// Non-socket WASIX stubs unused during headless embedded server operation.
func (h *wasixHost) Tty_get(_ *base.Module, _ int32) int32       { return 52 }
func (h *wasixHost) Tty_set(_ *base.Module, _ int32) int32       { return 52 }
func (h *wasixHost) Proc_parent(_ *base.Module, _, _ int32) int32 { return 52 }
func (h *wasixHost) Proc_signal(_ *base.Module, _, _ int32) int32 { return 52 }
