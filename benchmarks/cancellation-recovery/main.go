package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand"
	"strings"
	"sync"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/masahitojp/mymem"
)

const locs = 20000
const q = `SELECT b.id, IFNULL(d.total, 0)
FROM entities b LEFT JOIN (
  SELECT entity_id, SUM(IFNULL(dist, 0)) AS total, MAX(created_at) AS last_at
  FROM (SELECT entity_id, created_at,
               ABS(x - LAG(x) OVER (PARTITION BY entity_id ORDER BY created_at)) +
               ABS(y - LAG(y) OVER (PARTITION BY entity_id ORDER BY created_at)) AS dist
        FROM entity_events) t
  GROUP BY entity_id) d ON d.entity_id = b.id
WHERE b.group_id = ?`

func main() {
	mode := flag.String("mode", "loop", "loop, fixed or dual")
	flag.Parse()
	check(mysql.SetLogger(log.New(io.Discard, "", 0)))
	watchdog := time.AfterFunc(100*time.Second, func() { panic("recovery benchmark exceeded 100s") })
	defer watchdog.Stop()
	var ready sync.WaitGroup
	switch *mode {
	case "loop":
		ready.Add(1)
		run(32, false, &ready)
	case "fixed":
		ready.Add(1)
		run(96, true, &ready)
	case "dual":
		ready.Add(2)
		done := make(chan struct{})
		go func() { run(16, true, &ready); close(done) }()
		run(32, false, &ready)
		<-done
	default:
		log.Fatal("unknown mode")
	}
}

func run(g int, fixed bool, ready *sync.WaitGroup) {
	printf := func(format string, args ...any) { fmt.Printf("[%d] "+format+"\n", append([]any{g}, args...)...) }
	ctx := context.Background()
	db, err := mymem.Start(ctx, mymem.Options{QueryTimeout: 10 * time.Minute})
	check(err)
	cfg, err := mysql.ParseDSN(db.DSN())
	check(err)
	cfg.Timeout = 5 * time.Second
	pool, err := sql.Open("mysql", cfg.FormatDSN())
	check(err)
	pool.SetMaxIdleConns(g + 2)
	exec := func(s string) {
		if _, err := pool.Exec(s); err != nil {
			panic(err)
		}
	}
	exec("CREATE TABLE entities (id INT PRIMARY KEY, group_id INT, KEY(group_id))")
	exec("CREATE TABLE entity_events (id INT AUTO_INCREMENT PRIMARY KEY, entity_id INT, x INT, y INT, created_at DATETIME(6))")
	var vals []string
	for i := 0; i < 100; i++ {
		vals = append(vals, fmt.Sprintf("(%d,%d)", i, i%10))
	}
	exec("INSERT INTO entities VALUES " + strings.Join(vals, ","))
	for done := 0; done < locs; {
		vals = vals[:0]
		for j := 0; j < 1000 && done < locs; j, done = j+1, done+1 {
			vals = append(vals, fmt.Sprintf("(%d,%d,%d,NOW(6) - INTERVAL %d SECOND)", done%100, done%37, done%41, locs-done))
		}
		exec("INSERT INTO entity_events (entity_id, x, y, created_at) VALUES " + strings.Join(vals, ","))
	}

	var bp, tt, mm, mc int
	check(pool.QueryRow("select @@innodb_buffer_pool_size,@@temptable_max_ram,@@temptable_max_mmap,@@max_connections").Scan(&bp, &tt, &mm, &mc))
	t := time.Now()
	verify(pool)
	printf("buffer=%d ram=%d mmap=%d max=%d single=%v", bp, tt, mm, mc, time.Since(t))
	obs, err := pool.Conn(ctx)
	check(err)
	status := func(k string) int {
		var key string
		var n int
		pc, c := context.WithTimeout(ctx, 10*time.Second)
		defer c()
		check(obs.QueryRowContext(pc, "SHOW GLOBAL STATUS LIKE '"+k+"'").Scan(&key, &n))
		return n
	}
	baseline := status("Threads_running")
	if baseline != 1 {
		panic("unexpected idle baseline")
	}
	disk := status("Created_tmp_disk_tables")
	ce := status("Connection_errors_internal")
	conns := make([]*sql.Conn, g)
	if fixed {
		for i := range conns {
			conns[i], err = pool.Conn(ctx)
			check(err)
		}
	}
	start := make(chan struct{})
	end := make(chan struct{})
	var wg sync.WaitGroup
	var mu sync.Mutex
	counts := map[string]int{}
	var last, t0, stop, exit time.Time
	for i := 0; i < g; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			rng := rand.New(rand.NewSource(int64(i + 1)))
			<-start
			for fixed || time.Now().Before(stop) {
				dur := 50 * time.Millisecond
				if !fixed {
					dur = time.Duration(rng.Intn(300000)) * time.Microsecond
				}
				mu.Lock()
				last = time.Now()
				mu.Unlock()
				qc, c := context.WithTimeout(ctx, dur)
				var rows *sql.Rows
				var e error
				if fixed {
					rows, e = conns[i].QueryContext(qc, q, i%10)
				} else {
					rows, e = pool.QueryContext(qc, q, i%10)
				}
				n := 0
				if e == nil {
					for rows.Next() {
						n++
					}
					e = rows.Err()
					rows.Close()
				}
				// Explicit cancellation would mask the difference between a timeout and an admission failure.
				key := classify(e, n)
				c()
				mu.Lock()
				counts[key]++
				mu.Unlock()
				if fixed {
					check(conns[i].Close())
					break
				}
			}
		}(i)
	}
	ready.Done()
	ready.Wait()
	t0 = time.Now()
	stop = t0.Add(10 * time.Second)
	close(start)
	go func() {
		wg.Wait()
		exit = time.Now()
		close(end)
	}()
	// Only use probes started after worker exit to bracket the first idle observation.
	var prev time.Time
	peak, backlog := 0, -1
drain:
	for {
		t := time.Now()
		active := status("Threads_running") - baseline
		elapsed := time.Since(t0)
		peak = max(peak, active)
		printf("t=%.3f active=%d probe=%.3f", elapsed.Seconds(), active, time.Since(t).Seconds())
		select {
		case <-end:
			if !t.Before(exit) {
				if backlog < 0 {
					backlog = active
				}
				if active == 0 {
					upper := elapsed - exit.Sub(t0)
					lower := max(time.Duration(0), prev.Sub(exit))
					spills := status("Created_tmp_disk_tables") - disk
					internal := status("Connection_errors_internal") - ce
					printf("last=%.3f exit=%.3f peak=%d backlog=%d drain=(%.3f,%.3f] counts=%v disk=%d internal=%d", last.Sub(t0).Seconds(), exit.Sub(t0).Seconds(), peak, backlog, lower.Seconds(), upper.Seconds(), counts, spills, internal)
					if internal != 0 || counts["deadline"] == 0 || (g >= 32 && spills <= 0) {
						panic("health or workload check failed")
					}
					break drain
				}
				prev = t
			}
		default:
		}
		time.Sleep(250 * time.Millisecond)
	}
	check(obs.Close())
	check(pool.Close())
	cfg.ReadTimeout = 5 * time.Second
	fresh, err := sql.Open("mysql", cfg.FormatDSN())
	check(err)
	var v int
	check(fresh.QueryRow("select 1").Scan(&v))
	if v != 1 {
		panic("fresh")
	}
	verify(fresh)
	check(fresh.Close())
	check(db.Err())
	check(db.Close())
	printf("verified fresh connection, aggregates and shutdown")
}

func classify(err error, n int) string {
	var me *mysql.MySQLError
	switch {
	case err == nil:
		if n != 10 {
			panic(n)
		}
		return "ok"
	case errors.As(err, &me):
		return fmt.Sprint(me.Number)
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline"
	case errors.Is(err, context.Canceled):
		return "cancel"
	case errors.Is(err, mysql.ErrInvalidConn):
		return "invalid"
	default:
		return fmt.Sprintf("%T", err)
	}
}

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func verify(target *sql.DB) {
	r, e := target.Query(q, 1)
	check(e)
	defer r.Close()
	seen := map[int]bool{}
	for r.Next() {
		var id, total int
		check(r.Scan(&id, &total))
		sum := 0
		for k := id + 100; k < locs; k += 100 {
			for _, m := range []int{37, 41} {
				x := k%m - (k-100)%m
				if x < 0 {
					x = -x
				}
				sum += x
			}
		}
		if id < 0 || id >= 100 || id%10 != 1 || total != sum || seen[id] {
			panic("result mismatch")
		}
		seen[id] = true
	}
	check(r.Err())
	if len(seen) != 10 {
		panic("row count")
	}
}
