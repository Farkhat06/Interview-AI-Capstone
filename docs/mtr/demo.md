# Demo script: one interview from start to finish

About 5 minutes. Start with `go run .` and open http://localhost:8080 in Chrome or Edge. No API key is needed: the built-in rules score the answers.

| Step | Do | Show |
|---|---|---|
| 1 | Create an account | A weak password is refused (FR-01) |
| 2 | Choose Backend developer, Junior, Mixed, Medium; start | Setup becomes five questions (FR-03, FR-04) |
| 3 | Answer question 1 by voice | The words appear as text (FR-05). If the microphone fails, press "Type instead" |
| 4 | Type: "In my course project the search was slow, so I added an index. As a result search takes 0.2 seconds instead of 3." | A specific answer gets a high score (FR-06) |
| 5 | Type: "I like teamwork." | A vague answer gets a low score, and the tip quotes it (FR-07) |
| 6 | Press "End interview" | Only answered questions are scored (FR-11); the report opens (FR-08) |
| 7 | Open History | The score is saved (FR-09) |
| 8 | Log out; enter a wrong password five times, then the right one | The account is blocked for 15 minutes (NFR-06). Do this last |

Tests, in a second terminal: `go test ./...`, then `go test -v -run "TimeLimit|Twice|FailedLogins" .`
