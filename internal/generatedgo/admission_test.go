package generatedgo

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/masahitojp/mymem/internal/host"
)

func TestMySQLAdmission(t *testing.T) {
	for _, event := range []string{"release", "timeout", "cancel", "deadline", "close", "failure", "capture"} {
		t.Run(event, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				s := &mysql84Service{capacity: 151, disconnectChange: make(chan struct{}), failed: make(chan struct{})}
				ctx, cancel := context.WithCancel(context.Background())
				if event == "deadline" {
					cancel()
					ctx, cancel = context.WithTimeout(context.Background(), time.Millisecond)
				}
				defer cancel()
				for i := 0; i < 153; i++ {
					if err := s.admitActive(ctx); err != nil {
						t.Fatal(err)
					}
				}
				if s.Capacity() != 151 {
					t.Fatal("advertised capacity changed")
				}
				result := make(chan error, 1)
				start := time.Now()
				go func() { result <- s.admitActive(ctx) }()
				synctest.Wait()
				select {
				case err := <-result:
					t.Fatalf("did not wait: %v", err)
				default:
				}
				failed := errors.New("guest failure")
				var want error
				var code string
				switch event {
				case "release":
					s.releaseActive(&serverTrackedConn{})
				case "deadline":
					want = context.DeadlineExceeded
				case "cancel":
					cancel()
					want = context.Canceled
				case "timeout":
					time.Sleep(host.MySQLAdmissionWait / 2)
					s.mu.Lock()
					s.signalActiveLocked()
					s.mu.Unlock()
					code = "capacity"
				case "close", "capture":
					s.mu.Lock()
					s.closed = event == "close"
					s.capturing = event == "capture"
					s.signalActiveLocked()
					s.mu.Unlock()
					code = "closed"
				case "failure":
					s.mu.Lock()
					s.failure = failed
					close(s.failed)
					s.mu.Unlock()
					want = failed
				}
				err := <-result
				if code != "" {
					var rejected *host.Rejected
					if !errors.As(err, &rejected) || rejected.Code != code {
						t.Fatalf("want %s, got %v", code, err)
					}
				} else if !errors.Is(err, want) {
					t.Fatalf("want %v, got %v", want, err)
				}
				if s.Active() != 153 {
					t.Fatalf("active=%d", s.Active())
				}
				elapsed := time.Since(start)
				if event == "timeout" && elapsed != host.MySQLAdmissionWait || event != "timeout" && elapsed >= host.MySQLAdmissionWait {
					t.Fatalf("wait=%s", elapsed)
				}
			})
		})
	}
}
