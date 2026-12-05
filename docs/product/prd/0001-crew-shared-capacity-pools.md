# PRD 0001: Crew, shared-capacity trip pools

- **Status:** Draft. Moves to Approved only through an MR, once the gate in #26 is met.
- **Tracking issue:** #26
- **Problems:** north star = #15 + #16 + #21 (see `docs/product/problems.md`); #20 next

## Problem
A solo traveller who needs a fixed-capacity resource (a car rental, cab, room or boat) pays for empty seats or downgrades, because they can't find trustworthy people going to the same place at the same time (#15, #20). When they do find people, plans collapse once someone drops out (#21).

## Users
- **Primary:** solo travellers aged 20-35 on short trips (2-7 days) in dense corridors. Launch corridor: TBD. Candidates are Bengaluru to Coorg, Chikmagalur or Gokarna.
- **Secondary:** the *organiser*, the person who already has a booking with spare capacity.

## Product shape
A **Pool** is one shared, fixed-capacity resource with:
- a place
- a time window
- a capacity
- a total cost
- a cancellation policy

Travellers join a Pool rather than matching on profiles. A concrete shared plan converts better and avoids the dating-app dynamic.

### Pool lifecycle (to become `specs/statecharts/pool-lifecycle.json`)
```
open --join/leave--> open
open --fill--> full
full --leave--> open
full --confirm--> confirmed
open|full --cancel--> cancelled
confirmed --start--> ongoing
ongoing --settle--> settled
```
Final states: `settled`, `cancelled`.

### Invariants (TLA+ / property tests)
- **NoOverbooking:** members ≤ capacity in every state, including concurrent joins.
- **SplitConserved:** the per-member shares always add up to the total cost.
- **DepositConserved:** every deposit ends up either refunded or applied, never lost.

## Requirements (MVP)
| # | Requirement | Problem |
|---|---|---|
| R1 | An organiser creates a Pool: resource type, place, window, capacity, total cost | #15 |
| R2 | A traveller browses Pools by place and date and requests to join | #20 |
| R3 | Members can see each other's verified identity (phone plus government ID) and reviews from past pools before they confirm | #16 |
| R4 | Optional women-only Pools | #16 |
| R5 | Joining takes a refundable commitment deposit. A drop-out after `confirm` forfeits it to the remaining members | #21 |
| R6 | If a member leaves before `confirm`, the Pool reopens and the waitlist is offered the seat first | #21 |
| R7 | The cost split is fixed when someone joins. Settlement happens in the app (UPI) | #21 |
| R8 | Post-trip mutual reviews, plus "would travel again" | #16, #20 |

## Non-goals (MVP)
Itinerary planning (#18), discovery (#17), price guides (#24), emergency check-ins (#25), and in-app booking of the resource (the organiser books it externally).

## Success metrics
| Metric | Target (concierge → MVP) |
|---|---|
| Pool fill rate (pools reaching `full`) | ≥ 60% |
| Drop-out after `confirm` | < 15% |
| Median saving per member vs. going solo | ≥ 30% |
| "Would travel with this crew again" | ≥ 70% |
| Safety incidents reported | 0 tolerated; each one reviewed |

## Risks
- **Liquidity:** too few overlapping travellers. Mitigation: start in one dense corridor, with weekend trips only.
- **Trust or safety incident:** mitigated by verification, women-only pools and reviews. Emergency features (#25) follow soon after MVP.
- **Disintermediation:** members swap numbers and leave the app. That's acceptable early on, because the app's value is the trust layer and the deposit.

## Open questions
1. Which launch corridor and resource first: car rentals or stays?
2. Is the deposit a fixed amount or a percentage of the member's share?
3. Which ID verification provider, and what does it cost per user?
4. Does the organiser need to be verified before the Pool goes live?

## Validation plan (before Approved)
1. Interview at least 15 solo travellers. Record the findings on #15, #16, #20 and #21.
2. Concierge test: run 10 pools by hand (a form plus WhatsApp) in one corridor, with and without a deposit. Measure the metrics above.
