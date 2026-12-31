//go:build darwin

package base

import (
	"encoding/binary"
	"errors"
	"unsafe"
)

type ipcField struct {
	guest, guestSize, host, hostSize int
}

var ipcDarwinPerm = []ipcField{{0, 4, 20, 4}, {4, 4, 0, 4}, {8, 4, 4, 4}, {12, 4, 8, 4}, {16, 4, 12, 4}, {20, 4, 16, 2}, {24, 2, 18, 2}}

func ipcDarwinStruct(kind IPCKind) (int, []ipcField) {
	switch kind {
	case IPCMessageQueue:
		return 116, append(ipcDarwinPerm[:len(ipcDarwinPerm):len(ipcDarwinPerm)], ipcField{48, 8, 64, 8}, ipcField{56, 8, 76, 8},
			ipcField{64, 8, 88, 8}, ipcField{72, 8, 32, 8}, ipcField{80, 8, 40, 8}, ipcField{88, 8, 48, 8}, ipcField{96, 4, 56, 4},
			ipcField{100, 4, 60, 4})
	case IPCSemaphoreSet:
		return 72, append(ipcDarwinPerm[:len(ipcDarwinPerm):len(ipcDarwinPerm)], ipcField{48, 8, 32, 8}, ipcField{56, 8, 44, 8},
			ipcField{64, 8, 28, 2})
	}
	return 76, append(ipcDarwinPerm[:len(ipcDarwinPerm):len(ipcDarwinPerm)], ipcField{48, 8, 24, 8}, ipcField{56, 8, 44, 8},
		ipcField{64, 8, 52, 8}, ipcField{72, 8, 60, 8}, ipcField{80, 4, 36, 4}, ipcField{84, 4, 32, 4}, ipcField{88, 8, 40, 2})
}

func ipcCopyFields(dst, src []byte, fields []ipcField, toGuest bool) {
	for _, f := range fields {
		dOff, dSize, sOff, sSize := f.host, f.hostSize, f.guest, f.guestSize
		if toGuest {
			dOff, dSize, sOff, sSize = f.guest, f.guestSize, f.host, f.hostSize
		}
		d, s := dst[dOff:dOff+dSize], src[sOff:sOff+sSize]
		var v uint64
		switch len(s) {
		case 2:
			v = uint64(binary.LittleEndian.Uint16(s))
		case 4:
			v = uint64(binary.LittleEndian.Uint32(s))
		default:
			v = binary.LittleEndian.Uint64(s)
		}
		switch len(d) {
		case 2:
			binary.LittleEndian.PutUint16(d, uint16(v))
		case 4:
			binary.LittleEndian.PutUint32(d, uint32(v))
		default:
			binary.LittleEndian.PutUint64(d, v)
		}
	}
}

func ipcStat(kind IPCKind, id int32) ([]byte, error) {
	size, fields := ipcDarwinStruct(kind)
	st := make([]byte, size)
	if _, err := ipcCtl(kind, id, 0, ipcCmdStat, unsafe.Pointer(&st[0]), 0); err != nil {
		return nil, err
	}
	guest := make([]byte, ipcStructSize(kind))
	ipcCopyFields(guest, st, fields, true)
	return guest, nil
}

func ipcHostStruct(kind IPCKind, guest []byte) []byte {
	size, fields := ipcDarwinStruct(kind)
	st := make([]byte, size)
	ipcCopyFields(st, guest, fields, false)
	return st
}

func ipcHostCommand(kind IPCKind, cmd int32) (int32, bool) {
	switch {
	case cmd == ipcCmdRmid || cmd == ipcCmdSet || cmd == ipcCmdStat:
		return cmd, true
	case kind != IPCSemaphoreSet:
		return 0, false
	}
	switch cmd {
	case ipcCmdGetNcnt:
		return 3, true
	case ipcCmdGetPid:
		return 4, true
	case ipcCmdGetVal:
		return 5, true
	case ipcCmdGetAll:
		return 6, true
	case ipcCmdGetZcnt:
		return 7, true
	case ipcCmdSetVal:
		return 8, true
	case ipcCmdSetAll:
		return 9, true
	}
	return 0, false
}

const ipcMsgrcvUnsupported = 0o20000 | 0o40000

func (hostIPC) ShmAttach(id int32, at []byte, flags int32) error { return errors.ErrUnsupported }

func (hostIPC) ShmDetach(at []byte) error { return errors.ErrUnsupported }
