# Repository instructions

assay-harness, the successor to Jaekit v1: one Go binary (`assay-harness verify`, `assay-harness review`) and a core skill (plus optional skills the agent picks when needed) that let a person decide in 60 seconds, from a single brief, whether to trust an agent's change. Design: `docs/design.md`. How we work: `docs/workflow.md`. Read those two before changing anything.

## Rules

1. Delete before you guard. A guard is a fix only when the state it handles can legitimately occur; when that state should never exist, find and remove what produces it. When a review finding class repeats anyway, stop guarding: narrow the contract or remove the feature, and add no further check, shim or special case.
2. No compatibility code: no rule versions, no reading old formats, no deprecated flags. A behavior change removes the old path in the same PR.
3. Production Go stays at or under 1,200 lines (700 during Phase 1) and test Go at or under 1,500 (`scripts/check.sh` enforces it). Every PR body states net lines for production Go, test Go and docs.
4. Go standard library only: `go list -m all` lists this module and nothing else, so neither a `require` nor a `go.work` may bring in another module. Configuration is JSON.
5. Run commands as argv through `os/exec`, never as shell strings. Use the user's `git` CLI.
6. Output is deterministic: same repository state and inputs give the same bytes. The binary never calls a model except inside `assay-harness review`, and never reads the clock except to measure durations.
7. Exit 0 is the only pass. Anything that cannot be observed counts as not passed, never as passed.
8. The binary does not choose Tracks, gate merges, estimate cost, record events or store prompts.

## Tests

- Test against real `git init` repositories in `t.TempDir()`. No mocks of Git.
- Reviewer CLIs are replaced by small fake executables in tests. Real `claude` and `codex` runs are manual smoke checks, once per phase.
- Do not write tests that pin document wording.

## Verification

```sh
scripts/check.sh
```

It runs `go vet` and `go test -race`; `budget_test.go` inside `go test` checks gofmt formatting and the line and dependency budgets over the files Git tracks or would track. CI runs the same file on Ubuntu and macOS.

## Work

- One slice, one branch (`feat/<slug>`, `fix/<slug>`), one PR, net ≤300 lines of production Go. Tests are bounded by the test Go budget.
- The PR body is the brief, `git rev-parse --git-path assay-harness/brief.md`: the facts line written by `assay-harness verify`, then the five answers above the fold and the folded evidence (`docs/design.md` §6). Mark self-made decisions `[AUTO]` and open questions `[ASK]`.
- The session that implemented a PR does not count as its review. Every review round in this repository runs a fresh read-only claude session (owner decision 5 in `docs/workflow.md`); if it returns no result, the PR says why. Record each finding on one line in the form `docs/workflow.md` §3 gives.
- Risky areas in this repository (a change to any of them is Track 2): `internal/gitx/`, the pass or fail verdict in `internal/verify/verify.go`, review isolation in `internal/review/`, and exit codes in `cmd/assay-harness/main.go`.
- Targets: macOS and Linux only. No native Windows code paths.
- `.local/` is ignored and holds private inputs; Go tooling skips it. Never quote conversations, local config paths or private plans in commits, PRs or docs.
- Language: `AGENTS.md`, `SKILL.md`, code and comments in English. `README.md` is English and `README.ko.md` is its Korean version; change both in the same PR. `docs/` is in Korean.
