# Query deadlines and cross-host admission (#75)

These two finite models separate the command gate of one guest from the
Python snapshot that owns fork capacity.

## QueryDeadline

A trusted control greeting either supplies the full connection ID or ends
early. Only the former may bind an exemption (`CompleteOnly`). Two external
commands use the same session ID with different command tokens. A callback
can arrive after its command has returned or after Close has started.
`FirstWins` compares the published cause with the first terminal transition.
An overdue leave counts as a timeout even if the callback has not run.
Close winning the race represents a clean close without a timeout failure.

- `internal/generatedgo/query_timeout.go` handles the greeting and publishes
  failure before asynchronous teardown.
- `guest/baseoverlay/command_gate.go` checks session and command identity and
  the monotonic deadline at leave.
- `internal/generatedgo/query_timeout_test.go` exercises truncated writes
  over a pipe and forces both orderings during guest shutdown.

## TransferAdmission

Three remote forks share one snapshot slot, initially occupied by a local
fork. Two target hosts are compatible. A candidate holds the turn through
checking, waiting and failed startup cleanup. Once reserved, ownership moves
to the fork slot. Parent closure can occur during any phase.
`Bounded` limits unreserved hosts to one, `Checked` excludes incompatible
targets and `Capacity` limits the total number of slot owners.

- `python/mymem/snapshot.py` manages the per-snapshot turn and deadline.
- `python/mymem/__init__.py` verifies the live target before reservation.
- `python/tests/connector_account_e2e.py` checks real process counts during
  contention, timeout and parent closure.

Both models check eventual completion (`Drained`) with weak fairness of
`Next`. Work is finite. The models assume eventual completion of cleanup
and model a blocked caller as able to cancel. They do not establish a
wall-clock bound, scheduler fairness among unlimited arrivals, recovery
from an unkillable process, or correctness of MySQL packet parsing.

## Reproduce

Use the [TLA+ tools v1.8.0 jar](https://github.com/tlaplus/tlaplus/releases/tag/v1.8.0)
with SHA-256 `660e7b331afbf57249801377f8352d12d953c838bf94e1dedd6b4c42bc6766c8`.
Set `TLA_JAR` to its absolute path. From this directory run

```sh
for model in QueryDeadline TransferAdmission; do
  java -Xmx512m -XX:+UseParallelGC -cp "$TLA_JAR" tlc2.TLC -workers 2 \
    -noGenerateSpecTE -coverage 1 -config "$model-None.cfg" "$model.tla" || exit 1
done
```

TLC explored 165 distinct states for QueryDeadline and 216 for
TransferAdmission with no violations or deadlocks. To check a negative
control, replace `None` with the matching fault name. Expect TLC exit 12
and the specified invariant violation. A parse error or timeout fails the check.

| Model | Fault | Expected violation |
| --- | --- | --- |
| QueryDeadline | EarlyBind | CompleteOnly |
| QueryDeadline | SkipLeave | FirstWins |
| QueryDeadline | Stale | FirstWins |
| QueryDeadline | Late | FirstWins |
| TransferAdmission | Unlimited | Bounded |
| TransferAdmission | SkipCheck | Checked |
