# Midterm review: progress report

Student: Farit Farkhat, SE-2409 (individual project). State on 26 December 2026.

The core scenario works from registration to the report; the steps are in [demo.md](demo.md) and the screens in [screens/](screens/). It comes mostly from the Team Tribe prototype (commits up to `0c275a3`). The individual stage added the items below. AI use is recorded in [../ai-log.md](../ai-log.md).

## Finished since tag `pa2`

| Item | Before | Now | Tests |
|---|---|---|---|
| PB-02 | A slow Claude call could take 90 s; cost was not recorded | Each call stops after 20 s and the built-in rules score the answer; tokens and cost are logged | `ai_test.go` |
| PB-03 | The same answer sent twice was scored as the answer to the next question; deletion had no test | The browser sends the question number, and the store saves an answer only once; deletion and early end are tested | `flow_test.go` |
| PB-04 | Unlimited password guesses | 5 failures in 15 minutes block the account | `limit_test.go` |
| Bug fix | A tip quoted "0.2 seconds" as "2 seconds" | Decimal numbers stay whole | `TestQuoteKeepsDecimals` |
| Profession | No "DevOps engineer" in the list | Added by Farkhat in `3e2ccb9`, following steps from an AI assistant | Checked by hand |

## Tests

23 test functions pass (12 at tag `pa2`). Statement coverage is 75.2% (65.8% at tag `pa2`).

Farkhat completed a five-question interview as a DevOps engineer and got 40 of 100. It showed two limits: the offline rules gave 37 to the answer "I like it", so weak answers score too high, and the new profession gets general questions because it has none of its own. PB-07 and PB-09 will measure the first limit against human scores.

## Progress against the plan

Planned value is counted in expected hours from the [backlog](../pa2/backlog.md).

| Measure | Value |
|---|---|
| Finished | 15.8 of 119.5 h (13%), 3 of 12 items |
| Planned by 27 December | 0 h: sprint S1 starts on 28 December |
| Schedule variance by date | +15.8 h |
| Finished from the scope of milestone M2 (PB-01 to PB-06) | 15.8 of 44.3 h (36%), so 28.5 h of M2 remain |
| Cost variance, hours | 15.8 − 0.5 = about +15.3 h. Own work: about 0.25 h reported by Farkhat, plus about 0.25 h for the DevOps change, estimated from message times. An AI assistant wrote most of the code, so this shows AI use, not faster work |
| Cost variance, money | $0 planned, $0 spent |
| Velocity | Not known yet: no sprint has finished |

![Burndown chart](burndown.png)

The chart is drawn by [burndown.py](burndown.py). The revised sprints are in [project-plan.md](../pa2/project-plan.md), and the updated risks in [risk-register.md](../pa2/risk-register.md).
