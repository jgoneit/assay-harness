# Repository instructions

assay-harness: a zero-code Markdown skill plugin (core `assay-harness` + 4 optional skills: `architect`, `brownfield`, `decision-table`, `evidence`) for Claude Code, Codex, and agy. It defines what a finished change must show (pre-coding dissection/design alignment, base-commit control, clean-commit verification with the project's native test runner, single-pass read-only sub-agent review for Track 2, and a 60-second PR brief) with zero binary, zero hooks, and zero workflow lock-in. The legacy Go CLI is permanently archived at tag `v0.2.1`. Design: `docs/design.md`. Workflow: `docs/workflow.md`.

## Rules

1. Zero runtime code in the plugin: no Go binary, no `go.mod`, no agent hooks, and no state-machine ledgers (`scripts/check.sh` enforces zero `*.go` files).
2. Keep skills compact and budget-bound: `AGENTS.md <= 80` lines, `plugin/skills/assay-harness/SKILL.md <= 80`, `plugin/skills/architect/SKILL.md <= 35`, every other optional `plugin/skills/*/SKILL.md <= 50`.
3. Never lock how an agent codes or debugs; specify only what finished evidence and clean boundaries look like.
4. Keep manifest versions strictly synchronized across `plugin/plugin.json`, `plugin/.claude-plugin/plugin.json`, `plugin/.codex-plugin/plugin.json`, and `.claude-plugin/marketplace.json`.
5. Delete before you guard: fix root causes at clean boundaries instead of layering workaround rules or compatibility shims.

## Verification

```sh
scripts/check.sh
```

`scripts/check.sh` verifies zero Go files, skill line budgets, YAML frontmatter, zero stale binary CLI invocations in skills, and manifest JSON/version parity. Changes under `site/` also require `npm --prefix site run verify`.

## Work

- One coherent slice, one branch (`feat/<slug>`, `fix/<slug>`), one PR.
- Write the PR brief at `$(git rev-parse --path-format=absolute --git-path assay-harness)/brief.md` (untracked) and pass it to `gh pr create --body-file`.
- For non-trivial or risky changes (Track 2: plugin manifests, skills, `scripts/check.sh`, `site/` security/build scripts), run one clean-context read-only native sub-agent review on `git diff main..HEAD` without passing your implementation narrative.
- `.local/` is ignored and holds private notes. Never include conversations, local config paths, usernames, or private plans in commits, PRs, or docs.
- Language: `AGENTS.md`, `REVIEW.md`, `SKILL.md` in English; `README.md` (English) and `README.ko.md` (Korean) stay in parity; `docs/` and `site/` in Korean.
