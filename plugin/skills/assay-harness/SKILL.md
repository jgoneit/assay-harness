---
name: assay-harness
description: Verify a code change from pre-edit baseline to finished one-page brief so a person can decide in about a minute whether to trust it. Runs purely with Git, the project's own check command, and a single-pass read-only sub-agent review for risky changes (zero binary, zero hooks). Use before risky brownfield edits, when finishing or handing over a change, opening a pull request, or when asked for a brief, baseline, verification, or assay-harness.
---

# assay-harness

The person who decides on your change reads one page: the brief at `$(git rev-parse --path-format=absolute --git-path assay-harness)/brief.md`, stored inside the Git directory and never committed. No binary or hook is required; Git and the project's own test/check command supply the facts, and you write the brief (including its summary labels, section headings, and `<details>` label) in the user's language.

This skill fixes what a finished change must show (Before baseline, Clean verify, Challenge review) without locking how you code or debug.

## Ownership & Clean Architecture

Work as the repository's long-term owner: fix root causes at clean boundaries (delete or narrow what creates an invalid state instead of layering symptom-site guards, keep domain rules pure and IO/SQL/UI in outer adapters, and maintain one canonical source of truth for shared invariants). When a test failure or follow-up edit exposes a wrong assumption, remove the flawed patch and fix the root boundary instead of stacking extra guards or flags on top. Avoid redundant narrating comments or gratuitous wrappers; record structural boundary decisions as `[AUTO]` inside `<details>`.

## Track: how much evidence the result needs

- **0**: behaviour does not change and the change is trivial (typo, comment, formatting). This skill is not needed.
- **1**: default: clean-commit verification with the project's check command (plus a base-commit control run on brownfield or failing suites) and the one-page brief.
- **2**: money, permissions, security/SQL hardening, state transitions, migrations, or brownfield code with implicit contracts, or any path/component named risky in the base commit's `AGENTS.md` or `REVIEW.md`. Adds one clean-context read-only sub-agent review. When unsure, take Track 2.

## Stage 1 — Before (brownfield, migrations, security patches, failing suites)

1. Frame design options and pin contracts before editing when direction, callers, or UI reachability are not settled or pinned by tests (see `frame`, `brownfield`, `decision-table`, `evidence`).
2. Before editing existing behaviour or when the test suite already has pre-existing failures, run the project's check command on the clean base commit (or in a temporary `git worktree` at base if already on a branch) and note exact exit code and failing test IDs so pre-existing failures stay separated from new regressions.

## Stage 2 — Verify & Brief

1. Commit your work on a branch ahead of base (`git status --short` must be empty and `HEAD != base`).
2. Run the project's real check command directly (`scripts/check.sh`, `pytest`, `./gradlew test`, `go test ./...`, etc.), then confirm `git status --short` is still empty afterward (a run that mutates tracked/untracked files is not a clean pass).
3. Create the directory if needed (`mkdir -p "$(git rev-parse --path-format=absolute --git-path assay-harness)"`) and write `brief.md` using facts read from `git rev-parse --short HEAD`, base SHA, `git diff --shortstat <base>..HEAD`, and the actual command result. Wrap every cited path and `path:line` / `path#La-Lb` range in backticks and verify every cited range exists in `HEAD`.

## Stage 3 — Challenge (Track 2) & Pull Request

1. Spawn **one read-only native sub-agent** (e.g. `invoke_subagent` with `research`/`self`, Claude Code `Agent`, or Codex sub-agent) in a clean context. Pass **only** `git diff <base>..HEAD`, `AGENTS.md`/`REVIEW.md`, and risky consumer pointers — never your implementation narrative or justification. Ask for real defects only, each with (a) violated rule/invariant, (b) concrete failure scenario, and (c) `path:line` — explicitly checking symptom-site band-aids, boundary leaks, duplicated invariants, and contract breaks.
2. Fix valid findings, commit, and re-run the project's check command on the new clean commit; record every finding (`fix`/`reject`/`defer` with rationale) inside `<details>`, and note any `reject`/`defer` count on the top summary line.
3. Open the PR with `gh pr create --body-file "$(git rev-parse --path-format=absolute --git-path assay-harness)/brief.md"`.

## The brief

Top line (1 factual line from Git and the check run, localized to the user's language): ``**Verification summary** `<head>` (base `<base>`) · `<check-cmd>` **pass/fail** (vs baseline) · N files (+A/-D) · Track K · review status``.

Above the fold (read in ~60 seconds): at most three short sentences per heading in plain words (localized to the user's language); paths only under heading 4.

1. **What changed**: what changes for a user/caller, what existing contract stays intact, and one concrete effect.
2. **Key assumption**: the assumption that breaks this change if false, and how you know (user confirmed, ran it, real data, traced in code, or guess).
3. **What actually ran**: exact checks run and baseline delta. Put in **bold** with reasons: deleted/excluded/skipped tests, weakened expectations, flaky retries, unreached changed code (measured vs traced), pre-existing failures, and any missing or same-family-only Track 2 review.
4. **Where to look**: at most three `path:a-b` items verified against `HEAD`, each with its risk.
5. **Please decide**: `[ASK]` for unconfirmed hard-to-undo decisions (data, permissions, migrations, public interfaces), unclear existing behaviour, or choices only the person can make. Write none if none.

Inside `<details><summary>Detailed evidence</summary>` (summary label localized to the user's language): Track and reason; each `[AUTO]` decision with `path:line` and blast radius; pre-edit contract/rule/reachability notes; scenarios with test names and real boundaries touched; unchecked/mocked boundaries; every changed non-test file listed; Track 2 review dispositions (`fix`/`reject`/`defer`). Keep `[AUTO]` and `[ASK]` verbatim. Never include absolute paths, home directories, or usernames anywhere in the brief.
