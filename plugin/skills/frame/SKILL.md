---
name: frame
description: "Frame a non-trivial change before writing a spec or code: trace current runtime flow and commit history, compare 2-3 structural shapes, and settle decisions only a human can make. Use at the start of spec-driven development (SDD), unfamiliar codebase exploration, or structural trade-off discussions."
---

# frame

Use this **before** writing a spec or editing code, so you never build 400 lines in the wrong direction or bolt a symptom-site band-aid onto legacy code you have not understood. Keep working notes in `$(git rev-parse --path-format=absolute --git-path assay-harness)/frame.md` (untracked; never committed).

## 1. Understand current flow and origin

- **Live runtime path**: trace the real path from entry point to state/IO boundary (callers, data shapes, invariants, and side effects). Delegate broad repo reads to a read-only sub-agent to keep your context lean.
- **Commit history and intent**: for every non-obvious branch, guard, or constraint, check `git log -S` / `git log -L` / `git blame` and tests before treating it as dead code. Separate intentional domain rules from historical accidents.

## 2. Compare 2-3 structural shapes

Do not lock onto the first patch that comes to mind. Sketch **2 to 3 genuinely distinct shapes** (e.g. narrowing the boundary/model vs extracting a pure domain seam vs local patch) and compare each concisely:

- **Boundary & data shape**: where the invariant lives (pure domain vs SQL/HTTP/UI adapter) and whether duplicate enforcement collapses into one source of truth.
- **Blast radius & subtraction**: callers touched, legacy shims/branches removed vs added, and migration risk.
- **Verification surface**: how the change is proven at the outer boundary without mocking your own domain.

Name **one recommended shape** and the single assumption that would flip your recommendation.

## 3. Settle open decisions before spec or code

Resolve the open branches of the change before writing a spec or code:

- **Self-answer first**: never ask the person what reading code, running a command, or checking `git log` can settle.
- **Ask human-only decisions together**: surface only choices the code cannot decide (business intent, unclear legacy behaviour, irreversible schema/API/auth trade-offs, scope boundaries) in one concise turn (using structured choice tools when available), **each with your recommended answer and reason**.
- **Hand off into SDD & Assay**: once aligned, pin multi-condition rules with `decision-table` or legacy contracts with `brownfield` as needed, and carry settled `[AUTO]` boundary choices and any deferred `[ASK]` straight into the `assay-harness` brief.
