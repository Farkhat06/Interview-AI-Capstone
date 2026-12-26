# Proof of concept: scoring

**Riskiest part:** scoring depends on an external model. It can fail, and it can be wrong.

Run it from the repository root. No API key is needed:

```bash
go test -run PoC -v ./...
```

| Question | Test | Result on 26 December 2026 |
|---|---|---|
| Is a valid model reply used, even with extra text or parts out of range? | TestPoCModelScoreIsUsed | Yes |
| Does the interview go on when the model fails? | TestPoCFallbackWhenModelFails | Yes, in all 6 cases: error 500, limit 429, text instead of JSON, cut JSON, refusal, no reply |
| Do the rules rank answers better than counting words? | TestPoCRubricBeatsLengthBaseline | 18 of 18 pairs against 12 of 18 |
| Is offline scoring fast with 20 students at once? | TestPoCTwentyStudentsAtOnce | 100 answers: median 14 ms, 95th percentile 32 ms, maximum 42 ms (one run; varies by run and machine) |
| How much text does one interview send? | TestPoCPromptSize | 7 calls, about 39,000 characters (varies slightly between runs) |

## Limits

- The 18 calibration answers were written with an AI assistant that had seen the rubric. 18 of 18 is therefore too optimistic. It shows that the method works, not how good the scores are.
- In three of the six questions the weak answer was made the longest on purpose, to test length bias.
- The model was replaced by a local stand-in. Real Claude quality and speed have not been measured yet (PB-09).
- Times were measured on a cloud development machine, not on Render.
