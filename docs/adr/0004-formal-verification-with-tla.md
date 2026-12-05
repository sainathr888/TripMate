# ADR 0004: Formal verification with TLA+

Status: accepted

## Context
Optimistic concurrency bugs (lost updates, transitions from stale state) are hard to cover with example tests.

## Decision
`specs/tla/TripLifecycle.tla` models concurrent writers using `expectedVersion`. TLC checks `NoLostUpdates`, `LegalSteps`, `FinalAbsorbing` and `VersionMonotonic` in CI. Removing the version check from the model makes TLC fail `NoLostUpdates`.

## Consequences
Concurrency changes must update the model first. Bounded model checking (3 writers, 7 versions) gives strong evidence, not a proof for unbounded runs. Lean proofs are tracked in the backlog.
