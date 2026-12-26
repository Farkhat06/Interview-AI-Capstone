# Project plan

Week dates count from 30 November 2026, because PA2 opened on 14 December in week 3 of the course. Check them against Moodle.

| Week | Dates | Work | Milestone or result |
|---|---|---|---|
| 1 | 30 Nov – 6 Dec | PA1: problem definition and related work | Draft of PA1 |
| 2 | 7 – 13 Dec | PA1: related work; review of the existing prototype | PA1 |
| 3 | 14 – 20 Dec | PA2: requirements and first diagrams | Draft requirements |
| 4 | 21 – 27 Dec | PA2: design, risks, proof of concept | M1: PA2 and tag pa2 |
| 5 | 28 Dec – 3 Jan | PB-01 (start), PB-02, PB-03 | Safer scoring calls |
| 6 | 4 – 10 Jan | PB-01 (finish), PB-04, PB-05, PB-06 | M2: prototype for midterm review |
| 7 | 11 – 17 Jan | PB-07, PB-08 | Human-rated answer set |
| 8 | 18 – 24 Jan | PB-09, PB-10 (start) | M3: scoring results |
| 9 | 25 – 31 Jan | PB-10 (finish), PB-11 | M4: release candidate, tag v1.0 |
| 10 | 1 – 7 Feb | PB-12 | M5: final submission and defence |

**Effort.** 120 hours for weeks 5–10. At 24 hours a week there are 144 hours, so the reserve is 24 hours (17%). The 24 hours a week and the 30 November start are approximate.

**Sprints.** Weeks 5–10 are six one-week sprints. PB-01 is split 10 + 7 hours, and PB-10 is split in half.

| Sprint | Week | Items | Hours of 24 | Sprint result |
|---|---|---|---|---|
| S1 | 5 | PB-01 (start), PB-02, PB-03 | 21.7 | Safer scoring calls |
| S2 | 6 | PB-01 (finish), PB-04, PB-05, PB-06 | 22.7 | M2: prototype for midterm review |
| S3 | 7 | PB-07, PB-08 | 20.0 | Human-rated answer set |
| S4 | 8 | PB-09, PB-10 (start) | 16.2 | M3: scoring results |
| S5 | 9 | PB-10 (finish), PB-11 | 20.5 | M4: release candidate, tag v1.0 |
| S6 | 10 | PB-12 | 18.5 | M5: final submission and defence |

**Revised at the midterm review.** PB-02, PB-03 and PB-04 (15.8 hours) were finished before S1, so later items move up. The end date does not change.

| Sprint | Week | Items | Hours of 24 |
|---|---|---|---|
| S1 | 5 | PB-01, PB-06 | 23.3 |
| S2 | 6 | PB-05, PB-07 | 17.8 |
| S3 | 7 | PB-08, PB-09 | 17.7 |
| S4 | 8 | PB-10 | 11.7 |
| S5 | 9 | PB-11 | 14.7 |
| S6 | 10 | PB-12 | 18.5 |

**Order of work.** PB-01 → PB-05 → PB-10 → PB-11 → PB-12 is the longest chain (67 hours). PB-01 → PB-05 → PB-07 → PB-09 → PB-12 is close behind (64 hours).

**If time runs out,** cut in this order: PB-08 (follow-up questions), the accessibility part of PB-11, then the second Claude model in PB-09.

**Responsibility.** Farit Farkhat does all tasks. Two raters and ten pilot students are needed from outside.

**Definition of done.** Code is merged, CI passes, the acceptance test is automatic or recorded, and documents are updated.

## Budget

| Item | Calculation | USD |
|---|---|---|
| Pilot interviews | 20 × $0.14 | 2.80 |
| Model comparison | 60 answers × 3 repeats × 2 models | 3.25 |
| Development and demo | 40 interviews × $0.14 | 5.60 |
| Hosting | 2 months × ($7 server + $6 database) | 26.00 |
| Reserve | 20% | 7.55 |
| **Total** |  | **45.20** |

One interview: about 39,000 characters are sent, about 13,000 tokens at 3 characters per token. Seven replies are assumed to take 600 tokens each. With Claude Opus 5.5 at $4 and $20 per million tokens: 0.052 + 0.084 = **$0.14**. With Haiku 5.5 at $0.10 and $0.50: less than $0.01. The token figures are estimates until PB-02 adds a log.
