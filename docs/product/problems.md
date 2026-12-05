# Problem portfolio

Every problem starts as a hypothesis. Ratings change only through MRs. Evidence goes on the issue.

## Rubric
Each criterion is scored 1-5. **Score = total / 3** (out of 10).

| Criterion | 1 | 5 |
|---|---|---|
| Clarity | Vague feeling ("unsafe") | Specific who, when, and what breaks |
| Severity | Mild annoyance | Money, safety or the trip itself at stake |
| Frequency | Rare | Every trip |
| Willingness to pay | Nice to have | Directly saves or earns money |
| Solvability by software | Needs ops or regulation | Software alone moves the needle |
| Differentiation | Crowded, well served | No good existing option |

## Ratings
| # | Problem | Clar | Sev | Freq | WTP | Solv | Diff | Score | Priority |
|---|---|---|---|---|---|---|---|---|---|
| #20 | No compatible companion at the right place and time | 4 | 4 | 4 | 3 | 3 | 4 | **7.3** | 1 |
| #21 | A co-traveller drops out and the shared plan collapses *(brainstormed)* | 4 | 4 | 3 | 3 | 4 | 4 | **7.3** | 1 |
| #15 | Solo travellers pay for capacity they can't use | 4 | 3 | 4 | 4 | 3 | 3 | **7.0** | 1 |
| #22 | Settling shared costs with strangers *(brainstormed)* | 4 | 2 | 4 | 2 | 5 | 1 | 6.0 | 2 |
| #23 | Companion mismatch mid-trip *(brainstormed)* | 3 | 3 | 3 | 2 | 3 | 4 | 6.0 | 2 |
| #25 | No one knows where I am in an emergency *(split from #16)* | 4 | 5 | 1 | 3 | 3 | 2 | 6.0 | 2 |
| #16 | "Unsafe for solo travellers", reframed as trust in strangers | 1 | 5 | 3 | 3 | 2 | 2 | 5.3 | 1 (enabler) |
| #18 | Planning is hard, reframed as cascading disruption | 2 | 3 | 4 | 3 | 3 | 1 | 5.3 | 3 |
| #19 | Feeling awkward alone | 2 | 2 | 4 | 2 | 3 | 3 | 5.3 | 2 |
| #24 | Tourist pricing and scams *(brainstormed)* | 4 | 3 | 3 | 2 | 2 | 2 | 5.3 | 3 |
| #17 | Sponsored spots instead of local culture | 3 | 2 | 4 | 2 | 3 | 1 | 5.0 | 3 |

#16 and #18 are rated **as originally stated**. Their reframed versions would score about 2 points higher on clarity.

## Synthesis
- **One cluster, one product.** #15, #19, #20, #21, #22 and #23 are the same need: *a solo traveller wants a temporary, trusted crew for one part of a trip*. Saving money (#15) is the concrete, measurable reason to match. Company (#19, #20) is why people come back.
- **Trust is the gate, not a feature.** Until #16 is solved, nobody shares. It has priority 1 despite its low score.
- **Commitment is the hidden killer.** #21 wasn't in the original list but decides whether pools survive until departure.
- **Not now:** #17 (discovery) and #18 (planning) are crowded markets (Google, TripAdvisor, Wanderlog, AI planners). Revisit them as features of the crew product: an experienced co-traveller doubles as a guide.

The first PRD is [0001 Crew](prd/0001-crew-shared-capacity-pools.md) (#26).
