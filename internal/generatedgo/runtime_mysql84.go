package generatedgo

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/masahitojp/mymem/internal/generatedgo/code"
	"github.com/masahitojp/mymem/internal/generatedgo/code/base"
	"github.com/masahitojp/mymem/internal/host"
	"github.com/masahitojp/mymem/internal/prepared"
	"github.com/masahitojp/mymem/internal/serveropt"
	"github.com/masahitojp/mymem/internal/snapshot"
)

const bootstrapInitSQL = `CREATE DATABASE IF NOT EXISTS test;
CREATE USER IF NOT EXISTS 'root'@'127.0.0.1' IDENTIFIED BY '';
GRANT ALL PRIVILEGES ON *.* TO 'root'@'127.0.0.1' WITH GRANT OPTION;
`

const defaultMySQLCapacity = serveropt.MaxConnections

var nextVirtualPort atomic.Uint32

type discardMySQLLogger struct{}

func (discardMySQLLogger) Print(...any) {}

func allocVirtualPort() int {
	// Ephemeral loopback port range for synthetic in-memory client addresses.
	return 32768 + int(nextVirtualPort.Add(1)%28000)
}

var coldBaselineCache = struct {
	mu   sync.Mutex
	key  string
	root *prepared.Root
}{}

func getOrInitColdBaseline(ctx context.Context, errmsgSys []byte, stderr io.Writer) (*prepared.Root, error) {
	sum := sha256.Sum256(errmsgSys)
	key := hex.EncodeToString(sum[:])

	coldBaselineCache.mu.Lock()
	defer coldBaselineCache.mu.Unlock()
	if coldBaselineCache.root != nil && coldBaselineCache.key == key {
		return coldBaselineCache.root, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var (
		root *prepared.Root
		err  error
	)
	if len(embeddedColdBaseline) > 0 {
		root, err = loadColdBaselineTarGz(embeddedColdBaseline)
	} else {
		root, err = initColdBaselineLive(ctx, errmsgSys, stderr)
	}
	if err != nil {
		return nil, err
	}
	coldBaselineCache.key = key
	coldBaselineCache.root = root
	return root, nil
}

func initColdBaselineLive(ctx context.Context, errmsgSys []byte, stderr io.Writer) (*prepared.Root, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	fsys := base.NewBlockMemFS()
	for _, dir := range []string{"db/data", "db/tmp", "db/share/english", "dev"} {
		if err := fsys.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("mkdir %s: %w", dir, err)
		}
	}
	if err := fsys.WriteFile("db/share/english/errmsg.sys", errmsgSys, 0644); err != nil {
		return nil, fmt.Errorf("write errmsg.sys: %w", err)
	}
	if err := fsys.WriteFile("db/init.sql", []byte(bootstrapInitSQL), 0644); err != nil {
		return nil, fmt.Errorf("write init.sql: %w", err)
	}

	icu, err := mountICU(fsys)
	if err != nil {
		return nil, fmt.Errorf("mount ICU for initialization: %w", err)
	}
	defer icu.Close()

	initArgs := append(baseMysqldOptions(),
		"--tls-version=",
		"--innodb-fast-shutdown=0",
		"--initialize-insecure",
		"--skip-networking",
		"--init-file=/db/init.sql",
	)
	if err := runGuestSync(fsys, initArgs, stderr, nil, nil); err != nil {
		return nil, fmt.Errorf("mysql84 initialize: %w", err)
	}

	cap := &prepared.Capture{}
	if err := cap.BindRootSource(fsys.RootSource(), GuestSHA256); err != nil {
		return nil, fmt.Errorf("bind cold baseline capture: %w", err)
	}
	cap.Request()
	if err := fsys.FreezeRootAt("db/data", GuestSHA256, cap); err != nil {
		return nil, fmt.Errorf("freeze cold baseline: %w", err)
	}
	root, err := cap.TakeRoot(GuestSHA256)
	if err != nil {
		return nil, fmt.Errorf("take cold baseline root: %w", err)
	}
	return root, nil
}

type tailBuffer struct {
	mu  sync.Mutex
	buf []byte
	max int
	out io.Writer
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.mu.Lock()
	t.buf = append(t.buf, p...)
	if len(t.buf) > t.max {
		t.buf = append(t.buf[:0], t.buf[len(t.buf)-t.max:]...)
	}
	t.mu.Unlock()
	if t.out != nil {
		return t.out.Write(p)
	}
	return len(p), nil
}

func (t *tailBuffer) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.buf)
}

type mysql84Service struct {
	serverUUID         string
	mu                 sync.Mutex
	build              string
	port               int
	capacity           int
	ln                 net.Listener
	acceptDone         chan struct{}
	bridge             *base.InMemSocketBridge
	fsys               *base.BlockMemFS
	stderrTail         *tailBuffer
	done               chan struct{}
	failed             chan struct{}
	disconnectChange   chan struct{}
	active             int
	registering        int
	conns              map[*serverTrackedConn]struct{}
	snapshotHooks      *snapshotTestHooks
	terminateFn        func()
	terminateRequested bool
	failure            error
	closed             bool
	capturing          bool
	keepDone           chan struct{}
	disposed           bool
	closeOnce          sync.Once
	closeErr           error
	exitErr            error
}

var _ host.Service = (*mysql84Service)(nil)

func loopbackResolveAllowed(hostName string) bool {
	return hostName == "localhost" || hostName == "127.0.0.1" || hostName == "::1"
}

const linearMemoryCeiling = 512 * 1024 * 1024

func sharedLinearImage() *base.SharedImage {
	return base.NewSharedImage(func() (*base.Module, error) {
		return code.NewWithWASI(base.NewWASI(base.WASIConfig{}), nil, nil), nil
	})
}

// mapGuestMemory returns the reservation and the guest's logical initial size.
// On Darwin, initializing private data segments is cheaper than faulting in
// the sparse file-backed heap. Only build the shared image on fallback.
func mapGuestMemory(mapAnonymous func(int) ([]byte, error)) ([]byte, uint64) {
	if runtime.GOOS == "darwin" {
		if mem, err := mapAnonymous(linearMemoryCeiling); err == nil {
			return mem, code.InitialMemoryBytes
		}
	}
	img := sharedLinearImage()
	if mem, err := img.Memory(linearMemoryCeiling); err == nil {
		return mem, img.Size()
	}
	return nil, 0
}

func runGuestSync(
	fsys *base.BlockMemFS,
	args []string,
	stderr io.Writer,
	bridge *base.InMemSocketBridge,
	onReady func(terminate func()),
) (err error) {
	if stderr == nil {
		stderr = io.Discard
	}
	cfg := base.WASIConfig{
		FS:     entropyFS{fsys},
		Args:   args,
		Env:    []string{"TZ=UTC"},
		Stdout: stderr,
		Stderr: stderr,
	}
	if bridge != nil {
		cfg.NetAccess = func(string) bool { return true }
		cfg.Resolve = loopbackResolveAllowed
		cfg.TakeSignal = base.IgnoreSIGPIPE
	}
	wasi := base.NewWASI(cfg)
	if bridge != nil {
		base.AttachInMemSocketBridge(wasi, bridge)
		defer base.DetachInMemSocketBridge(wasi)
	}
	defer func() { err = errors.Join(err, wasi.CloseDescriptors()) }()
	adapter := &wasixHost{
		WasiStubs: wasi,
		fsys:      fsys,
		cwd:       "/",
	}
	var module *base.Module
	if mem, size := mapGuestMemory(base.MapMemory); mem != nil {
		// Register before construction; the worker join below runs first.
		defer base.UnmapMemory(mem)
		module = code.NewWithMemory(wasi, nil, adapter, mem, size)
	} else {
		module = code.NewWithWASI(wasi, nil, adapter)
	}
	if onReady != nil {
		onReady(func() { wasi.Terminate(module) })
	}
	defer func() {
		root := recover()
		switch value := root.(type) {
		case nil:
		case *base.WasiExitError:
			if value.Code != 0 {
				err = fmt.Errorf("mysqld exited with code %d", value.Code)
			}
		default:
			fmt.Fprintln(stderr, string(debug.Stack()))
			err = fmt.Errorf("mysqld trapped (%T): %v", value, value)
		}
		if module.Threads != nil {
			if worker := module.Threads.WaitThreads(); worker != nil {
				err = errors.Join(err, fmt.Errorf("mysqld worker trapped (%T): %v", worker, worker))
			}
		}
	}()
	code.Start(module)
	return nil
}

func baseMysqldOptions() []string {
	return []string{
		"mysqld",
		"--no-defaults",
		"--basedir=/db",
		"--datadir=/db/data",
		"--lc-messages-dir=/db/share",
		"--tmpdir=/db/tmp",
		"--secure-file-priv=NULL",
		"--default-time-zone=+00:00",
		"--log-error-verbosity=2",
		"--skip-log-bin",
		"--performance-schema=OFF",
		"--event-scheduler=OFF",
		// Allocate 24 MiB for InnoDB's buffer pool (1,536 pages) so heavy concurrent
		// on-disk TempTable spills do not starve buf_LRU_get_free_block at max_connections,
		// and rebalance temptable_max_ram to 112 MiB to preserve headroom under the
		// 512 MiB linearMemoryCeiling (preventing Error 1041 / Error 1135 errno 6).
		"--innodb-buffer-pool-size=24M",
		"--innodb-log-buffer-size=1M",
		"--temptable-max-ram=117440512",
		"--innodb-buffer-pool-dump-at-shutdown=OFF",
		"--innodb-buffer-pool-load-at-startup=OFF",
		"--innodb-doublewrite=OFF",
		"--innodb-checksum-algorithm=none",
		"--innodb-adaptive-hash-index=OFF",
		"--innodb-change-buffering=none",
		"--innodb-stats-persistent=OFF",
		"--innodb-redo-log-capacity=16777216",
		"--innodb-flush-method=fsync",
		"--innodb-fast-shutdown=2",
		"--innodb-log-writer-threads=OFF",
		"--innodb-read-io-threads=1",
		"--innodb-write-io-threads=1",
		"--innodb-purge-threads=1",
	}
}

// StartMySQL84 starts an isolated pure-Go MySQL 8.4 instance on BlockMemFS
// with a Go-host-owned TCP listener and zero-copy in-memory WASIX socket handoff.
func StartMySQL84(
	ctx context.Context,
	restore *snapshot.Owned,
	queryTimeout time.Duration,
	stderr io.Writer,
	opts host.StartOptions,
) (host.Service, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	capacity := defaultMySQLCapacity
	maxConnections, hasLimit := opts.ServerOptions[serveropt.KeyMaxConnections]
	if hasLimit {
		n, err := serveropt.ParseMaxConnections(maxConnections)
		if err != nil {
			return nil, &host.Rejected{Code: "invalid_options", Message: "max_connections: " + err.Error()}
		}
		capacity = n
	}
	localInfile, configured := opts.ServerOptions[serveropt.KeyLocalInfile]
	if configured && localInfile != "ON" && localInfile != "OFF" {
		return nil, &host.Rejected{Code: "invalid_options", Message: "local_infile must be ON or OFF"}
	}
	if opts.Account != (host.Account{}) {
		if err := opts.Account.Validate(); err != nil {
			return nil, &host.Rejected{Code: "invalid_options", Message: err.Error()}
		}
	}
	if len(embeddedErrmsgSys) == 0 {
		return nil, errors.New("embedded MySQL errmsg.sys is empty")
	}
	fsys := base.NewBlockMemFS()
	for _, dir := range []string{"db/data", "db/tmp", "db/share/english", "dev"} {
		if err := fsys.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("mkdir %s: %w", dir, err)
		}
	}
	if err := fsys.WriteFile("db/share/english/errmsg.sys", embeddedErrmsgSys, 0644); err != nil {
		return nil, fmt.Errorf("write errmsg.sys: %w", err)
	}

	var readyTLS *tls.Config
	if opts.TLS {
		var err error
		readyTLS, err = installServerTLS(fsys)
		if err != nil {
			return nil, fmt.Errorf("prepare server TLS: %w", err)
		}
	}

	var entries []prepared.Entry
	release := func() {}
	if restore != nil {
		var err error
		entries, release, err = restore.Acquire(GuestSHA256)
		if err != nil {
			return nil, fmt.Errorf("acquire snapshot baseline: %w", err)
		}
	} else {
		coldRoot, err := getOrInitColdBaseline(ctx, embeddedErrmsgSys, stderr)
		if err != nil {
			return nil, err
		}
		entries = []prepared.Entry{{Root: coldRoot}}
	}
	maps, err := base.MapPreparedHandles(fsys, entries, "db/data")
	release()
	if err != nil {
		return nil, fmt.Errorf("mount prepared BlockMemFS datadir: %w", err)
	}
	serverUUID, err := installServerUUID(fsys)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("prepare server UUID: %w", err), maps.Close())
	}
	icu, err := mountICU(fsys)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("mount ICU: %w", err), maps.Close())
	}
	closeMounts := func() error { return errors.Join(icu.Close(), maps.Close()) }
	if err := ctx.Err(); err != nil {
		_ = closeMounts()
		return nil, err
	}

	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		_ = closeMounts()
		return nil, fmt.Errorf("listen loopback port: %w", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	bridge := base.NewInMemSocketBridge(port)

	serveArgs := append(baseMysqldOptions(),
		"--bind-address=127.0.0.1",
		"--port="+strconv.Itoa(port),
		"--socket=",
		"--pid-file=/db/mysqld.pid",
		"--skip-name-resolve",
	)
	if opts.TLS {
		serveArgs = append(serveArgs, "--ssl-cert=/db/server-cert.pem", "--ssl-key=/db/server-key.pem", "--ssl-ca=/db/server-cert.pem")
	} else {
		serveArgs = append(serveArgs, "--tls-version=")
	}
	// Apply per-instance settings only when serving, never to the shared seed.
	if configured {
		serveArgs = append(serveArgs, "--local-infile="+localInfile)
	}
	if hasLimit {
		serveArgs = append(serveArgs, "--max-connections="+maxConnections)
	}
	if opts.SQLMode != nil {
		serveArgs = append(serveArgs, "--sql-mode="+*opts.SQLMode)
	}

	tail := &tailBuffer{max: 4096, out: stderr}
	svc := &mysql84Service{
		serverUUID:       serverUUID,
		build:            GuestSHA256,
		port:             port,
		capacity:         capacity,
		ln:               ln,
		acceptDone:       make(chan struct{}),
		bridge:           bridge,
		fsys:             fsys,
		stderrTail:       tail,
		done:             make(chan struct{}),
		failed:           make(chan struct{}),
		disconnectChange: make(chan struct{}),
		conns:            map[*serverTrackedConn]struct{}{},
	}

	bridge.Commands.SetQueryTimeout(queryTimeout, func() { svc.queryExpired(queryTimeout) })
	go svc.serveTCP()

	go func() {
		runErr := runGuestSync(fsys, serveArgs, tail, bridge, svc.bindTerminate)
		_ = ln.Close()
		_ = bridge.Close()
		<-svc.acceptDone
		runErr = errors.Join(runErr, closeMounts())
		svc.mu.Lock()
		svc.exitErr = runErr
		if !svc.closed && svc.failure == nil {
			if runErr != nil {
				svc.failure = runErr
			} else {
				svc.failure = errors.New("mysql84 server exited unexpectedly")
			}
			select {
			case <-svc.failed:
			default:
				close(svc.failed)
			}
		}
		svc.disposed = true
		svc.mu.Unlock()
		close(svc.done)
	}()

	readyErr := svc.waitReady(ctx, readyTLS)
	if readyErr == nil && opts.Account != (host.Account{}) {
		readyErr = svc.prepareAccount(ctx, opts.Account, restore == nil)
	}
	if readyErr != nil {
		closeCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return nil, errors.Join(readyErr, svc.Close(closeCtx))
	}
	return svc, nil
}

func (s *mysql84Service) serveTCP() {
	defer close(s.acceptDone)
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		if err := s.admitActive(context.Background()); err != nil {
			_ = conn.Close()
			continue
		}
		if !s.enqueueTCP(conn) {
			return
		}
	}
}

func (s *mysql84Service) enqueueTCP(conn net.Conn) bool {
	defer s.finishRegister()
	if hooks := s.snapshotHooks; hooks != nil && hooks.onAdmitBeforeEnqueue != nil {
		hooks.onAdmitBeforeEnqueue()
	}
	tcpConn, _ := conn.(*net.TCPConn)
	wrapped := &serverTrackedConn{
		Conn: conn,
		tcp:  tcpConn,
		svc:  s,
	}
	s.registerConn(wrapped)
	if err := s.bridge.Listener().Enqueue(wrapped); err != nil {
		_ = wrapped.Close()
		return false
	}
	return true
}

func (s *mysql84Service) dialInternalInMem(ctx context.Context, _, _ string) (net.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	localAddr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: s.port}
	remoteAddr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: allocVirtualPort()}
	client, server := base.NewBufferedPipe(localAddr, remoteAddr)
	if err := s.bridge.Listener().Enqueue(&controlConn{Conn: server, mark: s.bridge.Commands.MarkInternal}); err != nil {
		_ = server.Close()
		_ = client.Close()
		return nil, err
	}
	return client, nil
}

func (s *mysql84Service) openInternalDB(timeout, rwTimeout time.Duration) (*sql.DB, error) {
	return s.openAccountDB(host.Account{}.Connection(), timeout, rwTimeout, nil)
}

func (s *mysql84Service) openAccountDB(a host.Account, timeout, rwTimeout time.Duration, transport *tls.Config) (*sql.DB, error) {
	cfg := mysql.NewConfig()
	cfg.TLS = transport
	cfg.User = a.User
	cfg.Passwd = a.Password
	cfg.InterpolateParams = true
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort("127.0.0.1", strconv.Itoa(s.port))
	cfg.DBName = a.Database
	cfg.Timeout = timeout
	cfg.ReadTimeout = rwTimeout
	cfg.WriteTimeout = rwTimeout
	cfg.DialFunc = s.dialInternalInMem
	cfg.Logger = discardMySQLLogger{}
	connector, err := mysql.NewConnector(cfg)
	if err != nil {
		return nil, err
	}
	return sql.OpenDB(connector), nil
}

func (s *mysql84Service) waitReady(ctx context.Context, readyTLS *tls.Config) error {
	select {
	case <-s.bridge.Listening():
	case <-ctx.Done():
		return fmt.Errorf("mysql84 listen wait timed out: %w", ctx.Err())
	case <-s.done:
		s.mu.Lock()
		fail := s.failure
		s.mu.Unlock()
		if detail := s.stderrTail.String(); detail != "" {
			return fmt.Errorf("mysql84 exited before listening: %w\nstderr tail:\n%s", fail, detail)
		}
		return fmt.Errorf("mysql84 exited before listening: %w", fail)
	}

	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	var lastErr error
	for {
		db, err := s.openAccountDB(host.Account{}.Connection(), time.Second, 5*time.Second, readyTLS)
		if err == nil {
			pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			err = db.PingContext(pingCtx)
			cancel()
			_ = db.Close()
			if err == nil {
				return nil
			}
		}
		lastErr = err
		select {
		case <-ctx.Done():
			return fmt.Errorf("mysql84 readiness timed out (last err: %v): %w", lastErr, ctx.Err())
		case <-s.done:
			s.mu.Lock()
			fail := s.failure
			s.mu.Unlock()
			if detail := s.stderrTail.String(); detail != "" {
				return fmt.Errorf("mysql84 exited before ready: %w\nstderr tail:\n%s", fail, detail)
			}
			return fmt.Errorf("mysql84 exited before ready: %w", fail)
		case <-ticker.C:
		}
	}
}

func (s *mysql84Service) ServerUUID() string { return s.serverUUID }
func (s *mysql84Service) Port() int          { return s.port }

func (s *mysql84Service) admitActive(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var deadline time.Time
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if done := s.keepDone; done != nil && !s.closed && s.failure == nil {
			if h := s.snapshotHooks; h != nil && h.onKeepAdmissionWait != nil {
				close(h.onKeepAdmissionWait)
				h.onKeepAdmissionWait = nil
			}
			changed := s.disconnectChange
			s.mu.Unlock()
			select {
			case <-done:
			case <-changed:
			case <-s.failed:
			case <-ctx.Done():
			}
			s.mu.Lock()
			continue
		}
		if s.closed || s.capturing {
			return &host.Rejected{Code: "closed", Message: "mysql84 service closed"}
		}
		if s.failure != nil {
			return s.failure
		}
		if !deadline.IsZero() && !time.Now().Before(deadline) {
			return &host.Rejected{Code: "capacity", Message: "mysql84 connection capacity reached"}
		}
		if s.active < s.capacity+host.MySQLTransportHeadroom {
			s.active++
			s.registering++
			s.signalActiveLocked()
			return nil
		}
		// Wait only on the saturated path. Contending dials share the change
		// notification, so recheck and reserve atomically without renewing the budget.
		if deadline.IsZero() {
			deadline = time.Now().Add(host.MySQLAdmissionWait)
		}
		changed := s.disconnectChange
		s.mu.Unlock()
		select {
		case <-changed:
		case <-s.failed:
		case <-ctx.Done():
		case <-time.After(time.Until(deadline)):
		}
		s.mu.Lock()
	}
}

func (s *mysql84Service) finishRegister() {
	s.mu.Lock()
	if s.registering > 0 {
		s.registering--
	}
	s.signalActiveLocked()
	s.mu.Unlock()
}

func (s *mysql84Service) signalActiveLocked() {
	close(s.disconnectChange)
	s.disconnectChange = make(chan struct{})
}

func (s *mysql84Service) bindTerminate(fn func()) {
	s.mu.Lock()
	s.terminateFn = fn
	shouldRun := s.terminateRequested
	s.mu.Unlock()
	if shouldRun && fn != nil {
		fn()
	}
}

func (s *mysql84Service) requestTerminate() {
	s.mu.Lock()
	s.terminateRequested = true
	fn := s.terminateFn
	activeConns := make([]*serverTrackedConn, 0, len(s.conns))
	for c := range s.conns {
		activeConns = append(activeConns, c)
	}
	s.mu.Unlock()
	for _, c := range activeConns {
		_ = c.Close()
	}
	_ = s.bridge.Close()
	if fn != nil {
		fn()
	}
}

func (s *mysql84Service) registerConn(c *serverTrackedConn) {
	s.mu.Lock()
	if s.closed || s.failure != nil {
		s.mu.Unlock()
		_ = c.Close()
		return
	}
	s.conns[c] = struct{}{}
	s.mu.Unlock()
}

func (s *mysql84Service) releaseActive(c *serverTrackedConn) {
	s.mu.Lock()
	delete(s.conns, c)
	if s.active > 0 {
		s.active--
	}
	s.signalActiveLocked()
	s.mu.Unlock()
}

type serverTrackedConn struct {
	net.Conn
	tcp       *net.TCPConn
	svc       *mysql84Service
	closeOnce sync.Once
}

func (c *serverTrackedConn) UnwrapTCP() *net.TCPConn { return c.tcp }

func (c *serverTrackedConn) CloseRead() error {
	if sh, ok := c.Conn.(interface{ CloseRead() error }); ok {
		return sh.CloseRead()
	}
	return nil
}

func (c *serverTrackedConn) CloseWrite() error {
	if sh, ok := c.Conn.(interface{ CloseWrite() error }); ok {
		return sh.CloseWrite()
	}
	return nil
}

func (c *serverTrackedConn) Close() error {
	var err error
	c.closeOnce.Do(func() {
		err = c.Conn.Close()
		c.svc.releaseActive(c)
	})
	return err
}

// DialContext opens a pure in-memory connection directly into mysqld's WASIX
// accept queue without creating OS TCP sockets.
func (s *mysql84Service) DialContext(ctx context.Context) (net.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := s.admitActive(ctx); err != nil {
		return nil, err
	}
	defer s.finishRegister()
	if hooks := s.snapshotHooks; hooks != nil && hooks.onAdmitBeforeEnqueue != nil {
		hooks.onAdmitBeforeEnqueue()
	}
	localAddr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: s.port}
	remoteAddr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: allocVirtualPort()}
	client, server := base.NewBufferedPipe(localAddr, remoteAddr)
	wrapped := &serverTrackedConn{
		Conn: server,
		svc:  s,
	}
	s.registerConn(wrapped)
	if err := s.bridge.Listener().Enqueue(wrapped); err != nil {
		_ = wrapped.Close()
		_ = client.Close()
		return nil, &host.Rejected{Code: "closed", Message: "mysql84 service closed"}
	}
	return client, nil
}

func (s *mysql84Service) stopGuest(ctx context.Context, cleanForSnapshot bool) error {
	return s.stopGuestWithConn(ctx, cleanForSnapshot, nil)
}

func (s *mysql84Service) stopGuestWithConn(ctx context.Context, cleanForSnapshot bool, adminConn *sql.Conn) error {
	s.closeOnce.Do(func() {
		s.mu.Lock()
		s.closed = true
		s.signalActiveLocked()
		alreadyDone := s.disposed
		s.mu.Unlock()

		// Stop external TCP admission immediately.
		_ = s.ln.Close()

		var shutErr error
		if !alreadyDone {
			if cleanForSnapshot {
				if adminConn != nil {
					_, shutErr = adminConn.ExecContext(ctx, "SHUTDOWN")
				} else {
					shutErr = s.sendSQLShutdown(ctx, true)
				}
				if shutErr != nil {
					// SHUTDOWN failed so mysqld will not exit on its own; force termination immediately.
					s.requestTerminate()
				}
			} else {
				s.requestTerminate()
			}
		}
		waitCtx, waitCancel := context.WithTimeout(ctx, snapshotAbortBudget)
		defer waitCancel()
		select {
		case <-s.done:
			s.mu.Lock()
			exitErr := s.exitErr
			s.mu.Unlock()
			if exitErr != nil {
				if detail := s.stderrTail.String(); detail != "" {
					exitErr = fmt.Errorf("%w\nstderr tail:\n%s", exitErr, detail)
				}
			}
			s.closeErr = errors.Join(shutErr, exitErr)
		case <-waitCtx.Done():
			s.requestTerminate()
			s.closeErr = errors.Join(shutErr, fmt.Errorf("mysql84 shutdown wait: %w", waitCtx.Err()))
		}
	})
	return s.closeErr
}

func (s *mysql84Service) Close(ctx context.Context) error {
	return s.CloseWithStopped(ctx, nil)
}

func (s *mysql84Service) CloseWithStopped(ctx context.Context, onStopped func(error)) error {
	err := s.stopGuest(ctx, false)
	if onStopped != nil {
		onStopped(err)
	}
	return err
}

func (s *mysql84Service) sendSQLShutdown(ctx context.Context, cleanForSnapshot bool) error {
	db, err := s.openInternalDB(5*time.Second, 10*time.Second)
	if err != nil {
		return err
	}
	defer db.Close()
	if cleanForSnapshot {
		if _, err := db.ExecContext(ctx, "SET GLOBAL innodb_fast_shutdown = 1"); err != nil {
			return err
		}
	}
	_, err = db.ExecContext(ctx, "SHUTDOWN")
	return err
}

func (s *mysql84Service) DisconnectState() (int, <-chan struct{}, <-chan struct{}, <-chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.active, s.disconnectChange, s.failed, s.done
}

type snapshotTestHooks struct {
	onKeepAdmissionWait  chan<- struct{}
	beforeKeepCut        func(*sql.Conn) error
	onAdmitBeforeEnqueue func()
	beforeCommit         func(context.Context, *sql.Conn) error
	afterKill            func(context.Context, *sql.Conn, int64) error
	onPreflightUnlock    func(*sql.Conn) error
	onPreflightClose     func(*sql.Conn, *sql.DB) error
	onVerifyAdminGone    func(context.Context, int64) error
	preflightTimeout     time.Duration
	drainTimeout         time.Duration
	cleanupTimeout       time.Duration
}

const (
	snapshotPreflightBudget = 10 * time.Second
	snapshotDrainBudget     = 10 * time.Second
	snapshotCleanupBudget   = 5 * time.Second
	snapshotAbortBudget     = 15 * time.Second
)

type snapshotGrants struct {
	global           map[string]bool
	selectRestricted bool
}

func readSnapshotGrants(ctx context.Context, c *sql.Conn) (*snapshotGrants, error) {
	rows, err := c.QueryContext(ctx, "SHOW GRANTS FOR CURRENT_USER()")
	if err != nil {
		return nil, fmt.Errorf("check snapshot privileges: %w", err)
	}
	defer rows.Close()
	privs := &snapshotGrants{global: make(map[string]bool)}
	for rows.Next() {
		var grant string
		if err := rows.Scan(&grant); err != nil {
			return nil, fmt.Errorf("scan snapshot privileges: %w", err)
		}
		upper := strings.ToUpper(grant)
		// Partial revokes appear separately from the global GRANT.
		if list, ok := strings.CutPrefix(upper, "REVOKE "); ok {
			list, _, _ = strings.Cut(list, " ON ")
			for _, part := range strings.Split(list, ",") {
				if strings.TrimSpace(part) == "SELECT" {
					privs.selectRestricted = true
				}
			}
		}
		if !strings.HasPrefix(upper, "GRANT ") {
			continue
		}
		onIdx := strings.Index(upper, " ON *.* TO ")
		if onIdx < 0 {
			continue
		}
		list := upper[len("GRANT "):onIdx]
		for _, part := range strings.Split(list, ",") {
			p := strings.TrimSpace(part)
			if p != "" {
				privs.global[p] = true
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read snapshot privileges: %w", err)
	}
	return privs, nil
}

// verifySnapshotPrivileges checks global grants on CURRENT_USER() before
// committing to a consuming snapshot so missing authority fails in preflight
// without consuming the source database.
func verifySnapshotPrivileges(ctx context.Context, c *sql.Conn, rollback bool) error {
	grants, err := readSnapshotGrants(ctx, c)
	if err != nil {
		return err
	}
	privs := grants.global
	has := func(names ...string) bool {
		if privs["ALL PRIVILEGES"] {
			return true
		}
		for _, name := range names {
			if privs[name] {
				return true
			}
		}
		return false
	}
	if !has("SHUTDOWN") {
		return errors.New("administrator account lacks SHUTDOWN privilege for snapshot")
	}
	if !has("SYSTEM_VARIABLES_ADMIN", "SUPER") {
		return errors.New("administrator account lacks SYSTEM_VARIABLES_ADMIN/SUPER privilege for snapshot")
	}
	if !has("RELOAD", "FLUSH_TABLES") {
		return errors.New("administrator account lacks RELOAD/FLUSH_TABLES privilege for snapshot")
	}
	if rollback {
		if !has("PROCESS") {
			return errors.New("administrator account lacks PROCESS privilege for rollback snapshot")
		}
		if !has("CONNECTION_ADMIN", "SUPER") {
			return errors.New("administrator account lacks CONNECTION_ADMIN/SUPER privilege for rollback snapshot")
		}
		if !privs["SYSTEM_USER"] {
			return errors.New("administrator account lacks SYSTEM_USER privilege for rollback snapshot")
		}
	}
	return nil
}

func (s *mysql84Service) confirmSessionGone(ctx context.Context, connID int64) error {
	probeDB, err := s.openInternalDB(2*time.Second, 2*time.Second)
	if err != nil {
		return err
	}
	probeDB.SetMaxIdleConns(0)
	defer probeDB.Close()
	for {
		var remaining int
		err := probeDB.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.PROCESSLIST WHERE ID = ?", connID).Scan(&remaining)
		if err != nil {
			return err
		}
		if remaining == 0 {
			return nil
		}
		select {
		case <-time.After(5 * time.Millisecond):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func checkNoPreparedXA(ctx context.Context, c *sql.Conn) error {
	rows, err := c.QueryContext(ctx, "XA RECOVER")
	if err != nil {
		return err
	}
	found := rows.Next()
	closeErr := rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if found {
		return &host.Rejected{Code: "transaction_active", Message: "prepared XA transaction prevents snapshot"}
	}
	return nil
}

func (s *mysql84Service) SnapshotHeap(ctx context.Context, rollback bool) (*snapshot.Owned, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	s.mu.Lock()
	if s.closed || s.capturing {
		s.mu.Unlock()
		return nil, false, &host.Rejected{Code: "closed", Message: "mysql84 service closed"}
	}
	if s.failure != nil {
		fail := s.failure
		s.mu.Unlock()
		return nil, false, fail
	}
	if s.active > 0 && !rollback {
		s.mu.Unlock()
		return nil, false, &host.Rejected{Code: "busy", Message: "active connections present during snapshot"}
	}
	if s.registering > 0 {
		s.mu.Unlock()
		return nil, false, &host.Rejected{Code: "busy", Message: "connection registration in progress during snapshot"}
	}
	s.capturing = true
	s.signalActiveLocked()
	hooks := s.snapshotHooks
	s.mu.Unlock()

	preflightBudget := snapshotPreflightBudget
	drainBudget := snapshotDrainBudget
	cleanupBudget := snapshotCleanupBudget
	if hooks != nil {
		if hooks.preflightTimeout > 0 {
			preflightBudget = hooks.preflightTimeout
		}
		if hooks.drainTimeout > 0 {
			drainBudget = hooks.drainTimeout
		}
		if hooks.cleanupTimeout > 0 {
			cleanupBudget = hooks.cleanupTimeout
		}
	}

	var pool *sql.DB
	var adminConn *sql.Conn
	var adminConnID int64
	locked := false

	closeAdmin := func() error {
		if hooks != nil && hooks.onPreflightClose != nil && (adminConn != nil || pool != nil) {
			err := hooks.onPreflightClose(adminConn, pool)
			adminConn = nil
			pool = nil
			return err
		}
		var connErr, poolErr error
		if adminConn != nil {
			connErr = adminConn.Close()
			adminConn = nil
		}
		if pool != nil {
			poolErr = pool.Close()
			pool = nil
		}
		return errors.Join(connErr, poolErr)
	}

	abort := func(cause error) (*snapshot.Owned, bool, error) {
		_ = closeAdmin()
		abortCtx, abortCancel := context.WithTimeout(context.Background(), snapshotAbortBudget)
		defer abortCancel()
		stopErr := s.stopGuestWithConn(abortCtx, false, nil)
		return nil, true, errors.Join(cause, stopErr)
	}

	refuse := func(cause error) (*snapshot.Owned, bool, error) {
		var unlockErr, closeErr, verifyErr error
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), cleanupBudget)
		defer cleanCancel()
		if locked && adminConn != nil {
			if hooks != nil && hooks.onPreflightUnlock != nil {
				unlockErr = hooks.onPreflightUnlock(adminConn)
			} else {
				_, unlockErr = adminConn.ExecContext(cleanCtx, "UNLOCK TABLES")
			}
		}
		closeErr = closeAdmin()
		if locked && unlockErr != nil {
			if closeErr != nil || s.Failure() != nil || adminConnID == 0 {
				return abort(errors.Join(cause, unlockErr, closeErr))
			}
			if hooks != nil && hooks.onVerifyAdminGone != nil {
				verifyErr = hooks.onVerifyAdminGone(cleanCtx, adminConnID)
			} else {
				verifyErr = s.confirmSessionGone(cleanCtx, adminConnID)
			}
			if verifyErr != nil {
				return abort(errors.Join(cause, unlockErr, verifyErr))
			}
		}
		s.mu.Lock()
		s.capturing = false
		s.signalActiveLocked()
		s.mu.Unlock()
		return nil, false, cause
	}

	preflightCtx, preflightCancel := context.WithTimeout(ctx, preflightBudget)
	defer preflightCancel()

	var err error
	pool, err = s.openInternalDB(5*time.Second, 10*time.Second)
	if err != nil {
		return refuse(err)
	}
	pool.SetMaxIdleConns(0)
	adminConn, err = pool.Conn(preflightCtx)
	if err != nil {
		var me *mysql.MySQLError
		if errors.As(err, &me) && me.Number == 1040 {
			return refuse(&host.Rejected{Code: "capacity", Message: "mysql84 administrator connection slot unavailable"})
		}
		return refuse(err)
	}

	if err := adminConn.QueryRowContext(preflightCtx, "SELECT CONNECTION_ID()").Scan(&adminConnID); err != nil {
		return refuse(fmt.Errorf("read admin connection id: %w", err))
	}

	if err := verifySnapshotPrivileges(preflightCtx, adminConn, rollback); err != nil {
		return refuse(err)
	}

	var scheduler string
	if err := adminConn.QueryRowContext(preflightCtx, "SELECT @@GLOBAL.event_scheduler").Scan(&scheduler); err != nil {
		return refuse(fmt.Errorf("check event_scheduler: %w", err))
	}
	if !strings.EqualFold(scheduler, "OFF") {
		return refuse(&host.Rejected{Code: "busy", Message: "event_scheduler must be OFF during snapshot"})
	}

	if _, err := adminConn.ExecContext(preflightCtx, "FLUSH TABLES WITH READ LOCK"); err != nil {
		return refuse(err)
	}
	locked = true

	if err := checkNoPreparedXA(preflightCtx, adminConn); err != nil {
		return refuse(err)
	}
	if rollback {
		var key string
		var connected, visible int
		if err := adminConn.QueryRowContext(preflightCtx, "SHOW GLOBAL STATUS LIKE 'Threads_connected'").Scan(&key, &connected); err != nil {
			return refuse(fmt.Errorf("check connected sessions: %w", err))
		}
		if err := adminConn.QueryRowContext(preflightCtx, "SELECT COUNT(*) FROM information_schema.PROCESSLIST WHERE COMMAND <> 'Daemon' AND HOST <> ''").Scan(&visible); err != nil {
			return refuse(fmt.Errorf("check processlist visibility: %w", err))
		}
		if visible < connected {
			return refuse(fmt.Errorf("processlist visibility incomplete (%d visible < %d connected)", visible, connected))
		}
	}
	if hooks != nil && hooks.beforeCommit != nil {
		if err := hooks.beforeCommit(preflightCtx, adminConn); err != nil {
			return refuse(err)
		}
	}
	if err := ctx.Err(); err != nil {
		return refuse(err)
	}

	// Commit point: from here on the source is consumed and never reopened.
	if rollback {
		drainCtx, drainCancel := context.WithTimeout(ctx, drainBudget)
		defer drainCancel()
		for {
			rows, err := adminConn.QueryContext(
				drainCtx,
				"SELECT ID FROM information_schema.PROCESSLIST WHERE ID <> CONNECTION_ID() AND COMMAND <> 'Daemon' AND HOST <> ''",
			)
			if err != nil {
				return abort(err)
			}
			var pending []int64
			for rows.Next() {
				var id int64
				if err := rows.Scan(&id); err != nil {
					_ = rows.Close()
					return abort(err)
				}
				pending = append(pending, id)
			}
			closeErr := rows.Close()
			if err := rows.Err(); err != nil {
				return abort(err)
			}
			if closeErr != nil {
				return abort(closeErr)
			}
			for _, id := range pending {
				if _, err := adminConn.ExecContext(drainCtx, fmt.Sprintf("KILL CONNECTION %d", id)); err != nil {
					var me *mysql.MySQLError
					if !errors.As(err, &me) || me.Number != 1094 {
						return abort(err)
					}
				}
				if hooks != nil && hooks.afterKill != nil {
					if err := hooks.afterKill(drainCtx, adminConn, id); err != nil {
						return abort(err)
					}
				}
			}
			var key string
			var connected int
			if err := adminConn.QueryRowContext(drainCtx, "SHOW GLOBAL STATUS LIKE 'Threads_connected'").Scan(&key, &connected); err != nil {
				return abort(err)
			}
			if connected == 1 && s.Active() == 0 {
				break
			}
			select {
			case <-time.After(5 * time.Millisecond):
			case <-drainCtx.Done():
				return abort(drainCtx.Err())
			}
		}
		if err := checkNoPreparedXA(drainCtx, adminConn); err != nil {
			return abort(err)
		}
	}

	if err := ctx.Err(); err != nil {
		return abort(err)
	}
	prepCtx, prepCancel := context.WithTimeout(ctx, cleanupBudget)
	_, err = adminConn.ExecContext(prepCtx, "SET GLOBAL innodb_fast_shutdown = 1")
	prepCancel()
	if err != nil {
		return abort(err)
	}

	shutErr := s.stopGuestWithConn(ctx, true, adminConn)
	_ = closeAdmin()
	if shutErr != nil {
		return nil, true, fmt.Errorf("mysql84 snapshot shutdown: %w", shutErr)
	}
	if err := ctx.Err(); err != nil {
		return nil, true, err
	}
	owned, err := s.captureRoot(false)
	return owned, true, err
}

func (s *mysql84Service) captureRoot(keep bool) (*snapshot.Owned, error) {
	cap := &prepared.Capture{}
	if err := cap.BindRootSource(s.fsys.RootSource(), s.build); err != nil {
		return nil, fmt.Errorf("bind snapshot root source: %w", err)
	}
	cap.Request()
	cut := s.fsys.FreezeRootAt
	if keep {
		cut = s.fsys.CutRootAt
	}
	if err := cut("db/data", s.build, cap); err != nil {
		return nil, fmt.Errorf("freeze mysql84 datadir: %w", err)
	}
	root, err := cap.TakeRoot(s.build)
	if err != nil {
		return nil, fmt.Errorf("take snapshot root: %w", err)
	}
	owned, err := snapshot.OwnRoot(root, s.build)
	if err != nil {
		return nil, fmt.Errorf("own snapshot root: %w", err)
	}
	return owned, nil
}

func (s *mysql84Service) Snapshot(context.Context, string, bool) (bool, error) {
	return false, &host.Rejected{Code: "unsupported", Message: "directory snapshot export is not yet implemented"}
}

func (s *mysql84Service) Active() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.active
}

func (s *mysql84Service) Capacity() int         { return s.capacity }
func (s *mysql84Service) Busy() bool            { return s.Active() > 0 }
func (s *mysql84Service) Failure() error        { s.mu.Lock(); defer s.mu.Unlock(); return s.failure }
func (s *mysql84Service) Done() <-chan struct{} { return s.done }
func (s *mysql84Service) RuntimePID() int       { return os.Getpid() }
func (s *mysql84Service) SnapshotCapable() bool { return true }
func (s *mysql84Service) DisposalComplete() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.disposed
}
func (s *mysql84Service) CaptureDebt() error { return nil }
