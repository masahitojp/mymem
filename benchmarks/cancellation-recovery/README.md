# Cancellation recovery

This opt-in diagnostic measures how long the server takes to finish outstanding
work after clients exit. It uses a fresh local mymem instance, default memory
limits and two LAG windows over 20,000 events. Allow for high CPU and memory
use. Run one command at a time on an otherwise idle machine.

```sh
go build -o build/recovery ./benchmarks/cancellation-recovery
GOMAXPROCS=8 build/recovery -mode=loop
GOMAXPROCS=8 build/recovery -mode=fixed
GOMAXPROCS=8 build/recovery -mode=dual
```

* **loop** runs 32 workers for 10 seconds with per-worker seeded deadlines
  in [0, 300) ms. A saturated server may reject new connections (1040).
* **fixed** preconnects 96 workers and issues one query per worker with a
  50 ms deadline. Compare with loop to distinguish admission from drain cost.
* **dual** starts loop and a 16-worker fixed burst on separate instances in
  the same process. Output prefixes identify the worker count.

Compare two builds of this same command with identical CPU budgets, reversing
the order for a second pair. Record the last attempt and worker exit times,
peak active count, first post-exit backlog, error counts and disk table delta.
Active counts exclude the preconnected observer. The drain interval starts at
the last busy probe's start (or worker exit) and ends at the first idle probe's
completion, relative to worker exit. Probes sleep 250 ms between calls and
have individual 10 s deadlines. The process watchdog is 100 s.

Check that backlogs are comparable and inspect all error categories, including
failed admissions. Counts use the returned error before explicit cancellation.
A smaller backlog can shorten recovery independently of the change being tested.
The command checks for deadline pressure, disk spills (except the small dual
peer), zero internal connection error delta, exact per-ID totals before and
after load, a fresh connection and clean shutdown. Local times are diagnostic.
Keep the release regression in `temptable_mysql84_test.go` independent.
