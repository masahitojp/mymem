package base

import (
	"errors"
	"io"
	"net"
	"os"
	"sync"
	"time"
)

// InMemListener is an in-process net.Listener that plugs directly into
// WasiStubs.Poll_oneoff via waitSource (zero OS descriptors, instant channel wakeup).
type InMemListener struct {
	mu      sync.Mutex
	addr    *net.TCPAddr
	queue   []net.Conn
	closed  bool
	notify  chan struct{}
	waiters map[*wasiWake]bool
}

// NewInMemListener creates an in-memory listener advertising 127.0.0.1:<port>.
func NewInMemListener(port int) *InMemListener {
	return &InMemListener{
		addr:   &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port},
		notify: make(chan struct{}),
	}
}

func (l *InMemListener) wakeLocked() {
	close(l.notify)
	l.notify = make(chan struct{})
	for wk := range l.waiters {
		_ = wk.wake()
	}
}

// Enqueue hands an accepted or in-memory net.Conn directly to the guest's
// accept queue without relay goroutines or data copies.
func (l *InMemListener) Enqueue(conn net.Conn) error {
	if conn == nil {
		return errors.New("nil connection")
	}
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return net.ErrClosed
	}
	l.queue = append(l.queue, conn)
	l.wakeLocked()
	l.mu.Unlock()
	return nil
}

// TryAccept pops one queued connection without blocking.
func (l *InMemListener) TryAccept() (net.Conn, bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.queue) > 0 {
		c := l.queue[0]
		l.queue[0] = nil
		l.queue = l.queue[1:]
		return c, true, nil
	}
	if l.closed {
		return nil, false, net.ErrClosed
	}
	return nil, false, nil
}

// Accept implements net.Listener.
func (l *InMemListener) Accept() (net.Conn, error) {
	for {
		l.mu.Lock()
		if len(l.queue) > 0 {
			c := l.queue[0]
			l.queue[0] = nil
			l.queue = l.queue[1:]
			l.mu.Unlock()
			return c, nil
		}
		if l.closed {
			l.mu.Unlock()
			return nil, net.ErrClosed
		}
		ch := l.notify
		l.mu.Unlock()
		<-ch
	}
}

// Close closes the listener, wakes all poll/accept waiters, and closes any
// unaccepted connections still sitting in the queue so owner accounting releases them.
func (l *InMemListener) Close() error {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return nil
	}
	l.closed = true
	pending := l.queue
	l.queue = nil
	l.wakeLocked()
	l.mu.Unlock()

	var err error
	for _, c := range pending {
		err = errors.Join(err, c.Close())
	}
	return err
}

// Addr implements net.Listener.
func (l *InMemListener) Addr() net.Addr {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.addr
}

func (l *InMemListener) setPort(port int) {
	l.mu.Lock()
	if port > 0 {
		l.addr = &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port}
	}
	l.mu.Unlock()
}

// waitSource implementation for WasiStubs.Poll_oneoff.
func (l *InMemListener) ready() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.queue) > 0 || l.closed
}

func (l *InMemListener) addWaiter(wk *wasiWake) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.waiters == nil {
		l.waiters = map[*wasiWake]bool{}
	}
	l.waiters[wk] = true
}

func (l *InMemListener) removeWaiter(wk *wasiWake) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.waiters, wk)
}

type virtSockMeta struct {
	localAddr   wasiSockAddr
	flags       map[int32]bool
	recvTimeout time.Duration
	sendTimeout time.Duration
	linger      time.Duration
	hasLinger   bool
	recvBuf     int64
	sendBuf     int64
}

func newVirtSockMeta() *virtSockMeta {
	return &virtSockMeta{
		flags:   map[int32]bool{},
		recvBuf: 65536,
		sendBuf: 65536,
	}
}

// InMemSocketBridge binds a WasiStubs instance's WASIX32 TCP stream sockets
// to a Go-host-owned InMemListener without creating OS sockets inside the guest.
type InMemSocketBridge struct {
	Commands    CommandGate
	mu          sync.Mutex
	listener    *InMemListener
	listeningCh chan struct{}
	listening   bool
	virtSocks   map[*wasiOpen]*virtSockMeta
}

// NewInMemSocketBridge creates a bridge advertising 127.0.0.1:<port>.
func NewInMemSocketBridge(port int) *InMemSocketBridge {
	return &InMemSocketBridge{
		listener:    NewInMemListener(port),
		listeningCh: make(chan struct{}),
		virtSocks:   map[*wasiOpen]*virtSockMeta{},
	}
}

// Listener returns the in-memory listener that feeds mysqld's accept loop.
func (b *InMemSocketBridge) Listener() *InMemListener { return b.listener }

// Listening is closed as soon as the guest calls sock_listen.
func (b *InMemSocketBridge) Listening() <-chan struct{} { return b.listeningCh }

// Close closes the in-memory listener and drops virtual socket metadata.
func (b *InMemSocketBridge) Close() error {
	b.Commands.stop()
	err := b.listener.Close()
	b.mu.Lock()
	clear(b.virtSocks)
	b.mu.Unlock()
	return err
}

func (b *InMemSocketBridge) metaFor(op *wasiOpen) *virtSockMeta {
	b.mu.Lock()
	defer b.mu.Unlock()
	m := b.virtSocks[op]
	if m == nil {
		m = newVirtSockMeta()
		b.virtSocks[op] = m
	}
	return m
}

func (b *InMemSocketBridge) markListening(local wasiSockAddr) *InMemListener {
	if local.port > 0 {
		b.listener.setPort(local.port)
	}
	b.mu.Lock()
	if !b.listening {
		b.listening = true
		close(b.listeningCh)
	}
	b.mu.Unlock()
	return b.listener
}

var (
	inMemBridgeMu sync.RWMutex
	inMemBridges  = map[*WasiStubs]*InMemSocketBridge{}
)

// AttachInMemSocketBridge routes IPv4 stream sockets opened on w through b.
func AttachInMemSocketBridge(w *WasiStubs, b *InMemSocketBridge) {
	inMemBridgeMu.Lock()
	inMemBridges[w] = b
	inMemBridgeMu.Unlock()
}

// DetachInMemSocketBridge removes the bridge association for w.
func DetachInMemSocketBridge(w *WasiStubs) {
	inMemBridgeMu.Lock()
	delete(inMemBridges, w)
	inMemBridgeMu.Unlock()
}

func (w *WasiStubs) inMemBridge() *InMemSocketBridge {
	inMemBridgeMu.RLock()
	b := inMemBridges[w]
	inMemBridgeMu.RUnlock()
	return b
}

// Terminate requests an immediate cooperative stop of the guest instance: all
// WASI waits, Poll_oneoff calls, and AtomicWait futexes unwind with
// WasiExitError{Code: 0} so disposable instances join cleanly in milliseconds.
func (w *WasiStubs) Terminate(m *Module) {
	w.sig.mu.Lock()
	w.requestStopLocked(m, &WasiExitError{Code: 0})
	w.unlockSignals()
}

// --- Buffered in-memory full-duplex net.Conn ---

const defaultPipeCapacity = 64 * 1024

type pipeBuf struct {
	mu          sync.Mutex
	buf         []byte
	head        int
	count       int
	writeClosed bool
	readClosed  bool
	readNotify  chan struct{}
	writeNotify chan struct{}
}

func newPipeBuf(capacity int) *pipeBuf {
	return &pipeBuf{
		buf:         make([]byte, capacity),
		readNotify:  make(chan struct{}),
		writeNotify: make(chan struct{}),
	}
}

func (p *pipeBuf) wakeReadersLocked() {
	close(p.readNotify)
	p.readNotify = make(chan struct{})
}

func (p *pipeBuf) wakeWritersLocked() {
	close(p.writeNotify)
	p.writeNotify = make(chan struct{})
}

func (p *pipeBuf) read(dst []byte, deadline <-chan struct{}) (int, error) {
	if len(dst) == 0 {
		return 0, nil
	}
	for {
		p.mu.Lock()
		if p.count > 0 {
			n := min(len(dst), p.count)
			first := min(n, len(p.buf)-p.head)
			copy(dst[:first], p.buf[p.head:p.head+first])
			if first < n {
				copy(dst[first:n], p.buf[:n-first])
			}
			p.head = (p.head + n) % len(p.buf)
			p.count -= n
			p.wakeWritersLocked()
			p.mu.Unlock()
			return n, nil
		}
		if p.readClosed {
			p.mu.Unlock()
			return 0, net.ErrClosed
		}
		if p.writeClosed {
			p.mu.Unlock()
			return 0, io.EOF
		}
		ch := p.readNotify
		p.mu.Unlock()

		select {
		case <-ch:
		case <-deadline:
			return 0, os.ErrDeadlineExceeded
		}
	}
}

func (p *pipeBuf) write(src []byte, deadline <-chan struct{}) (int, error) {
	written := 0
	for written < len(src) {
		p.mu.Lock()
		if p.writeClosed {
			p.mu.Unlock()
			return written, net.ErrClosed
		}
		if p.readClosed {
			p.mu.Unlock()
			return written, io.ErrClosedPipe
		}
		space := len(p.buf) - p.count
		if space > 0 {
			n := min(len(src)-written, space)
			tail := (p.head + p.count) % len(p.buf)
			first := min(n, len(p.buf)-tail)
			copy(p.buf[tail:tail+first], src[written:written+first])
			if first < n {
				copy(p.buf[:n-first], src[written+first:written+n])
			}
			p.count += n
			written += n
			p.wakeReadersLocked()
			p.mu.Unlock()
			continue
		}
		ch := p.writeNotify
		p.mu.Unlock()

		select {
		case <-ch:
		case <-deadline:
			return written, os.ErrDeadlineExceeded
		}
	}
	return written, nil
}

func (p *pipeBuf) closeWrite() {
	p.mu.Lock()
	if !p.writeClosed {
		p.writeClosed = true
		p.wakeReadersLocked()
		p.wakeWritersLocked()
	}
	p.mu.Unlock()
}

func (p *pipeBuf) closeRead() {
	p.mu.Lock()
	if !p.readClosed {
		p.readClosed = true
		p.wakeReadersLocked()
		p.wakeWritersLocked()
	}
	p.mu.Unlock()
}

type pipeDeadline struct {
	mu     sync.Mutex
	timer  *time.Timer
	cancel chan struct{}
}

func newPipeDeadline() *pipeDeadline {
	return &pipeDeadline{cancel: make(chan struct{})}
}

func (d *pipeDeadline) set(t time.Time) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.timer != nil {
		d.timer.Stop()
		d.timer = nil
	}
	select {
	case <-d.cancel:
		d.cancel = make(chan struct{})
	default:
	}
	if t.IsZero() {
		return
	}
	wait := time.Until(t)
	if wait <= 0 {
		close(d.cancel)
		return
	}
	ch := d.cancel
	d.timer = time.AfterFunc(wait, func() {
		d.mu.Lock()
		if d.cancel == ch {
			select {
			case <-ch:
			default:
				close(ch)
			}
		}
		d.mu.Unlock()
	})
}

func (d *pipeDeadline) wait() <-chan struct{} {
	d.mu.Lock()
	ch := d.cancel
	d.mu.Unlock()
	return ch
}

type memPipeConn struct {
	in            *pipeBuf
	out           *pipeBuf
	localAddr     net.Addr
	remoteAddr    net.Addr
	readDeadline  *pipeDeadline
	writeDeadline *pipeDeadline
}

// NewBufferedPipe creates an in-memory, 64 KiB buffered full-duplex net.Conn pair
// with synthetic TCP loopback addresses so MySQL sees 127.0.0.1 peers with zero OS sockets.
func NewBufferedPipe(localAddr, remoteAddr net.Addr) (client net.Conn, server net.Conn) {
	c2s := newPipeBuf(defaultPipeCapacity)
	s2c := newPipeBuf(defaultPipeCapacity)
	client = &memPipeConn{
		in:            s2c,
		out:           c2s,
		localAddr:     remoteAddr,
		remoteAddr:    localAddr,
		readDeadline:  newPipeDeadline(),
		writeDeadline: newPipeDeadline(),
	}
	server = &memPipeConn{
		in:            c2s,
		out:           s2c,
		localAddr:     localAddr,
		remoteAddr:    remoteAddr,
		readDeadline:  newPipeDeadline(),
		writeDeadline: newPipeDeadline(),
	}
	return client, server
}

func (c *memPipeConn) Read(b []byte) (int, error)  { return c.in.read(b, c.readDeadline.wait()) }
func (c *memPipeConn) Write(b []byte) (int, error) { return c.out.write(b, c.writeDeadline.wait()) }
func (c *memPipeConn) CloseRead() error            { c.in.closeRead(); return nil }
func (c *memPipeConn) CloseWrite() error           { c.out.closeWrite(); return nil }
func (c *memPipeConn) Close() error {
	c.in.closeRead()
	c.out.closeWrite()
	return nil
}
func (c *memPipeConn) LocalAddr() net.Addr                { return c.localAddr }
func (c *memPipeConn) RemoteAddr() net.Addr               { return c.remoteAddr }
func (c *memPipeConn) SetReadDeadline(t time.Time) error  { c.readDeadline.set(t); return nil }
func (c *memPipeConn) SetWriteDeadline(t time.Time) error { c.writeDeadline.set(t); return nil }
func (c *memPipeConn) SetDeadline(t time.Time) error {
	c.readDeadline.set(t)
	c.writeDeadline.set(t)
	return nil
}
