//go:build darwin || (linux && !386 && !arm && !mips && !mipsle && !mips64 && !mips64le && !ppc64 && !ppc64le && !s390x)

package base

import (
	"encoding/binary"
	"errors"
	"syscall"
	"unsafe"
)

const ipcShmHugetlb = 0o4000

const ipcSemNsems = 64

func ipcCall(call func() (r, r2 uintptr, errno syscall.Errno)) (uintptr, error) {
	for {
		r, _, errno := call()
		switch errno {
		case 0:
			return r, nil
		case syscall.EINTR:
			continue
		}
		return 0, errno
	}
}

func (hostIPC) Get(kind IPCKind, key int32, arg uint64, flags int32) (int32, error) {
	if kind == IPCSharedMemory && flags&ipcShmHugetlb != 0 {
		return -1, syscall.EINVAL
	}
	r, err := ipcCall(func() (uintptr, uintptr, syscall.Errno) {
		switch kind {
		case IPCMessageQueue:
			return syscall.Syscall(syscall.SYS_MSGGET, uintptr(key), uintptr(flags), 0)
		case IPCSemaphoreSet:
			return syscall.Syscall(syscall.SYS_SEMGET, uintptr(key), uintptr(arg), uintptr(flags))
		case IPCSharedMemory:
			return syscall.Syscall(syscall.SYS_SHMGET, uintptr(key), uintptr(arg), uintptr(flags))
		}
		return 0, 0, syscall.EINVAL
	})
	if err != nil {
		return -1, err
	}
	return int32(r), nil
}

func ipcCtl(kind IPCKind, id, num, cmd int32, p unsafe.Pointer, value uintptr) (int64, error) {
	cmd, ok := ipcHostCommand(kind, cmd)
	if !ok {
		return -1, syscall.EINVAL
	}
	r, err := ipcCall(func() (uintptr, uintptr, syscall.Errno) {
		switch kind {
		case IPCMessageQueue:
			return syscall.Syscall(syscall.SYS_MSGCTL, uintptr(id), uintptr(cmd), uintptr(p))
		case IPCSemaphoreSet:
			if p == nil {
				return syscall.Syscall6(syscall.SYS_SEMCTL, uintptr(id), uintptr(num), uintptr(cmd), value, 0, 0)
			}
			return syscall.Syscall6(syscall.SYS_SEMCTL, uintptr(id), uintptr(num), uintptr(cmd), uintptr(p), 0, 0)
		case IPCSharedMemory:
			return syscall.Syscall(syscall.SYS_SHMCTL, uintptr(id), uintptr(cmd), uintptr(p))
		}
		return 0, 0, syscall.EINVAL
	})
	if err != nil {
		return -1, err
	}
	return int64(int32(r)), nil
}

func ipcStructOf(buf []byte, n int) ([]byte, error) {
	if len(buf) < n {
		return nil, syscall.EFAULT
	}
	return buf[:n], nil
}

func (hostIPC) Control(kind IPCKind, id, num, cmd int32, arg uint64, buf []byte) (int64, error) {
	switch {
	case cmd == ipcCmdStat:
		guest, err := ipcStructOf(buf, ipcStructSize(kind))
		if err != nil {
			return -1, err
		}
		st, err := ipcStat(kind, id)
		if err != nil {
			return -1, err
		}
		copy(guest, st)
		return 0, nil
	case cmd == ipcCmdSet:
		guest, err := ipcStructOf(buf, ipcStructSize(kind))
		if err != nil {
			return -1, err
		}
		st := ipcHostStruct(kind, guest)
		return ipcCtl(kind, id, num, cmd, unsafe.Pointer(&st[0]), 0)
	case kind == IPCSemaphoreSet && (cmd == ipcCmdGetAll || cmd == ipcCmdSetAll):

		st, err := ipcStat(kind, id)
		if err != nil {
			return -1, err
		}
		nsems := binary.LittleEndian.Uint64(st[ipcSemNsems:])
		if uint64(len(buf)) < 2*nsems {
			return -1, syscall.EFAULT
		}
		return ipcCtl(kind, id, num, cmd, unsafe.Pointer(unsafe.SliceData(buf)), 0)
	case kind == IPCSemaphoreSet && cmd == ipcCmdSetVal:
		return ipcCtl(kind, id, num, cmd, nil, uintptr(int32(arg)))
	case cmd == ipcCmdRmid,
		kind == IPCSemaphoreSet && (cmd == ipcCmdGetPid || cmd == ipcCmdGetVal || cmd == ipcCmdGetNcnt || cmd == ipcCmdGetZcnt),
		kind == IPCSharedMemory && (cmd == ipcCmdShmLock || cmd == ipcCmdShmUnlock):
		return ipcCtl(kind, id, num, cmd, nil, 0)
	}

	return -1, syscall.EINVAL
}

func (hostIPC) Semop(id int32, ops []byte) error {
	_, err := ipcCall(func() (uintptr, uintptr, syscall.Errno) {
		return syscall.Syscall(syscall.SYS_SEMOP, uintptr(id), uintptr(unsafe.Pointer(unsafe.SliceData(ops))), uintptr(len(ops)/6))
	})
	return err
}

func (hostIPC) Msgsnd(id int32, msg []byte, flags int32) error {
	if len(msg) < 8 {
		return syscall.EFAULT
	}
	_, err := ipcCall(func() (uintptr, uintptr, syscall.Errno) {
		return syscall.Syscall6(syscall.SYS_MSGSND, uintptr(id), uintptr(unsafe.Pointer(&msg[0])), uintptr(len(msg)-8), uintptr(flags), 0, 0)
	})
	return err
}

func (hostIPC) Msgrcv(id int32, msg []byte, typ int64, flags int32) (int, error) {
	if len(msg) < 8 {
		return -1, syscall.EFAULT
	}
	if flags&ipcMsgrcvUnsupported != 0 {
		return -1, errors.ErrUnsupported
	}
	r, err := ipcCall(func() (uintptr, uintptr, syscall.Errno) {
		return syscall.Syscall6(syscall.SYS_MSGRCV, uintptr(id), uintptr(unsafe.Pointer(&msg[0])), uintptr(len(msg)-8), uintptr(typ), uintptr(flags), 0)
	})
	if err != nil {
		return -1, err
	}
	return int(r), nil
}
