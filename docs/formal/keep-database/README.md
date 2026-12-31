# KeepDatabase online snapshot model (#74)

This finite model checks the ordering of one online capture. Two existing
sessions can each commit a row. Another connection goes through admission,
login and cleanup. One scheduled job may be reserved, start and commit, or
fail to start. The source starts with a committed row and a dirty index.

| Model | Implementation |
| --- | --- |
| CloseAdmission, Pause, Seal | `internal/generatedgo/snapshot_keep.go` and `guest/baseoverlay/command_gate.go` drain commands and account for queued logins. The model folds the session-count retry into the guard on Seal. |
| Reserve, RunJob, FinishJob | `guest/patches/mysql84/wasix-command-gate.patch` counts reservations before spawning a worker. Seal remembers a conflict even if that job subsequently finishes. |
| Check, Preload, BadStatus | `snapshot_keep.go` and `snapshot_myisam.go` require a quiet guest, complete table visibility and successful MyISAM status rows. One aggregate set represents all delayed keys. |
| FlushLogs, Cut | `FLUSH ENGINE LOGS` and `captureRoot(true)` record a second durability boundary and an atomic copy-on-write image. |
| Abort, Resume | Cancellation, rejected checks, failed capture or loss of the control connection before publication all release the gate locally. |

## Reproduce

Run the commands in this directory. CI pins the
[TLA+ tools release](https://github.com/tlaplus/tlaplus/releases/tag/v1.8.0)
and accepts replacement builds under that tag. Each run logs the asset ID
and SHA-256. The digest comes from the same GitHub release as the jar, so
this detects transfer errors and mismatched assets but trusts the upstream
publisher. To reproduce a past run exactly, retain the verified jar and
compare its SHA-256 with that run's log. A replaced asset may disappear.

### Full CI suite (#79)

The KeepDatabase TLC job in [Check](../../../.github/workflows/check.yml)
runs independently on pull requests targeting main and pushes to main.
It uses Ubuntu 24.04, Java 11 and Python 3.12 with a five-minute job limit.
To fetch the current jar with Python and curl, run:

```bash
set -euo pipefail
export TLA_JAR="$(mktemp -d)/tla2tools.jar"
python3 -B fetch_tlc.py "$TLA_JAR"
```

CI passes the read-only `GITHUB_TOKEN` only to the fetch step. Locally the
helper uses this environment variable if set, or makes anonymous requests
if unset. Both the release lookup and asset download use the GitHub API.
An authentication failure stops the fetch without an anonymous retry.

On failure, check the HTTP status and any numeric `X-RateLimit-Limit`,
`X-RateLimit-Remaining`, `X-RateLimit-Used`, `X-RateLimit-Reset` (Unix
seconds) and `Retry-After` (seconds) values in the log. A 403 alone
does not establish that the rate limit was exceeded.

The helper downloads by asset ID. Missing or ambiguous metadata, a digest mismatch, or an API
failure (including rate limiting) stops the job. There is no fallback to an
unchecked download. If upstream replaced the asset mid-run, retry the job
to fetch fresh metadata.

With a verified jar, both commands below run offline:

```sh
python3 -B check_reachability.py --all
python3 -B test_reachability.py -v
```

The first command runs all nine searches. It starts with the four
[self-test searches](#check-that-a-capture-can-succeed-78), then requires
the five named violations below. A control that passes, violates a different
invariant or times out fails the job. The checker also verifies the file
inventory and the Fault assignment immediately following SPECIFICATION Spec.
This distinguishes the two defects that both violate Quiescent.
The second command tests the checker, including modified model copies.
Expect zero exits and no skipped tests. Download or digest failures stop
the job before Java runs. For a model failure, inspect the reported config,
expected result and TLC output.

### Inspect an individual configuration

```sh
java -XX:+UseParallelGC -cp "$TLA_JAR" tlc2.TLC -workers 2 -coverage 1 \
  -noGenerateSpecTE -config Fixed.cfg KeepDatabase.tla
```

TLC explored 11,573 generated states, 3,948 distinct, with no violations
or deadlocks. Coverage includes Cut, BadStatus, Abort and Resume. The
fixed configuration checks five invariants and two temporal properties.
Complete requires every successful cut to include exactly the committed
rows at release, before Resume permits new writes. Consistent alone would
allow the same row to be missing from the data, index and log.
Immutable requires the captured image to survive later writes
unchanged. Progress requires capture to return and all modeled work to
finish, including requests waiting behind the gate.

Replace `Fixed.cfg` in the command with each negative control. Each must
exit with the named invariant violation. A parser error or timeout is a
test failure.

| Configuration | Injected defect | Observed violation |
| --- | --- | --- |
| BuggyAdmissionOnly.cfg | Existing clients can dispatch while paused | Quiescent |
| BuggyLateWorker.cfg | Ignore reserved jobs until their thread runs | Quiescent |
| BuggySkipPreload.cfg | Flush engine logs alone and capture stale keys | Consistent |
| BuggyIgnoreStatus.cfg | Accept an error row after a successful SQL call | NoFailedImage |
| BuggySkipResume.cfg | Leave the gate closed on failure | Released |

## Check that a capture can succeed (#78)

With the same `TLA_JAR`, run from this directory using Python 3.11 or later.

```sh
python3 check_reachability.py
python3 check_reachability.py --self-test
python3 -B test_reachability.py -v
```

The default check first runs `Fixed.cfg` to completion, including deadlock
and temporal checks. It then runs `Reach.cfg` separately. Progress allows
every request to abort, so we also require at least one execution that
reaches Finished with an open gate, no failure and nonempty image contents.
Later writes can make the source differ from that image.

The second search asks TLC to disprove `NoReturnedImage`. A counterexample
ends the search early, which is why it cannot replace the full fixed check.

| Search | Expected raw TLC result | Checker interpretation |
| --- | --- | --- |
| Reach.cfg | Exit 12, invariant violation 2110 naming NoReturnedImage | WITNESS |
| DisabledReach.cfg | Exit 0, completed search 2193 | NO_WITNESS |

The default command fails on NO_WITNESS. The self-test additionally disables
Cut, runs the fixed checks with that single change, then requires NO_WITNESS
for the disabled model. Both commands should exit zero on the intact model.
An unexpected violation, malformed output, or a 30-second timeout per TLC
invocation fails the check. Each run uses a temporary directory. Pass
`--workers 1` or `--workers 4` to change the default of two workers.

The tests remove a committed row from all three parts of the image and
require Fixed.cfg to report a Complete violation. They also exercise the
output classifier and run modified copies with Cut disabled, a different
invariant violation and a malformed configuration.
Without `TLA_JAR`, the offline download, configuration and classifier tests
still run, but the real TLC mutation tests are skipped.

For the corresponding guest test, run
`go test -count=1 -run '^TestKeepDatabaseCommandBoundary$' ./internal/generatedgo`
from the repository root. Two InnoDB uploads start before capture and send
their rows only after admission closes. Both forks must contain the seed
and both batches. The insert queued behind the sealed gate must appear
only in the source.

## Limits

Progress assumes weak fairness of Next, finite one-shot work, a live guest
and the ability to abort before the cut. It allows a refused snapshot.
It gives no latency bound or guarantee under unbounded retries or load.
The model assumes correct session flags, privilege checks, actual key
writeback on preload success, log flushing and atomic root isolation.
Rows are logical versions, not a simulation of MySQL recovery. The model
does not exercise the SQL parser, table enumeration, lock or HANDLER
semantics, guest traps, or repeated snapshots. Keep the generated-guest
tests in `snapshot_keep_mysql84_test.go` and
`internal/generatedgo/snapshot_keep_test.go` as separate checks.
