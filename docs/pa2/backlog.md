# Product backlog

In priority and time order. Owner of every item: Farit Farkhat. Estimate in hours: optimistic / likely / pessimistic, and expected = (O + 4L + P) / 6.

Task board: https://github.com/users/Farkhat06/projects/1

| ID | Item | Requirements | Priority | O / L / P | Expected, h | Week | Depends on |
|---|---|---|---|---|---|---|---|
| PB-01 | Move storage from JSON file to PostgreSQL | NFR-04 | Must | 10 / 16 / 28 | 17.0 | 5–6 | — |
| PB-02 | 20 s limit for model calls; log tokens and cost | NFR-02, NFR-09 | Must | 3 / 5 / 9 | 5.3 | 5 | — |
| PB-03 | Tests for deletion and early end; block double submit | FR-10, FR-11 | Must | 4 / 6 / 10 | 6.3 | 5 | — |
| PB-04 | Limit failed logins | NFR-06 | Must | 2 / 4 / 7 | 4.2 | 6 | PB-01 |
| PB-05 | AI notice, consent and updated privacy page | FR-13, NFR-07 | Must | 3 / 5 / 8 | 5.2 | 6 | PB-01 |
| PB-06 | Protect scoring from instructions hidden in answers | FR-06 | Must | 3 / 6 / 11 | 6.3 | 6 | PB-02 |
| PB-07 | Collect 60 answers and scores from two human raters | FR-06 | Must | 8 / 12 / 20 | 12.7 | 7 | PB-05 |
| PB-08 | Turn on and tune follow-up questions | FR-12 | Should | 4 / 7 / 12 | 7.3 | 7 | PB-06 |
| PB-09 | Compare length, offline rubric and two Claude models | FR-06, NFR-02 | Must | 6 / 10 / 16 | 10.3 | 8 | PB-02, PB-07 |
| PB-10 | Pilot with 10 students and SUS survey | FR-05, FR-08 | Must | 8 / 11 / 18 | 11.7 | 8–9 | PB-04, PB-05 |
| PB-11 | Fix pilot findings; accessibility check | NFR-08 | Should | 8 / 14 / 24 | 14.7 | 9 | PB-10 |
| PB-12 | Final report, demo video and defence slides | All | Must | 12 / 18 / 27 | 18.5 | 10 | PB-09, PB-11 |

Total expected effort: **120 hours**.

## State at tag `mtr`

| Item | State | Evidence |
|---|---|---|
| PB-02 | Done, 26 December 2026 | `ai.go`, `ai_test.go` |
| PB-03 | Done, 26 December 2026 | `flow_test.go`, `store.go`, `web/app.js` |
| PB-04 | Done, 26 December 2026 | `limit.go`, `limit_test.go`. The counter is in memory, so the item did not have to wait for PB-01 |
| Other items | Not started | 104 hours left; the new weeks are in [project-plan.md](project-plan.md) |

## Findings from the code review that became backlog items

- The answer request does not say which question it answers. If the browser sends the same answer twice, the second copy is scored as the answer to the next question (PB-03).
- A model call may take up to 90 seconds before the fallback starts (PB-02).
- Offline scores add a level and difficulty correction after the four parts are summed, so the parts shown in the report may not add up to the score. Claude scores do not have this correction. Both paths should use one rule (PB-09).
- Login has no limit on failed attempts (PB-04).
- The answer text goes into the prompt without marking it as untrusted data (PB-06).
