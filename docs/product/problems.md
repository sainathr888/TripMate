# Problem portfolio

Every problem is a **hypothesis** until it has evidence on its issue. Ratings change only through MRs.

## Rubric
Each criterion is scored 1-5. **Score = total / 3** (out of 10). A 10 needs every criterion at 5: a precise statement, high stakes, every trip, a direct money saving, solvable by software alone, and no existing solution.

| Criterion | 1 | 5 |
|---|---|---|
| Clarity | Vague feeling ("unsafe") | Who, when and the exact failure are explicit |
| Severity | Mild annoyance | Money, safety or the trip itself at stake |
| Frequency | Rare | Every trip |
| Willingness to pay | Nice to have | Directly saves or earns money |
| Solvability by software | Needs ops or regulation | Software alone moves the needle |
| Differentiation | Crowded, well served | No good existing option |

## North-star problem (9.3)
> **Solo travellers can't turn a fixed-capacity booking into a shared one with people they trust to show up.**

This combines #15 (cost), #16 (trust) and #21 (commitment). Each one alone leaves the trip unshared: savings without trust don't happen, and trust without commitment collapses. Together they score Clarity 5, Severity 5, Frequency 4, WTP 5, Solvability 4, Differentiation 5, for 28/30 = **9.3**.

It isn't a 10 because not every trip needs fixed capacity (Frequency), and filling pools depends on liquidity in a corridor, not on software alone (Solvability). [PRD 0001](prd/0001-crew-shared-capacity-pools.md) targets this problem.

## Top 5
| Rank | # | Problem (reframed) | Clar | Sev | Freq | WTP | Solv | Diff | Score |
|---|---|---|---|---|---|---|---|---|---|
| 1 | #21 | Strangers sharing a booking have no way to commit, so one drop-out breaks the plan | 5 | 4 | 4 | 4 | 5 | 5 | **9.0** |
| 2 | #15 | Solo travellers pay for seats and beds they cannot fill | 5 | 4 | 4 | 5 | 4 | 4 | **8.7** |
| 3 | #16 | Solo travellers cannot verify a stranger before committing to share a car, room or day | 5 | 5 | 4 | 4 | 4 | 3 | **8.3** |
| 4 | #20 | Solo travellers cannot find a compatible companion for a specific place and time | 5 | 4 | 4 | 3 | 3 | 4 | **7.7** |
| 5 | #25 | No one knows a solo traveller's plan or location when something goes wrong | 5 | 5 | 2 | 3 | 4 | 3 | **7.3** |

**Build order:** #15 → #16 → #21 together make up the MVP (the north star). #20 comes next and reuses the same profiles and reviews. #25 follows once trips and crews exist.

## 1. #21 Strangers sharing a booking have no way to commit, so one drop-out breaks the plan

### Problem statement
When 2-5 solo travellers who met online agree to share a fixed-capacity booking, **no one is bound to the plan**. Anyone can drop out at no cost up to departure. The others then pay a higher share or lose the booking. Whoever fronted the money has to chase repayment.

### Original statement
> (Brainstormed; absorbs #22) Shared plans with near-strangers are fragile, and settling money with them is awkward.

### Who and when
Every shared-cost plan between people who don't already know each other. Drop-outs cluster in the 72 hours before departure.

### Example (illustrative numbers)
Five people agree to split a Rs 13,000 SUV (Rs 2,600 each). Two drop out the night before. The remaining three now pay Rs 4,333 each (+67%), or the organiser cancels and eats the deposit.

### Root causes
- No stake: joining costs nothing, so leaving costs nothing.
- The split is agreed verbally in chat, with no record and no enforcement.
- The organiser carries all the financial risk.

### Current workarounds
Advance UPI transfers to the organiser on trust, "no refunds" messages in WhatsApp groups, and Splitwise after the trip.

### Rating
| Criterion | Score | Why |
|---|---|---|
| Clarity | 5 | One mechanism with an exact failure (a drop-out leads to a share increase or a lost booking) |
| Severity | 4 | Direct money loss plus a collapsed trip |
| Frequency | 4 | Every pool among strangers is exposed |
| Willingness to pay | 4 | Removes the main risk of sharing; a deposit is a natural fee point |
| Solvability by software | 5 | A deposit, escrow, re-pricing and a waitlist are pure software |
| Differentiation | 5 | Nothing on the market binds strangers to a shared booking |
| **Total** | **27/30 = 9.0** | |

**Why not 10:** Frequency: it only arises once people pool (#15). WTP: travellers may resist deposits until trust (#16) exists.

### Validation
- **Success signal:** In the concierge test, the drop-out rate after confirming is under 15% with a deposit, against our expectation of over 30% without one.
- **Kill criterion:** Drop-outs are already rare (under 10%) without any mechanism.

## 2. #15 Solo travellers pay for seats and beds they cannot fill

### Problem statement
A solo traveller who needs a **fixed-capacity resource** (a self-drive car, a cab for a day, a private room or villa, a boat, a guide) pays for **all of the capacity** or downgrades to a worse, sometimes less safe option. That's because there is no way to find travellers going **the same route on the same dates** in time to share it.

### Original statement
> Trip is expensive when travelling alone. Ex: Car rental can accommodate 5 people but if travelling alone, I will have to book a scooty which still had place for one more who could have shared the cost and car travel would be even cheaper if 5 people come.

### Who and when
Solo travellers aged 20-35 on 2-7 day trips. The pain is sharpest for self-drive road trips and private stays in popular corridors (for example Bengaluru to Coorg).

### Example (illustrative numbers)
A 3-day Bengaluru-Coorg self-drive SUV costs about Rs 13,000 with fuel. Alone, that's Rs 13,000. Split five ways, it's Rs 2,600, an 80% saving. Today the traveller rides 260 km on a scooter instead.

### Root causes
- Fixed capacity with per-booking (not per-seat) pricing.
- Demand is fragmented: overlapping travellers exist but can't see each other.
- Discovery is too slow: travel groups surface matches after the booking is already made.

### Current workarounds
Facebook and WhatsApp travel groups, hostel notice boards, BlaBlaCar (intercity rides only), or downgrading to a scooter or bus.

### Rating
| Criterion | Score | Why |
|---|---|---|
| Clarity | 5 | Who, resource, mechanism and saving are all explicit |
| Severity | 4 | Up to 80% overspend, or a worse and riskier mode of travel |
| Frequency | 4 | Every solo trip that needs a car or private stay |
| Willingness to pay | 5 | The saving is cash in hand, so a cut of it is easy to justify |
| Solvability by software | 4 | Matching plus listing is software; liquidity (enough overlapping travellers) is the risk |
| Differentiation | 4 | Ride-sharing covers intercity seats only; nothing covers renting a car or stay together |
| **Total** | **26/30 = 8.7** | |

**Why not 10:** Solvability depends on liquidity, which needs a dense launch corridor. Frequency: not every solo trip needs fixed capacity.

### Validation
- **Success signal:** At least 60% of concierge pools fill to capacity, and the median saving is at least 30%.
- **Kill criterion:** Fewer than 1 in 3 interviewees would share a car or stay with a verified stranger even at a 50% saving.

## 3. #16 Solo travellers cannot verify a stranger before committing to share a car, room or day

### Problem statement
Before agreeing to share a car, room or day with someone met online, a solo traveller **can't check who the person is or how they behaved with past co-travellers**. So they either don't share, giving up the savings in #15, or they share blind and take on personal risk. Women travelling solo feel this most.

### Original statement
> Trip is unsafe for solo travellers.

### Who and when
Every solo traveller at the moment they decide whether to share with or meet a stranger. Women solo travellers especially.

### Example (illustrative numbers)
A woman finds a car-share post for Gokarna from a profile with no photo. She can't verify the person, so she books a bus alone, and the four other seats in that car stay empty.

### Root causes
- Identity is unverified across chat apps and social groups.
- No portable reputation: reviews from past trips don't follow a person.
- No safe defaults, such as women-only groups or verified-only pools.

### Current workarounds
Checking Instagram profiles, mutual friends, meeting in public first, and women-only WhatsApp groups.

### Rating
| Criterion | Score | Why |
|---|---|---|
| Clarity | 5 | One decision moment, two missing signals (identity, reputation) |
| Severity | 5 | Personal safety |
| Frequency | 4 | Every sharing decision |
| Willingness to pay | 4 | Verification is a credible premium or deposit justification |
| Solvability by software | 4 | ID verification plus reviews are off-the-shelf software |
| Differentiation | 3 | Verification exists in dating apps, not tied to travel plans |
| **Total** | **25/30 = 8.3** | |

**Why not 10:** Differentiation: verification alone is copyable; it wins only bundled with pools (#15) and commitment (#21).

### Validation
- **Success signal:** With verified profiles and reviews, at least 60% of interviewees would share. Under 10% of concierge participants back out after seeing a co-traveller's profile.
- **Kill criterion:** Verification does not change willingness to share.

## 4. #20 Solo travellers cannot find a compatible companion for a specific place and time

### Problem statement
A solo traveller wants company for **a specific part of a trip** (a trek, a day trip, an evening) but can't find someone who matches all three of: **the same place, an overlapping time window, and a compatible pace, budget and habits**. Existing tools match on only one of these. So the traveller either goes alone and feels awkward (#19), or travels with someone who turns out to be a poor fit (#23).

### Original statement
> Difficult to find companion with a shared interest at that point in time.  (Also absorbs #19 "Feeling awkward at a new place alone" and #23 "companion mismatch".)

### Who and when
Solo travellers before a trip (planning a shared segment) and during it ("who's in Hampi tomorrow?").

### Example (illustrative numbers)
On a Hampi trip, a traveller asks in a 4,000-member group for a sunrise-hike partner. The replies come two days later, from people in other cities.

### Root causes
- Groups match on place, apps match on interests; nothing matches place, time and compatibility together.
- Profiles lack the attributes that predict friction (pace, budget, smoking or drinking, sleep schedule).

### Current workarounds
Facebook and Reddit buddy posts, Couchsurfing hangouts, hostel common rooms, Bumble BFF.

### Rating
| Criterion | Score | Why |
|---|---|---|
| Clarity | 5 | Three explicit matching dimensions |
| Severity | 4 | Missed experiences, loneliness, or conflict mid-trip |
| Frequency | 4 | Most solo trips |
| Willingness to pay | 3 | People pay for experiences, less for introductions |
| Solvability by software | 3 | Matching is software; liquidity at a given place and time is the hard part |
| Differentiation | 4 | No one matches place, time and compatibility together |
| **Total** | **23/30 = 7.7** | |

**Why not 10:** WTP is weaker than for money problems. Liquidity is harder than in #15 because time windows are narrower.

### Validation
- **Success signal:** In one corridor, at least 30% of posted plans get a match, and at least 70% of matched pairs would travel together again.
- **Kill criterion:** Travellers prefer to meet people on the spot (hostels) and won't plan ahead.

## 5. #25 No one knows a solo traveller's plan or location when something goes wrong

### Problem statement
When a solo traveller is sick, lost, injured or harassed, **no one nearby or at home knows their plan or where they are**, and they don't know whom to contact locally. Help comes late, or not at all.

### Original statement
> (Split from "Trip is unsafe for solo travellers".)

### Who and when
Solo travellers on treks, in remote areas and late at night.

### Example (illustrative numbers)
A trekker sprains an ankle on a remote trail with no signal. Family only expected a call "sometime this week", so no one notices for two days.

### Root causes
- Live location sharing is manual and isn't linked to an expected itinerary.
- No missed-check-in escalation.
- Local emergency contacts are unknown.

### Current workarounds
WhatsApp live location, telling family the plan, Google Maps location sharing.

### Rating
| Criterion | Score | Why |
|---|---|---|
| Clarity | 5 | Clear trigger and failure (no one knows) |
| Severity | 5 | Life and limb |
| Frequency | 2 | Rare per trip, but it happens |
| Willingness to pay | 3 | Families might pay; travellers underestimate the risk |
| Solvability by software | 4 | Check-ins tied to the plan, with escalation, are software |
| Differentiation | 3 | Generic location sharing exists; nothing is plan-aware |
| **Total** | **22/30 = 7.3** | |

**Why not 10:** Frequency is low, and willingness to pay is weak until something goes wrong.

### Validation
- **Success signal:** At least 50% of solo-trekker interviewees would turn on plan-based check-ins.
- **Kill criterion:** Existing location sharing is judged good enough.

## Not in the Top 5
| # | Problem | Original | Clar | Sev | Freq | WTP | Solv | Diff | Score | Why not now |
|---|---|---|---|---|---|---|---|---|---|---|
| #18 | One broken booking cascades through a multi-leg trip | Planning is difficult as Flights + Connecting Flights + Places + ... | 2 | 3 | 4 | 3 | 3 | 1 | 5.3 | Crowded (TripIt, Wanderlog, AI planners). Revisit as a crew feature. |
| #24 | Tourist pricing and scams | (Brainstormed) | 4 | 3 | 3 | 2 | 2 | 2 | 5.3 | A feature of pools later: fair-price ranges from past members. |
| #17 | Promoted spots instead of local culture | Lack of travel experience to a place ... | 3 | 2 | 4 | 2 | 3 | 1 | 5.0 | Crowded. An experienced co-traveller (#20) may solve it better. |

## Merged
| # | Merged into | Reason |
|---|---|---|
| #19 | #20 | Feeling awkward alone is the emotional side of finding a companion |
| #23 | #20 | Mismatch is the compatibility part of matching |
| #22 | #21 | Settlement is part of the commitment mechanism |
