------------------------- MODULE QueryDeadline -------------------------
EXTENDS Naturals
CONSTANT Fault
VARIABLES login, bound, cmd, running, overdue, pending, first, cause, disposed
vars == <<login, bound, cmd, running, overdue, pending, first, cause, disposed>>

\* Two commands share a session ID. Each gets a fresh identity.
Init == /\ login = "prefix" /\ bound = FALSE /\ cmd = 0 /\ running = FALSE /\ overdue = FALSE
        /\ pending = {} /\ first = "none" /\ cause = "none" /\ disposed = FALSE

Greeting == /\ login = "prefix"
            /\ login' \in {"complete", "eof"}
            /\ bound' = (login' = "complete" \/ Fault = "EarlyBind")
            /\ UNCHANGED <<cmd, running, overdue, pending, first, cause, disposed>>

Enter == /\ login # "prefix" /\ first = "none" /\ running = FALSE /\ cmd < 2
         /\ cmd' = cmd + 1 /\ running' = TRUE /\ overdue' = FALSE
         /\ pending' = pending \cup {cmd'}
         /\ UNCHANGED <<login, bound, first, cause, disposed>>

Due == /\ running /\ overdue = FALSE /\ first = "none" /\ overdue' = TRUE
       /\ UNCHANGED <<login, bound, cmd, running, pending, first, cause, disposed>>

\* Completion and the timer compete under the command gate lock.
Leave == /\ running /\ first = "none"
         /\ running' = FALSE /\ overdue' = FALSE
         /\ first' = IF overdue THEN "timeout" ELSE first
         /\ cause' = IF overdue /\ Fault # "SkipLeave" THEN "timeout" ELSE cause
         /\ UNCHANGED <<login, bound, cmd, pending, disposed>>

\* A callback already queued before Stop may still run after leave or Close.
Fire(i) == /\ i \in pending
           /\ (running = FALSE \/ i # cmd \/ overdue \/ first # "none")
           /\ pending' = pending \ {i}
           /\ LET valid == running /\ i = cmd /\ overdue /\ first = "none"
              IN /\ first' = IF valid THEN "timeout" ELSE first
                 /\ cause' = IF valid \/ (Fault = "Stale" /\ running /\ i # cmd)
                                    \/ (Fault = "Late" /\ first = "close")
                              THEN "timeout" ELSE cause
           /\ UNCHANGED <<login, bound, cmd, running, overdue, disposed>>

Stop(reason) == /\ first = "none"
                /\ first' = reason /\ cause' = reason
                /\ UNCHANGED <<login, bound, cmd, running, overdue, pending, disposed>>

Dispose == /\ first # "none" /\ ~disposed /\ disposed' = TRUE
           /\ running' = FALSE /\ overdue' = FALSE
           /\ UNCHANGED <<login, bound, cmd, pending, first, cause>>

Finished == disposed /\ pending = {} /\ login # "prefix"
Next == \/ Greeting \/ Enter \/ Due \/ Leave \/ Dispose
        \/ \E i \in pending : Fire(i)
        \/ Stop("close") \/ Stop("exit")
        \/ /\ Finished /\ UNCHANGED vars

Spec == Init /\ [][Next]_vars /\ WF_vars(Next)
CompleteOnly == bound = (login = "complete")
FirstWins == cause = first
Drained == <>Finished
========================================================================
