---
name: assay-harness
description: Finish a code change so a person can decide in about a minute whether to trust it. Verify it on a clean commit with the assay-harness binary and write the answer-first brief that becomes the pull request body. Use when you finish or hand over a change, open a pull request, or the user asks for a brief, for verification, or for assay-harness.
---

# assay-harness

The person who decides on your change reads one page: the brief, `git rev-parse --git-path assay-harness/brief.md`, in the Git directory and never committed. The `assay-harness` binary writes its facts line; you write the rest. Write the brief in the user's language.

This skill fixes what a finished change must show, not how you work: plan, explore, test and debug in whatever way fits the task.

## Track: how much evidence the result needs

- **0**: behaviour does not change and the change is trivial (typo, comment, formatting). This skill is not needed.
- **1**: the default: a passing verify and the brief.
- **2**: money, permissions, state transitions, migrations, or a brownfield area with many implicit contracts: also an independent review (Finish, step 5). So is a change to a path or component that the repository's `AGENTS.md` or `REVIEW.md` names as risky: read them as of the base commit before you pick, so a change cannot drop its own area. A general warning about the whole codebase names no area. When unsure, take the higher Track.

## Finish

1. Commit your work. `assay-harness verify` refuses uncommitted changes.
2. Run `assay-harness verify -- <the project's check command>`. Exit 0 is the only pass. The other codes:
   - 1: the command failed;
   - 2: usage or brief error, or the command could not start;
   - 3: refused (uncommitted changes, no base, not a repository);
   - 4: the command changed the repository, or git could not run.
3. Read the facts line at the top of the brief. It counts the `path:line` and `path:a-b` references that exist at HEAD (가리킨 줄): fix the rest. It lists changed non-test files the brief never names (브리프에 없는 변경 파일): name each one in backticks, as `path` or `path:line`, in the fold if not above it.
4. Write the brief as described below. Write every path in backticks. Rerun verify after each edit; it rewrites only the facts block.
5. Track 2: run `assay-harness review --reviewer <name>`, with a model family other than yours when one can answer (`claude` or `codex`). Add `--context <file>` with the rules you changed, consumers outside the diff, and what to attack. It reviews committed HEAD in a read-only snapshot and writes its report to `reviews/` next to the brief. Change no tracked file until it ends: a changed repository discards the review. Fix, reject or defer each finding in the report, and say which in the fold. Each answer ends with a `Ruled out` list; its entries are not findings, but treat one as a finding when its cited line does not rule the risk out.
6. After any new commit, rerun verify so the facts describe HEAD. Then open the pull request with the brief as its body: `gh pr create --body-file "$(git rev-parse --git-path assay-harness/brief.md)"`.

## The brief

The person reads only the part above the fold, in about a minute. Under each of its five headings write at most three short sentences in plain words: no requirement IDs, no formulas unless the formula is the assumption, and file paths only under the fourth heading.

1. **무엇이 바뀌었나**: what a user or caller now sees differently, with one concrete effect.
2. **가장 중요한 가정**: the one assumption that makes the change wrong if it is wrong, and how you know it: the user confirmed it, you ran it, you compared it with real data, you traced it in the code, or it is your guess.
3. **실제로 돌린 것**: the checks that ran and their result. Put in bold every test you deleted, excluded or skipped, every test whose expectation you changed or weakened, every check that failed and then passed with no fix in between, changed code that no check you ran reaches (say whether you measured that or traced it), and any independent review you did not get or got only from your own model family, each with its reason.
4. **직접 볼 곳**: at most three `path:a-b` items, each with its risk.
5. **정해 주세요**: `[ASK]` for each decision that is hard to undo (stored data, permissions, migrations, public interfaces) and that the person has not confirmed, for existing behaviour you cannot tell is intended or a bug, and for choices only the person can make. Write that there are none when there are none.

Below the fold, inside `<details>`: your Track and one reason; each decision you made alone as `[AUTO]`, with `path:line` and what breaks if it is wrong; scenarios with their test names and the real boundary each touched (a real database, a real API, a browser, or unit tests only); and what was not checked, such as boundaries replaced by mocks and data you could not compare.

`[AUTO]` and `[ASK]` are fixed tokens. Keep them as written.

The brief becomes a public pull request body. Above the fold, describe the change as it stands at HEAD, not the attempts that led there; how you handled each review finding belongs in the fold. No absolute path, home directory or user name may appear anywhere in it, including commands and output you quote and the command you give verify, which the facts line prints: cut each path to its part below the repository root. Do not copy the facts line's numbers, such as its duration and counts, into your text: verify rewrites that line, and a copy goes stale.

## Setup

- Install the binary: `go install github.com/jgoneit/assay-harness/cmd/assay-harness@latest`.
