package generatedgo

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"

	"github.com/masahitojp/mymem/internal/generatedgo/code/base"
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
