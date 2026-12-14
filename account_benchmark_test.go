package mymem

import (
	"context"
	"database/sql"
	"slices"
	"testing"
	"time"
)

func readyAccountChild(t testing.TB, s *Snapshot) *Database {
	t.Helper()
	p := s.prewarm
	p.wg.Wait()
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.ready) != 1 {
		t.Fatalf("expected one ready standby, got %d", len(p.ready))
	}
	return p.ready[0]
}

// BenchmarkAccountLifecycle measures paired cohorts. Wait for an actual standby
// before starting each checkout timer and check which child was served.
func BenchmarkAccountLifecycle(b *testing.B) {
	ctx := context.Background()
	check := func(err error) {
		b.Helper()
		if err != nil {
			b.Fatal(err)
		}
	}
	samples := map[string][]time.Duration{}
	record := func(name string, t time.Time) { samples[name] = append(samples[name], time.Since(t)) }
	for i := 0; i < b.N; i++ {
		for _, configured := range []bool{i%2 == 0, i%2 != 0} {
			opts := Options{}
			name := "default-"
			if configured {
				opts = Options{User: "app", Password: "sample7", Database: "app_test"}
				name = "account-"
			}
			t := time.Now()
			db, err := Start(ctx, opts)
			record(name+"start", t)
			check(err)
			s, err := db.Snapshot(ctx, SnapshotOptions{MaxForks: 4})
			check(err)
			t = time.Now()
			f, err := s.Fork(ctx)
			record(name+"cold", t)
			check(err)
			check(f.Close())
			// Reuse the same frozen baseline for both cold and ready cohorts.
			s.prewarm = newPrewarmPool(s, 1)
			next := readyAccountChild(b, s)
			t = time.Now()
			f, err = s.Fork(ctx)
			record(name+"ready", t)
			check(err)
			if f != next {
				b.Fatal("missed ready fork")
			}
			check(f.Close())
			readyAccountChild(b, s)
			live, err := s.Live(ctx)
			check(err)
			next = readyAccountChild(b, s)
			t = time.Now()
			err = live.Reset(ctx, ResetOptions{})
			record(name+"reset", t)
			check(err)
			pool, err := sql.Open("mysql", live.DSN())
			check(err)
			var port int
			check(pool.QueryRow("SELECT @@port").Scan(&port))
			if port != next.ConnectionInfo().Port {
				b.Fatal("missed ready reset")
			}
			check(pool.Close())
			check(live.Close())
			check(s.Close())
		}
	}
	for name, x := range samples {
		slices.Sort(x)
		b.ReportMetric(float64(x[(len(x)-1)/2]+x[len(x)/2])/2e6, name+"-median-ms")
		b.ReportMetric(float64(x[(95*len(x)+99)/100-1])/1e6, name+"-p95-ms")
	}
}
