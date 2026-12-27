package generatedgo

import (
	"context"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/go-sql-driver/mysql"
	"github.com/masahitojp/mymem/internal/generatedgo/code/base"
	"github.com/masahitojp/mymem/internal/host"
)

// startSyntheticTrapService creates a mysql84Service backed by a real TCP
// listener, InMemSocketBridge, WasiStubs, and a guest goroutine parked in
// Poll_oneoff. Closing triggerTrap causes a worker launched via ThreadLaunch
// to panic with trapVal.
func startSyntheticTrapService(t *testing.T, trapVal string) (*mysql84Service, chan struct{}) {
	t.Helper()

	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	bridge := base.NewInMemSocketBridge(port)
	fsys := base.NewBlockMemFS()
	if err := fsys.MkdirAll("db/data", 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	svc := &mysql84Service{
		build:            GuestSHA256,
		port:             port,
		capacity:         defaultMySQLCapacity,
		ln:               ln,
		acceptDone:       make(chan struct{}),
		bridge:           bridge,
		fsys:             fsys,
		stderrTail:       &tailBuffer{max: 4096, out: io.Discard},
		done:             make(chan struct{}),
		failed:           make(chan struct{}),
		disconnectChange: make(chan struct{}),
		conns:            map[*serverTrackedConn]struct{}{},
	}

	go svc.serveTCP()

	triggerTrap := make(chan struct{})
	ready := make(chan struct{})

	go func() {
		runErr := func() (err error) {
			wasi := base.NewWASI(base.WASIConfig{NetAccess: func(string) bool { return true }})
			base.AttachInMemSocketBridge(wasi, bridge)
			defer base.DetachInMemSocketBridge(wasi)
			defer func() { err = errors.Join(err, wasi.CloseDescriptors()) }()

			mem := make([]byte, 4096)
			sz := &atomic.Uint64{}
			sz.Store(uint64(len(mem)))
			m := &base.Module{
				Memory:                 mem,
				M:                      unsafe.Pointer(unsafe.SliceData(mem)),
				MemSize:                sz,
				MemShared:              true,
				Wasi_snapshot_preview1: wasi,
				Threads:                &base.ThreadPool{},
			}
			svc.bindTerminate(func() { wasi.Terminate(m) })

			defer func() {
				root := recover()
				switch value := root.(type) {
				case nil:
				case *base.WasiExitError:
					if value.Code != 0 {
						err = fmt.Errorf("mysqld exited with code %d", value.Code)
					}
				default:
					err = fmt.Errorf("mysqld trapped (%T): %v", value, value)
				}
				if worker := m.Threads.WaitThreads(); worker != nil {
					err = errors.Join(err, fmt.Errorf("mysqld worker trapped (%T): %v", worker, worker))
				}
			}()

			if errno := wasi.WasixSockOpen(m, 1, 1, 0, 256); errno != 0 {
				return fmt.Errorf("WasixSockOpen: %d", errno)
			}
			listenFD := int32(binary.LittleEndian.Uint32(mem[256:260]))
			mem[300] = 1
			binary.LittleEndian.PutUint16(mem[302:304], uint16(port))
			copy(mem[304:308], []byte{127, 0, 0, 1})
			if errno := wasi.WasixSockBind(m, listenFD, 300); errno != 0 {
				return fmt.Errorf("WasixSockBind: %d", errno)
			}
			if errno := wasi.WasixSockListen(m, listenFD, 16); errno != 0 {
				return fmt.Errorf("WasixSockListen: %d", errno)
			}

			base.ThreadLaunch(m, func(_ *base.Module, _ int32) {
				<-triggerTrap
				panic(trapVal)
			})

			close(ready)

			// Loop like mysqld's listener: wait in Poll_oneoff and accept connections.
			binary.LittleEndian.PutUint64(mem[512:520], 1)
			mem[520] = 1 // EVENTTYPE_FD_READ
			binary.LittleEndian.PutUint32(mem[528:532], uint32(listenFD))
			for {
				if errno := wasi.Poll_oneoff(m, 512, 640, 1, 700); errno != 0 {
					return fmt.Errorf("Poll_oneoff: %d", errno)
				}
				_ = wasi.WasixSockAcceptV2(m, listenFD, 0, 720, 740)
			}
		}()

		_ = ln.Close()
		_ = bridge.Close()
		<-svc.acceptDone
		svc.mu.Lock()
		svc.exitErr = runErr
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
		close(svc.done)
	}()

	<-ready
	return svc, triggerTrap
}

func TestWorkerTrapPropagatesToClientsCloseAndSnapshot(t *testing.T) {
	svc, triggerTrap := startSyntheticTrapService(t, "synthetic-worker-boom")

	// Open an active external TCP connection and wait until the guest accepts it.
	addr := fmt.Sprintf("127.0.0.1:%d", svc.port)
	activeConn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("dial active conn: %v", err)
	}
	defer activeConn.Close()

	// Also open an in-memory DialContext connection.
	inMemConn, err := svc.DialContext(t.Context())
	if err != nil {
		t.Fatalf("DialContext: %v", err)
	}
	defer inMemConn.Close()

	// Give the guest Poll_oneoff loop a moment to accept both connections.
	time.Sleep(30 * time.Millisecond)

	// Trigger the worker trap.
	close(triggerTrap)

	// 1. Service must mark itself failed and done promptly.
	select {
	case <-svc.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("service did not exit promptly after worker trap")
	}
	if err := svc.Failure(); err == nil || !strings.Contains(err.Error(), "synthetic-worker-boom") {
		t.Fatalf("Failure() = %v, want error containing synthetic-worker-boom", err)
	}

	// 2. Existing active TCP and in-memory connections must be released promptly.
	for name, conn := range map[string]net.Conn{"tcp": activeConn, "inmem": inMemConn} {
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		buf := make([]byte, 1)
		_, readErr := conn.Read(buf)
		if readErr == nil {
			t.Fatalf("%s active connection remained open without EOF/error", name)
		}
		var netErr net.Error
		if errors.As(readErr, &netErr) && netErr.Timeout() {
			t.Fatalf("%s active connection timed out instead of closing after worker trap", name)
		}
	}

	// 3. New connections must fail promptly instead of hanging.
	newConn, dialErr := net.DialTimeout("tcp", addr, 2*time.Second)
	if dialErr == nil {
		_ = newConn.Close()
		t.Fatal("new TCP dial unexpectedly succeeded after worker trap")
	}
	if _, memErr := svc.DialContext(t.Context()); memErr == nil {
		t.Fatal("new DialContext unexpectedly succeeded after worker trap")
	}

	// 4. SnapshotHeap must refuse to create a snapshot from a failed service.
	snapCtx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	owned, _, snapErr := svc.SnapshotHeap(snapCtx, false)
	if owned != nil || snapErr == nil || !strings.Contains(snapErr.Error(), "synthetic-worker-boom") {
		t.Fatalf("SnapshotHeap = (%v, %v), want nil snapshot and worker trap error", owned, snapErr)
	}

	// 5. Close() must deterministically return the worker trap error.
	closeCtx, closeCancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer closeCancel()
	if closeErr := svc.Close(closeCtx); closeErr == nil || !strings.Contains(closeErr.Error(), "synthetic-worker-boom") {
		t.Fatalf("Close() = %v, want error containing synthetic-worker-boom", closeErr)
	}
}

func TestStopGuestDeterministicallyPreservesExitErr(t *testing.T) {
	// Repeat across many iterations to rule out any select nondeterminism when
	// s.done is already closed before Close() is called.
	for i := 0; i < 30; i++ {
		want := fmt.Sprintf("trap-iter-%d", i)
		svc, triggerTrap := startSyntheticTrapService(t, want)
		close(triggerTrap)

		select {
		case <-svc.Done():
		case <-time.After(2 * time.Second):
			t.Fatalf("iter %d: service did not finish", i)
		}

		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		err := svc.Close(ctx)
		cancel()
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("iter %d: Close() = %v, want error containing %q", i, err, want)
		}
	}
}

type epipeInjectConn struct {
	net.Conn
	armNextWrite atomic.Bool
	injected     atomic.Bool
}

func (c *epipeInjectConn) Write(p []byte) (int, error) {
	if c.armNextWrite.CompareAndSwap(true, false) {
		c.injected.Store(true)
		_ = c.Conn.Close()
		return 0, syscall.EPIPE
	}
	return c.Conn.Write(p)
}

func (c *epipeInjectConn) CloseRead() error {
	if sh, ok := c.Conn.(interface{ CloseRead() error }); ok {
		return sh.CloseRead()
	}
	return nil
}

func (c *epipeInjectConn) CloseWrite() error {
	if sh, ok := c.Conn.(interface{ CloseWrite() error }); ok {
		return sh.CloseWrite()
	}
	return nil
}

func openInjectedTestDB(
	svc *mysql84Service,
	armOnConnect bool,
) (*sql.DB, func() *epipeInjectConn, error) {
	var current atomic.Pointer[epipeInjectConn]
	cfg := mysql.NewConfig()
	cfg.User = "root"
	cfg.Passwd = ""
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort("127.0.0.1", strconv.Itoa(svc.port))
	cfg.DBName = "test"
	cfg.Timeout = 5 * time.Second
	cfg.ReadTimeout = 5 * time.Second
	cfg.WriteTimeout = 5 * time.Second
	cfg.Logger = discardMySQLLogger{}
	cfg.DialFunc = func(ctx context.Context, _, _ string) (net.Conn, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := svc.admitActive(ctx); err != nil {
			return nil, err
		}
		defer svc.finishRegister()
		localAddr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: svc.port}
		remoteAddr := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: allocVirtualPort()}
		client, server := base.NewBufferedPipe(localAddr, remoteAddr)
		inj := &epipeInjectConn{Conn: server}
		if armOnConnect {
			inj.armNextWrite.Store(true)
		}
		current.Store(inj)
		wrapped := &serverTrackedConn{
			Conn: inj,
			svc:  svc,
		}
		svc.registerConn(wrapped)
		if err := svc.bridge.Listener().Enqueue(wrapped); err != nil {
			_ = wrapped.Close()
			_ = client.Close()
			return nil, &host.Rejected{Code: "closed", Message: "mysql84 service closed"}
		}
		return client, nil
	}
	connector, err := mysql.NewConnector(cfg)
	if err != nil {
		return nil, nil, err
	}
	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	return db, current.Load, nil
}

func waitServiceDisconnected(ctx context.Context, svc *mysql84Service) error {
	for {
		active, ch, failed, done := svc.DisconnectState()
		if active == 0 {
			return nil
		}
		select {
		case <-ch:
		case <-failed:
			return fmt.Errorf("service failed while waiting for disconnect: %v", svc.Failure())
		case <-done:
			return fmt.Errorf("service exited while waiting for disconnect: %v", svc.Failure())
		case <-ctx.Done():
			return fmt.Errorf("timed out waiting for active=%d to reach 0: %w", active, ctx.Err())
		}
	}
}

func TestClientBrokenPipeIsolatesSession(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping real MySQL 8.4 broken-pipe regression in -short mode")
	}

	cases := []struct {
		name string
		mode string
	}{
		{name: "normal_close", mode: "normal"},
		{name: "greeting_write_epipe", mode: "greeting"},
		{name: "result_write_epipe", mode: "result"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
			defer cancel()

			rawSvc, err := StartMySQL84(ctx, nil, 0, io.Discard, host.StartOptions{})
			if err != nil {
				t.Fatalf("StartMySQL84: %v", err)
			}
			svc := rawSvc.(*mysql84Service)
			closed := false
			defer func() {
				if !closed {
					closeCtx, closeCancel := context.WithTimeout(context.Background(), 15*time.Second)
					defer closeCancel()
					_ = svc.Close(closeCtx)
				}
			}()

			// Open a pinned independent session and store session-local state.
			heldDB, err := sql.Open("mysql", fmt.Sprintf("root:@tcp(127.0.0.1:%d)/test?timeout=5s&readTimeout=5s&writeTimeout=5s", svc.Port()))
			if err != nil {
				t.Fatalf("open heldDB: %v", err)
			}
			heldDB.SetMaxOpenConns(1)
			defer heldDB.Close()

			heldConn, err := heldDB.Conn(ctx)
			if err != nil {
				t.Fatalf("heldDB.Conn: %v", err)
			}
			defer heldConn.Close()

			var heldID uint64
			if err := heldConn.QueryRowContext(ctx, "SELECT CONNECTION_ID()").Scan(&heldID); err != nil {
				t.Fatalf("held CONNECTION_ID: %v", err)
			}
			if _, err := heldConn.ExecContext(ctx, "SET @mymem_session_marker = 'alive'"); err != nil {
				t.Fatalf("held SET marker: %v", err)
			}

			// Exercise the target connection path.
			testDB, getInj, err := openInjectedTestDB(svc, tc.mode == "greeting")
			if err != nil {
				t.Fatalf("openInjectedTestDB: %v", err)
			}

			opCtx, opCancel := context.WithTimeout(ctx, 10*time.Second)
			switch tc.mode {
			case "normal":
				var one int
				if err := testDB.QueryRowContext(opCtx, "SELECT 1").Scan(&one); err != nil || one != 1 {
					opCancel()
					_ = testDB.Close()
					t.Fatalf("control SELECT 1: val=%d err=%v", one, err)
				}
				if inj := getInj(); inj == nil || inj.injected.Load() {
					opCancel()
					_ = testDB.Close()
					t.Fatalf("control unexpectedly injected EPIPE (inj=%v)", inj)
				}
			case "greeting":
				pingErr := testDB.PingContext(opCtx)
				if pingErr == nil {
					opCancel()
					_ = testDB.Close()
					t.Fatal("greeting EPIPE was unexpectedly swallowed; client PingContext succeeded")
				}
				if inj := getInj(); inj == nil || !inj.injected.Load() {
					opCancel()
					_ = testDB.Close()
					t.Fatalf("greeting EPIPE was not reached (inj=%v, pingErr=%v)", inj, pingErr)
				}
			case "result":
				testConn, err := testDB.Conn(opCtx)
				if err != nil {
					opCancel()
					_ = testDB.Close()
					t.Fatalf("result testDB.Conn: %v", err)
				}
				if err := testConn.PingContext(opCtx); err != nil {
					opCancel()
					_ = testConn.Close()
					_ = testDB.Close()
					t.Fatalf("result pre-query ping: %v", err)
				}
				inj := getInj()
				if inj == nil {
					opCancel()
					_ = testConn.Close()
					_ = testDB.Close()
					t.Fatal("result injector handle is nil")
				}
				inj.armNextWrite.Store(true)
				var payload string
				queryErr := testConn.QueryRowContext(opCtx, "SELECT REPEAT('x', 4096)").Scan(&payload)
				_ = testConn.Close()
				if queryErr == nil {
					opCancel()
					_ = testDB.Close()
					t.Fatal("result EPIPE was unexpectedly swallowed; query succeeded")
				}
				if !inj.injected.Load() {
					opCancel()
					_ = testDB.Close()
					t.Fatalf("result EPIPE was not reached (queryErr=%v)", queryErr)
				}
			}
			opCancel()
			_ = testDB.Close()

			// The service must remain healthy with no recorded failure.
			if fail := svc.Failure(); fail != nil {
				t.Fatalf("service failed after %s: %v", tc.name, fail)
			}

			// The pinned session must retain its exact CONNECTION_ID and session state.
			var gotID uint64
			var marker string
			var one int
			if err := heldConn.QueryRowContext(ctx, "SELECT CONNECTION_ID(), @mymem_session_marker, 1").Scan(&gotID, &marker, &one); err != nil {
				t.Fatalf("held session query after %s: %v (svc.Failure=%v)", tc.name, err, svc.Failure())
			}
			if gotID != heldID || marker != "alive" || one != 1 {
				t.Fatalf("held session state = (%d, %q, %d), want (%d, %q, 1)", gotID, marker, one, heldID, "alive")
			}

			// A genuinely new connection must also succeed on the same instance.
			newDB, err := sql.Open("mysql", fmt.Sprintf("root:@tcp(127.0.0.1:%d)/test?timeout=5s&readTimeout=5s&writeTimeout=5s", svc.Port()))
			if err != nil {
				t.Fatalf("open newDB: %v", err)
			}
			newDB.SetMaxOpenConns(1)
			var newID uint64
			var newOne int
			if err := newDB.QueryRowContext(ctx, "SELECT CONNECTION_ID(), 1").Scan(&newID, &newOne); err != nil {
				_ = newDB.Close()
				t.Fatalf("new session query after %s: %v (svc.Failure=%v)", tc.name, err, svc.Failure())
			}
			if newID == heldID || newOne != 1 {
				_ = newDB.Close()
				t.Fatalf("new session = (%d, %d), want distinct ID from %d and 1", newID, newOne, heldID)
			}

			// Close all clients and verify bounded disconnect accounting + clean teardown.
			if err := newDB.Close(); err != nil {
				t.Fatalf("newDB.Close: %v", err)
			}
			if err := heldConn.Close(); err != nil {
				t.Fatalf("heldConn.Close: %v", err)
			}
			if err := heldDB.Close(); err != nil {
				t.Fatalf("heldDB.Close: %v", err)
			}

			waitCtx, waitCancel := context.WithTimeout(ctx, 10*time.Second)
			defer waitCancel()
			if err := waitServiceDisconnected(waitCtx, svc); err != nil {
				t.Fatalf("waitServiceDisconnected: %v", err)
			}

			if fail := svc.Failure(); fail != nil {
				t.Fatalf("service failure before Close: %v", fail)
			}
			closeCtx, closeCancel := context.WithTimeout(ctx, 15*time.Second)
			defer closeCancel()
			closed = true
			if err := svc.Close(closeCtx); err != nil {
				t.Fatalf("svc.Close: %v", err)
			}
		})
	}
}

func TestIgnoreSIGPIPEPreservesUnrelatedSignals(t *testing.T) {
	const (
		wasiSIGPIPE int32 = 13
		wasiSIGTERM int32 = 15
	)
	newMod := func(w *base.WasiStubs) *base.Module {
		mem := make([]byte, 4096)
		sz := &atomic.Uint64{}
		sz.Store(uint64(len(mem)))
		return &base.Module{
			Memory:                 mem,
			M:                      unsafe.Pointer(unsafe.SliceData(mem)),
			MemSize:                sz,
			MemShared:              true,
			Wasi_snapshot_preview1: w,
			Threads:                &base.ThreadPool{},
		}
	}

	t.Run("default raises SIGPIPE", func(t *testing.T) {
		w := base.NewWASI(base.WASIConfig{})
		defer w.CloseDescriptors()
		m := newMod(w)

		var recovered any
		func() {
			defer func() { recovered = recover() }()
			_ = w.Proc_raise(m, wasiSIGPIPE)
		}()
		sigErr, ok := recovered.(*base.WasiSignalError)
		if !ok || sigErr.Signal != wasiSIGPIPE {
			t.Fatalf("recovered = %T(%v), want *base.WasiSignalError{Signal: %d}", recovered, recovered, wasiSIGPIPE)
		}
	})

	t.Run("IgnoreSIGPIPE takes SIGPIPE and leaves SIGTERM intact", func(t *testing.T) {
		w := base.NewWASI(base.WASIConfig{TakeSignal: base.IgnoreSIGPIPE})
		defer w.CloseDescriptors()
		m := newMod(w)

		if taken, err := base.IgnoreSIGPIPE(w, wasiSIGPIPE); err != nil || !taken {
			t.Fatalf("IgnoreSIGPIPE(SIGPIPE) = (%v, %v), want (true, nil)", taken, err)
		}
		if taken, err := base.IgnoreSIGPIPE(w, wasiSIGTERM); err != nil || taken {
			t.Fatalf("IgnoreSIGPIPE(SIGTERM) = (%v, %v), want (false, nil)", taken, err)
		}
		if rc := w.Proc_raise(m, wasiSIGPIPE); rc != 0 {
			t.Fatalf("Proc_raise(SIGPIPE) = %d, want 0", rc)
		}

		var recovered any
		func() {
			defer func() { recovered = recover() }()
			_ = w.Proc_raise(m, wasiSIGTERM)
		}()
		sigErr, ok := recovered.(*base.WasiSignalError)
		if !ok || sigErr.Signal != wasiSIGTERM {
			t.Fatalf("SIGTERM recovered = %T(%v), want *base.WasiSignalError{Signal: %d}", recovered, recovered, wasiSIGTERM)
		}
	})
}

func TestWorkerUncaughtWasmExceptionTriggersTrap(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	bridge := base.NewInMemSocketBridge(port)
	fsys := base.NewBlockMemFS()
	if err := fsys.MkdirAll("db/data", 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	svc := &mysql84Service{
		build:            GuestSHA256,
		port:             port,
		capacity:         defaultMySQLCapacity,
		ln:               ln,
		acceptDone:       make(chan struct{}),
		bridge:           bridge,
		fsys:             fsys,
		stderrTail:       &tailBuffer{max: 4096, out: io.Discard},
		done:             make(chan struct{}),
		failed:           make(chan struct{}),
		disconnectChange: make(chan struct{}),
		conns:            map[*serverTrackedConn]struct{}{},
	}

	go svc.serveTCP()

	triggerExc := make(chan struct{})
	ready := make(chan struct{})

	go func() {
		runErr := func() (err error) {
			wasi := base.NewWASI(base.WASIConfig{NetAccess: func(string) bool { return true }})
			base.AttachInMemSocketBridge(wasi, bridge)
			defer base.DetachInMemSocketBridge(wasi)
			defer func() { err = errors.Join(err, wasi.CloseDescriptors()) }()

			mem := make([]byte, 4096)
			sz := &atomic.Uint64{}
			sz.Store(uint64(len(mem)))
			m := &base.Module{
				Memory:                 mem,
				M:                      unsafe.Pointer(unsafe.SliceData(mem)),
				MemSize:                sz,
				MemShared:              true,
				Wasi_snapshot_preview1: wasi,
				Threads:                &base.ThreadPool{},
			}
			svc.bindTerminate(func() { wasi.Terminate(m) })

			defer func() {
				root := recover()
				switch value := root.(type) {
				case nil:
				case *base.WasiExitError:
					if value.Code != 0 {
						err = fmt.Errorf("mysqld exited with code %d", value.Code)
					}
				default:
					err = fmt.Errorf("mysqld trapped (%T): %v", value, value)
				}
				if worker := m.Threads.WaitThreads(); worker != nil {
					err = errors.Join(err, fmt.Errorf("mysqld worker trapped (%T): %v", worker, worker))
				}
			}()

			if errno := wasi.WasixSockOpen(m, 1, 1, 0, 256); errno != 0 {
				return fmt.Errorf("WasixSockOpen: %d", errno)
			}
			listenFD := int32(binary.LittleEndian.Uint32(mem[256:260]))
			mem[300] = 1
			binary.LittleEndian.PutUint16(mem[302:304], uint16(port))
			copy(mem[304:308], []byte{127, 0, 0, 1})
			if errno := wasi.WasixSockBind(m, listenFD, 300); errno != 0 {
				return fmt.Errorf("WasixSockBind: %d", errno)
			}
			if errno := wasi.WasixSockListen(m, listenFD, 16); errno != 0 {
				return fmt.Errorf("WasixSockListen: %d", errno)
			}

			// Simulate a guest worker returning normally with an uncaught Wasm exception.
			base.ThreadLaunch(m, func(child *base.Module, _ int32) {
				<-triggerExc
				child.ExcPending = 1
				child.ExcTag = 0
				child.ExcVals[0] = 135
			})

			close(ready)

			binary.LittleEndian.PutUint64(mem[512:520], 1)
			mem[520] = 1 // EVENTTYPE_FD_READ
			binary.LittleEndian.PutUint32(mem[528:532], uint32(listenFD))
			for {
				if errno := wasi.Poll_oneoff(m, 512, 640, 1, 700); errno != 0 {
					return fmt.Errorf("Poll_oneoff: %d", errno)
				}
				_ = wasi.WasixSockAcceptV2(m, listenFD, 0, 720, 740)
			}
		}()

		_ = ln.Close()
		_ = bridge.Close()
		<-svc.acceptDone
		svc.mu.Lock()
		svc.exitErr = runErr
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
		close(svc.done)
	}()

	<-ready
	close(triggerExc)

	select {
	case <-svc.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("service did not exit promptly after uncaught worker wasm exception")
	}

	fail := svc.Failure()
	if fail == nil || !strings.Contains(fail.Error(), "uncaught wasm exception") || !strings.Contains(fail.Error(), "val=0x87") {
		t.Fatalf("Failure() = %v, want error containing uncaught wasm exception and val=0x87", fail)
	}

	closeCtx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	if closeErr := svc.Close(closeCtx); closeErr == nil || !strings.Contains(closeErr.Error(), "uncaught wasm exception") {
		t.Fatalf("Close() = %v, want error containing uncaught wasm exception", closeErr)
	}
}
