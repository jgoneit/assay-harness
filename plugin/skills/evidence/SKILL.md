---
name: evidence
description: Show that a bug fix or a refactor does what it claims. Use when you fix a reported bug, or restructure code without meaning to change its behaviour, and want evidence a reader can trust: the failure reproduced before the fix and gone after it, or the kept behaviour pinned and unchanged across the refactor.
---

# evidence

In the brief, say in one sentence under 실제로 돌린 것 which evidence you have. Put the commands and the quoted failure in the fold.

## Bug fix

- A reproduction on the surface where the bug was reported: the same API call, screen or command. A unit test of one branch shows that branch, not that the reported bug is gone; say which one you have.
- It fails at the commit before the fix and passes at HEAD. Quote the failure itself (the wrong output or the error), not only the assertion line.
- Only code the evidence needs. Code added because it might help is a guess, and code written for a hypothesis the evidence disproved is removed.

## Refactor

- Checks that pin the behaviour you keep (characterization tests, output snapshots, or old and new run on the same inputs), passing both at the commit before the refactor and at HEAD.
- Type checks, lint, and tests that never reach the moved code do not show that behaviour stayed the same.
- If behaviour changed after all, it is not a refactor: say so in the brief and treat it as a change.
