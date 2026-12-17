---
name: assay-harness
description: Verify a code change from baseline to finished brief so a person can decide in about a minute whether to trust it. Capture a base-commit baseline on brownfield or failing suites, verify on a clean commit with the assay-harness binary, refresh brief references without re-running tests, and write the answer-first brief that becomes the pull request body. Use before risky brownfield edits, when finishing or handing over a change, opening a pull request, or when asked for a brief, baseline, verification, or assay-harness.
---

# assay-harness

The person who decides on your change reads one page: the brief, `git rev-parse --path-format=absolute --git-path assay-harness/brief.md`, stored in the Git directory (or `ASSAY_HARNESS_DIR` when set) and never committed. The `assay-harness` binary writes its facts block; you write the rest in the user's language.

This skill defines the three-stage assay (Before baseline, Compare verify, Challenge review) without locking how you code or debug.

## Ownership & Clean Architecture

Work as the repository's long-term owner: fix root causes at clean boundaries (delete or narrow what creates an invalid state instead of layering symptom-site guards, keep domain rules pure and IO/SQL/UI in outer adapters, and maintain one canonical source of truth for shared invariants). Record any structural boundary or seam decision as `[AUTO]` inside `<details>`.

## Track: how much evidence the result needs

- **0**: behaviour does not change and the change is trivial (typo, comment, formatting). This skill is not needed.
- **1**: default: passing `verify` (plus `baseline` when changing existing behaviour or working in a repo with pre-existing test failures) and the brief.
- **2**: money, permissions, security/SQL hardening, state transitions, migrations, or brownfield code with implicit contracts, or any path/component named risky in the base commit's `AGENTS.md` or `REVIEW.md`. Adds an independent review. When unsure, take Track 2.

## Stage 1 — Before (brownfield, migrations, security patches, failing suites)

1. Pin contracts before editing when existing behaviour, callers, or UI reachability are not pinned by tests (see `brownfield`, `decision-table`, `evidence`).
2. On a clean base commit before editing, capture the control run: `assay-harness baseline -- <the project's check command>`. Both exit `0` (clean baseline) and exit `1` (failing baseline with pre-existing failures) save the record; `2`/`3`/`4` save nothing. If you already committed on a feature branch, pass `--worktree` to capture at the base commit in a temporary worktree.

## Stage 2 — Compare & Brief

1. Commit your work on a branch ahead of base (`verify` refuses dirty trees and `base == HEAD`).
2. Run `assay-harness verify -- <the project's check command>` from the repository root or the target subproject directory (`verify` preserves your current working directory and prints the command above the fold). Exit codes: `0` pass, `1` command failed (writes facts with baseline regression delta when a baseline exists), `2` usage/brief/start error, `3` refused (dirty, `base == HEAD`, no base), `4` repo mutated or git stopped.
3. Edit the brief at `$(git rev-parse --path-format=absolute --git-path assay-harness/brief.md)`. Wrap every path and `path:line` / `path#La-Lb` citation in backticks.
4. After prose edits (or after importing a review), run `assay-harness brief` to refresh `가리킨 줄`, unmentioned files, review freshness (including disputed `reject`/`defer` counts), and post-verify hook telemetry in milliseconds without re-running tests or overwriting the recorded command.

## Stage 3 — Challenge (Track 2) & Pull Request

1. Obtain an independent review of committed `HEAD`:
   - When using a structured `clean-review` workflow (rounds in a git-ignored directory), complete triage and `clean-review` check, then run `assay-harness review import <round-dir>...` to verify the commit chain and dispositions, surface any disputed (`reject`/`defer`) findings, and mark the brief `리뷰 최신`.
   - Or run `assay-harness review --reviewer <name>` (`claude` or `codex`, preferring another model family) with `--context <file>` stored outside the worktree (e.g. under `$(git rev-parse --path-format=absolute --git-path assay-harness)/context.md`). Create or change no tracked or untracked files while `review` runs.
2. Run `assay-harness brief` (or `assay-harness verify` after any new commit), then open the PR with `gh pr create --body-file "$(git rev-parse --path-format=absolute --git-path assay-harness/brief.md)"`.

## The brief

Above the fold (read in ~60 seconds): at most three short sentences per heading in plain words; paths only under heading 4.

1. **무엇이 바뀌었나** (What changed): what changes for a user/caller, what existing contract stays intact, and one concrete effect.
2. **가장 중요한 가정** (Key assumption): the assumption that breaks this change if false, and how you know (user confirmed, ran it, real data, traced in code, or guess).
3. **실제로 돌린 것** (What actually ran): checks run and baseline delta. Put in **bold** with reasons: deleted/excluded/skipped tests, weakened expectations, flaky retries, unreached changed code (measured vs traced), and any missing or same-family-only independent review.
4. **직접 볼 곳** (Where to look): at most three `path:a-b` items, each with its risk.
5. **정해 주세요** (Please decide): `[ASK]` for unconfirmed hard-to-undo decisions (data, permissions, migrations, public interfaces), unclear existing behaviour, or choices only the person can make. Write none if none.

Inside `<details>` (Detailed evidence): Track and reason; each `[AUTO]` decision with `path:line` and blast radius; pre-edit contract/rule/reachability notes; scenarios with test names and real boundaries touched; unchecked/mocked boundaries; review dispositions (`fix`/`reject`/`defer`). Keep `[AUTO]` and `[ASK]` verbatim. Never include absolute paths, home directories, usernames, or copied facts-line counts anywhere in the brief.

## Setup

- Install or update the binary: `go install github.com/jgoneit/assay-harness/cmd/assay-harness@latest` (check with `assay-harness version`).
