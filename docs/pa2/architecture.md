# Architecture

InterviewAI is one Go program. It serves the web app and a JSON API, stores data, and calls the Claude API for questions and scoring. If the call fails, built-in rules do the same job.

## Fig. 1. System context

![Fig. 1. System context](diagrams/01-context.png)

- **Purpose:** Shows who uses the system and what crosses its border.
- **Elements:** Student, visitor, browser speech services, Claude API.
- **Alternative:** Recording audio on our server was rejected (ADR-0003).
- **In the code:** app.js, ai.go
- **Source:** [01-context.mmd](diagrams/01-context.mmd)

## Fig. 2. Use cases

![Fig. 2. Use cases](diagrams/02-use-cases.png)

- **Purpose:** Shows what each actor can do.
- **Elements:** UC1–UC8; UC8 is part of UC4.
- **Alternative:** A teacher role was left out: there is no requirement for it.
- **In the code:** Routes in main.go
- **Source:** [02-use-cases.mmd](diagrams/02-use-cases.mmd)

## Fig. 3. Components

![Fig. 3. Components](diagrams/03-components.png)

- **Purpose:** Shows how the code is divided.
- **Elements:** Web app and six server files.
- **Alternative:** Separate services were rejected: one developer, one binary to deploy.
- **In the code:** One box is one file
- **Source:** [03-components.mmd](diagrams/03-components.mmd)

## Fig. 4. Scoring an answer

![Fig. 4. Scoring an answer](diagrams/04-sequence-answer.png)

- **Purpose:** Shows what happens when the model fails.
- **Elements:** Seven participants, one alternative branch.
- **Alternative:** Showing an error to the student was rejected (NFR-03).
- **In the code:** answer() and Evaluate()
- **Source:** [04-sequence-answer.mmd](diagrams/04-sequence-answer.mmd)

## Fig. 5. Data model

![Fig. 5. Data model](diagrams/05-er.png)

- **Purpose:** Shows stored data and links.
- **Elements:** Six entities.
- **Alternative:** Audio is not stored. JSON file today, tables after PB-01.
- **In the code:** Structs in store.go
- **Source:** [05-er.mmd](diagrams/05-er.mmd)

## Fig. 6. Deployment

![Fig. 6. Deployment](diagrams/06-deployment.png)

- **Purpose:** Shows where the parts run.
- **Elements:** Browser, Render, GitHub, Claude API.
- **Alternative:** GitHub Pages cannot run a Go server.
- **In the code:** render.yaml, ci.yml
- **Source:** [06-deployment.mmd](diagrams/06-deployment.mmd)

## Fig. 7. Interview states

![Fig. 7. Interview states](diagrams/07-state-interview.png)

- **Purpose:** Shows when an interview can change.
- **Elements:** Active and finished.
- **Alternative:** A paused state was rejected: an active interview can already be continued.
- **In the code:** Status in store.go
- **Source:** [07-state-interview.mmd](diagrams/07-state-interview.mmd)

To rebuild a picture: `npx -p @mermaid-js/mermaid-cli mmdc -i diagrams/01-context.mmd -o diagrams/01-context.png`
