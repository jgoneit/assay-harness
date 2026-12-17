---
name: decision-table
description: Pin down what a change must do when the rules it touches have several conditions or the request leaves behaviour unstated. Produces a decision table, the gaps a request rarely states, and the questions only the person can answer, each with a recommended answer. Use before or while building such a change, or when the user asks for a spec, a decision table, or spec-driven development.
---

# decision-table

A good result has three parts.

- **A decision table**: one row for each combination of conditions that matters, with the expected result or error. Each row becomes a test, and the person can verify intent from the table without reading code.
- **The gaps a request rarely states**, each answered in the table or turned into a question: counts and ownership; lifecycle (creation, change, end); concurrency; allowed and unique values; what is left behind after a failure.
- **Questions for the person**, asked together and once, each with a recommended answer and why. What running the code or reading its git history can settle is not a question.

Answers become rows, and rows become tests. Enduring domain knowledge that cannot be a test goes in `docs/domain/<area>.md`, 10 to 20 lines per area.

## Where it lives

- Single-PR work: summarize the table in the `assay-harness` brief's `<details>` fold (`$(git rev-parse --path-format=absolute --git-path assay-harness)/brief.md`).
- Multi-PR work: keep the table, PR slices, and open questions in one issue comment (ask the person before creating or editing a public issue). Until then, keep it in `$(git rev-parse --path-format=absolute --git-path assay-harness)/spec-<name>.md` (never committed).
- Questions still open at finish go under `정해 주세요` (Please decide) as `[ASK]`.
