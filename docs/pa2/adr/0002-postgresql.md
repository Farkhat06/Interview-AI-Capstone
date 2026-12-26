# ADR-0002: Replace the JSON file with PostgreSQL

Status: accepted, 26 December 2026

## Context

All data is in one JSON file that is rewritten on every change. The README says that free Render hosting deletes files on every restart or deploy. The pilot needs accounts that last.

## Decision

Move `store.go` to PostgreSQL in weeks 5–6 and keep the same method names, so the handlers do not change.

## Alternatives

| Option | For | Against |
|---|---|---|
| JSON file on a paid disk | Almost no code change; $7 a month plus $0.25 per GB | Whole file is rewritten on each save; one server only |
| SQLite on a paid disk | Real transactions, simple | Still needs the paid disk and one server |
| **PostgreSQL** | Transactions, backups, survives redeploys | About 17 hours of work; paid database is $6 a month |

## Consequences

- Good: NFR-04 can be met, and two requests cannot overwrite each other.
- Bad: local setup and CI need a database.

Requirements: NFR-04, NFR-06, FR-09, FR-10
