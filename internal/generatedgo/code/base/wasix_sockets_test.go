package base

import (
	"encoding/binary"
	"net"
	"testing"
)

func newSocketTestModule() *Module {
	m := allocationModule()
	m.Threads = &ThreadPool{}
	return m
}

func loopbackOnlyWASI() *WasiStubs {
	return NewWASI(WASIConfig{
		NetAccess: func(op string) bool { return true },
		Listen: func(network, address string) bool {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return false
			}
			ip := net.ParseIP(host)
			return ip != nil && ip.IsLoopback()
		},
		Dial: func(network, host, ip string, port int) bool {
			parsed := net.ParseIP(ip)
			return parsed != nil && parsed.IsLoopback()
		},
		Resolve: func(host string) bool {
			return host == "localhost" || host == "127.0.0.1" || host == "::1"
		},
	})
}

func TestWasixSocketsLoopbackRoundTrip(t *testing.T) {
	w := loopbackOnlyWASI()
	defer func() {
		if err := w.CloseDescriptors(); err != nil {
			t.Fatalf("close descriptors: %v", err)
		}
	}()
	m := newSocketTestModule()

	// Open server IPv4 TCP socket.
	if rc := w.WasixSockOpen(m, wasixAFInet4, wasixSockTypeStream, 6, 0); rc != 0 {
		t.Fatalf("WasixSockOpen server rc=%d", rc)
	}
	srvFD := int32(binary.LittleEndian.Uint32(m.Memory[0:4]))

	// Set SO_REUSEADDR and verify get.
	if rc := w.WasixSockSetOptFlag(m, srvFD, wasixSockOptReuseAddr, 1); rc != 0 {
		t.Fatalf("WasixSockSetOptFlag reuseaddr rc=%d", rc)
	}
	if rc := w.WasixSockGetOptFlag(m, srvFD, wasixSockOptReuseAddr, 8); rc != 0 || m.Memory[8] != 1 {
		t.Fatalf("WasixSockGetOptFlag reuseaddr rc=%d val=%d", rc, m.Memory[8])
	}

	// Bind to 127.0.0.1:0.
	const bindAddr = 64
	clear(m.Memory[bindAddr : bindAddr+wasixAddrPortSize])
	m.Memory[bindAddr] = wasixAFInet4
	binary.LittleEndian.PutUint16(m.Memory[bindAddr+2:bindAddr+4], 0)
	copy(m.Memory[bindAddr+4:bindAddr+8], []byte{127, 0, 0, 1})
	if rc := w.WasixSockBind(m, srvFD, bindAddr); rc != 0 {
		t.Fatalf("WasixSockBind rc=%d", rc)
	}
	if rc := w.WasixSockListen(m, srvFD, 8); rc != 0 {
		t.Fatalf("WasixSockListen rc=%d", rc)
	}

	// Read bound port via sock_addr_local.
	const localAddr = 256
	if rc := w.WasixSockAddrLocal(m, srvFD, localAddr); rc != 0 {
		t.Fatalf("WasixSockAddrLocal rc=%d", rc)
	}
	if m.Memory[localAddr] != wasixAFInet4 {
		t.Fatalf("local family=%d", m.Memory[localAddr])
	}
	port := binary.LittleEndian.Uint16(m.Memory[localAddr+2 : localAddr+4])
	if port == 0 {
		t.Fatalf("expected nonzero ephemeral port")
	}

	// Non-loopback bind must be rejected by policy.
	if rc := w.WasixSockOpen(m, wasixAFInet4, wasixSockTypeStream, 6, 12); rc != 0 {
		t.Fatalf("WasixSockOpen denied rc=%d", rc)
	}
	deniedFD := int32(binary.LittleEndian.Uint32(m.Memory[12:16]))
	const anyAddr = 512
	clear(m.Memory[anyAddr : anyAddr+wasixAddrPortSize])
	m.Memory[anyAddr] = wasixAFInet4
	if rc := w.WasixSockBind(m, deniedFD, anyAddr); rc != _wasiEACCES {
		t.Fatalf("expected EACCES on 0.0.0.0 bind, got %d", rc)
	}

	// Connect a Go TCP client, accept via WasixSockAcceptV2, echo data.
	clientDone := make(chan error, 1)
	go func() {
		conn, err := net.Dial("tcp4", (&net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: int(port)}).String())
		if err != nil {
			clientDone <- err
			return
		}
		defer conn.Close()
		if _, err := conn.Write([]byte("ping")); err != nil {
			clientDone <- err
			return
		}
		buf := make([]byte, 4)
		if _, err := conn.Read(buf); err != nil {
			clientDone <- err
			return
		}
		if string(buf) != "pong" {
			t.Errorf("got %q, want pong", buf)
		}
		clientDone <- nil
	}()

	const peerAddr = 768
	if rc := w.WasixSockAcceptV2(m, srvFD, 0, 16, peerAddr); rc != 0 {
		t.Fatalf("WasixSockAcceptV2 rc=%d", rc)
	}
	connFD := int32(binary.LittleEndian.Uint32(m.Memory[16:20]))
	if m.Memory[peerAddr] != wasixAFInet4 {
		t.Fatalf("peer family=%d", m.Memory[peerAddr])
	}

	// Read "ping" via WASI Sock_recv, reply "pong" via WASI Sock_send.
	const recvBuf = 1024
	const iov = 1088
	binary.LittleEndian.PutUint32(m.Memory[iov:iov+4], recvBuf)
	binary.LittleEndian.PutUint32(m.Memory[iov+4:iov+8], 16)
	if rc := w.Sock_recv(m, connFD, iov, 1, 0, 20, 24); rc != 0 {
		t.Fatalf("Sock_recv rc=%d", rc)
	}
	n := binary.LittleEndian.Uint32(m.Memory[20:24])
	if got := string(m.Memory[recvBuf : recvBuf+n]); got != "ping" {
		t.Fatalf("Sock_recv got %q, want ping", got)
	}

	const sendBuf = 1152
	copy(m.Memory[sendBuf:], "pong")
	binary.LittleEndian.PutUint32(m.Memory[iov:iov+4], sendBuf)
	binary.LittleEndian.PutUint32(m.Memory[iov+4:iov+8], 4)
	if rc := w.Sock_send(m, connFD, iov, 1, 0, 28); rc != 0 {
		t.Fatalf("Sock_send rc=%d", rc)
	}
	if err := <-clientDone; err != nil {
		t.Fatalf("client: %v", err)
	}

	// Verify resolve("127.0.0.1") and resolve("localhost").
	const hostPtr = 1280
	const addrsPtr = 1312
	copy(m.Memory[hostPtr:], "127.0.0.1")
	if rc := w.WasixResolve(m, hostPtr, 9, 0, addrsPtr, 4, 32); rc != 0 {
		t.Fatalf("WasixResolve 127.0.0.1 rc=%d", rc)
	}
	if cnt := binary.LittleEndian.Uint32(m.Memory[32:36]); cnt != 1 {
		t.Fatalf("WasixResolve count=%d, want 1", cnt)
	}
	if m.Memory[addrsPtr] != wasixAFInet4 || string(m.Memory[addrsPtr+2:addrsPtr+6]) != string([]byte{127, 0, 0, 1}) {
		t.Fatalf("WasixResolve unexpected IP record: %v", m.Memory[addrsPtr:addrsPtr+6])
	}
}
