---
name: assay-harness
description: Finish a code change so a person can decide in about a minute whether to trust it. Pick a Track, verify on a clean commit with the assay-harness binary, and write the answer-first brief that becomes the pull request body. Use when you finish or hand over a change, open a pull request, or the user asks for a brief, for verification, or for assay-harness.
---

# assay-harness

The person who decides on your change reads one page: `.assay-harness/brief.md`. The `assay-harness` binary writes its facts line; you write the rest. Write the brief in the user's language.

## Start: pick a Track

- **0**: behaviour does not change and the change is trivial (typo, comment, formatting). Stop here; this skill is not needed.
- **1**: the default.
- **2**: money, permissions, state transitions, migrations, or a brownfield area with many implicit contracts. When unsure, take the higher Track.

For Track 1 and 2, before you code, write a decision table for the rules you change, and check five things a request rarely states: counts and ownership, lifecycle, concurrency, allowed and unique values, and what is left behind after a failure.

In a brownfield area, also search for every consumer of what you change and compare with real data where you can. If the behaviour cannot be observed, choose one way out and say which: snapshot the boundary first, land a seam PR that changes no behaviour, or state that it stays unobserved.

## Finish

1. Commit your work. `assay-harness verify` refuses uncommitted changes. `--allow-dirty` runs anyway, but the facts then say the run is not evidence. If you set `"verify"` in `.assay-harness.json`, commit that file too.
2. Run `assay-harness verify -- <the project's check command>`, or `assay-harness verify` when `.assay-harness.json` sets `"verify"`. Exit 0 is the only pass. The other codes:
   - 1: the command failed;
   - 2: usage, configuration or brief error, or the command could not start;
   - 3: refused (uncommitted changes, no base, not a repository);
   - 4: the command changed the repository, or git could not run.
3. Read the facts line at the top of `.assay-harness/brief.md`. It counts the `path:line` and `path:a-b` references that exist at HEAD (가리킨 줄): fix the rest. It lists changed non-test files the brief never names (브리프에 없는 변경 파일): name each one in backticks, as `path` or `path:line`, in the fold if not above it.
4. Write the brief as described below. Write every path in backticks. Rerun verify after each edit; it rewrites only the facts block.
5. Track 2: run `assay-harness review --reviewer <name>` with a model family other than yours (`claude`, `codex` or `agy`), adding `--context <file>` with your decision table, consumers outside the diff, and what to attack. It reviews committed HEAD in a read-only snapshot and writes `.assay-harness/reviews/`. Fix, reject or defer each finding in the report, and say which in the fold. If no reviewer could answer, say so in bold under 실제로 돌린 것.
6. After any new commit, rerun verify so the facts describe HEAD. Then open the pull request with the brief as its body: `gh pr create --body-file .assay-harness/brief.md`.

## The brief

The person reads only the part above the fold, in about a minute. Under each of its five headings write at most three short sentences in plain words: no requirement IDs, no formulas unless the formula is the assumption, and file paths only under the fourth heading.

1. **무엇이 바뀌었나**: what a user or caller now sees differently, with one concrete effect.
2. **가장 중요한 가정**: the one assumption that makes the change wrong if it is wrong, and its source: the user confirmed it, data, or your own guess.
3. **실제로 돌린 것**: the checks that ran and their result. Put in bold every test you deleted, excluded or skipped, every test whose expectation you changed or weakened, and any independent review you did not get, each with its reason.
4. **직접 볼 곳**: at most three `path:a-b` items, each with its risk.
5. **정해 주세요**: `[ASK]` for existing behaviour you cannot tell is intended or a bug, and for choices only the person can make. Write that there are none when there are none.

Below the fold, inside `<details>`: your Track and one reason; each decision you made alone as `[AUTO]`, with `path:line` and what breaks if it is wrong; scenarios with their test names and the real boundary each touched (a real database, a real API, a browser, or unit tests only); and what was not checked, such as boundaries replaced by mocks and data you could not compare.

`[AUTO]` and `[ASK]` are fixed tokens. Keep them as written.

## Setup

- Install the binary: `go install github.com/jgoneit/assay-harness/cmd/assay-harness@latest`.
- Keep the brief out of commits. If `git check-ignore -q .assay-harness/brief.md` fails, add `.assay-harness/` to the file `git rev-parse --git-path info/exclude` prints. In a linked worktree that file is shared with the main checkout, which is intended.

## Lasting knowledge

When you touch the same area a second time, or an `[ASK]` comes up, record 10 to 20 lines in `docs/domain/<area>.md`. Turn a defect that comes back into a test or a lint rule.
