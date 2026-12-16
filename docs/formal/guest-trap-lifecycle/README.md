# Guest Trap Lifecycle TLA+ Model

Formal TLA+ model for Issue #28 covering guest worker-trap propagation (`ThreadLaunch` -> `WasiStubs.Terminate`) and `mysql84Service.stopGuest` / `Close` / `SnapshotHeap` completion semantics.

## Configurations

- `Fixed.cfg` (`UseWasiTerminate = TRUE`, `UseSelectRace = FALSE`): verifies all safety invariants (`NoSnapshotFromFailedGuest`, `NoSilentCloseErrorDrop`, `NoActiveConnsOrListenerAfterDone`) and liveness (`TrapEventuallyTearsDown`) with 0 errors across the full state space (649 states / 175 distinct).
- `BuggyNoWasiTerminate.cfg` (`UseWasiTerminate = FALSE`): reproduces the liveness counterexample where `Poll_oneoff` stalls indefinitely after a worker trap.
- `BuggySelectRace.cfg` (`UseSelectRace = TRUE`): reproduces the safety counterexample where the `guestExit`/`done` `select` race drops `exitErr` on `Close()`.

## Running TLC

```bash
java -XX:+UseParallelGC -cp /path/to/tla2tools.jar tlc2.TLC -deadlock -config Fixed.cfg GuestTrapLifecycle.tla
```
