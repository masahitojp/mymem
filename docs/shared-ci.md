# Sharing CPU on CI

Start by limiting the number of queries in flight. If the job still competes
with other jobs, try a smaller `GOMAXPROCS`. For an enforceable CPU budget,
set a quota on the whole job. The numbers below are examples to tune on your
runner.

## Limit the work you submit

- In **Go**, call `pool.SetMaxOpenConns(4)` on the application's `*sql.DB`.
  When all four connections are busy, further requests wait for a connection.
  Apply the limit to each pool and leave room for any additional connections
  a transaction or test fixture needs.
- In **Python**, use
  `ThreadPoolExecutor(max_workers=4)` with one connection per worker and one
  query at a time. Count all pytest-xdist workers when sizing the job.
  Four processes with four such workers each can submit 16 queries at once.

Use [`max_connections`](../README.md#connection-limits) to test login
limits. It can reject clients instead of queuing them. Snapshot
`MaxForks` (Python `max_forks`) limits concurrent children of one snapshot.
Automatic sizing uses a memory budget when available and falls back to
`GOMAXPROCS` at capture time. Neither setting limits CPU per query.
Live needs at least two fork slots. If automatic sizing yields one, set
`MaxForks: 2` in Go or `max_forks=2` in Python when capturing the snapshot,
provided the runner has memory for both children.

## Set Go parallelism before launch

For a Go project, run one package at a time and allow two parallel tests
within each test binary.

```sh
GOMAXPROCS=2 go test -p 1 -parallel 2 ./...
```

The application, test code and all in-process mymem instances share the
same Go runtime. [Go test's `-parallel` flag](https://pkg.go.dev/cmd/go#hdr-Testing_flags)
applies to tests using `t.Parallel()`. A single test can still launch many
goroutines.

For a Python project using pytest, set the variable before starting Python.

```sh
GOMAXPROCS=2 python -m pytest
```

Each independent `mymem.start()` launches a Go host that inherits the
environment. A normal fork from a snapshot and its Live endpoint reuse the
existing host. Changing `os.environ` later only affects newly launched
hosts. Python workers and other host processes have separate CPU usage.

These commands use POSIX shell syntax. In PowerShell, set
`$env:GOMAXPROCS = "2"` in the job before running the test command.

[`GOMAXPROCS`](https://pkg.go.dev/runtime#GOMAXPROCS) limits how many OS
threads can execute Go code simultaneously in one process. It does not cap
the total thread count or CPU time. On Linux, the Go runtime can account
for cgroup CPU limits when choosing its default. An explicit value disables
automatic adjustments, so check the job's existing allocation first.

## Enforce a job budget and verify recovery

For a Linux container, add [`--cpus=2`](https://docs.docker.com/engine/containers/resource_constraints/#cpu)
to the job's `docker run` command to share two CPUs' worth of time across
all processes in that container. On managed CI, use the runner's CPU quota
for the job. A quota can throttle bursts and increase latency.

Compare the same workload with the default setting and the proposed limit.
Record CPU seconds for the whole job, elapsed time, timeouts and errors.
For example, two CPU seconds over one elapsed second means about two cores
used on average. Machine load average alone cannot attribute CPU to mymem.

Lower parallelism can increase timeouts. A client deadline can expire while
MySQL is still finishing the query, and immediate retries can build a backlog.
After stopping submissions, check that `Threads_running` returns to its idle
baseline, then verify a fresh connection and a known query result. See the
[cancellation recovery benchmark](../benchmarks/cancellation-recovery/)
for an opt-in stress test on a dedicated runner.

## Example measurement

On one macOS arm64 machine with Go 1.26.11 and CPython 3.11, four
preconnected clients each ran `SELECT BENCHMARK(100000, SQRT(12345))`
240 times against a single instance. Each row covers two runs with startup
and shutdown excluded. The default was 8 on this machine.

| Client | Effective GOMAXPROCS | CPU seconds | Elapsed seconds |
| --- | ---: | ---: | ---: |
| Go | 8 | 2.28–2.29 | 0.58 |
| Go | 2 | 2.15 | 1.08–1.09 |
| Python | 8 | 2.25 | 0.58 |
| Python | 2 | 2.14 | 1.08–1.10 |

CPU time includes the client and server in Go. For Python it covers only
the Go host. All 960 queries per run returned the expected result, and
all connections drained. In this workload, reducing parallelism spread
roughly the same CPU work over a longer interval. Measure your own test
suite before setting a timeout or choosing a worker count.
