package base

import (
	"encoding/binary"
	"net"
	"net/netip"
	"os"
	"strings"
	"syscall"
	"time"
)

func wasiAddrFromNetAddr(addr net.Addr) wasiSockAddr {
	if a, ok := addr.(*net.TCPAddr); ok {
		if v4 := a.IP.To4(); v4 != nil {
			return wasiSockAddr{family: wasiSockFamilyIPv4, ip: v4, port: a.Port}
		}
		if v6 := a.IP.To16(); v6 != nil {
			return wasiSockAddr{family: wasiSockFamilyIPv6, ip: v6, port: a.Port}
		}
	}
	return wasiSockAddr{family: wasiSockFamilyIPv4, ip: net.IPv4(127, 0, 0, 1).To4(), port: 0}
}

func (w *WasiStubs) openSocketAny(fd int32) (*wasiOpen, *os.File, int32) {
	w.mu.Lock()
	op := w.openLocked(fd)
	w.mu.Unlock()
	if op == nil {
		return nil, nil, _wasiEBADF
	}
	if !op.isSocket && op.conn == nil && op.listener == nil {
		return nil, nil, _wasiENOTSOCK
	}
	return op, op.hostSocket(), _wasiESUCCESS
}

const (
	_wasiENOPROTOOPT    int32 = 50
	_wasiEPROTONOSUPPORT int32 = 66

	wasixAFUnspec = 0
	wasixAFInet4  = 1
	wasixAFInet6  = 2
	wasixAFUnix   = 3

	wasixSockTypeStream = 1
	wasixSockTypeDgram  = 2

	wasixSockOptNoop           = 0
	wasixSockOptReusePort      = 1
	wasixSockOptReuseAddr      = 2
	wasixSockOptNoDelay        = 3
	wasixSockOptDontRoute      = 4
	wasixSockOptOnlyV6         = 5
	wasixSockOptBroadcast      = 6
	wasixSockOptListening      = 10
	wasixSockOptLastError      = 11
	wasixSockOptKeepAlive      = 12
	wasixSockOptLinger         = 13
	wasixSockOptRecvBufSize    = 15
	wasixSockOptSendBufSize    = 16
	wasixSockOptRecvTimeout    = 19
	wasixSockOptSendTimeout    = 20
	wasixSockOptConnectTimeout = 21
	wasixSockOptAcceptTimeout  = 22
	wasixSockOptType           = 25
	wasixSockOptProto          = 26

	wasixAddrPortSize        = 110
	wasixAddrIPSize          = 18
	wasixOptionTimestampSize = 16
)

func (w *WasiStubs) readWasixAddrPort(m *Module, ptr uint64) (wasiSockAddr, int32) {
	rec := w.memBytes(m, ptr, wasixAddrPortSize)
	if rec == nil {
		return wasiSockAddr{}, _wasiEFAULT
	}
	switch rec[0] {
	case wasixAFUnspec:
		return wasiSockAddr{family: 0}, _wasiESUCCESS
	case wasixAFInet4:
		port := int(binary.LittleEndian.Uint16(rec[2:4]))
		ip := net.IPv4(rec[4], rec[5], rec[6], rec[7]).To4()
		return wasiSockAddr{family: wasiSockFamilyIPv4, ip: ip, port: port}, _wasiESUCCESS
	case wasixAFInet6:
		port := int(binary.LittleEndian.Uint16(rec[2:4]))
		ip := make(net.IP, 16)
		for i := 0; i < 8; i++ {
			seg := binary.LittleEndian.Uint16(rec[4+i*2 : 6+i*2])
			binary.BigEndian.PutUint16(ip[i*2:i*2+2], seg)
		}
		scopeHi := uint32(binary.LittleEndian.Uint16(rec[24:26]))
		scopeLo := uint32(binary.LittleEndian.Uint16(rec[26:28]))
		return wasiSockAddr{family: wasiSockFamilyIPv6, ip: ip, port: port, scope: (scopeHi << 16) | scopeLo}, _wasiESUCCESS
	case wasixAFUnix:
		raw := rec[2:wasixAddrPortSize]
		n := len(raw)
		for i, b := range raw {
			if b == 0 {
				n = i
				break
			}
		}
		return wasiSockAddr{family: wasiSockFamilyUnix, name: string(raw[:n])}, _wasiESUCCESS
	default:
		return wasiSockAddr{}, _wasiEAFNOSUPPORT
	}
}

func (w *WasiStubs) writeWasixAddrPort(m *Module, ptr uint64, a wasiSockAddr) int32 {
	rec := w.memBytes(m, ptr, wasixAddrPortSize)
	if rec == nil {
		return _wasiEFAULT
	}
	clear(rec)
	switch a.family {
	case 0:
		rec[0] = wasixAFUnspec
	case wasiSockFamilyIPv4:
		rec[0] = wasixAFInet4
		binary.LittleEndian.PutUint16(rec[2:4], uint16(a.port))
		copy(rec[4:8], a.ip.To4())
	case wasiSockFamilyIPv6:
		rec[0] = wasixAFInet6
		binary.LittleEndian.PutUint16(rec[2:4], uint16(a.port))
		ip16 := a.ip.To16()
		for i := 0; i < 8; i++ {
			seg := binary.BigEndian.Uint16(ip16[i*2 : i*2+2])
			binary.LittleEndian.PutUint16(rec[4+i*2:6+i*2], seg)
		}
		binary.LittleEndian.PutUint16(rec[24:26], uint16(a.scope>>16))
		binary.LittleEndian.PutUint16(rec[26:28], uint16(a.scope))
	case wasiSockFamilyUnix:
		rec[0] = wasixAFUnix
		copy(rec[2:wasixAddrPortSize], a.name)
	default:
		return _wasiEAFNOSUPPORT
	}
	return _wasiESUCCESS
}

func (w *WasiStubs) writeWasixAddrIP(m *Module, ptr uint64, a netip.Addr) int32 {
	rec := w.memBytes(m, ptr, wasixAddrIPSize)
	if rec == nil {
		return _wasiEFAULT
	}
	clear(rec)
	if a.Is4() {
		rec[0] = wasixAFInet4
		v4 := a.As4()
		copy(rec[2:6], v4[:])
		return _wasiESUCCESS
	}
	rec[0] = wasixAFInet6
	v6 := a.As16()
	for i := 0; i < 8; i++ {
		seg := binary.BigEndian.Uint16(v6[i*2 : i*2+2])
		binary.LittleEndian.PutUint16(rec[2+i*2:4+i*2], seg)
	}
	return _wasiESUCCESS
}

// WasixSockOpen implements wasix_32v1.sock_open.
func (w *WasiStubs) WasixSockOpen(m *Module, af, socktype, sockProto, fdOutPtr int32) int32 {
	out := w.memBytes(m, zext(fdOutPtr), 4)
	if out == nil {
		return _wasiEFAULT
	}
	var family int32
	switch af {
	case wasixAFInet4:
		family = wasiSockFamilyIPv4
	case wasixAFInet6:
		family = wasiSockFamilyIPv6
	case wasixAFUnix:
		family = wasiSockFamilyUnix
	default:
		return _wasiEAFNOSUPPORT
	}
	var dgram bool
	switch socktype {
	case wasixSockTypeStream:
		dgram = false
	case wasixSockTypeDgram:
		dgram = true
	default:
		return _wasiEINVAL
	}
	if sockProto != 0 && sockProto != 6 && sockProto != 17 {
		return _wasiEPROTONOSUPPORT
	}
	if !dgram && family == wasiSockFamilyIPv4 {
		if bridge := w.inMemBridge(); bridge != nil {
			op := &wasiOpen{isSocket: true, family: family, dgram: false}
			bridge.metaFor(op)
			w.mu.Lock()
			fd, errno := w.addFDLocked(op)
			w.mu.Unlock()
			if errno != _wasiESUCCESS {
				return errno
			}
			binary.LittleEndian.PutUint32(out, uint32(fd))
			return _wasiESUCCESS
		}
	}
	if !hostOpensSockets {
		return _wasiENOTSUP
	}
	rc := w.openSocketEntry(family, dgram)
	if rc < 0 {
		return -rc
	}
	binary.LittleEndian.PutUint32(out, uint32(rc))
	return _wasiESUCCESS
}

// WasixSockBind implements wasix_32v1.sock_bind.
func (w *WasiStubs) WasixSockBind(m *Module, fd, addrPtr int32) int32 {
	a, errno := w.readWasixAddrPort(m, zext(addrPtr))
	if errno != _wasiESUCCESS {
		return errno
	}
	op, host, errno := w.openSocketAny(fd)
	if errno != _wasiESUCCESS {
		return errno
	}
	if a.family == 0 {
		return _wasiEINVAL
	}
	if host == nil {
		bridge := w.inMemBridge()
		if bridge == nil || a.family != wasiSockFamilyIPv4 {
			return _wasiENOTSOCK
		}
		meta := bridge.metaFor(op)
		bridge.mu.Lock()
		meta.localAddr = a
		bridge.mu.Unlock()
		return _wasiESUCCESS
	}
	address, hostPath := "", ""
	if a.family == wasiSockFamilyUnix {
		if hostPath, errno = w.unixHostPath(a, a.name); errno != _wasiESUCCESS {
			return errno
		}
		address = hostPath
	} else {
		address = a.hostPort()
	}
	if !w.listenAllowed(op, address) {
		return _wasiEACCES
	}
	var failed error
	if errno := w.socketCall("wasix_sock_bind", host, func(sysfd int) { failed = hostBind(sysfd, a, hostPath) }); errno != _wasiESUCCESS {
		return errno
	}
	if failed != nil {
		return w.guestErrno("wasix_sock_bind", failed)
	}
	op.mu.Lock()
	op.sock.reachable = true
	if a.family == wasiSockFamilyUnix {
		op.sock.unixLocal = a.name
	}
	op.mu.Unlock()
	return _wasiESUCCESS
}

// WasixSockListen implements wasix_32v1.sock_listen.
func (w *WasiStubs) WasixSockListen(m *Module, fd, backlog int32) int32 {
	op, host, errno := w.openSocketAny(fd)
	if errno != _wasiESUCCESS {
		return errno
	}
	if host == nil {
		bridge := w.inMemBridge()
		if bridge == nil {
			return _wasiENOTSOCK
		}
		meta := bridge.metaFor(op)
		bridge.mu.Lock()
		local := meta.localAddr
		bridge.mu.Unlock()
		ln := bridge.markListening(local)
		op.mu.Lock()
		op.listener = ln
		op.mu.Unlock()
		return _wasiESUCCESS
	}
	rc := w.Sock_listen(m, fd, backlog)
	if rc < 0 {
		return -rc
	}
	return _wasiESUCCESS
}

// WasixSockAcceptV2 implements wasix_32v1.sock_accept_v2.
func (w *WasiStubs) WasixSockAcceptV2(m *Module, fd, flags, fdOutPtr, addrOutPtr int32) int32 {
	w.endUnregistered()
	fdOut := w.memBytes(m, zext(fdOutPtr), 4)
	if fdOut == nil {
		return _wasiEFAULT
	}
	if addrOutPtr != 0 && w.memBytes(m, zext(addrOutPtr), wasixAddrPortSize) == nil {
		return _wasiEFAULT
	}
	op, host, errno := w.openSocketAny(fd)
	if errno != _wasiESUCCESS {
		return errno
	}
	if host == nil {
		op.mu.Lock()
		ln := op.listener
		op.mu.Unlock()
		inMem, ok := ln.(*InMemListener)
		if !ok || inMem == nil {
			return _wasiEINVAL
		}
		var conn net.Conn
		var err error
		if op.nonblocking() {
			var got bool
			conn, got, err = inMem.TryAccept()
			if err != nil {
				if op.shutClosed.Load() {
					return _wasiEINVAL
				}
				return w.guestErrno("wasix_sock_accept_v2", err)
			}
			if !got {
				return _wasiEAGAIN
			}
		} else {
			conn, err = inMem.Accept()
			if err != nil {
				if op.shutClosed.Load() {
					return _wasiEINVAL
				}
				return w.guestErrno("wasix_sock_accept_v2", err)
			}
		}
		accepted := &wasiOpen{
			isSocket: true,
			family:   op.family,
			dgram:    op.dgram,
			fdflags:  flags,
			conn:     conn,
		}
		w.mu.Lock()
		newFD, err2 := w.addFDLocked(accepted)
		w.mu.Unlock()
		if err2 != _wasiESUCCESS {
			_ = conn.Close()
			return err2
		}
		binary.LittleEndian.PutUint32(fdOut, uint32(newFD))
		if addrOutPtr != 0 {
			if err3 := w.writeWasixAddrPort(m, zext(addrOutPtr), wasiAddrFromNetAddr(conn.RemoteAddr())); err3 != _wasiESUCCESS {
				return err3
			}
		}
		return _wasiESUCCESS
	}
	newFD, errno := w.acceptSocket(m, op, host, flags)
	if errno != _wasiESUCCESS {
		return errno
	}
	binary.LittleEndian.PutUint32(fdOut, uint32(newFD))
	if addrOutPtr != 0 {
		var peer wasiSockAddr
		if _, peerHost, perr := w.rawSocketOf(newFD); perr == _wasiESUCCESS {
			var failed error
			_ = w.socketCall("wasix_sock_accept_v2", peerHost, func(sysfd int) {
				peer, failed = hostSocketName(sysfd, true)
			})
			if failed != nil {
				peer = wasiSockAddr{}
			}
		}
		if err2 := w.writeWasixAddrPort(m, zext(addrOutPtr), peer); err2 != _wasiESUCCESS {
			return err2
		}
	}
	return _wasiESUCCESS
}

// WasixSockConnect implements wasix_32v1.sock_connect.
func (w *WasiStubs) WasixSockConnect(m *Module, fd, addrPtr int32) int32 {
	a, errno := w.readWasixAddrPort(m, zext(addrPtr))
	if errno != _wasiESUCCESS {
		return errno
	}
	op, host, errno := w.rawSocketOf(fd)
	if errno != _wasiESUCCESS {
		return errno
	}
	return w.connectSocket(m, "wasix_sock_connect", op, host, a, a.name)
}

func (w *WasiStubs) wasixSockAddr(m *Module, fd, addrOutPtr int32, peer bool) int32 {
	op, host, errno := w.openSocketAny(fd)
	if errno != _wasiESUCCESS {
		return errno
	}
	if host == nil {
		op.mu.Lock()
		conn := op.conn
		ln := op.listener
		op.mu.Unlock()
		if conn != nil {
			if peer {
				return w.writeWasixAddrPort(m, zext(addrOutPtr), wasiAddrFromNetAddr(conn.RemoteAddr()))
			}
			return w.writeWasixAddrPort(m, zext(addrOutPtr), wasiAddrFromNetAddr(conn.LocalAddr()))
		}
		if peer {
			return _wasiENOTCONN
		}
		if ln != nil {
			return w.writeWasixAddrPort(m, zext(addrOutPtr), wasiAddrFromNetAddr(ln.Addr()))
		}
		if bridge := w.inMemBridge(); bridge != nil {
			meta := bridge.metaFor(op)
			bridge.mu.Lock()
			a := meta.localAddr
			bridge.mu.Unlock()
			if a.family == 0 {
				a = wasiSockAddr{family: wasiSockFamilyIPv4, ip: net.IPv4(127, 0, 0, 1).To4()}
			}
			return w.writeWasixAddrPort(m, zext(addrOutPtr), a)
		}
		return _wasiENOTSOCK
	}
	var a wasiSockAddr
	var failed error
	if errno := w.socketCall("wasix_sock_addr", host, func(sysfd int) { a, failed = hostSocketName(sysfd, peer) }); errno != _wasiESUCCESS {
		return errno
	}
	if failed != nil {
		return w.guestErrno("wasix_sock_addr", failed)
	}
	if a.family == wasiSockFamilyUnix {
		op.mu.Lock()
		given := op.sock.unixLocal
		if peer {
			given = op.sock.unixPeer
		}
		op.mu.Unlock()
		if given != "" {
			a.name = given
		}
	}
	return w.writeWasixAddrPort(m, zext(addrOutPtr), a)
}

// WasixSockAddrLocal implements wasix_32v1.sock_addr_local.
func (w *WasiStubs) WasixSockAddrLocal(m *Module, fd, addrOutPtr int32) int32 {
	return w.wasixSockAddr(m, fd, addrOutPtr, false)
}

// WasixSockAddrPeer implements wasix_32v1.sock_addr_peer.
func (w *WasiStubs) WasixSockAddrPeer(m *Module, fd, addrOutPtr int32) int32 {
	return w.wasixSockAddr(m, fd, addrOutPtr, true)
}

func mapWasixFlagOpt(opt int32) (int32, bool) {
	switch opt {
	case wasixSockOptReusePort:
		return wasiSockOptReusePort, true
	case wasixSockOptReuseAddr:
		return wasiSockOptReuseAddr, true
	case wasixSockOptNoDelay:
		return wasiSockOptNoDelay, true
	case wasixSockOptOnlyV6:
		return wasiSockOptV6Only, true
	case wasixSockOptBroadcast:
		return wasiSockOptBroadcast, true
	case wasixSockOptListening:
		return wasiSockOptAccepting, true
	case wasixSockOptKeepAlive:
		return wasiSockOptKeepAlive, true
	default:
		return 0, false
	}
}

// WasixSockSetOptFlag implements wasix_32v1.sock_set_opt_flag.
func (w *WasiStubs) WasixSockSetOptFlag(m *Module, fd, opt, flag int32) int32 {
	op, host, errno := w.openSocketAny(fd)
	if errno != _wasiESUCCESS {
		return errno
	}
	if opt == wasixSockOptNoop {
		return _wasiESUCCESS
	}
	mapped, ok := mapWasixFlagOpt(opt)
	if !ok {
		return _wasiENOPROTOOPT
	}
	if host == nil {
		if bridge := w.inMemBridge(); bridge != nil {
			meta := bridge.metaFor(op)
			bridge.mu.Lock()
			meta.flags[opt] = flag != 0
			bridge.mu.Unlock()
		}
		op.mu.Lock()
		conn := op.conn
		op.mu.Unlock()
		if unwrapper, ok := conn.(interface{ UnwrapTCP() *net.TCPConn }); ok {
			if tc := unwrapper.UnwrapTCP(); tc != nil {
				switch opt {
				case wasixSockOptNoDelay:
					_ = tc.SetNoDelay(flag != 0)
				case wasixSockOptKeepAlive:
					_ = tc.SetKeepAlive(flag != 0)
				}
			}
		}
		return _wasiESUCCESS
	}
	val := int32(0)
	if flag != 0 {
		val = 1
	}
	var failed error
	if errno := w.socketCall("wasix_sock_set_opt_flag", host, func(sysfd int) { failed = setHostSockOpt(sysfd, mapped, val) }); errno != _wasiESUCCESS {
		return errno
	}
	return w.guestErrno("wasix_sock_set_opt_flag", failed)
}

// WasixSockGetOptFlag implements wasix_32v1.sock_get_opt_flag.
func (w *WasiStubs) WasixSockGetOptFlag(m *Module, fd, opt, outPtr int32) int32 {
	out := w.memBytes(m, zext(outPtr), 1)
	if out == nil {
		return _wasiEFAULT
	}
	op, host, errno := w.openSocketAny(fd)
	if errno != _wasiESUCCESS {
		return errno
	}
	if opt == wasixSockOptNoop {
		out[0] = 0
		return _wasiESUCCESS
	}
	mapped, ok := mapWasixFlagOpt(opt)
	if !ok {
		return _wasiENOPROTOOPT
	}
	if host == nil {
		var set bool
		if opt == wasixSockOptListening {
			op.mu.Lock()
			set = op.listener != nil
			op.mu.Unlock()
		} else if bridge := w.inMemBridge(); bridge != nil {
			meta := bridge.metaFor(op)
			bridge.mu.Lock()
			set = meta.flags[opt]
			bridge.mu.Unlock()
		}
		if set {
			out[0] = 1
		} else {
			out[0] = 0
		}
		return _wasiESUCCESS
	}
	var val int32
	var failed error
	if errno := w.socketCall("wasix_sock_get_opt_flag", host, func(sysfd int) { val, failed = getHostSockOpt(sysfd, mapped) }); errno != _wasiESUCCESS {
		return errno
	}
	if failed != nil {
		return w.guestErrno("wasix_sock_get_opt_flag", failed)
	}
	if val != 0 {
		out[0] = 1
	} else {
		out[0] = 0
	}
	return _wasiESUCCESS
}

// WasixSockSetOptTime implements wasix_32v1.sock_set_opt_time.
func (w *WasiStubs) WasixSockSetOptTime(m *Module, fd, opt, timePtr int32) int32 {
	rec := w.memBytes(m, zext(timePtr), wasixOptionTimestampSize)
	if rec == nil {
		return _wasiEFAULT
	}
	op, host, errno := w.openSocketAny(fd)
	if errno != _wasiESUCCESS {
		return errno
	}
	var dur time.Duration
	hasVal := rec[0] != 0
	if hasVal {
		ns := binary.LittleEndian.Uint64(rec[8:16])
		if ns > uint64(1<<63-1) {
			return _wasiEINVAL
		}
		dur = time.Duration(ns)
	}
	if host == nil {
		bridge := w.inMemBridge()
		switch opt {
		case wasixSockOptRecvTimeout:
			if bridge != nil {
				meta := bridge.metaFor(op)
				bridge.mu.Lock()
				meta.recvTimeout = dur
				bridge.mu.Unlock()
			}
			return _wasiESUCCESS
		case wasixSockOptSendTimeout:
			if bridge != nil {
				meta := bridge.metaFor(op)
				bridge.mu.Lock()
				meta.sendTimeout = dur
				bridge.mu.Unlock()
			}
			return _wasiESUCCESS
		case wasixSockOptLinger:
			if bridge != nil {
				meta := bridge.metaFor(op)
				bridge.mu.Lock()
				meta.hasLinger = hasVal
				meta.linger = dur
				bridge.mu.Unlock()
			}
			return _wasiESUCCESS
		case wasixSockOptConnectTimeout, wasixSockOptAcceptTimeout:
			return _wasiESUCCESS
		default:
			return _wasiENOPROTOOPT
		}
	}
	switch opt {
	case wasixSockOptRecvTimeout, wasixSockOptSendTimeout:
		send := opt == wasixSockOptSendTimeout
		var failed error
		if errno := w.socketCall("wasix_sock_set_opt_time", host, func(sysfd int) {
			failed = setHostSocketTimeout(sysfd, send, dur)
		}); errno != _wasiESUCCESS {
			return errno
		}
		return w.guestErrno("wasix_sock_set_opt_time", failed)
	case wasixSockOptLinger:
		secs := int32(-1)
		if hasVal {
			secs = int32(dur / time.Second)
		}
		var failed error
		if errno := w.socketCall("wasix_sock_set_opt_time", host, func(sysfd int) {
			failed = setHostSockOpt(sysfd, wasiSockOptLinger, secs)
		}); errno != _wasiESUCCESS {
			return errno
		}
		return w.guestErrno("wasix_sock_set_opt_time", failed)
	case wasixSockOptConnectTimeout, wasixSockOptAcceptTimeout:
		return _wasiESUCCESS
	default:
		return _wasiENOPROTOOPT
	}
}

// WasixSockGetOptTime implements wasix_32v1.sock_get_opt_time.
func (w *WasiStubs) WasixSockGetOptTime(m *Module, fd, opt, outPtr int32) int32 {
	out := w.memBytes(m, zext(outPtr), wasixOptionTimestampSize)
	if out == nil {
		return _wasiEFAULT
	}
	op, host, errno := w.openSocketAny(fd)
	if errno != _wasiESUCCESS {
		return errno
	}
	clear(out)
	if host == nil {
		bridge := w.inMemBridge()
		switch opt {
		case wasixSockOptRecvTimeout:
			if bridge != nil {
				meta := bridge.metaFor(op)
				bridge.mu.Lock()
				dur := meta.recvTimeout
				bridge.mu.Unlock()
				if dur > 0 {
					out[0] = 1
					binary.LittleEndian.PutUint64(out[8:16], uint64(dur))
				}
			}
			return _wasiESUCCESS
		case wasixSockOptSendTimeout:
			if bridge != nil {
				meta := bridge.metaFor(op)
				bridge.mu.Lock()
				dur := meta.sendTimeout
				bridge.mu.Unlock()
				if dur > 0 {
					out[0] = 1
					binary.LittleEndian.PutUint64(out[8:16], uint64(dur))
				}
			}
			return _wasiESUCCESS
		case wasixSockOptLinger:
			if bridge != nil {
				meta := bridge.metaFor(op)
				bridge.mu.Lock()
				hasLinger, dur := meta.hasLinger, meta.linger
				bridge.mu.Unlock()
				if hasLinger {
					out[0] = 1
					binary.LittleEndian.PutUint64(out[8:16], uint64(dur))
				}
			}
			return _wasiESUCCESS
		case wasixSockOptConnectTimeout, wasixSockOptAcceptTimeout:
			return _wasiESUCCESS
		default:
			return _wasiENOPROTOOPT
		}
	}
	switch opt {
	case wasixSockOptRecvTimeout, wasixSockOptSendTimeout:
		send := opt == wasixSockOptSendTimeout
		var dur time.Duration
		var failed error
		if errno := w.socketCall("wasix_sock_get_opt_time", host, func(sysfd int) {
			dur, failed = hostSocketTimeout(sysfd, send)
		}); errno != _wasiESUCCESS {
			return errno
		}
		if failed != nil {
			return w.guestErrno("wasix_sock_get_opt_time", failed)
		}
		if dur > 0 {
			out[0] = 1
			binary.LittleEndian.PutUint64(out[8:16], uint64(dur))
		}
		return _wasiESUCCESS
	case wasixSockOptLinger:
		var secs int32
		var failed error
		if errno := w.socketCall("wasix_sock_get_opt_time", host, func(sysfd int) {
			secs, failed = getHostSockOpt(sysfd, wasiSockOptLinger)
		}); errno != _wasiESUCCESS {
			return errno
		}
		if failed != nil {
			return w.guestErrno("wasix_sock_get_opt_time", failed)
		}
		if secs >= 0 {
			out[0] = 1
			binary.LittleEndian.PutUint64(out[8:16], uint64(secs)*uint64(time.Second))
		}
		return _wasiESUCCESS
	case wasixSockOptConnectTimeout, wasixSockOptAcceptTimeout:
		return _wasiESUCCESS
	default:
		return _wasiENOPROTOOPT
	}
}

// WasixSockSetOptSize implements wasix_32v1.sock_set_opt_size.
func (w *WasiStubs) WasixSockSetOptSize(m *Module, fd, opt int32, size int64) int32 {
	op, host, errno := w.openSocketAny(fd)
	if errno != _wasiESUCCESS {
		return errno
	}
	if size < 0 || size > int64(1<<31-1) {
		return _wasiEINVAL
	}
	var mapped int32
	switch opt {
	case wasixSockOptRecvBufSize:
		mapped = wasiSockOptRcvBuf
	case wasixSockOptSendBufSize:
		mapped = wasiSockOptSndBuf
	default:
		return _wasiENOPROTOOPT
	}
	if host == nil {
		if bridge := w.inMemBridge(); bridge != nil {
			meta := bridge.metaFor(op)
			bridge.mu.Lock()
			if opt == wasixSockOptRecvBufSize {
				meta.recvBuf = size
			} else {
				meta.sendBuf = size
			}
			bridge.mu.Unlock()
		}
		return _wasiESUCCESS
	}
	var failed error
	if errno := w.socketCall("wasix_sock_set_opt_size", host, func(sysfd int) {
		failed = setHostSockOpt(sysfd, mapped, int32(size))
	}); errno != _wasiESUCCESS {
		return errno
	}
	return w.guestErrno("wasix_sock_set_opt_size", failed)
}

// WasixSockGetOptSize implements wasix_32v1.sock_get_opt_size.
func (w *WasiStubs) WasixSockGetOptSize(m *Module, fd, opt, outPtr int32) int32 {
	out := w.memBytes(m, zext(outPtr), 8)
	if out == nil {
		return _wasiEFAULT
	}
	op, host, errno := w.openSocketAny(fd)
	if errno != _wasiESUCCESS {
		return errno
	}
	if host == nil {
		switch opt {
		case wasixSockOptLastError:
			binary.LittleEndian.PutUint64(out, 0)
			return _wasiESUCCESS
		case wasixSockOptType:
			binary.LittleEndian.PutUint64(out, wasixSockTypeStream)
			return _wasiESUCCESS
		case wasixSockOptProto:
			binary.LittleEndian.PutUint64(out, 6)
			return _wasiESUCCESS
		case wasixSockOptRecvBufSize, wasixSockOptSendBufSize:
			val := int64(65536)
			if bridge := w.inMemBridge(); bridge != nil {
				meta := bridge.metaFor(op)
				bridge.mu.Lock()
				if opt == wasixSockOptRecvBufSize {
					val = meta.recvBuf
				} else {
					val = meta.sendBuf
				}
				bridge.mu.Unlock()
			}
			binary.LittleEndian.PutUint64(out, uint64(val))
			return _wasiESUCCESS
		default:
			return _wasiENOPROTOOPT
		}
	}
	var mapped int32
	switch opt {
	case wasixSockOptRecvBufSize:
		mapped = wasiSockOptRcvBuf
	case wasixSockOptSendBufSize:
		mapped = wasiSockOptSndBuf
	case wasixSockOptLastError:
		if errCode, failed := w.takeHostConnect("wasix_sock_get_opt_size", op, true); failed {
			binary.LittleEndian.PutUint64(out, uint64(uint32(errCode)))
			return _wasiESUCCESS
		}
		mapped = wasiSockOptError
	case wasixSockOptType:
		if op.dgram {
			binary.LittleEndian.PutUint64(out, wasixSockTypeDgram)
		} else {
			binary.LittleEndian.PutUint64(out, wasixSockTypeStream)
		}
		return _wasiESUCCESS
	case wasixSockOptProto:
		if op.dgram {
			binary.LittleEndian.PutUint64(out, 17)
		} else {
			binary.LittleEndian.PutUint64(out, 6)
		}
		return _wasiESUCCESS
	default:
		return _wasiENOPROTOOPT
	}
	var val int32
	var failed error
	if errno := w.socketCall("wasix_sock_get_opt_size", host, func(sysfd int) {
		val, failed = getHostSockOpt(sysfd, mapped)
	}); errno != _wasiESUCCESS {
		return errno
	}
	if failed != nil {
		return w.guestErrno("wasix_sock_get_opt_size", failed)
	}
	if mapped == wasiSockOptError && val != 0 {
		val = w.guestErrno("wasix_sock_get_opt_size", syscall.Errno(val))
	}
	binary.LittleEndian.PutUint64(out, uint64(uint32(val)))
	return _wasiESUCCESS
}

// WasixSockSendTo implements wasix_32v1.sock_send_to.
func (w *WasiStubs) WasixSockSendTo(m *Module, fd, siData, siDataLen, siFlags, addrPtr, retLenPtr int32) int32 {
	w.endUnregistered()
	bufs, ok := w.iovecSlices(m, wasiABI32, zext(siData), zext(siDataLen))
	lenOut := w.memBytes(m, zext(retLenPtr), 4)
	if !ok || lenOut == nil {
		return _wasiEFAULT
	}
	op, host, errno := w.openSocketAny(fd)
	if errno != _wasiESUCCESS {
		return errno
	}
	if host == nil {
		op.mu.Lock()
		conn := op.conn
		op.mu.Unlock()
		if conn == nil {
			return w.signalBrokenPipe(m, _wasiEPIPE, siFlags)
		}
		n, errno := w.writeFd(m, "wasix_sock_send_to", op, conn, bufs, siFlags)
		if errno = op.afterShutdown(errno, true); errno != _wasiESUCCESS {
			return w.signalBrokenPipe(m, errno, siFlags)
		}
		binary.LittleEndian.PutUint32(lenOut, uint32(n))
		return _wasiESUCCESS
	}
	var to *wasiSockAddr
	hostPath := ""
	if addrPtr != 0 {
		a, err2 := w.readWasixAddrPort(m, zext(addrPtr))
		if err2 != _wasiESUCCESS {
			return err2
		}
		if a.family != 0 {
			if op.dgram {
				if hostPath, errno = w.destination(op, a, a.name); errno != _wasiESUCCESS {
					return errno
				}
				if errno := w.allowReachable("wasix_sock_send_to", op, host, true); errno != _wasiESUCCESS {
					return errno
				}
			} else if a.family == wasiSockFamilyUnix {
				hostPath = a.name
			}
			to = &a
		}
	}
	n, errno := w.socketSend(m, "wasix_sock_send_to", op, host, bufs, siFlags, to, hostPath)
	binary.LittleEndian.PutUint32(lenOut, uint32(n))
	return w.signalBrokenPipe(m, errno, siFlags)
}

// WasixResolve implements wasix_32v1.resolve.
func (w *WasiStubs) WasixResolve(m *Module, hostPtr, hostLen, port, addrsPtr, naddrs, retCountPtr int32) int32 {
	w.endUnregistered()
	hostBytes := w.memBytes(m, zext(hostPtr), zext(hostLen))
	countOut := w.memBytes(m, zext(retCountPtr), 4)
	if (hostBytes == nil && hostLen != 0) || countOut == nil || naddrs < 0 {
		return _wasiEFAULT
	}
	name := strings.TrimSpace(string(hostBytes))
	var found []netip.Addr
	if name == "" {
		found = []netip.Addr{netip.MustParseAddr("127.0.0.1")}
	} else {
		var errno int32
		found, errno = w.resolveHost(m, name, "ip")
		if errno != _wasiESUCCESS {
			return errno
		}
	}
	var written int32
	for _, wantV4 := range []bool{true, false} {
		for _, a := range found {
			if a.Is4() != wantV4 || written >= naddrs {
				continue
			}
			if errno := w.writeWasixAddrIP(m, zext(addrsPtr)+uint64(written)*wasixAddrIPSize, a); errno != _wasiESUCCESS {
				return errno
			}
			written++
		}
	}
	if written == 0 {
		return _wasiENOENT
	}
	binary.LittleEndian.PutUint32(countOut, uint32(written))
	return _wasiESUCCESS
}
