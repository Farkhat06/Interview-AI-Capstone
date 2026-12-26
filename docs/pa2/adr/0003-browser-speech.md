# ADR-0003: Use browser speech recognition

Status: accepted, 26 December 2026

## Context

Students should answer out loud. Audio is sensitive and large.

## Decision

Use the Web Speech API in the browser and send only text to our server. If it is missing or blocked, show a text box.

## Alternatives

| Option | For | Against |
|---|---|---|
| **Browser speech API** | Free; no audio on our server; words appear live | Quality depends on the browser; some browsers process audio in their own cloud |
| Paid cloud speech service | Better and even quality | Cost per minute; audio leaves the device through us |
| Model on our server | Full control | Needs far more memory than the 512 MB of the small plan |

## Consequences

- Good: no audio storage and no speech cost.
- Bad: voice does not work in every browser, and mistakes in the transcript can lower a score (R-07).

Requirements: FR-05, NFR-07
