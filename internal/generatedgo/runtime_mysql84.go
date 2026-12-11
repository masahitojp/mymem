//go:build mymem_generated_guest

package generatedgo

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"runtime/debug"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/masahitojp/mymem/internal/generatedgo/code"
	"github.com/masahitojp/mymem/internal/generatedgo/code/base"
	"github.com/masahitojp/mymem/internal/host"
	"github.com/masahitojp/mymem/internal/prepared"
	"github.com/masahitojp/mymem/internal/snapshot"
)

const bootstrapInitSQL = `CREATE DATABASE IF NOT EXISTS test;
CREATE USER IF NOT EXISTS 'root'@'127.0.0.1' IDENTIFIED BY '';
GRANT ALL PRIVILEGES ON *.* TO 'root'@'127.0.0.1' WITH GRANT OPTION;
`

const defaultMySQLCapacity = 151

var (
	internalDialers sync.Map // string -> func(context.Context) (net.Conn, error)
	nextServiceID   atomic.Uint64
	nextVirtualPort atomic.Uint32
)

func init() {
	mysql.RegisterDialContext("mymem-inmem", func(ctx context.Context, addr string) (net.Conn, error) {
		fn, ok := internalDialers.Load(addr)
		if !ok {
			return nil, net.ErrClosed
		}
		return fn.(func(context.Context) (net.Conn, error))(ctx)
	})
}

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

	initArgs := append(baseMysqldOptions(),
		"--initialize-insecure",
		"--skip-networking",
		"--init-file=/db/init.sql",
	)
	if err := runGuestSync(fsys, initArgs, stderr, nil); err != nil {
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
	coldBaselineCache.key = key
	coldBaselineCache.root = root
	return root, nil
}

type mysql84Service struct {
	mu               sync.Mutex
	build            string
	internalID       string
	port             int
	capacity         int
	ln               net.Listener
	acceptDone       chan struct{}
	bridge           *base.InMemSocketBridge
	fsys             *base.BlockMemFS
	done             chan struct{}
	failed           chan struct{}
	disconnectChange chan struct{}
	active           int
	failure          error
	closed           bool
	capturing        bool
	disposed         bool
	closeOnce        sync.Once
	closeErr         error
	guestExit        chan error
}

var _ host.Service = (*mysql84Service)(nil)

func loopbackResolveAllowed(hostName string) bool {
	return hostName == "localhost" || hostName == "127.0.0.1" || hostName == "::1"
}

func runGuestSync(fsys *base.BlockMemFS, args []string, stderr io.Writer, bridge *base.InMemSocketBridge) (err error) {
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
		fdFlags:   map[int32]uint16{0: 0, 1: 0, 2: 0, 3: 0},
	}
	module := code.NewWithWASI(wasi, nil, adapter)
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
		"--log-error-verbosity=3",
		"--innodb-buffer-pool-size=32M",
		"--innodb-flush-method=fsync",
		"--innodb-fast-shutdown=0",
		"--innodb-log-writer-threads=OFF",
		"--innodb-read-io-threads=1",
		"--innodb-write-io-threads=1",
		"--innodb-purge-threads=1",
	}
}

// StartMySQL84 starts an isolated pure-Go MySQL 8.4.13 instance on BlockMemFS
// with a Go-host-owned TCP listener and zero-copy in-memory WASIX socket handoff.
func StartMySQL84(
	ctx context.Context,
	restore *snapshot.Owned,
	_ time.Duration,
	stderr io.Writer,
	opts host.StartOptions,
) (host.Service, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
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
	if err := ctx.Err(); err != nil {
		_ = maps.Close()
		return nil, err
	}

	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		_ = maps.Close()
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
	if opts.SQLMode != nil {
		serveArgs = append(serveArgs, "--sql-mode="+*opts.SQLMode)
	}

	id := strconv.FormatUint(nextServiceID.Add(1), 10)
	svc := &mysql84Service{
		build:            GuestSHA256,
		internalID:       id,
		port:             port,
		capacity:         defaultMySQLCapacity,
		ln:               ln,
		acceptDone:       make(chan struct{}),
		bridge:           bridge,
		fsys:             fsys,
		done:             make(chan struct{}),
		failed:           make(chan struct{}),
		disconnectChange: make(chan struct{}),
		guestExit:        make(chan error, 1),
	}
	internalDialers.Store(id, svc.dialInternalInMem)

	go svc.serveTCP()

	go func() {
		runErr := runGuestSync(fsys, serveArgs, stderr, bridge)
		_ = ln.Close()
		_ = bridge.Close()
		<-svc.acceptDone
		internalDialers.Delete(id)
		runErr = errors.Join(runErr, maps.Close())
		svc.mu.Lock()
		if !svc.closed {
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
		svc.guestExit <- runErr
		close(svc.done)
	}()

	if err := svc.waitReady(ctx); err != nil {
		closeCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return nil, errors.Join(err, svc.Close(closeCtx))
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
		if err := s.admitActive(); err != nil {
			_ = conn.Close()
			continue
		}
		tcpConn, _ := conn.(*net.TCPConn)
		wrapped := &serverTrackedConn{
			Conn: conn,
			tcp:  tcpConn,
			svc:  s,
		}
		if err := s.bridge.Listener().Enqueue(wrapped); err != nil {
			_ = wrapped.Close()
			return
		}
	}
}

func (s *mysql84Service) dialInternalInMem(ctx context.Context) (net.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	localAddr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: s.port}
	remoteAddr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: allocVirtualPort()}
	client, server := base.NewBufferedPipe(localAddr, remoteAddr)
	if err := s.bridge.Listener().Enqueue(server); err != nil {
		_ = server.Close()
		_ = client.Close()
		return nil, err
	}
	return client, nil
}

func (s *mysql84Service) waitReady(ctx context.Context) error {
	select {
	case <-s.bridge.Listening():
	case <-ctx.Done():
		return fmt.Errorf("mysql84 listen wait timed out: %w", ctx.Err())
	case <-s.done:
		s.mu.Lock()
		fail := s.failure
		s.mu.Unlock()
		return fmt.Errorf("mysql84 exited before listening: %w", fail)
	}

	dsn := fmt.Sprintf("root:@mymem-inmem(%s)/test?timeout=1s&readTimeout=5s&writeTimeout=5s", s.internalID)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	var lastErr error
	for {
		db, err := sql.Open("mysql", dsn)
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
			return fmt.Errorf("mysql84 exited before ready: %w", fail)
		case <-ticker.C:
		}
	}
}

func (s *mysql84Service) Port() int { return s.port }

func (s *mysql84Service) admitActive() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.capturing {
		return &host.Rejected{Code: "closed", Message: "mysql84 service closed"}
	}
	if s.failure != nil {
		return s.failure
	}
	if s.active >= s.capacity {
		return &host.Rejected{Code: "capacity", Message: "mysql84 connection capacity reached"}
	}
	s.active++
	close(s.disconnectChange)
	s.disconnectChange = make(chan struct{})
	return nil
}

func (s *mysql84Service) releaseActive() {
	s.mu.Lock()
	if s.active > 0 {
		s.active--
	}
	close(s.disconnectChange)
	s.disconnectChange = make(chan struct{})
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
	err := c.Conn.Close()
	c.closeOnce.Do(func() { c.svc.releaseActive() })
	return err
}

// DialContext opens a pure in-memory connection directly into mysqld's WASIX
// accept queue without creating OS TCP sockets.
func (s *mysql84Service) DialContext(ctx context.Context) (net.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := s.admitActive(); err != nil {
		return nil, err
	}
	localAddr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: s.port}
	remoteAddr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: allocVirtualPort()}
	client, server := base.NewBufferedPipe(localAddr, remoteAddr)
	wrapped := &serverTrackedConn{
		Conn: server,
		svc:  s,
	}
	if err := s.bridge.Listener().Enqueue(wrapped); err != nil {
		_ = wrapped.Close()
		_ = client.Close()
		return nil, &host.Rejected{Code: "closed", Message: "mysql84 service closed"}
	}
	return client, nil
}

func (s *mysql84Service) stopGuest(ctx context.Context) error {
	s.closeOnce.Do(func() {
		s.mu.Lock()
		s.closed = true
		alreadyDone := s.disposed
		s.mu.Unlock()

		// Stop external TCP admission immediately while keeping the in-memory
		// bridge open so internal SHUTDOWN reaches mysqld cleanly.
		_ = s.ln.Close()

		var shutErr error
		if !alreadyDone {
			shutErr = s.sendSQLShutdown(ctx)
		}
		select {
		case exitErr := <-s.guestExit:
			s.closeErr = errors.Join(shutErr, exitErr)
		case <-s.done:
			s.closeErr = shutErr
		case <-ctx.Done():
			_ = s.bridge.Close()
			s.closeErr = errors.Join(shutErr, fmt.Errorf("mysql84 shutdown wait: %w", ctx.Err()))
		}
	})
	return s.closeErr
}

func (s *mysql84Service) Close(ctx context.Context) error {
	return s.CloseWithStopped(ctx, nil)
}

func (s *mysql84Service) CloseWithStopped(ctx context.Context, onStopped func(error)) error {
	err := s.stopGuest(ctx)
	if onStopped != nil {
		onStopped(err)
	}
	return err
}

func (s *mysql84Service) sendSQLShutdown(ctx context.Context) error {
	dsn := fmt.Sprintf("root:@mymem-inmem(%s)/test?timeout=5s&readTimeout=10s&writeTimeout=10s", s.internalID)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.ExecContext(ctx, "SHUTDOWN")
	return err
}

func (s *mysql84Service) DisconnectState() (int, <-chan struct{}, <-chan struct{}, <-chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.active, s.disconnectChange, s.failed, s.done
}

func (s *mysql84Service) SnapshotHeap(ctx context.Context, _ bool) (*snapshot.Owned, bool, error) {
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil, false, &host.Rejected{Code: "closed", Message: "mysql84 service closed"}
	}
	if s.failure != nil {
		fail := s.failure
		s.mu.Unlock()
		return nil, false, fail
	}
	if s.active > 0 {
		s.mu.Unlock()
		return nil, false, &host.Rejected{Code: "busy", Message: "active connections present during snapshot"}
	}
	s.capturing = true
	s.mu.Unlock()

	if err := s.stopGuest(ctx); err != nil {
		return nil, true, fmt.Errorf("mysql84 snapshot shutdown: %w", err)
	}
	cap := &prepared.Capture{}
	if err := cap.BindRootSource(s.fsys.RootSource(), s.build); err != nil {
		return nil, true, fmt.Errorf("bind snapshot root source: %w", err)
	}
	cap.Request()
	if err := s.fsys.FreezeRootAt("db/data", s.build, cap); err != nil {
		return nil, true, fmt.Errorf("freeze mysql84 datadir: %w", err)
	}
	root, err := cap.TakeRoot(s.build)
	if err != nil {
		return nil, true, fmt.Errorf("take snapshot root: %w", err)
	}
	owned, err := snapshot.OwnRoot(root, s.build)
	if err != nil {
		return nil, true, fmt.Errorf("own snapshot root: %w", err)
	}
	return owned, true, nil
}

func (s *mysql84Service) SnapshotKeep(context.Context) (*snapshot.Owned, error) {
	return nil, &host.Rejected{Code: "unsupported", Message: "KeepDatabase online snapshot is not yet implemented"}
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
