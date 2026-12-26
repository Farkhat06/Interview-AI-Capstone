# Risk register

Owner of every risk: Farit Farkhat. Reviewed every Sunday.

Exposure = probability × (hours × $5 + direct cost). The $5 hour is an assumed value that makes hours and money comparable. Probabilities are expert estimates, not measurements.

Level: high from $35, medium from $15, low below that.

| ID | Risk | Probability | Impact, h | Direct cost, $ | Exposure, $ | Level | Response |
|---|---|---|---|---|---|---|---|
| R-01 | AI scores differ from human judgement, so feedback misleads students | 40% | 20 | 10 | 44 | High | Reduce: rate 60 answers by hand in week 7 and compare; use the best scorer; show the reason for every score |
| R-04 | Accounts and interviews are lost when free hosting restarts | 80% | 10 | 0 | 40 | High | Avoid: PostgreSQL in weeks 5–6; no pilot before that |
| R-08 | One developer: illness or exams stop the work | 30% | 25 | 0 | 38 | High | Accept with reserve: 40 h of free capacity after the midterm review; drop PB-08 first |
| R-05 | Answers with personal data go abroad without proper consent | 30% | 15 | 0 | 23 | Medium | Reduce: consent screen, no account data in prompts, delete button; confirm the rules with the supervisor |
| R-07 | Speech recognition mishears accented English and lowers the score | 50% | 8 | 0 | 20 | Medium | Reduce: word list for technical terms; let the student edit the text; measure in the pilot |
| R-09 | Not enough raters or pilot students | 40% | 10 | 0 | 20 | Medium | Reduce: invite 15 to get 10; recruit in week 6; smallest useful set is 40 answers |
| R-06 | A student hides instructions in an answer to get a high score | 40% | 8 | 0 | 16 | Medium | Reduce: mark answers as data in the prompt; 10 attack tests in week 6 |
| R-03 | Financial: API spending goes over budget because of a bug, long answers or abuse | 20% | 3 | 40 | 11 | Low | Avoid: prepaid credit without auto-reload; 8,000-character limit; token log (done); cheaper model |
| R-10 | Financial: free hosting is not enough or its terms change | 30% | 2 | 26 | 11 | Low | Transfer: paid plan ($7 server + $6 database a month); any host that runs a Go binary works |
| R-02 | Claude API is slow or down during a demo or pilot | 30% | 3 | 0 | 5 | Low | Reduced: offline fallback and 20 s limit are done and tested |
| R-11 | AI wrote most of the new code, and the student cannot explain it at a review | 40% | 10 | 0 | 20 | Medium | Reduce: small commits with one purpose each; read and run every changed file before the review |
| R-12 | Someone blocks another student's login by typing wrong passwords on purpose | 10% | 3 | 0 | 2 | Low | Accept for the pilot: the block ends after 15 minutes |

Total exposure: **$248** (at tag `pa2`: $231). R-02 went down; R-11 and R-12 are new.
