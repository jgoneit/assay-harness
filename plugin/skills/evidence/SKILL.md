---
name: evidence
description: "Show that a bug fix, security patch, or refactor does what it claims. Use when you want before-and-after proof a reader can trust: the failure reproduced at base and gone at HEAD, pre-existing failures separated from new regressions, or kept behaviour pinned and unchanged across a refactor."
---

# evidence

In the `assay-harness` brief (`$(git rev-parse --path-format=absolute --git-path assay-harness)/brief.md`), state in one sentence under `실제로 돌린 것` (What actually ran) what evidence you have, and put the exact commands and quoted outputs inside `<details>`.

## Bug fix

- Reproduce on the surface where the bug was reported: the same API call, query, screen, or CLI command. A unit test of one branch proves only that branch; state which surface you reproduced.
- Run the failing reproduction on the base commit (directly before editing, or in a temporary `git worktree` at base) and re-run the exact same command on committed `HEAD`, so the before/after transition and any pre-existing unrelated failures are separated cleanly.
- Quote the actual failure output (wrong value or error), not only the assertion line. Keep only code the evidence needs.

## Refactor or contract-preserving change

- Pin kept behaviour at the outer boundary (characterization tests, input-contract matrices, output snapshots, or old and new run on identical inputs) and run those checks against both `base` and `HEAD` to prove parity.
- Type checks, lint, and tests that never reach the moved code do not prove behaviour stayed the same.
- If behaviour changed after all, state it plainly in the brief and treat it as a change.
