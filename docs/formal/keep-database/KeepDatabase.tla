-------------------------- MODULE KeepDatabase --------------------------

\* One online snapshot, two existing writers and a scheduled job. Each
\* writer commits a distinct row whose delayed index entry starts dirty.
CONSTANT Fault
Writers == {"a", "b"}
VARIABLES phase, gate, client, socket, worker, conflict,
          rows, keys, logs, image, failed

ctl == <<phase, gate, conflict, image, failed>>
env == <<client, socket, worker>>
data == <<rows, keys, logs>>
vars == <<ctl, env, data>>
Empty == [contents |-> {}, index |-> {}, durable |-> {}]
Init ==
    /\ phase = "idle" /\ gate = "open" /\ failed = FALSE
    /\ client = [i \in Writers |-> "pending"]
    /\ socket = "pending" /\ worker = "pending"
    /\ conflict = FALSE /\ image = Empty
    /\ rows = {"seed"} /\ keys = {} /\ logs = {}

Dispatch(i) ==
    /\ client[i] = "pending"
    /\ gate = "open" \/ Fault = "AdmissionOnly"
    /\ client' = [client EXCEPT ![i] = "running"]
    /\ UNCHANGED <<socket, worker, data, ctl>>

Commit(i) ==
    /\ client[i] = "running"
    /\ client' = [client EXCEPT ![i] = "done"]
    /\ rows' = rows \cup {i}
    /\ UNCHANGED <<socket, worker, keys, logs, ctl>>

\* One connection crosses admission, authentication, idle and cleanup.
\* Admission closes before Pause. A queued login must finish before seal.
SocketStep ==
    /\ CASE socket = "pending" -> phase \in {"idle", "done"} /\ socket' = "queued"
         [] socket = "queued" -> socket' = "login"
         [] socket = "login" -> socket' = "idle"
         [] socket = "idle" -> gate # "sealed" /\ socket' = "cleanup"
         [] socket = "cleanup" -> socket' = "gone"
         [] OTHER -> FALSE
    /\ UNCHANGED <<client, worker, ctl, data>>

\* Reservation predates thread creation. An earlier job may still run
\* with the scheduler OFF. Release also represents a failed spawn.
Reserve ==
    /\ worker = "pending" /\ gate # "sealed"
    /\ worker' = "reserved"
    /\ UNCHANGED <<client, socket, ctl, data>>
RunJob ==
    /\ worker = "reserved" /\ worker' = "running"
    /\ UNCHANGED <<client, socket, ctl, data>>
FinishJob ==
    /\ worker \in {"reserved", "running"} /\ worker' = "done"
    /\ rows' = IF worker = "running" THEN rows \cup {"job"} ELSE rows
    /\ UNCHANGED <<client, socket, ctl, keys, logs>>

CloseAdmission ==
    /\ phase = "idle" /\ phase' = "control"
    /\ UNCHANGED <<gate, conflict, image, failed, env, data>>
Pause ==
    /\ phase = "control" /\ phase' = "drain" /\ gate' = "paused"
    /\ UNCHANGED <<conflict, image, failed, env, data>>
Seal ==
    /\ phase = "drain"
    /\ \A i \in Writers : client[i] # "running"
    /\ socket \notin {"queued", "login", "cleanup"}
    /\ gate' = "sealed" /\ phase' = "check"
    /\ conflict' = (worker = "running" \/
                   (worker = "reserved" /\ Fault # "LateWorker"))
    /\ UNCHANGED <<image, failed, env, data>>

\* Successful session, scheduler, XA and visibility checks. Abort below
\* covers rejected checks, timeouts and SQL errors up to the cut.
Check ==
    /\ phase = "check" /\ ~conflict /\ phase' = "preload"
    /\ UNCHANGED <<gate, conflict, image, failed, env, data>>
Preload ==
    /\ phase = "preload" /\ phase' = "flush"
    /\ keys' = IF Fault = "SkipPreload" THEN keys ELSE rows
    /\ UNCHANGED <<rows, logs, gate, conflict, image, failed, env>>
FlushLogs ==
    /\ phase = "flush" /\ phase' = "ready" /\ logs' = rows
    /\ UNCHANGED <<rows, keys, gate, conflict, image, failed, env>>
Cut ==
    /\ Fault # "DisableCut"
    /\ phase = "ready" /\ phase' = "release"
    /\ image' = [contents |-> rows, index |-> keys, durable |-> logs]
    /\ UNCHANGED <<gate, conflict, failed, env, data>>
\* MySQL can report a preload failure in a result row after SQL success.
BadStatus ==
    /\ phase = "preload" /\ failed' = TRUE
    /\ phase' = IF Fault = "IgnoreStatus" THEN "flush" ELSE "release"
    /\ UNCHANGED <<gate, conflict, image, env, data>>
Abort ==
    /\ phase \in {"control","drain","check","preload","flush","ready"}
    /\ phase' = "release" /\ failed' = TRUE
    /\ UNCHANGED <<gate, conflict, image, env, data>>
Resume ==
    /\ phase = "release" /\ phase' = "done"
    /\ gate' = IF failed /\ Fault = "SkipResume" THEN gate ELSE "open"
    /\ UNCHANGED <<conflict, image, failed, env, data>>

Capture == CloseAdmission \/ Pause \/ Seal \/ Check \/ Preload \/ FlushLogs
           \/ Cut \/ BadStatus \/ Abort \/ Resume
Environment == (\E i \in Writers : Dispatch(i) \/ Commit(i))
               \/ SocketStep \/ Reserve \/ RunJob \/ FinishJob
Finished == phase = "done" /\ socket = "gone" /\ worker = "done"
            /\ \A i \in Writers : client[i] = "done"
Next == Capture \/ Environment \/ (Finished /\ UNCHANGED vars)
Spec == Init /\ [][Next]_vars /\ WF_vars(Next)

Quiescent == phase \in {"preload","flush","ready"} =>
    /\ gate = "sealed" /\ worker \notin {"reserved","running"}
    /\ socket \notin {"queued","login","cleanup"}
    /\ \A i \in Writers : client[i] # "running"
Consistent == image # Empty =>
    /\ image.contents = image.index /\ image.contents = image.durable
    /\ image.contents \subseteq rows
\* Compare before Resume allows later source writes.
Complete == phase = "release" /\ ~failed => image.contents = rows
NoFailedImage == failed => image = Empty
Released == phase = "done" => gate = "open"
Immutable == [][image # Empty => image' = image]_vars
Progress == <>Finished

\* Reach.cfg asks TLC for a counterexample, separately from Fixed.cfg.
ReturnedImage == Finished /\ gate = "open" /\ ~failed /\ image.contents # {}
NoReturnedImage == ~ReturnedImage
=============================================================================
