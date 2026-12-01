---
name: decision-table
description: Pin down what a change must do when the rules it touches have several conditions or the request leaves behaviour unstated. Produces a decision table, the gaps a request rarely states, and the questions only the person can answer, each with a recommended answer. Use before or while building such a change, or when the user asks for a spec, a decision table or spec-driven development.
---

# decision-table

A good result has three parts.

- **A decision table**: one row for each combination of conditions that matters, with the expected result or error. Each row can become a test, and the person can check the intent from the table without reading code.
- **The gaps a request rarely states**, each answered in the table or turned into a question: counts and ownership; lifecycle (creation, change, end); concurrency; allowed and unique values; what is left behind after a failure.
- **Questions for the person**, asked together and once, each with the answer you recommend and why. What running the code or reading its history can settle is not a question.

Answers become rows, and rows become tests. Knowledge that outlives this work and cannot be a test goes in `docs/domain/<area>.md`, 10 to 20 lines per area.

## Where it lives

- Work that fits one pull request: the table goes in the brief's fold.
- Work that spans several pull requests: one comment, kept up to date, on the issue the work came from. It holds the table, the slices (one pull request each) and the open questions. An issue is public: ask the person before creating an issue, posting the comment, or changing it later. Until then, or without an issue, keep it next to the brief, in `spec-<name>.md` in the folder `git rev-parse --git-path assay-harness` prints, which is never committed.
- Questions still open at the end go under 정해 주세요 as `[ASK]`.
