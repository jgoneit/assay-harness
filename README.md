<p align="center"><strong>assay-harness</strong><br />Zero-code Markdown skills to verify a change cleanly and review any PR in 60 seconds.</p>

<p align="center">
  <a href="https://github.com/jgoneit/assay-harness/tags"><img src="https://img.shields.io/github/v/tag/jgoneit/assay-harness?label=version&amp;color=4F6CF7" alt="Latest tag" /></a>
  <a href="#install"><img src="https://img.shields.io/badge/runtime-zero--code%20skills-0F766E" alt="Zero-code skills" /></a>
  <a href="#install"><img src="https://img.shields.io/badge/agents-Claude%20Code%20%C2%B7%20Codex%20%C2%B7%20agy-8A63D2" alt="Claude Code, Codex and agy" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-168975" alt="MIT license" /></a>
</p>

<p align="center"><strong>English</strong> · <a href="README.ko.md">한국어</a> · <a href="https://jgoneit.github.io/assay-harness/">Docs Site</a><br /><a href="#install">Install</a> · <a href="#workflow">Workflow</a> · <a href="#reading-a-brief">Reading a brief</a> · <a href="#skills">Skills</a> · <a href="#known-limits">Known limits</a> · <a href="docs/design.md">Design (Korean)</a></p>

**assay-harness** is a **zero-code Markdown skill plugin** for Claude Code, Codex, and Antigravity (`agy`). Its single goal is to cut human PR review and verification time to about **60 seconds** without locking how the agent codes or wrapping it in brittle binaries and `Stop` hooks. Interactive guide: [jgoneit.github.io/assay-harness](https://jgoneit.github.io/assay-harness/).

- **One-page 60-second PR brief.** Written untracked at `$(git rev-parse --path-format=absolute --git-path assay-harness)/brief.md` and submitted directly with `gh pr create --body-file`. Five concise answers above the fold show what changed, the key assumption, what actually ran (with untested/weakened checks in bold), up to three risky spots, and what only a human can decide (`[ASK]`); detailed proof lives inside `<details>`.
- **Zero binary, zero hook friction.** Uses only Git, the repository's own test/lint command, and the host's native read-only sub-agent. No `go install`, no Stop hooks interrupting WIP commits, and no runtime conflicts across Java/Spring, TypeScript, Python, Go, Rust, or mixed monorepos.
- **End-to-end SDD & clean boundaries.** Five compact skills (**under 150 lines total**) cover the full loop without workflow lock-in: frame structural options and open decisions before writing a spec, pin caller contracts and base-commit baselines, fix root causes at clean domain/adapter seams, and surface uncertainty plainly instead of hiding it behind green checkmarks.

## Why

On real brownfield codebases, writing a patch is rarely the bottleneck — **verifying and trusting the change** is:

- Did the change preserve existing caller contracts and implicit legacy rules?
- Were pre-existing test failures separated from new regressions?
- Did the project's real check command pass on a clean commit without leaving dirty files?
- Which assumptions, unreached branches, `[AUTO]` decisions, or `[ASK]` questions actually need a human?

In theory, locking agents behind custom binaries and hard hooks sounds safer; in practice, real work is full of broken legacy suites, shifting specs, and sandbox differences. Heavy meta-harnesses push agents toward satisfying gate checks instead of digging into real risks. `assay-harness` delegates deterministic enforcement to **your repository's own tests and CI**, and focuses purely on transparent, 60-second human review.

## Workflow

```mermaid
%%{init: {"sequence": {"mirrorActors": false}}}%%
sequenceDiagram
    actor You
    participant Agent as Coding agent
    participant Sub as Read-only sub-agent

    You->>Agent: Task or change request
    opt Spec-driven framing, brownfield, or failing suite
        Note over Agent: Trace live flow & git history, compare 2-3 shapes & settle decisions, pin contracts / base check
    end
    Note over Agent: Implements fix at clean boundary and commits on branch
    Note over Agent: Runs project check command on clean HEAD (git status empty)
    opt Risky changes (Track 2)
        Agent->>Sub: git diff + AGENTS.md/REVIEW.md + consumer pointers (no narrative)
        Sub-->>Agent: Concrete defects with failure scenarios + path:line
        Note over Agent: Fixes valid defects, re-commits, re-runs check
    end
    Note over Agent: Writes 60-second brief.md inside .git/assay-harness/
    Agent->>You: gh pr create --body-file .git/assay-harness/brief.md
    Note over You: Read above the fold in 60 seconds and decide
```

## Track 0 · 1 · 2

| Track | Scope | Required finish line |
| --- | --- | --- |
| **Track 0** | Behaviour unchanged and trivial (typo, formatting, comment) | Skip `assay-harness` |
| **Track 1** | Default feature, fix, or refactor | Clean-commit run of the project's check command (+ base-commit control on failing suites) and 1-page brief |
| **Track 2** | Money, permissions, security/SQL hardening, state transitions, migrations, implicit brownfield contracts, or risky paths named in `AGENTS.md`/`REVIEW.md` | Track 1 + one clean-context read-only native sub-agent review (without implementation narrative) |

## Reading a brief

Every PR body starts with one factual summary line read from Git and the check command, followed by five short sections above the fold (at most three sentences each) and folded details, all localized to the user's language (keeping `[AUTO]` and `[ASK]` verbatim):

| Order | Section | What to inspect in ~60 seconds |
| --- | --- | --- |
| 1 | **Summary line** | Commit & base SHA, exact check command + pass/fail + baseline delta, changed file stats, Track, and review status (including any `reject`/`defer` count) |
| 2 | **Please decide** | `[ASK]` items for hard-to-undo decisions (data, permissions, migrations, public APIs) or unclear legacy behaviour |
| 3 | **Key assumption** | What breaks the change if false, and provenance (`user confirmed`, `ran it`, `real data`, `traced in code`, or `guess`) |
| 4 | **What actually ran** | **Bold** disclosures of skipped/weakened/deleted tests, flaky retries, unreached changed code, pre-existing failures, or missing/same-family reviews |
| 5 | **Where to look** | At most three `path:a-b` ranges verified against `HEAD`, each with its risk |

Detailed evidence (`Track`, `[AUTO]` decisions with `path:line` and blast radius, pre-edit contract/parity tables, test scenarios, mocked boundaries, full changed file list, and Track 2 review dispositions) lives inside `<details><summary>Detailed evidence</summary>`.

## Install

Install the skill plugin directly into your agent host — no binary download required.

### Claude Code

```text
/plugin marketplace add jgoneit/assay-harness
/plugin install assay-harness@assay-harness
```

Update later:

```sh
claude plugin marketplace update assay-harness
claude plugin update assay-harness@assay-harness
```

### Codex

```sh
codex plugin marketplace add jgoneit/assay-harness --ref main
codex plugin add assay-harness@assay-harness
```

Update later:

```sh
codex plugin marketplace upgrade assay-harness
```

### Antigravity (`agy`)

```sh
git clone https://github.com/jgoneit/assay-harness.git ~/plugins/assay-harness
~/plugins/assay-harness/scripts/sync-local.sh
agy plugin validate --strict ~/.gemini/config/plugins/assay-harness
```

Update later:

```sh
git -C ~/plugins/assay-harness pull --ff-only
~/plugins/assay-harness/scripts/sync-local.sh
```

## Skills

All 5 skills ship inside `plugin/skills/` and stay strictly under line budgets enforced by `scripts/check.sh`:

| Skill | When it applies | What it defines |
| --- | --- | --- |
| `assay-harness` (core, <=80 lines) | Finishing or handing over a change, risky brownfield work, opening a PR | Clean Architecture ownership default, Track 0/1/2, base vs clean `HEAD` verification, Track 2 clean-context native sub-agent review, and the 60-second brief |
| `frame` (<=35 lines) | Starting spec-driven development (SDD), unfamiliar/legacy code, or structural trade-offs | Live runtime path & commit-history origin trace, 2-3 distinct structural shapes compared, and human-only decisions settled in one pass with recommended answers |
| `brownfield` (<=50 lines) | Before editing legacy code, SQL hardening, migrations, or UI regressions | Caller & input contract matrix, 1:1 rule parity ledger (`KEEP`/`CHANGE`/`UNCLEAR -> [ASK]`), reachable user flows, clean domain/adapter seams, and deterministic linter ratchets |
| `decision-table` (<=50 lines) | Multi-condition rules or unstated requirements | Decision table, five commonly omitted gaps (counts/ownership, lifecycle, concurrency, allowed/unique values, failure residue), and recommended-answer questions asked once |
| `evidence` (<=50 lines) | Bug fixes, security patches, and refactors | Before/after reproduction on the reported surface (base commit / worktree vs `HEAD`) and outer-boundary parity proof |

## Known limits

- **No binary guardrails by design.** By design, the agent itself runs Git and the project's test runner and writes the summary line — there is no compiled binary verifying `HEAD` blob line numbers or blocking Stop events. CI (`scripts/check.sh` / GitHub Actions) and human PR review remain the authoritative merge gates.
- **Native sub-agent review is single-pass and advisory.** Read-only sub-agents catch cross-file regressions, band-aids, and contract breaks cheaply without multi-round ledger delays; teams wanting external sandboxed dual-model ledgers can still invoke specialized review tools manually when needed.
- **Archive of Go CLI (`v0.2.1`).** If you specifically want deterministic binary facts blocks, `baseline` failure parsers, or post-verify hook JSONL emission, check out tag [`v0.2.1`](https://github.com/jgoneit/assay-harness/tree/v0.2.1).

## Repository check

```sh
scripts/check.sh
npm --prefix site run verify   # when editing site/
```
