------------------------- MODULE GuestTrapLifecycle -------------------------
EXTENDS FiniteSets, TLC

CONSTANTS
    Workers,           \* Set of worker IDs, e.g. {"w1", "w2"}
    UseWasiTerminate,  \* TRUE = fix (w.Terminate(m)); FALSE = bug (m.Threads.stop(r) only)
    UseSelectRace      \* FALSE = fix (s.exitErr + <-s.done); TRUE = bug (select guestExit vs done)

VARIABLES
    mainState,         \* "ParkedPoll" | "Unwinding" | "Exited"
    workerState,       \* [Workers -> "Running" | "ParkedAtomic" | "ParkedSock" | "Trapped" | "Exited"]
    trap,              \* "none" | "worker_trap"
    atomicEnd,         \* BOOLEAN (m.Threads.end != nil)
    wasiStop,          \* BOOLEAN (w.sig.stop != nil)
    lnOpen,            \* BOOLEAN (TCP listener open)
    activeConns,       \* BOOLEAN (at least one accepted client connection open)
    svcClosed,         \* BOOLEAN (s.closed)
    svcDisposed,       \* BOOLEAN (s.disposed)
    svcFailure,        \* "none" | "worker_trap" | "unexpected_exit"
    svcExitErr,        \* "none" | "worker_trap"
    guestExitReady,    \* BOOLEAN (buffered guestExit channel has value, when UseSelectRace)
    doneClosed,        \* BOOLEAN (s.done closed)
    closeState,        \* "Idle" | "Waiting" | "Done" | "TimedOut"
    closeResult,       \* "none" | "ok" | "err" | "timeout"
    snapState          \* "Idle" | "Stopping" | "Frozen" | "Rejected"

vars == <<
    mainState, workerState, trap, atomicEnd, wasiStop,
    lnOpen, activeConns, svcClosed, svcDisposed, svcFailure, svcExitErr,
    guestExitReady, doneClosed, closeState, closeResult, snapState
>>

AllWorkersExited == \A w \in Workers : workerState[w] = "Exited"

TypeOK ==
    /\ mainState \in {"ParkedPoll", "Unwinding", "Exited"}
    /\ workerState \in [Workers -> {"Running", "ParkedAtomic", "ParkedSock", "Trapped", "Exited"}]
    /\ trap \in {"none", "worker_trap"}
    /\ atomicEnd \in BOOLEAN
    /\ wasiStop \in BOOLEAN
    /\ lnOpen \in BOOLEAN
    /\ activeConns \in BOOLEAN
    /\ svcClosed \in BOOLEAN
    /\ svcDisposed \in BOOLEAN
    /\ svcFailure \in {"none", "worker_trap", "unexpected_exit"}
    /\ svcExitErr \in {"none", "worker_trap"}
    /\ guestExitReady \in BOOLEAN
    /\ doneClosed \in BOOLEAN
    /\ closeState \in {"Idle", "Waiting", "Done", "TimedOut"}
    /\ closeResult \in {"none", "ok", "err", "timeout"}
    /\ snapState \in {"Idle", "Stopping", "Frozen", "Rejected"}

Init ==
    /\ mainState = "ParkedPoll"
    /\ workerState = [w \in Workers |-> "Running"]
    /\ trap = "none"
    /\ atomicEnd = FALSE
    /\ wasiStop = FALSE
    /\ lnOpen = TRUE
    /\ activeConns = TRUE
    /\ svcClosed = FALSE
    /\ svcDisposed = FALSE
    /\ svcFailure = "none"
    /\ svcExitErr = "none"
    /\ guestExitReady = FALSE
    /\ doneClosed = FALSE
    /\ closeState = "Idle"
    /\ closeResult = "none"
    /\ snapState = "Idle"

\* --- Guest worker transitions ---

WorkerParkAtomic(w) ==
    /\ workerState[w] = "Running"
    /\ workerState' = [workerState EXCEPT ![w] = "ParkedAtomic"]
    /\ UNCHANGED <<mainState, trap, atomicEnd, wasiStop, lnOpen, activeConns,
                   svcClosed, svcDisposed, svcFailure, svcExitErr, guestExitReady,
                   doneClosed, closeState, closeResult, snapState>>

WorkerParkSock(w) ==
    /\ workerState[w] = "Running"
    /\ workerState' = [workerState EXCEPT ![w] = "ParkedSock"]
    /\ UNCHANGED <<mainState, trap, atomicEnd, wasiStop, lnOpen, activeConns,
                   svcClosed, svcDisposed, svcFailure, svcExitErr, guestExitReady,
                   doneClosed, closeState, closeResult, snapState>>

\* A running worker hits a panic/trap inside ThreadLaunch.
WorkerTrap(w) ==
    /\ workerState[w] = "Running"
    /\ workerState' = [workerState EXCEPT ![w] = "Exited"]
    /\ trap' = IF trap = "none" THEN "worker_trap" ELSE trap
    /\ atomicEnd' = TRUE
    /\ wasiStop' = IF UseWasiTerminate THEN TRUE ELSE wasiStop
    /\ UNCHANGED <<mainState, lnOpen, activeConns, svcClosed, svcDisposed,
                   svcFailure, svcExitErr, guestExitReady, doneClosed,
                   closeState, closeResult, snapState>>

\* A worker wakes from AtomicWait (atomicEnd) or socket/running WASI check (wasiStop).
WorkerUnwind(w) ==
    /\ \/ (workerState[w] = "ParkedAtomic" /\ atomicEnd)
       \/ (workerState[w] = "ParkedSock" /\ wasiStop)
       \/ (workerState[w] = "Running" /\ (wasiStop \/ atomicEnd))
    /\ workerState' = [workerState EXCEPT ![w] = "Exited"]
    /\ UNCHANGED <<mainState, trap, atomicEnd, wasiStop, lnOpen, activeConns,
                   svcClosed, svcDisposed, svcFailure, svcExitErr, guestExitReady,
                   doneClosed, closeState, closeResult, snapState>>

\* --- Guest main thread & runGuestSync / StartMySQL84 goroutine ---

\* Main thread in Poll_oneoff only wakes when wasiStop is set (WasiStubs.Terminate / SQL SHUTDOWN).
MainWakeFromPoll ==
    /\ mainState = "ParkedPoll"
    /\ wasiStop
    /\ mainState' = "Unwinding"
    /\ UNCHANGED <<workerState, trap, atomicEnd, wasiStop, lnOpen, activeConns,
                   svcClosed, svcDisposed, svcFailure, svcExitErr, guestExitReady,
                   doneClosed, closeState, closeResult, snapState>>

\* runGuestSync waits for WaitThreads(), closes WASI descriptors (releasing activeConns),
\* then StartMySQL84 closes ln, records exitErr/failure, and closes done.
GuestFinishAndTeardown ==
    /\ mainState = "Unwinding"
    /\ AllWorkersExited
    /\ mainState' = "Exited"
    /\ lnOpen' = FALSE
    /\ activeConns' = FALSE
    /\ svcExitErr' = trap
    /\ svcFailure' = IF ~svcClosed
                     THEN (IF trap /= "none" THEN trap ELSE "unexpected_exit")
                     ELSE svcFailure
    /\ svcDisposed' = TRUE
    /\ guestExitReady' = TRUE
    /\ doneClosed' = TRUE
    /\ UNCHANGED <<workerState, trap, atomicEnd, wasiStop, svcClosed,
                   closeState, closeResult, snapState>>

\* --- Host Close(ctx) ---

CloseStart ==
    /\ closeState = "Idle"
    /\ snapState = "Idle"
    /\ svcClosed' = TRUE
    /\ lnOpen' = FALSE
    /\ wasiStop' = IF ~svcDisposed THEN TRUE ELSE wasiStop
    /\ atomicEnd' = IF ~svcDisposed THEN TRUE ELSE atomicEnd
    /\ closeState' = "Waiting"
    /\ UNCHANGED <<mainState, workerState, trap, activeConns, svcDisposed,
                   svcFailure, svcExitErr, guestExitReady, doneClosed,
                   closeResult, snapState>>

CloseCompleteFixed ==
    /\ ~UseSelectRace
    /\ closeState = "Waiting"
    /\ doneClosed
    /\ closeState' = "Done"
    /\ closeResult' = IF svcExitErr /= "none" THEN "err" ELSE "ok"
    /\ UNCHANGED <<mainState, workerState, trap, atomicEnd, wasiStop, lnOpen,
                   activeConns, svcClosed, svcDisposed, svcFailure, svcExitErr,
                   guestExitReady, doneClosed, snapState>>

\* Models Go select { case <-s.guestExit: ...; case <-s.done: ... }
CloseCompleteSelectGuestExit ==
    /\ UseSelectRace
    /\ closeState = "Waiting"
    /\ guestExitReady
    /\ guestExitReady' = FALSE
    /\ closeState' = "Done"
    /\ closeResult' = IF svcExitErr /= "none" THEN "err" ELSE "ok"
    /\ UNCHANGED <<mainState, workerState, trap, atomicEnd, wasiStop, lnOpen,
                   activeConns, svcClosed, svcDisposed, svcFailure, svcExitErr,
                   doneClosed, snapState>>

CloseCompleteSelectDone ==
    /\ UseSelectRace
    /\ closeState = "Waiting"
    /\ doneClosed
    /\ closeState' = "Done"
    /\ closeResult' = "ok"   \* <-- drops exitErr!
    /\ UNCHANGED <<mainState, workerState, trap, atomicEnd, wasiStop, lnOpen,
                   activeConns, svcClosed, svcDisposed, svcFailure, svcExitErr,
                   guestExitReady, doneClosed, snapState>>

CloseTimeout ==
    /\ closeState = "Waiting"
    /\ ~doneClosed
    /\ wasiStop' = TRUE
    /\ atomicEnd' = TRUE
    /\ closeState' = "TimedOut"
    /\ closeResult' = "timeout"
    /\ UNCHANGED <<mainState, workerState, trap, lnOpen, activeConns, svcClosed,
                   svcDisposed, svcFailure, svcExitErr, guestExitReady, doneClosed,
                   snapState>>

\* --- Host SnapshotHeap(ctx) ---

SnapshotStart ==
    /\ snapState = "Idle"
    /\ closeState = "Idle"
    /\ IF svcClosed \/ svcFailure /= "none" THEN
          /\ snapState' = "Rejected"
          /\ UNCHANGED <<svcClosed, lnOpen, wasiStop, atomicEnd>>
       ELSE
          /\ svcClosed' = TRUE
          /\ lnOpen' = FALSE
          /\ wasiStop' = TRUE
          /\ atomicEnd' = TRUE
          /\ snapState' = "Stopping"
    /\ UNCHANGED <<mainState, workerState, trap, activeConns, svcDisposed,
                   svcFailure, svcExitErr, guestExitReady, doneClosed,
                   closeState, closeResult>>

SnapshotCompleteFixed ==
    /\ ~UseSelectRace
    /\ snapState = "Stopping"
    /\ doneClosed
    /\ snapState' = IF svcExitErr /= "none" THEN "Rejected" ELSE "Frozen"
    /\ UNCHANGED <<mainState, workerState, trap, atomicEnd, wasiStop, lnOpen,
                   activeConns, svcClosed, svcDisposed, svcFailure, svcExitErr,
                   guestExitReady, doneClosed, closeState, closeResult>>

SnapshotCompleteSelectGuestExit ==
    /\ UseSelectRace
    /\ snapState = "Stopping"
    /\ guestExitReady
    /\ guestExitReady' = FALSE
    /\ snapState' = IF svcExitErr /= "none" THEN "Rejected" ELSE "Frozen"
    /\ UNCHANGED <<mainState, workerState, trap, atomicEnd, wasiStop, lnOpen,
                   activeConns, svcClosed, svcDisposed, svcFailure, svcExitErr,
                   doneClosed, closeState, closeResult>>

SnapshotCompleteSelectDone ==
    /\ UseSelectRace
    /\ snapState = "Stopping"
    /\ doneClosed
    /\ snapState' = "Frozen" \* <-- freezes even if svcExitErr /= "none"!
    /\ UNCHANGED <<mainState, workerState, trap, atomicEnd, wasiStop, lnOpen,
                   activeConns, svcClosed, svcDisposed, svcFailure, svcExitErr,
                   guestExitReady, doneClosed, closeState, closeResult>>

Next ==
    \/ \E w \in Workers : WorkerParkAtomic(w) \/ WorkerParkSock(w) \/ WorkerTrap(w) \/ WorkerUnwind(w)
    \/ MainWakeFromPoll
    \/ GuestFinishAndTeardown
    \/ CloseStart
    \/ CloseCompleteFixed
    \/ CloseCompleteSelectGuestExit
    \/ CloseCompleteSelectDone
    \/ CloseTimeout
    \/ SnapshotStart
    \/ SnapshotCompleteFixed
    \/ SnapshotCompleteSelectGuestExit
    \/ SnapshotCompleteSelectDone

\* Weak fairness on system progress steps (unwinding, teardown, and completion).
Fairness ==
    /\ \A w \in Workers : WF_vars(WorkerUnwind(w))
    /\ WF_vars(MainWakeFromPoll)
    /\ WF_vars(GuestFinishAndTeardown)
    /\ WF_vars(CloseCompleteFixed)
    /\ WF_vars(SnapshotCompleteFixed)

Spec == Init /\ [][Next]_vars /\ Fairness

\* --- Safety Invariants ---

NoSnapshotFromFailedGuest ==
    snapState = "Frozen" => (trap = "none" /\ svcExitErr = "none")

NoSilentCloseErrorDrop ==
    (closeState = "Done" /\ trap /= "none") => (closeResult = "err")

NoActiveConnsOrListenerAfterDone ==
    doneClosed => (~activeConns /\ ~lnOpen)

\* --- Liveness Property ---

TrapEventuallyTearsDown ==
    (trap /= "none") ~> (doneClosed /\ ~lnOpen /\ ~activeConns)

=============================================================================
