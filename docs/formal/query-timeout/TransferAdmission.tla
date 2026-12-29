----------------------- MODULE TransferAdmission -----------------------
EXTENDS Naturals, FiniteSets
CONSTANT Fault
VARIABLES phase, occupied, closed
vars == <<phase, occupied, closed>>

Clients == 1..3
Compatible == {1, 2}
Pending == {"checking", "waiting", "retiring"}
Targets == {i \in Clients : phase[i] \in Pending}
Owners == {i \in Clients : phase[i] = "owned"}
Finished == \A i \in Clients : phase[i] = "done"

\* One local fork holds the only slot at startup.
Init == /\ phase = [i \in Clients |-> "queued"]
        /\ occupied = TRUE
        /\ closed = FALSE

Move(i, to) == /\ phase' = [phase EXCEPT ![i] = to]
               /\ UNCHANGED <<occupied, closed>>

Start(i) == /\ phase[i] = "queued" /\ ~closed
            /\ (Targets = {} \/ Fault = "Unlimited")
            /\ Move(i, "checking")

Check(i) == /\ phase[i] = "checking"
            /\ Move(i, IF i \in Compatible \/ Fault = "SkipCheck"
                       THEN "waiting" ELSE "retiring")

Reserve(i) == /\ phase[i] = "waiting" /\ ~closed
              /\ ~occupied /\ Owners = {}
              /\ Move(i, "owned")

\* Deadline, parent closure, or launch failure. Retain the turn until exit.
Cancel(i) == /\ phase[i] \in {"queued", "checking", "waiting"}
             /\ Move(i, IF phase[i] = "queued" THEN "done" ELSE "retiring")

Finish(i) == /\ phase[i] \in {"retiring", "owned"}
             /\ Move(i, "done")

Next == \/ \E i \in Clients : Start(i) \/ Check(i) \/ Reserve(i) \/ Cancel(i) \/ Finish(i)
        \/ /\ occupied /\ occupied' = FALSE /\ UNCHANGED <<phase, closed>>
        \/ /\ ~closed /\ closed' = TRUE /\ UNCHANGED <<phase, occupied>>
        \/ /\ Finished /\ UNCHANGED vars

Spec == Init /\ [][Next]_vars /\ WF_vars(Next)
Bounded == Cardinality(Targets) <= 1
Checked == Owners \subseteq Compatible
Capacity == Cardinality(Owners) + (IF occupied THEN 1 ELSE 0) <= 1
Drained == <>Finished
=======================================================================
