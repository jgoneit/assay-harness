# Review rules

Rules for reviewing a change to this repository, taken from `AGENTS.md` and `docs/design.md`. Report a break of one of them with the rule, a reproducible failure scenario, and `path:line`.

## Flag

- **Re-introduced binary/hook scaffolding.** Flag any `.go` source, `go.mod`, hook script, or state-machine ledger added back into the zero-code skill plugin.
- **Skill budget or stale CLI drift.** Flag any skill exceeding line budgets (`AGENTS.md <= 80`, core `SKILL.md <= 80`, `architect <= 35`, other optional skills `<= 50`), missing YAML frontmatter (`name` + `description`), or referencing retired `assay-harness` binary subcommands (`verify`, `baseline`, `brief`, `review`) or `go install`.
- **Manifest mismatch.** Flag version drift or invalid JSON across `plugin/plugin.json`, `plugin/.claude-plugin/plugin.json`, `plugin/.codex-plugin/plugin.json`, `.claude-plugin/marketplace.json`, and `.agents/plugins/marketplace.json`.
- **Docs site regression.** Flag changes to `site/` that introduce external CDN/Three.js dependencies, em/en-dashes (`—`/`–`), contrast violations, broken path allowlist checks in `site/scripts/serve.mjs`, or failing `npm --prefix site run verify`.
- **English/Korean parity and hygiene.** `AGENTS.md`, `REVIEW.md`, and `SKILL.md` must stay in English; `README.md` and `README.ko.md` must not contradict each other; zero private repo names, local paths, usernames, or `.local/` content anywhere in commits, PRs, or docs.

## Do not flag

- **Korean where it belongs.** `docs/`, `README.ko.md`, `site/`, and Korean brief examples in skills/docs are in Korean on purpose.
- **Intentional historical references to `v0.2.1`.** Noting in `README`/`docs/design.md` that the Go CLI is archived at tag `v0.2.1` is intentional.
