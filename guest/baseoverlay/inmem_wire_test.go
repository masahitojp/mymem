package base

import (
	"bytes"
	"encoding/binary"
	"io"
	"net"
	"os"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"
)

func TestBufferedPipeFullDuplexAndDeadlines(t *testing.T) {
	srvAddr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 3306}
	cliAddr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 45001}
	client, server := NewBufferedPipe(srvAddr, cliAddr)
	defer client.Close()
	defer server.Close()

	// Buffered write must not block even before peer starts reading.
	msg := bytes.Repeat([]byte("mysql-handshake-"), 1024) // 16 KiB < 64 KiB buffer
	if n, err := server.Write(msg); err != nil || n != len(msg) {
		t.Fatalf("server.Write: n=%d err=%v", n, err)
	}
	got := make([]byte, len(msg))
	if _, err := io.ReadFull(client, got); err != nil {
		t.Fatalf("client ReadFull: %v", err)
	}
	if !bytes.Equal(got, msg) {
		t.Fatal("payload mismatch")
	}

	// Read deadline must fire promptly.
	if err := client.SetReadDeadline(time.Now().Add(20 * time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	var one [1]byte
	if _, err := client.Read(one[:]); !os.IsTimeout(err) {
		t.Fatalf("expected timeout error, got %v", err)
	}
	if err := client.SetReadDeadline(time.Time{}); err != nil {
		t.Fatal(err)
	}

	// Half-close write signals EOF to peer while reverse direction stays open.
	if err := client.(interface{ CloseWrite() error }).CloseWrite(); err != nil {
		t.Fatal(err)
	}
	if n, err := server.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("expected EOF after peer CloseWrite, got n=%d err=%v", n, err)
	}
	if _, err := server.Write([]byte("bye")); err != nil {
		t.Fatalf("reverse write after client CloseWrite failed: %v", err)
	}
	bye := make([]byte, 3)
	if _, err := io.ReadFull(client, bye); err != nil || string(bye) != "bye" {
		t.Fatalf("reverse read got %q err=%v", string(bye), err)
	}
}

func TestWasixInMemBridgePollAndRoundTrip(t *testing.T) {
	w := NewWASI(WASIConfig{
		NetAccess: func(string) bool { return true },
	})
	bridge := NewInMemSocketBridge(3307)
	AttachInMemSocketBridge(w, bridge)
	defer func() {
		DetachInMemSocketBridge(w)
		_ = bridge.Close()
		if err := w.CloseDescriptors(); err != nil {
			t.Fatalf("CloseDescriptors: %v", err)
		}
	}()
	m := newSocketTestModule()

	// Open virtual IPv4 stream socket (no OS socket created).
	if rc := w.WasixSockOpen(m, wasixAFInet4, wasixSockTypeStream, 6, 0); rc != 0 {
		t.Fatalf("WasixSockOpen rc=%d", rc)
	}
	srvFD := int32(binary.LittleEndian.Uint32(m.Memory[0:4]))

	// Set and verify SO_REUSEADDR on virtual socket.
	if rc := w.WasixSockSetOptFlag(m, srvFD, wasixSockOptReuseAddr, 1); rc != 0 {
		t.Fatalf("WasixSockSetOptFlag rc=%d", rc)
	}
	if rc := w.WasixSockGetOptFlag(m, srvFD, wasixSockOptReuseAddr, 8); rc != 0 || m.Memory[8] != 1 {
		t.Fatalf("WasixSockGetOptFlag rc=%d val=%d", rc, m.Memory[8])
	}

	// Bind and listen.
	const bindAddr = 64
	clear(m.Memory[bindAddr : bindAddr+wasixAddrPortSize])
	m.Memory[bindAddr] = wasixAFInet4
	binary.LittleEndian.PutUint16(m.Memory[bindAddr+2:bindAddr+4], 3307)
	copy(m.Memory[bindAddr+4:bindAddr+8], []byte{127, 0, 0, 1})
	if rc := w.WasixSockBind(m, srvFD, bindAddr); rc != 0 {
		t.Fatalf("WasixSockBind rc=%d", rc)
	}
	if rc := w.WasixSockListen(m, srvFD, 16); rc != 0 {
		t.Fatalf("WasixSockListen rc=%d", rc)
	}
	select {
	case <-bridge.Listening():
	default:
		t.Fatal("Listening() channel not closed after WasixSockListen")
	}

	// Set non-blocking on listener and verify EAGAIN before enqueue.
	if rc := w.Fd_fdstat_set_flags(m, srvFD, wasiFdflagNonblock); rc != 0 {
		t.Fatalf("Fd_fdstat_set_flags rc=%d", rc)
	}
	if rc := w.WasixSockAcceptV2(m, srvFD, wasiFdflagNonblock, 200, 256); rc != _wasiEAGAIN {
		t.Fatalf("expected EAGAIN on empty queue, got rc=%d", rc)
	}

	// Poll_oneoff on listener must block until Enqueue wakes it via waitSource.
	const subPtr = 1024
	const evPtr = 2048
	const nevPtr = 3072
	clear(m.Memory[subPtr : subPtr+96])
	// Sub 0: fd_read on srvFD
	binary.LittleEndian.PutUint64(m.Memory[subPtr:], 42)
	m.Memory[subPtr+8] = 1
	binary.LittleEndian.PutUint32(m.Memory[subPtr+16:], uint32(srvFD))
	// Sub 1: 2s monotonic clock fallback
	binary.LittleEndian.PutUint64(m.Memory[subPtr+48:], 99)
	m.Memory[subPtr+48+8] = 0
	binary.LittleEndian.PutUint32(m.Memory[subPtr+48+16:], 1)
	binary.LittleEndian.PutUint64(m.Memory[subPtr+48+24:], uint64(2*time.Second))

	client, server := NewBufferedPipe(
		&net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 3307},
		&net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 54321},
	)
	defer client.Close()

	pollDone := make(chan int32, 1)
	go func() {
		pollDone <- w.Poll_oneoff(m, subPtr, evPtr, 2, nevPtr)
	}()
	time.Sleep(15 * time.Millisecond)
	if err := bridge.Listener().Enqueue(server); err != nil {
		t.Fatalf("Enqueue: %v", err)
	}
	select {
	case rc := <-pollDone:
		if rc != 0 {
			t.Fatalf("Poll_oneoff rc=%d", rc)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("Poll_oneoff did not wake on Enqueue")
	}
	nev := binary.LittleEndian.Uint32(m.Memory[nevPtr : nevPtr+4])
	if nev != 1 || binary.LittleEndian.Uint64(m.Memory[evPtr:evPtr+8]) != 42 {
		t.Fatalf("unexpected poll result: nev=%d userdata=%d", nev, binary.LittleEndian.Uint64(m.Memory[evPtr:evPtr+8]))
	}

	// Accept connection and verify peer address is 127.0.0.1:54321.
	if rc := w.WasixSockAcceptV2(m, srvFD, wasiFdflagNonblock, 200, 256); rc != 0 {
		t.Fatalf("WasixSockAcceptV2 rc=%d", rc)
	}
	connFD := int32(binary.LittleEndian.Uint32(m.Memory[200:204]))
	if m.Memory[256] != wasixAFInet4 || binary.LittleEndian.Uint16(m.Memory[258:260]) != 54321 {
		t.Fatalf("unexpected peer addr family=%d port=%d", m.Memory[256], binary.LittleEndian.Uint16(m.Memory[258:260]))
	}

	// Client sends "ping", guest receives via Poll_oneoff + Sock_recv, replies "pong" via Sock_send.
	if _, err := client.Write([]byte("ping")); err != nil {
		t.Fatal(err)
	}
	// Non-blocking recv may return EAGAIN until streamReader finishes its read; poll until readable.
	clear(m.Memory[subPtr : subPtr+48])
	binary.LittleEndian.PutUint64(m.Memory[subPtr:], 7)
	m.Memory[subPtr+8] = 1
	binary.LittleEndian.PutUint32(m.Memory[subPtr+16:], uint32(connFD))
	if rc := w.Poll_oneoff(m, subPtr, evPtr, 1, nevPtr); rc != 0 {
		t.Fatalf("Poll_oneoff conn rc=%d", rc)
	}

	const iovPtr = 4096
	const dataPtr = 4200
	binary.LittleEndian.PutUint32(m.Memory[iovPtr:], dataPtr)
	binary.LittleEndian.PutUint32(m.Memory[iovPtr+4:], 16)
	if rc := w.Sock_recv(m, connFD, iovPtr, 1, 0, 4120, 4128); rc != 0 {
		t.Fatalf("Sock_recv rc=%d", rc)
	}
	n := binary.LittleEndian.Uint32(m.Memory[4120:4124])
	if string(m.Memory[dataPtr:dataPtr+n]) != "ping" {
		t.Fatalf("guest recv got %q", string(m.Memory[dataPtr:dataPtr+n]))
	}

	copy(m.Memory[dataPtr:], "pong")
	binary.LittleEndian.PutUint32(m.Memory[iovPtr+4:], 4)
	if rc := w.Sock_send(m, connFD, iovPtr, 1, 0, 4120); rc != 0 {
		t.Fatalf("Sock_send rc=%d", rc)
	}
	reply := make([]byte, 4)
	if _, err := io.ReadFull(client, reply); err != nil || string(reply) != "pong" {
		t.Fatalf("client read got %q err=%v", string(reply), err)
	}

	if rc := w.Fd_close(m, connFD); rc != 0 {
		t.Fatalf("Fd_close conn rc=%d", rc)
	}
	if rc := w.Fd_close(m, srvFD); rc != 0 {
		t.Fatalf("Fd_close srv rc=%d", rc)
	}
}

func TestBlockMemFSDirSeekRewind(t *testing.T) {
	fsys := NewBlockMemFS()
	if err := fsys.MkdirAll("d", 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"d/a", "d/b", "d/c"} {
		if err := fsys.WriteFile(name, []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	f, err := fsys.OpenFile("d", os.O_RDONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	first, err := f.ReadDir(-1)
	if err != nil || len(first) != 3 {
		t.Fatalf("first ReadDir: len=%d err=%v", len(first), err)
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	second, err := f.ReadDir(-1)
	if err != nil || len(second) != 3 {
		t.Fatalf("second ReadDir after Seek(0,0): len=%d err=%v", len(second), err)
	}
}

func TestWorkerTrapWakesAtomicWait(t *testing.T) {
	mem := make([]byte, 64)
	sz := &atomic.Uint64{}
	sz.Store(uint64(len(mem)))
	parked := make(chan uint64, 1)
	m := &Module{
		Memory:    mem,
		M:         unsafe.Pointer(unsafe.SliceData(mem)),
		MemSize:   sz,
		MemShared: true,
		Threads: &ThreadPool{
			parkedHook: parked,
		},
	}

	release := make(chan struct{})
	ThreadLaunch(m, func(_ *Module, _ int32) {
		<-release
		panic("boom-worker-trap")
	})

	done := make(chan any, 1)
	go func() {
		defer func() { done <- recover() }()
		AtomicWait32At(m, 0, 0, -1)
	}()

	<-parked
	close(release)

	select {
	case got := <-done:
		if got != "boom-worker-trap" {
			t.Fatalf("waiter recovered %v, want boom-worker-trap", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("AtomicWait deadlocked after worker trap")
	}
	if trap := m.Threads.WaitThreads(); trap != "boom-worker-trap" {
		t.Fatalf("WaitThreads = %v, want boom-worker-trap", trap)
	}
}

func TestWorkerTrapWakesPollOneoffAndAtomicWait(t *testing.T) {
	mem := make([]byte, 4096)
	sz := &atomic.Uint64{}
	sz.Store(uint64(len(mem)))

	wasi := NewWASI(WASIConfig{NetAccess: func(string) bool { return true }})
	bridge := NewInMemSocketBridge(3306)
	AttachInMemSocketBridge(wasi, bridge)
	defer DetachInMemSocketBridge(wasi)
	defer wasi.CloseDescriptors()
	defer bridge.Close()

	parked := make(chan uint64, 1)
	m := &Module{
		Memory:                 mem,
		M:                      unsafe.Pointer(unsafe.SliceData(mem)),
		MemSize:                sz,
		MemShared:              true,
		Wasi_snapshot_preview1: wasi,
		Threads: &ThreadPool{
			parkedHook: parked,
		},
	}

	if errno := wasi.WasixSockOpen(m, 1, 1, 0, 256); errno != 0 {
		t.Fatalf("WasixSockOpen: %d", errno)
	}
	listenFD := int32(binary.LittleEndian.Uint32(mem[256:260]))
	mem[300] = 1
	binary.LittleEndian.PutUint16(mem[302:304], 3306)
	copy(mem[304:308], []byte{127, 0, 0, 1})
	if errno := wasi.WasixSockBind(m, listenFD, 300); errno != 0 {
		t.Fatalf("WasixSockBind: %d", errno)
	}
	if errno := wasi.WasixSockListen(m, listenFD, 16); errno != 0 {
		t.Fatalf("WasixSockListen: %d", errno)
	}

	binary.LittleEndian.PutUint64(mem[512:520], 42)
	mem[520] = 1
	binary.LittleEndian.PutUint32(mem[528:532], uint32(listenFD))

	release := make(chan struct{})
	ThreadLaunch(m, func(_ *Module, _ int32) {
		<-release
		panic("boom-poll-trap")
	})

	pollDone := make(chan any, 1)
	go func() {
		defer func() { pollDone <- recover() }()
		errno := wasi.Poll_oneoff(m, 512, 640, 1, 700)
		pollDone <- errno
	}()

	waitDone := make(chan any, 1)
	go func() {
		defer func() { waitDone <- recover() }()
		AtomicWait32At(m, 0, 0, -1)
	}()

	<-parked
	time.Sleep(20 * time.Millisecond)
	close(release)

	select {
	case got := <-pollDone:
		if _, ok := got.(*WasiExitError); !ok {
			t.Fatalf("Poll_oneoff returned/recovered %T(%v), want *WasiExitError", got, got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Poll_oneoff deadlocked after worker trap")
	}

	select {
	case got := <-waitDone:
		if _, ok := got.(*WasiExitError); !ok {
			t.Fatalf("AtomicWait recovered %T(%v), want *WasiExitError", got, got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("AtomicWait deadlocked after worker trap")
	}

	if trap := m.Threads.WaitThreads(); trap != "boom-poll-trap" {
		t.Fatalf("WaitThreads = %v, want boom-poll-trap", trap)
	}
}
