package mymem_test

import (
	"database/sql"
	"testing"
	"time"

	"github.com/masahitojp/mymem"
)

// BenchmarkMySQL84Snapshot measures clean shutdown and capture, not startup or
// disconnect. Also report time through the first read to catch deferred work.
func BenchmarkMySQL84Snapshot(b *testing.B) {
	ctx := b.Context()
	check := func(err error) {
		b.Helper()
		if err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	var throughRead time.Duration
	for i := 0; i < b.N; i++ {
		func() {
			src, err := mymem.Start(ctx, mymem.Options{})
			check(err)
			defer src.Close()
			seed, err := sql.Open("mysql", src.DSN())
			check(err)
			defer seed.Close()
			_, err = seed.ExecContext(ctx, "CREATE TABLE snapshot_seed (id INT PRIMARY KEY) ENGINE=InnoDB")
			check(err)
			_, err = seed.ExecContext(ctx, "INSERT INTO snapshot_seed VALUES (?)", i)
			check(err)
			check(seed.Close())
			check(src.WaitDisconnected(ctx))

			b.StartTimer()
			start := time.Now()
			snap, err := src.Snapshot(ctx, mymem.SnapshotOptions{})
			b.StopTimer()
			check(err)
			defer snap.Close()
			child, err := snap.Fork(ctx)
			check(err)
			defer child.Close()
			pool, err := sql.Open("mysql", child.DSN())
			check(err)
			defer pool.Close()
			var got int
			check(pool.QueryRowContext(ctx, "SELECT id FROM snapshot_seed").Scan(&got))
			throughRead += time.Since(start)
			if got != i {
				b.Fatalf("restored id = %d, want %d", got, i)
			}
		}()
	}
	b.ReportMetric(float64(throughRead)/float64(b.N)/1e6, "through-read-ms/op")
}
