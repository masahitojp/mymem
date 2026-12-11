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
	"time"

	_ "github.com/go-sql-driver/mysql"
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
	if err := runGuestSync(fsys, initArgs, stderr, false); err != nil {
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
	port             int
	fsys             *base.BlockMemFS
	done             chan struct{}
	failed           chan struct{}
	disconnectChange chan struct{}
	active           int
	failure          error
	closed           bool
	disposed         bool
	closeOnce        sync.Once
	closeErr         error
	guestExit        chan error
}

var _ host.Service = (*mysql84Service)(nil)

func loopbackListenAllowed(network, address string) bool {
	if network != "tcp" && network != "tcp4" && network != "tcp6" {
		return false
	}
	h, _, err := net.SplitHostPort(address)
	if err != nil {
		return false
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

func loopbackDialAllowed(_, _, ip string, _ int) bool {
	parsed := net.ParseIP(ip)
	return parsed != nil && parsed.IsLoopback()
}

func loopbackResolveAllowed(hostName string) bool {
	return hostName == "localhost" || hostName == "127.0.0.1" || hostName == "::1"
}

func reserveLoopbackPort() (int, error) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	port := ln.Addr().(*net.TCPAddr).Port
	if err := ln.Close(); err != nil {
		return 0, err
	}
	return port, nil
}

func runGuestSync(fsys *base.BlockMemFS, args []string, stderr io.Writer, allowNet bool) (err error) {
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
	if allowNet {
		cfg.NetAccess = func(string) bool { return true }
		cfg.Listen = loopbackListenAllowed
		cfg.Dial = loopbackDialAllowed
		cfg.Resolve = loopbackResolveAllowed
	}
	wasi := base.NewWASI(cfg)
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

// StartMySQL84 starts an isolated pure-Go MySQL 8.4.13 instance on BlockMemFS.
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

	port, err := reserveLoopbackPort()
	if err != nil {
		_ = maps.Close()
		return nil, fmt.Errorf("reserve loopback port: %w", err)
	}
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

	svc := &mysql84Service{
		build:            GuestSHA256,
		port:             port,
		fsys:             fsys,
		done:             make(chan struct{}),
		failed:           make(chan struct{}),
		disconnectChange: make(chan struct{}),
		guestExit:        make(chan error, 1),
	}

	go func() {
		runErr := runGuestSync(fsys, serveArgs, stderr, true)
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

func (s *mysql84Service) waitReady(ctx context.Context) error {
	dsn := fmt.Sprintf("root:@tcp(127.0.0.1:%d)/test?timeout=1s&readTimeout=5s&writeTimeout=5s", s.port)
	ticker := time.NewTicker(25 * time.Millisecond)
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

type trackedConn struct {
	net.Conn
	svc       *mysql84Service
	closeOnce sync.Once
}

func (c *trackedConn) Close() error {
	err := c.Conn.Close()
	c.closeOnce.Do(func() {
		c.svc.mu.Lock()
		c.svc.active--
		close(c.svc.disconnectChange)
		c.svc.disconnectChange = make(chan struct{})
		c.svc.mu.Unlock()
	})
	return err
}

func (s *mysql84Service) DialContext(ctx context.Context) (net.Conn, error) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil, &host.Rejected{Code: "closed", Message: "mysql84 service closed"}
	}
	if s.failure != nil {
		fail := s.failure
		s.mu.Unlock()
		return nil, fail
	}
	s.mu.Unlock()

	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(s.port)))
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.active++
	close(s.disconnectChange)
	s.disconnectChange = make(chan struct{})
	s.mu.Unlock()
	return &trackedConn{Conn: conn, svc: s}, nil
}

func (s *mysql84Service) stopGuest(ctx context.Context) error {
	s.closeOnce.Do(func() {
		s.mu.Lock()
		s.closed = true
		alreadyDone := s.disposed
		s.mu.Unlock()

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
	dsn := fmt.Sprintf("root:@tcp(127.0.0.1:%d)/test?timeout=5s&readTimeout=10s&writeTimeout=10s", s.port)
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

func (s *mysql84Service) Capacity() int         { return 151 }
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
