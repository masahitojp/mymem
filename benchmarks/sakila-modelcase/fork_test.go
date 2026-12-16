package sakila

import (
	"testing"
	"time"
)

// BenchmarkColdFork times a serial Fork through the first SQL response, so
// moving startup work to the client cannot make the benchmark look faster.
func BenchmarkColdFork(b *testing.B) {
	ctx := b.Context()
	check := func(err error) {
		b.Helper()
		if err != nil {
			b.Fatal(err)
		}
	}
	s := suite{inMem: true, start: time.Now()}
	stop, err := s.embedded(ctx)
	defer func() { check(stop()) }()
	check(err)
	check(baseline(ctx, s.reader))

	var forkTime time.Duration
	for b.Loop() {
		func() {
			start := time.Now()
			child, err := s.snap.Fork(ctx)
			forkTime += time.Since(start)
			check(err)
			defer func() { check(child.Close()) }()
			pool, err := openMyMemDB(child, s.inMem)
			check(err)
			defer func() { check(pool.Close()) }()
			check(expect(ctx, pool, 1, "SELECT 1"))
			b.StopTimer()
			check(baseline(ctx, pool))
		}()
		b.StartTimer()
	}
	b.ReportMetric(ms(forkTime)/float64(b.N), "fork-ms/op")
}
