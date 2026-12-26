# AI use log

## 26 December 2026: PA2

Tool: Claude Opus 5.6 (Claude Code).

What the AI did:

- read the code, ran the app and the tests;
- drafted the PA2 report and every file in `docs/pa2`;
- wrote `poc_scoring_test.go` and the calibration answers in `testdata/calibration.json`;
- drew the diagrams from the code and took the screenshots;
- suggested the estimates, risks and evaluation targets.

What the AI did not do: rate real answers, talk to users, or give supervisor feedback.

Key prompts (translated from Russian):

1. "I have the project Interview-AI on GitHub. I need to run it and do the assignments."
2. The PA2 assignment file, sent without other text.
3. "Only one person, Farit Farkhat, SE-2409."
4. "I am the author of the code, and for the supervisor you can put Aitmukhanbetova Elvira." (Item 5 corrects the first part.)
5. "It was a group project, and now it is an individual project."

## 26 December 2026: midterm review (MTR)

Tool: Claude Opus 5.6 (Claude Code).

What the AI did:

- wrote the code and tests for PB-02, PB-03 and PB-04, and fixed quotes that cut decimal numbers;
- ran the main scenario in a browser and took the screenshots in `docs/mtr/screens`;
- drafted the progress report, the demo script, the burndown chart and the revised plan;
- gave Farkhat the steps for adding "DevOps engineer" to the professions; Farkhat made the change, ran the tests and pushed commit `3e2ccb9`;
- described the scoring limits seen in Farkhat's screenshots of that interview.

Key prompt (translated from Russian): "Next, we have one more assignment", with the MTR assignment file. The choice of PB-02, PB-03 and PB-04 was suggested by the AI.

## Earlier work

Commit `0c275a3` (13 November 2026, sprints 1–3) lists Claude Opus 5.5 as a co-author. The product itself also uses Claude to write questions and score answers.
