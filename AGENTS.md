# Repository instructions

assay-harness (`v0.2.0`), the successor to Jaekit v1: one Go binary (`baseline`, `verify`, `brief`, `review` / `review import`, `version`) and a modular skill set that verify changes from base-commit baseline to 60-second inspection brief. Design: `docs/design.md`. Workflow: `docs/workflow.md`. Read both before changing anything.

## Rules

1. Delete before you guard. Guard only states that can legitimately occur; when a state should never exist, remove what produces it.
2. No compatibility code: no rule versions, no reading old formats, no deprecated flags. A behavior change removes the old path in the same PR.
3. Production Go stays at or under 3,200 lines and test Go at or under 3,200 (`scripts/check.sh` enforces it, alongside manifest version parity and skill budgets).
4. Go standard library only: `go list -m all` lists this module and nothing else, so neither a `require` nor a `go.work` may bring in another module. Configuration is JSON (`.assay-harness.json`: `reviewers`, `lang`).
5. Run commands as argv through `os/exec`, never as shell strings. Use the user's `git` CLI.
6. Output is deterministic: same repository state and inputs give the same bytes. The binary never calls a model except inside `assay-harness review`, and never reads the clock except to measure durations.
7. Exit 0 is the only pass across `baseline`, `verify`, `brief`, `review`, and `review import`. Anything unobserved, unverified, failed, dirty, or mutated never exits 0.
8. The binary does not choose Tracks, gate merges, estimate cost, record event history, or store prompts. Passing JSON facts to `ASSAY_HARNESS_POST_VERIFY_HOOK` is not recording.

## Tests

- Test against real `git init` repositories in `t.TempDir()`. No mocks of Git.
- Reviewer CLIs are replaced by small fake executables in tests. Real CLI runs are manual smoke checks.
- Do not write tests that pin prose document wording.

## Verification

```sh
scripts/check.sh
```

It runs `go vet` and `go test -race`; `budget_test.go` checks gofmt formatting, line budgets, zero external Go modules, and version parity across plugin manifests. Changes under `site/` also require `npm --prefix site run verify`.

## Work

- One coherent slice, one branch (`feat/<slug>`, `fix/<slug>`), one PR.
- The PR body is the brief (`git rev-parse --path-format=absolute --git-path assay-harness/brief.md`): facts block written by `assay-harness verify`/`brief`, five answers above the fold, folded evidence (`docs/design.md` §6). Mark self-made decisions `[AUTO]` and open questions `[ASK]`.
- The session that implemented a PR does not count as its review. Use independent read-only review (`assay-harness review` or structured `clean-review` rounds imported via `assay-harness review import`).
- Risky areas (Track 2): `internal/gitx/`, `internal/baseline/`, `internal/markdown/`, `internal/verify/`, `internal/review/`, and exit codes in `cmd/assay-harness/main.go`.
- Targets: macOS and Linux only. No native Windows code paths.
- `.local/` is ignored and holds private inputs; Go tooling skips it. Never quote conversations, local config paths, usernames, or private plans in commits, PRs, or docs.
- Language: `AGENTS.md`, `REVIEW.md`, `SKILL.md`, code, and comments in English. `README.md` is English and `README.ko.md` is its Korean counterpart; update both in the same PR. `docs/` is in Korean.
