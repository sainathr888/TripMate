---------------------------- MODULE TripLifecycle ----------------------------
(***************************************************************************)
(* Trip lifecycle under concurrent optimistic-locking writers.             *)
(* The state machine is read from the same JSON statechart that generates  *)
(* the Go and TypeScript code, so the model cannot drift from the product. *)
(***************************************************************************)
EXTENDS Naturals, Sequences, FiniteSets, Json

CONSTANTS Writers, MaxVersion

Chart == JsonDeserialize("../statecharts/trip-lifecycle.json")
SeqToSet(s) == {s[i] : i \in DOMAIN s}
States == SeqToSet(Chart.states)
Events == SeqToSet(Chart.events)
Final == SeqToSet(Chart.final)
Transitions == SeqToSet(Chart.transitions)

EnabledEvents(s) == {t.event : t \in {x \in Transitions : x.from = s}}
Target(s, e) == (CHOOSE t \in Transitions : t.from = s /\ t.event = e).to

RECURSIVE Replay(_, _)
Replay(s, log) == IF log = <<>> THEN s ELSE Replay(Target(s, Head(log)), Tail(log))

NoSnapshot == [status |-> "none", version |-> 0]

VARIABLES status, version, log, snapshot
vars == <<status, version, log, snapshot>>

Init ==
  /\ status = Chart.initial
  /\ version = 1
  /\ log = <<>>
  /\ snapshot = [w \in Writers |-> NoSnapshot]

\* A writer loads the trip (GET /trips/{id}).
Read(w) ==
  /\ snapshot[w] = NoSnapshot
  /\ version < MaxVersion
  /\ snapshot' = [snapshot EXCEPT ![w] = [status |-> status, version |-> version]]
  /\ UNCHANGED <<status, version, log>>

\* POST /transitions with expectedVersion succeeds only on the current version.
Commit(w, e) ==
  /\ snapshot[w] # NoSnapshot
  /\ snapshot[w].version = version
  /\ e \in EnabledEvents(snapshot[w].status)
  /\ status' = Target(snapshot[w].status, e)
  /\ version' = version + 1
  /\ log' = Append(log, e)
  /\ snapshot' = [snapshot EXCEPT ![w] = NoSnapshot]

\* A stale writer gets 409 version_conflict and must re-read.
Conflict(w) ==
  /\ snapshot[w] # NoSnapshot
  /\ snapshot[w].version # version
  /\ snapshot' = [snapshot EXCEPT ![w] = NoSnapshot]
  /\ UNCHANGED <<status, version, log>>

\* A writer walks away without submitting.
Abandon(w) ==
  /\ snapshot[w] # NoSnapshot
  /\ snapshot' = [snapshot EXCEPT ![w] = NoSnapshot]
  /\ UNCHANGED <<status, version, log>>

Next ==
  \E w \in Writers :
    \/ Read(w)
    \/ Conflict(w)
    \/ Abandon(w)
    \/ \E e \in Events : Commit(w, e)

Spec == Init /\ [][Next]_vars

-----------------------------------------------------------------------------
TypeOK ==
  /\ status \in States
  /\ version \in 1..MaxVersion
  /\ log \in Seq(Events)
  /\ \A w \in Writers : snapshot[w] = NoSnapshot \/ (snapshot[w].status \in States /\ snapshot[w].version \in 1..version)

\* Every committed write is accounted for and replaying the log reproduces the
\* stored state: no update was lost or applied to a stale status.
NoLostUpdates ==
  /\ version = Len(log) + 1
  /\ status = Replay(Chart.initial, log)

\* Every status change is an edge of the statechart.
LegalSteps == [][(status' # status) => (\E t \in Transitions : t.from = status /\ t.to = status')]_vars

\* Completed and cancelled trips never change again.
FinalAbsorbing == [][(status \in Final) => (status' = status)]_vars

\* Versions only move forward, one step per accepted write.
VersionMonotonic == [][version' \in {version, version + 1}]_vars
=============================================================================
