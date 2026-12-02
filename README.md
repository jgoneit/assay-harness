<p align="center"><strong>assay-harness</strong><br />Decide in a minute, from one brief, whether to trust a change your coding agent finished.</p>

<p align="center">
  <a href="https://github.com/jgoneit/assay-harness/releases"><img src="https://img.shields.io/github/v/release/jgoneit/assay-harness?display_name=tag&amp;label=release&amp;color=4F6CF7" alt="Latest release" /></a>
  <a href="#install"><img src="https://img.shields.io/badge/macOS%20%C2%B7%20Linux-arm64%20%C2%B7%20amd64-596579" alt="macOS and Linux, arm64 and amd64" /></a>
  <a href="#install"><img src="https://img.shields.io/badge/agents-Claude%20Code%20%C2%B7%20Codex%20%C2%B7%20agy-8A63D2" alt="Claude Code, Codex and agy" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-168975" alt="MIT license" /></a>
</p>

<p align="center"><strong>English</strong> · <a href="README.ko.md">한국어</a><br /><a href="#install">Install</a> · <a href="#first-run">First run</a> · <a href="#reading-a-brief">Reading a brief</a> · <a href="#commands">Commands</a> · <a href="#skills">Skills</a> · <a href="#known-limits">Known limits</a> · <a href="docs/design.md">Design (Korean)</a></p>

assay-harness lets you decide whether to trust a change that a coding agent such as Claude Code, Codex or agy has finished, **without reading all of the code**. It is one Go binary and a set of skills.

- **Facts are checked and written by assay-harness itself.** It writes one line at the top of the brief: whether the check passed, how many test files were added, changed or deleted, whether the lines the brief points at exist, and whether the review is for the current code.
- **Judgment is written by the agent, in fixed places.** It answers five questions: what changed, the assumption that must not be wrong and how it is known, what actually ran, where you should look, and what you need to decide.
- **How the agent works is not prescribed.** Only what a finished change must show is. Methods such as a decision table or exploring unfamiliar code are optional skills the agent picks when it needs them, so a better model's strengths carry straight through.

The current release is **v0.1.1** (2026-12-01). It is early and being refined in real use. It is v2 of [Jaekit](https://github.com/jgoneit/jaekit) and replaces it.

## Why

When an agent says "done", you have two options: read the diff from the start, or just trust it. The first takes time and the second is risky. And what you want to know is nearly always the same:

- Did the check really run, and did it pass on this commit?
- Were existing tests deleted or weakened?
- Which of the things the agent decided alone would hurt if they were wrong?
- Where do I need to look myself?

assay-harness puts the answers on one page. It shows the facts it checked apart from the agent's judgment. You read that page for a minute and decide whether to trust the change or what to look at next.

## How it works

The brief is the one page you read to decide on a change. Its top line is the facts line, which assay-harness writes. The agent writes the rest.

```mermaid
%%{init: {"sequence": {"mirrorActors": false}}}%%
sequenceDiagram
    actor You
    participant Agent as Your agent
    participant AH as assay-harness

    You->>Agent: A change to make
    Note over Agent: Works in its own way,<br/>then commits
    Agent->>AH: verify (runs your check command)
    AH-->>Agent: The brief, with the facts line on top
    Note over Agent: Answers the brief's<br/>five questions
    opt Risky changes only
        Agent->>AH: review, with a reviewer model it picks
        AH-->>Agent: Findings from that model
        Note over Agent: Fixes, rejects or defers each finding,<br/>and says which in the brief
    end
    Agent->>AH: verify again, after each brief edit or new commit
    AH-->>Agent: The facts line, updated
    Agent->>You: A pull request, with the brief as its body
    Note over You: Read it in a minute,<br/>then decide
```

Steps 2 to 5 need nothing from you. The assay-harness skill tells your agent to do them when it finishes a change. A trivial change that does not alter behaviour, such as a typo fix, does not use assay-harness at all (Track 0 in [First run](#first-run)).

1. **You ask for a change.** Give it to your agent as usual.
2. **The agent commits and runs the check.** It runs your project's check command through assay-harness, for example `assay-harness verify -- pytest -q`. assay-harness refuses to run while there are uncommitted changes, so the result always belongs to one commit. Only exit 0 counts as a pass, and a finished change needs one.
3. **The agent writes the brief.** The first run of verify creates it. Below the facts line, the agent answers the five questions. It writes its questions for you as `[ASK]` items.
4. **A risky change also gets a review.** A change is risky when it touches one of these, where a mistake is costly or hard to undo:
   - money: payments, prices, coupons
   - permissions: who may see or do what
   - state transitions: an order going from paid to cancelled
   - migrations: changing stored data or its structure
   - existing code with many implicit contracts: behaviour other code relies on that nobody wrote down
   - a path or component the repository's `AGENTS.md` or `REVIEW.md` named as risky before the change (a general warning about the whole codebase does not count)

   This is Track 2, the highest of the three evidence levels in [First run](#first-run). When unsure, the agent takes the higher level. It picks a reviewer, `claude` or `codex`, and runs `assay-harness review` with it. It picks a model family other than its own when that one can answer. It fixes, rejects or defers each finding and says which in the brief. If it got no review, or got reviews only from its own model family, the brief says so in bold.
5. **The agent checks again and opens the pull request.** After each brief edit or new commit, it runs verify again. A rerun rewrites only the facts at the top and leaves the agent's answers alone, so the facts match the final commit and the finished brief. Then the agent opens the pull request with the brief as its body.
6. **You read and decide.** Read the brief for about a minute. Answer any `[ASK]` items, then merge or look closer where the brief points. For a Track 2 change, look at the end of the facts line. If it is not `리뷰 최신` (fresh review), the facts line does not show a review of the final change, and you can ask the agent for a new review. [Reading a brief](#reading-a-brief) suggests an order.

## Example brief

This is what a made-up shop repository might get for "restore the coupon when an order is fully cancelled". It is a synthetic example that shows the format. On a pull request the `<details>` parts are folded.

The facts block and the template's headings, including the folded summaries, come from the binary and its template, and they are in Korean today (see [Known limits](#known-limits)). The agent writes its answers in your language. The table after the example translates the fixed parts.

````markdown
<!-- assay-harness:facts -->
**자동 확인** `4c2e9a1` (변경 전 `b71d03f`) · 검증 **통과** 12.4초 · 테스트 외 2파일 +38/-6 · 테스트 추가 1 · 수정 0 · 삭제 0 · 가리킨 줄 3/3 있음 · 브리프에 없는 변경 파일 0 · 리뷰 최신
<details><summary>검증 명령과 테스트 파일</summary>

`pytest -q` · 테스트 추가 1 +64/-0 · 수정 0 +0/-0 · 삭제 0 +0/-0
</details>
<!-- /assay-harness:facts -->

### 무엇이 바뀌었나
Fully cancelling an order now makes the coupon used on it usable again. Until now the coupon stayed used, and support restored it by hand.

### 가장 중요한 가정
A partial cancellation does not restore the coupon. User confirmed: they answered "full cancellations only" on the issue.

### 실제로 돌린 것
All of `pytest -q` passed, and the new tests checked the cancellation and the coupon state in one transaction on a local PostgreSQL. **No test reached the expired-coupon branch (traced in code): the seed data has no expired coupon.**

### 직접 볼 곳
1. `shop/orders/cancel.py:41-63` — whether cancelling and restoring are one transaction. If only one happens, the coupon can be used twice.
2. `shop/coupons/models.py:88-97` — whether restoring checks the expiry date again.

### 정해 주세요
- [ASK] Should an expired coupon be restored too? Right now it is not restored and the cancellation record notes it.

<details><summary>자세한 근거</summary>

- Track 2 — changes money (coupon value) and a state transition.
- [AUTO] A restored coupon keeps its original expiry — `shop/coupons/models.py:92`. If wrong: coupons from late cancellations expire right away.
- Scenarios → `test_full_cancel_restores_coupon`, `test_partial_cancel_keeps_coupon_used`, `test_double_cancel` (real database: local PostgreSQL)
- Not checked: the payment provider's cancellation webhook was replaced by a mock.
- Review (codex): round 1, one finding — cancelling twice at once restored the coupon twice (fixed, `test_double_cancel`). Round 2 on the fixed commit: no findings.

</details>
````

| Korean | Meaning |
| --- | --- |
| 자동 확인 `a` (변경 전 `b`) | Checked by assay-harness: HEAD `a`, base `b` |
| 검증 **통과** / **실패** 12.4초 | The check passed / failed, 12.4 seconds |
| 테스트 외 N파일 +x/-y | N changed files that are not tests, lines added/removed |
| 테스트 추가 · 수정 · 삭제 | Test files added · existing test files changed · existing test files deleted |
| 줄어듦 | A changed test file that lost more lines than it gained |
| 가리킨 줄 n/m 있음 | n of the m `path:line` and `path:a-b` references in the brief exist at HEAD |
| 브리프에 없는 변경 파일 | Changed non-test files the brief never names |
| 리뷰 최신 · 낡음 · 없음 | Review fresh · stale · none |
| 무엇이 바뀌었나 | What changed |
| 가장 중요한 가정 | The key assumption |
| 실제로 돌린 것 | What actually ran |
| 직접 볼 곳 | Where to look |
| 정해 주세요 | Decisions needed |
| 자세한 근거 | Detailed evidence |
| 검증 명령과 테스트 파일 | "Check command and test files": folded under the facts line, with the command and, for each test group (added, changed, deleted), the file count, lines added/removed and the names of changed test files |

## Reading a brief

It takes a minute. We suggest this order.

| Order | Where | What to check |
| --- | --- | --- |
| 1 | The facts line at the top | Did the check **pass**? If test **changes or deletions** are not 0, find the reason; a test named after `줄어듦` lost more lines than it gained. Do all referenced lines exist, and are 0 changed files left out of the brief? Does it end in `리뷰 최신` (fresh review) for Track 2? |
| 2 | Decisions needed | The `[ASK]` items you must answer. Hard-to-undo decisions belong here |
| 3 | The key assumption | How it is known: the user confirmed it, the agent ran it, compared it with real data, traced it in the code, or guessed. Look closer when it is a guess |
| 4 | What actually ran | **Bold** text marks tests deleted, excluded or skipped, changed or weakened expectations, checks that failed and then passed with no fix in between, changed code no check reached, and reviews not received or received only from the author's model family |
| 5 | Where to look | Three places at most. If you have time, open only these |

The binary writes the facts line, and nobody edits it by hand. The rest is the agent's judgment: anything it decided alone is marked `[AUTO]`, with what breaks if it is wrong.

## Install

macOS and Linux (arm64, amd64) are supported. There is no Windows binary, and WSL has not been tested.

### 1. The binary

With Go 1.26 or later:

```sh
go install github.com/jgoneit/assay-harness/cmd/assay-harness@latest
```

Without Go, download your system's binary (`assay-harness_<os>_<arch>`) and `SHA256SUMS` from [Releases](https://github.com/jgoneit/assay-harness/releases), check it, and put it on your `PATH`.

```sh
grep assay-harness_darwin_arm64 SHA256SUMS | shasum -a 256 -c -   # on Linux: sha256sum -c -
chmod +x assay-harness_darwin_arm64
mv assay-harness_darwin_arm64 /usr/local/bin/assay-harness
```

### 2. The skills

Install the plugin in each agent host you use. One plugin holds the core skill and the optional skills.

| Host | Command |
| --- | --- |
| Claude Code | `claude plugin install assay-harness --marketplace jgoneit/assay-harness` |
| Codex | `codex plugin marketplace add jgoneit/assay-harness --ref main`, then `codex plugin add assay-harness@assay-harness` |
| agy | `agy plugin install https://github.com/jgoneit/assay-harness/tree/main/plugin` |

The brief, the review reports and any decision table the agent keeps live in the Git directory, in the folder `git rev-parse --git-path assay-harness` prints. They are never in the work tree, so they are never committed and need no ignore rule; each linked worktree has its own folder.

### Updating

- Binary: run the same `go install … @latest` again, or download the new release.
- Claude Code: `claude plugin marketplace update assay-harness`, then `claude plugin update assay-harness@assay-harness`. Restart Claude Code to apply it.
- From v0.1.0: the brief used to live in `.assay-harness/` in the work tree. That folder, and its line in `info/exclude`, can be deleted.

## First run

With the skills installed there is nothing to call: the core skill loads when the agent finishes a change or opens a pull request, and the agent goes through these steps. To try them by hand:

```sh
git add -A && git commit -m "Restore coupons on full cancellation"   # new files too
assay-harness verify -- pytest -q          # the project's check command after --
$EDITOR "$(git rev-parse --git-path assay-harness/brief.md)"   # answer the five questions
assay-harness verify -- pytest -q          # rerunning rewrites only the facts line
gh pr create --body-file "$(git rev-parse --git-path assay-harness/brief.md)"
```

How much evidence a change needs depends on its risk (Track). The agent picks the Track, and the higher one when unsure.

| Track | For | Needs |
| --- | --- | --- |
| 0 | Trivial changes that do not change behaviour (typos, comments, formatting) | Nothing. The tool is not used |
| 1 | The default | A passing `verify` and the brief |
| 2 | Money, permissions, state transitions, migrations, existing code with many implicit contracts, areas the repository names as risky | Also an independent review from `assay-harness review`, from another model family where possible; a same-family review is disclosed in bold in the brief |

## Commands

### `assay-harness verify`

```sh
assay-harness verify [--base <ref>] -- <cmd> [args...]
```

- **Runs only on a clean commit.** With uncommitted changes it does not start the command.
- **Runs the command as is, without a shell.** No time limit; output goes straight to the terminal. Only exit 0 passes.
- **A command that changes the repository does not pass.** It checks HEAD and the work tree again afterwards and exits 4 if they changed. It does not undo the change.
- **The base** is `--base`, else the merge base with `origin/HEAD`, else the merge base with `main`.
- **The facts line** holds:

  | Item | Meaning |
  | --- | --- |
  | 자동 확인 | The HEAD that was checked and the base |
  | 검증 통과·실패 | The command's result and how long it took |
  | 테스트 외 N파일 | Number of changed files that are not tests, with line counts |
  | 테스트 추가·수정·삭제 | New test files, changes to existing test files, deleted existing test files. Deleted tests, and changed tests that lost more lines than they gained (`줄어듦`), are named |
  | 가리킨 줄 n/m 있음 | How many of the brief's `` `path:line` `` and `` `path:a-b` `` references exist at HEAD |
  | 브리프에 없는 변경 파일 | Changed non-test files the brief never names, by name |
  | 리뷰 최신·낡음·없음 | Fresh: a `review` report for HEAD's code (tree), made against the same base as this `verify`, in which at least one reviewer answered. Stale: reports exist, but none answered for the current code and base. None: no report |

- **Test files are recognised by name and folder only.** `*_test.go`, `test_*.py`, `*_test.py`, `*.test.*`, `*.spec.*`, or a file under a folder named `test`, `tests`, `__tests__`, `spec` or `testdata` (such as `src/test/`) counts as a test. Everything else counts as `other`, without claiming it is product code.
- **Brief update:** without a brief it creates one from the template; with one, it rewrites only the `<!-- assay-harness:facts -->` block. The same inputs give the same bytes.
- **Post-verify hook:** when `ASSAY_HARNESS_POST_VERIFY_HOOK` holds an absolute path, `verify` runs that program as it ends, whatever its exit code (only a usage error in its own flags skips it), after the facts when it writes them. The program runs in the repository top (outside a repository, in the folder `verify` was started in) with no arguments, gets the run as one line of JSON on stdin, and its output is discarded. A relative path is not run, and after 5 seconds the program is killed. Nothing the hook does changes the exit code; a relative path, a failure or a timeout prints one line to stderr. assay-harness keeps no log of its own, so a hook that appends this line to a file is how runs are collected for later analysis.

  ```json
  {"base":"9f8e7d6…","brief":{"refs":6,"refs_ok":6,"unmentioned":1},"duration_ms":1820,"exit_code":0,"head":"a1b2c3d…","other":{"added":85,"deleted":12,"files":3},"result":"pass","review":"none","tests":{"added":26,"changed":1,"deleted":0,"new":1,"removed":7},"tree":"5e6f7a8…"}
  ```

  `result` is `verify`'s own exit as a word: `pass` (0), `fail` (1), `usage` (2), `refused` (3) or `changed` (4). `exit_code` is the command's (-1 when a signal ended it, `null` when it never ran); `review` is `fresh`, `stale` or `none`; `tests.added` and `tests.removed` are lines across all test files. Every value but `result` is what `verify` saw before it stopped: a run that stopped early has an empty string (`review` too) or a zero for what it did not reach. There are no paths, commands, output, brief text or times: the hook adds the time, and its working directory is the repository. For example, with `jq`:

  ```sh
  #!/bin/sh
  # Append each verify run, with the time and the repository, to a JSON Lines file.
  out="$HOME/.local/share/assay-harness"
  mkdir -p "$out" && jq -c --arg ts "$(date -u +%Y-%m-%dT%H:%M:%SZ)" --arg repo "$PWD" \
    '{ts: $ts, repo: $repo, verify: .}' >> "$out/verify.jsonl"
  ```

| exit | Meaning |
| --- | --- |
| 0 | Passed |
| 1 | The check command failed |
| 2 | Usage or brief error, or the command could not start |
| 3 | Refused: uncommitted changes, HEAD or the base cannot be read, not a Git repository |
| 4 | The run changed the repository, or git failed after HEAD and the base were read (except in the brief's reference check, where the reference just counts as missing) |

Git that could not start or was killed by a signal gives 4 at any step; only in the brief's reference check does the reference count as missing instead.

### `assay-harness review`

```sh
assay-harness review [--base <ref>] [--context <file>] [--reviewer <name>]...
```

- **Reviewers** are `claude` and `codex`, chosen with `--reviewer` (repeatable) or in the configuration file. There is no default reviewer.
- **Every reviewer gets the same packet:** the review instructions, the `REVIEW.md` from the base commit (if any; an edit to `REVIEW.md` inside the reviewed diff does not apply to that review, only to reviews whose base includes it), the brief, the `--context` file, the list of changed files, the test diff, then the rest of the diff. If the packet is over 256 KiB, no model is called and it exits 2; split the change.
- **Reviewers work on a read-only snapshot.**
  - Committed HEAD is written to a temporary folder byte for byte as Git stores it, and write permission is removed. A symbolic link becomes a file holding its target, so no link in the snapshot leads outside it.
  - Each reviewer CLI runs in its own read-only mode. Claude Code, for example, is kept from loading the repository's settings files, hooks and MCP servers.
  - Each reviewer has a 10-minute limit.
- **A changed original discards the result.** It compares the original repository's HEAD and work tree (tracked files and new files that are not ignored) before and after; if they differ it writes no report and exits 4. Do not commit, create or edit files while a review runs.
- **The form of a finding:** each one needs the rule that breaks, a failure scenario someone can reproduce, and `path:line`. Style findings are not wanted. Mismatches between the brief and the diff (an unmarked `[AUTO]`, a mocked boundary left unnamed, a hidden test weakening) are reported too. The reviewer forms its findings from the diff before it weighs the brief, and every answer, with findings or without, ends with at most three risks it checked and ruled out, each with the `path:line` that rules it out.
- **The report** goes to `reviews/<first 12 characters of the tree>.md` in the brief's folder. It holds each reviewer's status and full answer, with no verdict or state machine. Whether each finding is fixed, rejected or deferred is written in the brief.

| exit | Meaning |
| --- | --- |
| 0 | At least one reviewer answered |
| 2 | Usage or configuration error, or the packet is over the limit |
| 3 | Not a Git repository, or HEAD or the base cannot be read |
| 4 | Every reviewer failed, the original changed, the snapshot or the report could not be written, or git failed after HEAD and the base were read |

Git that could not start or was killed by a signal gives 4 at any step.

### Configuration

`.assay-harness.json` at the repository root is optional and has one key:

```json
{"reviewers": ["codex"]}
```

`review` uses this list when no `--reviewer` is given. An unknown key or broken JSON exits 2. `verify` does not read the configuration.

## Skills

One core skill and three optional skills. The core skill neither calls the optional skills nor checks whether they were used; the agent reads each skill's description and picks it when it needs it.

| Skill | When it applies | What it fixes |
| --- | --- | --- |
| `assay-harness` (core) | When a change is finished or a pull request is opened | What a finished change must show: the Track, a passing `verify`, the brief's five answers with how the key assumption is known, `[ASK]` for hard-to-undo decisions, and the Track 2 review |
| `decision-table` | When the rules a change touches have several conditions, or the request leaves behaviour unstated | A decision table, the five things a request rarely states (counts and ownership, lifecycle, concurrency, allowed and unique values, what a failure leaves behind), and questions asked once, each with a recommended answer |
| `brownfield` | When changing existing code whose behaviour or callers you do not fully know | Consumers, including ones a text search misses, current behaviour pinned at the outer boundary, a comparison with real data, and what could not be observed with what protects it instead |
| `evidence` | When fixing a bug or refactoring | Bug: a reproduction that fails at the commit before the fix and passes now. Refactor: kept behaviour pinned with the same results on both commits |

For work that spans several pull requests, the decision table lives in one comment on the issue the work came from. Issues are public, so the agent asks before creating an issue, posting the comment or changing it.

## Known limits

As of `main`, including changes made after v0.1.1 and not yet tagged:

- `리뷰 최신` (fresh review) on the facts line is an unsigned marker. A hand-written report file can fake it.
- The referenced-lines count only checks that a line exists. A range that points at the wrong place still counts.
- Test classification uses names and folders only. A test inside a product file, such as Rust's inline `#[cfg(test)]`, counts as `other`; a non-test file under a folder such as `spec/` counts as a test.
- The before-and-after check of the original does not see changes to ignored files, or a further change to a file that was already changed or untracked. Reviewer descendants that start a new session with `setsid` are not stopped ([design §7-6 and §7-8](docs/design.md)).
- The post-verify hook's 5-second limit kills only the hook program. Programs it started keep running.
- The reviewer works in a snapshot of HEAD, so a `REVIEW.md` or `AGENTS.md` the change edited is still there to read. The review instructions tell the reviewer to treat such files as material under review. `claude` runs with `--safe-mode`, which turns off `CLAUDE.md` ([design §7-7](docs/design.md)); whether `codex` loads `AGENTS.md` from its working folder has not been checked.
- The facts block and the brief template's headings, including the folded summaries, are in Korean. The agent writes the answers in the user's language.

## Relation to Jaekit v1

assay-harness succeeds [Jaekit](https://github.com/jgoneit/jaekit) (`ha`, `spar`). The biggest difference is what each one governs.

| | Jaekit v1 | assay-harness |
| --- | --- | --- |
| Governs | The agent's process: goal documents, plans, run budgets, which paths may change | The finished result: the facts line, the brief, review by risk |
| Documents left | SPEC, PLAN, REVIEW, PROGRESS and run records | One brief (= the pull request body) |
| Review | Spar, with stages, caps and gates | One packet and a plain report |
| Size | About 25,000 lines of production Go, 24 commands | At most 1,200 lines of production Go, 2 commands |

It keeps v1's review summary, independent review and the five rarely stated gaps, and drops baselines, completion records and the protected-regression list. The reasons and how they were decided are in the [design document](docs/design.md) (Korean).

## Documents

| Document | Contents |
| --- | --- |
| [docs/design.md](docs/design.md) (Korean) | Decision summary, issues and decisions, stack, command contracts, brief format, non-goals |
| [docs/workflow.md](docs/workflow.md) (Korean) | Roles, phases and gates, pull request flow, checks, owner decisions |
| [AGENTS.md](AGENTS.md) | Rules for agents working in this repository |

## Development

```sh
scripts/check.sh
```

It runs `go vet` and `go test -race`; a test inside also checks the size budgets.

| Target | Limit |
| --- | --- |
| Production Go | 1,200 lines |
| Test Go | 1,500 lines |
| `AGENTS.md` | 80 lines |
| Core skill | 70 lines |
| Each optional skill | 40 lines |

No external modules (Go standard library only). CI runs the same check on Ubuntu and macOS, and pushing a `v*` tag builds the release binaries. To add a feature, first choose something to delete.

License: [MIT](LICENSE)
