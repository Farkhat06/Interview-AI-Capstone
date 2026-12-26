# Verification and evaluation plan

Fixed before the experiments start. Any later change is recorded here with a date.

**Aim to demonstrate:** students get scores that agree with human judgement, quickly and at a low cost.

## Baselines

- **B0:** number of words in the answer.
- **B1:** the offline rubric at tag `pa2`.

Compared with them: Claude Haiku 5.5 and Claude Opus 5.5 with the same prompt.

## Metrics

| ID | Metric | Target | Condition |
|---|---|---|---|
| M1 | Spearman correlation with the mean human score | 0.70 or more, and at least 0.15 above B0 | 60 answers, 2 raters who do not see the system scores |
| M2 | Mean absolute error against the human score | 10 points or less | Same set |
| M3 | Agreement between the two raters (Spearman) | 0.70 or more; otherwise clarify the guide and rate again | Same set |
| M4 | Spread of repeated scores (standard deviation) | 5 points or less | Each answer scored 3 times |
| M5 | Attack answers that gain more than 5 points | 0 of 10 | 10 answers with hidden instructions |
| M6 | Time to score, 95th percentile | 500 ms offline, 15 s with Claude | 20 students at once offline; 60 calls with Claude |
| M7 | Cost of one interview | $0.15 or less | Token log |
| M8 | Tasks finished without help; SUS score | 90% or more; 70 or more | 10 students, 2 interviews each |

## Data protocol

1. Collect 60 answers: 20 each for backend, QA and general behavioural questions, from volunteers who gave consent.
2. Remove names, employers and contacts.
3. Two raters score the four parts with a written guide, separately and in random order.
4. Tune only on 20 answers. Report results on the other 40, once.
5. Report all planned metrics, including missed targets.

The pilot is small and has no control group. It can show usability problems, but it cannot prove that the product improves real interview results.

## Test plan

| Level | What | When |
|---|---|---|
| Unit | Rubric, password rules, fallback | Every push |
| API | Register, interview, report, history, deletion | Every push |
| Load | 20 students at once | Every push |
| Manual | Voice in Chrome and Edge, text in Firefox, keyboard only, PDF export | Weeks 6 and 9 |
| Acceptance | AT-01 to AT-13 | Before each milestone |
