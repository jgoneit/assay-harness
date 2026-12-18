---
name: brownfield
description: Change existing code whose current behaviour, callers, implicit business rules, or UI reachability are not pinned by tests — such as SQL injection hardening (MyBatis), legacy migrations, UI regression fixes, or shared tables. Use BEFORE editing code to pin caller input contracts, rule parity ledgers, reachable user flows, and a base-commit control run.
---

# brownfield

Use this before editing code. Keep working recon notes in `$(git rev-parse --path-format=absolute --git-path assay-harness)/recon.md` (untracked), summarize them in the brief's `<details>` fold, raise unclear legacy rules under `Please decide` (`[ASK]`), and pass the recon file (not your implementation narrative) to Track 2 review as context.

## Pre-edit pins (pick what matches the change)

- **Caller & Input Contract Matrix** (security/SQL hardening, API or query refactors): trace callers across controllers, mappers, batches, UI, and external consumers beyond text search. List real existing input shapes that must keep working (e.g. compound `ORDER BY`, empty string vs `null`, legacy codes) alongside inputs that must now be rejected or parameterized. Verify both halves: legitimate inputs stay equivalent to `base` and attack/invalid inputs fail safely.
- **Rule Parity Ledger** (legacy migrations and rewrites): enumerate every legacy branch, exception, null/rounding order, and side effect before rewriting, tagging each row:
  - `KEEP` -> mapped 1:1 to new `path:line` and test name (an unmapped `KEEP` row is incomplete);
  - `CHANGE` -> intentional behaviour change with reason;
  - `UNCLEAR -> [ASK]` -> existing behaviour you cannot confirm as intended or buggy (check git history/PRs first; never silently drop it as "cleanup").
- **Reachable Flow & Before/After Delta** (UI and end-to-end regressions): start from real routes, auth guards, and state transitions to identify user-reachable paths instead of isolated mocked components. Record observable before/after evidence (real DOM/network/console state or browser snapshots) and run the check command at the base commit (or temporary `git worktree`) first so pre-existing failures stay separated from new regressions.
- **Deterministic Linter/Checker Ratchet**: when fixing a recurring defect class (e.g. unsafe `${...}` interpolation or forbidden boundary calls), encode a deterministic check into the project's test/lint command rather than relying on prose reminders.
- **Clean Seam & Single Source of Truth**: before patching tangled legacy code, isolate pure domain/decision rules behind a small cohesive seam decoupled from SQL, HTTP, filesystem, or UI adapters, and unify duplicate enforcement points (live vs batch, runtime vs evaluator, SQL vs fake) instead of bolting ad-hoc flags or copy-pasted branches onto symptoms.
- **Real data & honest blind spots**: compare against reachable schema/sample rows where possible; state plainly what could not be observed and what protects it (seam PR, dry run, flag, or staged rollout). Mock only boundaries that are separate in production, and name every mock in the brief.
