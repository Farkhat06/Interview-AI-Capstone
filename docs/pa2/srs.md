# Requirements specification

**Purpose.** InterviewAI helps students and junior specialists practise job interviews out loud. It asks questions, scores each answer and explains how to improve it.

**Users.** Visitor (no account) and student (registered).

**Out of scope in this course.** Video, a teacher role, a mobile app, Russian and Kazakh versions.

**Assumptions.** The student has a modern browser and an internet connection. Interviews are in English.

Priorities: Must, Should, Could. Status is the state of the code at tag `mtr`; the version at tag `pa2` is in the Git history.

## Functional requirements

| ID | Requirement | Priority | Status | Acceptance test | Evidence |
|---|---|---|---|---|---|
| FR-01 | A visitor can register with name, email and a strong password | Must | Done | AT-01: valid data gives 200; a repeated email gives 409; a weak password is rejected | TestRegisterAndLogin, TestCheckPassword |
| FR-02 | A user can log in, stay logged in and log out | Must | Done | AT-02: after logout /api/me gives 401; a wrong password gives 401 | TestRegisterAndLogin |
| FR-03 | A student chooses profession, level, type and difficulty | Must | Done | AT-03: a valid setup creates an interview; an unknown difficulty gives 400 | TestFullInterview |
| FR-04 | The system asks five questions that fit the setup | Must | Done | AT-04: exactly 5 questions are asked, then the status is "finished" | TestFullInterview |
| FR-05 | Questions are read aloud; answers are spoken or typed | Must | Done | AT-05: in Chrome an answer can be given by voice; without a microphone the text box opens | Manual check |
| FR-06 | Each answer gets a score of 0–100 from four rubric parts | Must | Done | AT-06: parts stay within 0–25; a long answer does not win by length | TestPoCModelScoreIsUsed, TestLengthIsNotQuality |
| FR-07 | Each score has a reason and a tip that quotes the answer | Must | Done | AT-07: the tip contains words from the answer | TestAdviceQuotesAnswer |
| FR-08 | A final report shows score, strengths, weak spots, next steps | Must | Done | AT-08: the finished interview has a report with all four skills | TestFullInterview |
| FR-09 | A student sees past interviews and score progress | Should | Done | AT-09: a finished interview appears in history with its score | TestFullInterview |
| FR-10 | A student can delete the history or the whole account | Must | Done | AT-10: after deletion the interviews are gone and the login fails | TestDeleteHistoryAndAccount, TestDeleteKeepsOtherStudents |
| FR-11 | A student can end an interview early | Should | Done | AT-11: answered questions are scored; an interview with no answers is deleted | TestEndInterviewEarly |
| FR-12 | The interviewer asks follow-up questions | Should | Planned | AT-12: Medium gives at most 2 follow-ups, Easy gives none | Planned, week 7 (PB-08) |
| FR-13 | The student is told that AI scores the answers and gives consent | Must | Planned | AT-13: no answer text is sent to the Claude API before consent is saved | Planned, week 6 (PB-05) |
| FR-14 | The interface and questions are available in Russian and Kazakh | Could | Not in this course | AT-14: every screen has a translation | Not planned |

## Non-functional requirements

| ID | Requirement | Priority | State | How it is checked |
|---|---|---|---|---|
| NFR-01 | Speed: offline scoring answers in 500 ms or less (95th percentile) with 20 students at once | Must | Met: 32 ms | TestPoCTwentyStudentsAtOnce |
| NFR-02 | Speed: Claude scoring answers in 15 s or less (95th percentile), and falls back after 20 s at most | Must | 20 s limit met; real speed not measured | TestModelCallHasTimeLimit, live test with PB-09 |
| NFR-03 | Reliability: a model error, refusal, bad reply or timeout never stops an interview | Must | Met: 6 of 6 cases | TestPoCFallbackWhenModelFails |
| NFR-04 | Durability: accounts and interviews survive a restart and a deploy | Must | Not met on free hosting | PB-01, restart test |
| NFR-05 | Security: salted PBKDF2 hashes (210,000 rounds); session cookie is HttpOnly and Secure over HTTPS | Must | Met | TestCookieSecureBehindProxy, code review |
| NFR-06 | Security: 5 failed logins in 15 minutes block further attempts for that account | Must | Met | TestFailedLoginsBlockAccount |
| NFR-07 | Privacy: our server gets no audio; the model gets no account name or email | Must | Met by design | Code review of ai.go and app.js; test in PB-05 |
| NFR-08 | Accessibility: main flow works by keyboard; Lighthouse accessibility score is 90 or more | Should | Not measured | PB-11 |
| NFR-09 | Cost: one interview with Claude costs $0.15 or less | Should | Estimate: $0.14 | Usage log is ready; no real calls yet |
| NFR-10 | Maintainability: CI passes on every push; statement coverage is 70% or more | Should | Met: 75.2% | GitHub Actions, go test -cover |
