# ADR-0001: Claude scores first, built-in rules as a fallback

Status: accepted, 26 December 2026

## Context

Scoring free-form answers needs language understanding, but an external model can be slow, unavailable or return a bad reply. An interview must not stop because of that.

## Decision

Ask Claude for the four rubric parts as JSON. If anything goes wrong, score the same four parts with rules in `scoring.go`. The final score is always calculated by our code.

## Alternatives

| Option | For | Against |
|---|---|---|
| Claude only | Best understanding of meaning | Interview stops when the API does; every test costs money |
| Rules only | Free, fast, repeatable | Looks at words, not meaning; can be tricked |
| Own trained model | No external service | No training data and no time in a 10-week course |
| **Claude with rules as fallback** | Works without a key or network | Two scoring paths can disagree |

## Consequences

- Good: the app runs and can be tested without a key; NFR-03 is met.
- Bad: scores from the two paths are not directly comparable, so the evaluation has to measure both.

Requirements: FR-06, FR-07, NFR-02, NFR-03, NFR-09
