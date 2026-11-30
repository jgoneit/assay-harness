---
name: assay-harness
description: Finish a code change so a person can decide in about a minute whether to trust it. Pick a Track, verify on a clean commit with the assay-harness binary, and write the four-block brief that becomes the pull request body. Use when you finish or hand over a change, open a pull request, or the user asks for a brief, for verification, or for assay-harness.
---

# assay-harness

The person who decides on your change reads one page: `.assay-harness/brief.md`. The `assay-harness` binary writes its facts block; you write the four blocks below it. Write the brief in the user's language.

## Start: pick a Track

- **0**: behaviour does not change and the change is trivial (typo, comment, formatting). Stop here; this skill is not needed.
- **1**: the default.
- **2**: money, permissions, state transitions, migrations, or a brownfield area with many implicit contracts. When unsure, take the higher Track.

For Track 1 and 2, before you code, write a decision table for the rules you change, and check five things a request rarely states: counts and ownership, lifecycle, concurrency, allowed and unique values, and what is left behind after a failure.

In a brownfield area, also search for every consumer of what you change and compare with real data where you can. If the behaviour cannot be observed, choose one way out and say which: snapshot the boundary first, land a seam PR that changes no behaviour, or state that it stays unobserved.

## Finish

1. Commit your work. `assay-harness verify` refuses uncommitted changes. `--allow-dirty` runs anyway, but the facts then say "not evidence". If you set `"verify"` in `.assay-harness.json`, commit that file too.
2. Run `assay-harness verify -- <the project's check command>`, or `assay-harness verify` when `.assay-harness.json` sets `"verify"`. Exit 0 is the only pass. The other codes:
   - 1: the command failed;
   - 2: usage, configuration or brief error, or the command could not start;
   - 3: refused (uncommitted changes, no base, not a repository);
   - 4: the command changed the repository, or git could not run.
3. Read the facts block at the top of `.assay-harness/brief.md`:
   - tests changed or deleted are named: say why in block 1;
   - `brief refs` counts the `path:line` and `path:a-b` references that exist at HEAD: fix the rest;
   - `unmentioned changed files` lists changed non-test files the brief never names: name each one in backticks, as `path` or `path:line`.
4. Replace the Track line under the facts block with your Track and one reason, then fill in the four blocks. Write every path in backticks. Keep the brief between 45 and 75 lines. Rerun verify after each edit; it rewrites only the facts block.
5. Track 2: ask the user for an independent review by another model family. Fix, reject or defer each finding, and say which in block 1.
6. After any new commit, rerun verify so the facts describe HEAD. Then open the pull request with the brief as its body: `gh pr create --body-file .assay-harness/brief.md`.

## The four blocks

1. **What changed and why.** One or two lines. Each judgment as "X instead of Y: reason, source (user confirmed, `path:line`, or data)". Each decision you made alone as `[AUTO]`, with `path:line` and what breaks if it is wrong.
2. **How it was checked.** Decision table rows or scenarios, each with its test name, and which real boundary each one touched: a real database, a real API, a browser, or unit tests only.
3. **What was not checked.** Boundaries replaced by mocks, data you could not compare, and untestable parts with their fallback (dry run, flag, staged rollout).
4. **Where to look.** At most five `path:a-b` items, each with its risk, and `[ASK]` for existing behaviour you cannot tell is intended or a bug.

`[AUTO]` and `[ASK]` are fixed tokens. Keep them as written.

## Setup

- Install the binary: `go install github.com/jgoneit/assay-harness/cmd/assay-harness@latest`.
- Keep the brief out of commits. If `git check-ignore -q .assay-harness/brief.md` fails, add `.assay-harness/` to `.git/info/exclude`.

## Lasting knowledge

When you touch the same area a second time, or an `[ASK]` comes up, record 10 to 20 lines in `docs/domain/<area>.md`. Turn a defect that comes back into a test or a lint rule.
