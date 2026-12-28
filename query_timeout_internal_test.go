package mymem

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	stored "github.com/masahitojp/mymem/internal/snapshot"
)

func TestPrewarmedChildInheritsQueryTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	db, err := Start(ctx, Options{QueryTimeout: 400 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	snap, err := db.Snapshot(ctx, SnapshotOptions{MaxForks: 2, Prewarm: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer snap.Close()
	ready := readyAccountChild(t, snap)
	child, err := snap.Fork(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer child.Close()
	if child != ready {
		t.Fatal("missed prewarmed fork")
	}
	pool, err := sql.Open("mysql", child.DSN())
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.ExecContext(ctx, "SELECT SLEEP(5)"); err == nil || !errors.Is(child.Err(), ErrQueryTimeout) {
		t.Fatalf("query=%v child=%v", err, child.Err())
	}
}

type expiredCapture struct {
	*fakeService
	failure error
}

func (s *expiredCapture) Failure() error { return s.failure }
func (s *expiredCapture) SnapshotHeap(ctx context.Context, _ bool) (*stored.Owned, bool, error) {
	s.failure = ErrQueryTimeout
	_ = s.Close(ctx)
	return nil, true, errors.New("admin connection lost")
}

func TestTimeoutDuringConsumingSnapshot(t *testing.T) {
	svc := &expiredCapture{fakeService: newFakeService(t)}
	db := &Database{server: svc}
	defer db.Close()
	_, err := db.Snapshot(t.Context(), SnapshotOptions{Rollback: true})
	for _, e := range []error{err, db.Err()} {
		if !errors.Is(e, ErrQueryTimeout) || !errors.Is(e, ErrUnusable) {
			t.Fatalf("lost timeout: %v", e)
		}
	}
}
