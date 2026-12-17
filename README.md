<p align="center"><strong>assay-harness</strong><br />Decide in a minute, from one brief, whether to trust a change your coding agent finished.</p>

<p align="center">
  <a href="https://github.com/jgoneit/assay-harness/releases"><img src="https://img.shields.io/github/v/release/jgoneit/assay-harness?display_name=tag&amp;label=release&amp;color=4F6CF7" alt="Latest release" /></a>
  <a href="#install"><img src="https://img.shields.io/badge/macOS%20%C2%B7%20Linux-arm64%20%C2%B7%20amd64-596579" alt="macOS and Linux, arm64 and amd64" /></a>
  <a href="#install"><img src="https://img.shields.io/badge/agents-Claude%20Code%20%C2%B7%20Codex%20%C2%B7%20agy-8A63D2" alt="Claude Code, Codex and agy" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-168975" alt="MIT license" /></a>
</p>

<p align="center"><strong>English</strong> · <a href="README.ko.md">한국어</a> · <a href="https://jgoneit.github.io/assay-harness/">Docs Site</a><br /><a href="#install">Install</a> · <a href="#first-run">First run</a> · <a href="#reading-a-brief">Reading a brief</a> · <a href="#commands">Commands</a> · <a href="#skills">Skills</a> · <a href="#known-limits">Known limits</a> · <a href="docs/design.md">Design (Korean)</a></p>

assay-harness lets you decide whether to trust a change that a coding agent such as Claude Code, Codex, or agy has finished, **without reading all of the code**. It is one zero-dependency Go binary and a lean set of skills designed for both greenfield and brownfield repositories.

- **Three-stage control-vs-sample assay.** Capture a base-commit control (`baseline`), verify the clean `HEAD` commit from root or any subproject (`verify` + zero-retest `brief`), and attach an independent read-only review (`review` or `review import`).
- **Facts are checked and written by assay-harness itself.** The top line of the brief exposes the exact command, working directory, pass/fail status, baseline regression delta (separating pre-existing failures from new regressions), test additions/shrinks/deletions, valid line references (`path:line` and `path#La-Lb`), unmentioned changed files, and review freshness.
- **Judgment is written by the agent, in five fixed slots.** How the agent codes is never locked; pre-edit contract pinning (`brownfield`, `decision-table`, `evidence`) is modular so stronger models keep their full speed while implicit rules stay protected.

The current version is **v0.2.1** (2026-12-17). It succeeds and replaces [Jaekit](https://github.com/jgoneit/jaekit) v1. Interactive guide: [jgoneit.github.io/assay-harness](https://jgoneit.github.io/assay-harness/).

## Why

When an agent says "done", especially in an existing brownfield system, writing the code is rarely the hard part. The hard parts are keeping existing caller contracts intact, preserving implicit legacy rules, testing reachable user flows, and separating pre-existing failures from new regressions:

- Which command actually ran, in which subproject, and did it pass on this commit?
- Did pre-existing suite failures stay unchanged, or did this change introduce a new regression?
- Were existing tests deleted or shrunk, and do all cited lines exist at `HEAD`?
- Which decisions made alone (`[AUTO]`) or open questions (`[ASK]`) need a person?

assay-harness separates binary-verified facts from agent judgment on one page so you can decide in about a minute.

## How it works

```mermaid
%%{init: {"sequence": {"mirrorActors": false}}}%%
sequenceDiagram
    actor You
    participant Agent as Your agent
    participant AH as assay-harness

    You->>Agent: A change to make
    opt Brownfield, migration, or failing suite
        Note over Agent: Pin caller contracts / rule ledger / reachable flows
        Agent->>AH: baseline (capture base commit control)
        AH-->>Agent: Stored baseline record
    end
    Note over Agent: Implements change and commits on a branch
    Agent->>AH: verify (runs check in cwd, compares vs baseline)
    AH-->>Agent: Brief with facts line (command, delta, test counts)
    Note over Agent: Writes five answers + folded evidence
    Agent->>AH: brief (refreshes refs & review status without re-running tests)
    opt Risky changes (Track 2)
        Agent->>AH: review (standalone) OR review import (clean-review rounds)
        AH-->>Agent: Verified review report for HEAD tree
        Agent->>AH: brief (stamps review fresh)
    end
    Agent->>You: Pull request with brief.md as body
    Note over You: Read in 60 seconds and decide
```

## Example brief

Use `--lang en` (or `ASSAY_HARNESS_LANG=en` / `.assay-harness.json` `"lang": "en"`) for English facts and templates; the default is Korean (`ko`).

````markdown
<!-- assay-harness:facts -->
**Verified** `4c2e9a1` (base `b71d03f`) · check **PASS** (`pytest -q`, 12.4s) · baseline parity pass · non-test 2 files +38/-6 · tests +1 new · ~0 changed · -0 deleted · cited lines 3/3 valid · unmentioned files 0 · review fresh
<details><summary>Verification command and test files</summary>

`pytest -q` · new 1 +64/-0 · changed 0 +0/-0 · deleted 0 +0/-0
</details>
<!-- /assay-harness:facts -->

### What changed
Fully cancelling an order now restores its coupon while preserving existing partial-cancellation behaviour.

### Key assumption
A partial cancellation never restores the coupon. User confirmed on the issue.

### What actually ran
`pytest -q` passed with baseline parity on local PostgreSQL. **No test reached the expired-coupon branch (traced in code): seed data has no expired coupon.**

### Where to look
1. `shop/orders/cancel.py:41-63` — cancellation and coupon restore share one transaction.
2. `shop/coupons/models.py:88-97` — expiry check on restore.

### Please decide
- [ASK] Should an expired coupon be restored too? Currently skipped and logged.

<details><summary>Detailed evidence</summary>

- Track 2 — money and state transition.
- [AUTO] Restored coupon keeps original expiry — `shop/coupons/models.py:92`.
- Scenarios -> `test_full_cancel_restores_coupon`, `test_partial_cancel_keeps_coupon_used`, `test_double_cancel` (real local PostgreSQL)
- Not checked: payment webhook mocked.
- Review: clean-review rounds imported (1 fixed, 0 rejected, 0 deferred).

</details>
````

## Reading a brief

| Order | Where | What to check |
| --- | --- | --- |
| 1 | The facts line at the top | Look at the **exact command and cwd** that ran, pass/fail + **baseline delta**, test changes/shrinks/deletions, `cited lines n/m`, `unmentioned files 0`, and `review fresh` (`리뷰 최신`) for Track 2 |
| 2 | Please decide (`정해 주세요`) | `[ASK]` items for hard-to-undo decisions or unclear legacy behaviour |
| 3 | Key assumption (`가장 중요한 가정`) | How it is known (confirmed, ran, real data, traced, or guess) |
| 4 | What actually ran (`실제로 돌린 것`) | **Bold** disclosures of deleted/weakened tests, flaky retries, unreached changed code, or missing/same-family reviews |
| 5 | Where to look (`직접 볼 곳`) | At most three `path:a-b` ranges |

## Install

macOS and Linux (`arm64`, `amd64`) are supported. There is no Windows binary.

### 1. The binary

With Go 1.26 or later:

```sh
go install github.com/jgoneit/assay-harness/cmd/assay-harness@latest
assay-harness version
```

Without Go, download `assay-harness_<os>_<arch>` and `SHA256SUMS` from [Releases](https://github.com/jgoneit/assay-harness/releases):

```sh
grep assay-harness_darwin_arm64 SHA256SUMS | shasum -a 256 -c -   # on Linux: sha256sum -c -
chmod +x assay-harness_darwin_arm64
mv assay-harness_darwin_arm64 /usr/local/bin/assay-harness
```

### 2. The skills

Install the plugin in each agent host you use:

| Host | Command |
| --- | --- |
| Claude Code | `claude plugin install assay-harness --marketplace jgoneit/assay-harness` |
| Codex | `codex plugin marketplace add jgoneit/assay-harness --ref main`, then `codex plugin add assay-harness@assay-harness` |
| agy | `agy plugin install https://github.com/jgoneit/assay-harness/tree/main/plugin` |

Artifacts (`brief.md`, `last-verify.json`, `baselines/`, `reviews/`) live inside `git rev-parse --path-format=absolute --git-path assay-harness` (per-worktree isolated and untracked). In sandboxes that mount `.git` read-only, set `ASSAY_HARNESS_DIR` to an absolute directory path.

### Updating

- Binary: rerun `go install github.com/jgoneit/assay-harness/cmd/assay-harness@latest` (or run `./scripts/sync-local.sh` inside a local checkout).
- Claude Code: `claude plugin marketplace update assay-harness`, then `claude plugin update assay-harness@assay-harness`, then restart.

## First run

```sh
# 1. Optional (brownfield / failing suite): capture baseline before editing (or --worktree later)
assay-harness baseline -- pytest -q

# 2. Commit on a branch ahead of base and verify (from repo root or subproject dir)
git switch -c feat/coupon-restore
git add -A && git commit -m "Restore coupons on full cancellation"
assay-harness verify -- pytest -q

# 3. Edit the brief and refresh citations/review status without re-running tests
$EDITOR "$(git rev-parse --path-format=absolute --git-path assay-harness/brief.md)"
assay-harness brief

# 4. Track 2: run standalone review OR import verified clean-review rounds, then refresh brief
assay-harness review import docs/reviews/pr-1/01-impl docs/reviews/pr-1/02-delta
assay-harness brief
gh pr create --body-file "$(git rev-parse --path-format=absolute --git-path assay-harness/brief.md)"
```

| Track | For | Needs |
| --- | --- | --- |
| 0 | Trivial behaviour-preserving edits (typos, comments, formatting) | Nothing |
| 1 | Default changes | `verify` (plus `baseline` on brownfield/failing suites) and the brief |
| 2 | Money, permissions, security/SQL hardening, state transitions, migrations, implicit brownfield contracts, or risky areas in base `AGENTS.md`/`REVIEW.md` | Track 1 + independent review (`review` or `review import`) |

## Commands

### `assay-harness baseline`

```sh
assay-harness baseline [--base <ref>] [--worktree] [--lang ko|en] -- <cmd> [args...]
```

- Captures the control run at the base commit (in-place when on a clean base commit, or inside an isolated temporary detached worktree with `--worktree`) and extracts deterministic failure IDs across Go, pytest, Jest/Vitest, Cargo, Gradle/JUnit, and `node --test`.
- Saves the baseline record on both exit `0` (clean baseline) and exit `1` (pre-existing failures recorded). Exit `2` (usage/cannot start), `3` (refused), `4` (mutated repo / git stopped) save nothing.

### `assay-harness verify`

```sh
assay-harness verify [--base <ref>] [--lang ko|en] -- <cmd> [args...]
```

- Requires a clean commit with `base != HEAD` (`origin/HEAD` -> `origin/main` -> `main` -> `origin/master` -> `master`).
- Preserves the caller's subproject working directory (`cwd`) and displays the executed command and `cwd` directly on the facts line above the fold.
- Compares failures against any recorded baseline for `(base, cwd, cmd)`: `parity_pass`, `fixed`, `unchanged_fail` (only when structured failure IDs exist in both runs and `new == 0`), `unparsed_fail` (when both failed without parsed IDs), or `regressed`.
- Uses a CommonMark fence-aware parser for `` `path:line` ``, `` `path:a-b` ``, and `` `path#La-Lb` `` so odd backticks inside fenced code blocks never invert parity.
- **Post-verify hook (`ASSAY_HARNESS_POST_VERIFY_HOOK`)**: runs an absolute executable path in the repository top with a 5-second process-group timeout and single-line sorted JSON on stdin:

  ```json
  {"base":"9f8e7d6...","baseline":"parity_pass","brief":{"digest":"...","refs":6,"refs_ok":6,"unmentioned":0},"command":["go","test","./..."],"cwd":".","duration_ms":1820,"event":"verify","exit_code":0,"head":"a1b2c3d...","other":{"added":85,"deleted":12,"files":3},"result":"pass","review":"fresh","review_stats":{"deferred":0,"disputed":0,"duplicate":0,"fixed":2,"rejected":0,"rounds":2},"tests":{"added":26,"changed":1,"deleted":0,"new":1,"removed":7},"tree":"5e6f7a8...","version":"0.2.1"}
  ```

  ```sh
  #!/bin/sh
  out="$HOME/.local/share/assay-harness"
  mkdir -p "$out" && jq -c --arg ts "$(date -u +%Y-%m-%dT%H:%M:%SZ)" --arg repo "$PWD" \
    '{ts: $ts, repo: $repo, verify: .}' >> "$out/verify.jsonl"
  ```

| exit | Meaning |
| --- | --- |
| 0 | Passed |
| 1 | Check command failed (facts and baseline delta still written) |
| 2 | Usage, config, brief, or baseline record error, or command could not start |
| 3 | Refused: dirty worktree, `base == HEAD`, unknown base, or not a Git repo |
| 4 | Command mutated the repository, or git failed/stopped |

### `assay-harness brief`

```sh
assay-harness brief [--base <ref>] [--lang ko|en]
```

- Refreshes `brief.md` references, unmentioned files, and review freshness (including disputed `reject`/`defer` counts) in milliseconds without re-running tests or overwriting the recorded verify command.
- Reuses `last-verify.json` only when `(HEAD, Base, Tree)` match; when matched, emits the post-verify hook with `"event": "brief"` so final brief/review states reach external collectors without redundant test reruns. Otherwise renders `UNVERIFIED` / `미실행`, exits `1`, and skips the hook.

### `assay-harness review` & `assay-harness review import`

```sh
assay-harness review [--base <ref>] [--context <file>] [--reviewer <name>]...
assay-harness review import [--base <ref>] <round-dir>...
```

- **Standalone `review`**: runs `claude` and/or `codex` on a streamed, O(1)-memory, `chmod a-w` snapshot of committed `HEAD` (`GIT_DIR=/dev/null`, symlinks materialized as plain files, `REVIEW.md` loaded from `base`, 256 KiB packet cap, 10-minute timeout). Sequential runs for the same `(HEAD, base)` merge outcomes instead of overwriting earlier reviewers.
- **Structured `review import`**: deterministically verifies `clean-review/round/v1` round directories (`round.json`, `findings.json`, `ledger.jsonl`) — checking the unbroken `impl` -> `delta` commit chain from `base` to `HEAD` (or `HEAD^{tree}`), reviewer completion/waives, and valid dispositions (`fix` ancestor commit, `reject` evidence, `defer` target + quote, non-cyclic `duplicate`) — and writes the canonical report with disputed (`reject`/`defer`) findings surfaced via verified repository paths and structured stats (`review fresh (N disputed)` on the facts line when `N > 0`). Exits `1` without writing if any finding is undisposed or the chain is broken.

### `assay-harness version`

```sh
assay-harness version   # or --version / -v
```

### Configuration

Optional `.assay-harness.json` at repository root (`DisallowUnknownFields`):

```json
{"reviewers": ["codex"], "lang": "en"}
```

## Skills

| Skill | When it applies | What it defines |
| --- | --- | --- |
| `assay-harness` (core) | Before risky brownfield work and when finishing / opening a PR | Three-stage assay (`baseline` -> `verify`/`brief` -> `review`/`review import`), Track 0/1/2, and the 60-second brief |
| `brownfield` | Before editing legacy code, SQL hardening, migrations, or UI regressions | Caller & input contract matrix, 1:1 rule parity ledger (`KEEP`/`CHANGE`/`[ASK]`), reachable user flows + before/after snapshots, clean domain/adapter seams (single source of truth over band-aids), and deterministic linter ratchets |
| `decision-table` | Multi-condition rules or unstated requirements | Decision table, five commonly omitted gaps, and recommended-answer questions asked once |
| `evidence` | Bug fixes, security patches, and refactors | Before/after reproduction or parity proof backed by `assay-harness baseline` and `verify` |

## Known limits

As of v0.2.1:

- `review fresh` (`리뷰 최신`) is an unsigned local report check (though `review import` validates the full commit chain and finding dispositions before writing it).
- Line citation checks verify line bounds exist at `HEAD`, not semantic relevance.
- Baseline failure extraction recognizes standard runner formats (Go, pytest, Jest/Vitest, Cargo, Gradle/JUnit, `node --test`); unrecognized runners report `unparsed_fail` rather than claiming zero regressions.
- Test classification is path/filename-based (`*_test.go`, `test_*.py`, `*_test.py`, `*.test.*`, `*.spec.*`, `*Test.java`, `*Tests.java`, `*IT.java`, and `test/`, `tests/`, `__tests__/`, `spec/`, `testdata/`). Inline tests such as Rust `#[cfg(test)]` count as `other`.
- Descendant processes that call `setsid` escape process-group cleanup.

## Relation to Jaekit v1

| | Jaekit v1 | assay-harness v0.2.1 |
| --- | --- | --- |
| Governs | Agent process (plans, path locks, run budgets) | Verifiable control-vs-sample results (baseline delta, brief, independent review) |
| Artifacts | SPEC, PLAN, REVIEW, PROGRESS, logs | One brief (`brief.md`) + untracked baseline/review records |
| Size | ~25,000 lines of Go, 24 commands | <= 3,200 lines of stdlib-only Go, 5 commands |

## Documents

| Document | Contents |
| --- | --- |
| [Docs Site](https://jgoneit.github.io/assay-harness/) | Interactive PR brief workbench, 3-stage architecture, and Korean reference guide |
| [docs/design.md](docs/design.md) (Korean) | Design decisions, v0.2.0 revision, command contracts, non-goals |
| [docs/workflow.md](docs/workflow.md) (Korean) | Roles, gates, PR workflow, owner decisions |
| [AGENTS.md](AGENTS.md) | Repository rules for agents |

## Development

```sh
scripts/check.sh
npm --prefix site run verify
```

| Target | Limit |
| --- | --- |
| Production Go | 3,200 lines |
| Test Go | 3,200 lines |
| `AGENTS.md` | 80 lines |
| Core skill | 80 lines |
| Each optional skill | 50 lines |

License: [MIT](LICENSE)
