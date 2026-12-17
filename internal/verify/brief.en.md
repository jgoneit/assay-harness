<!-- assay-harness:facts -->
<!-- /assay-harness:facts -->

### What changed
One or two short sentences on what changes for a user or caller, what existing contract is preserved, and one concrete effect.

### Key assumption
The one assumption that breaks this change if false, and how you know it (user confirmed, ran it, compared with real data, traced in code, or guess).

### What actually ran
Checks run and baseline delta. Put in **bold** with reasons: deleted/excluded/skipped tests, weakened expectations, flaky retries, unreached changed code (measured vs traced), and any missing or same-family-only independent review.

### Where to look
1. `path:a-b` — why this spot is risky (at most 3)

### Please decide
- [ASK] Unconfirmed hard-to-undo decisions (stored data, permissions, migrations, public interfaces), existing behaviour whose intent is unclear, or choices only the person can make. Write "None" if there are none.

<details><summary>Detailed evidence</summary>

- Track 1 — one-line reason
- [AUTO] Self-made decision — `path:line`, blast radius if wrong
- Pre-edit contract matrix, rule parity ledger, or reachable user flows (for brownfield, migration, or UI changes)
- Scenario -> test name, real boundary touched (real DB, real API, browser, or unit tests only)
- Not checked: mocked boundaries, uncompared data, untestable seams and protections

</details>
