//go:build linux && !386

package base

import "syscall"

const (
	hostSysRecvmsg    = syscall.SYS_RECVMSG
	hostSysSendmsg    = syscall.SYS_SENDMSG
	hostSysConnect    = syscall.SYS_CONNECT
	hostSysGetsockopt = syscall.SYS_GETSOCKOPT
)
