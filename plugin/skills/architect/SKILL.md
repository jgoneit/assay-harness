---
name: architect
description: "Dissect unfamiliar or legacy code (how it runs and why git history shaped it), compare 2-3 distinct design options before coding, and stress-test the plan through a concise grill-me interview on decisions only a human can settle. Use during initial planning, unfamiliar codebase exploration, architectural trade-offs, or when asked to dissect, compare options, architect, or grill a plan."
---

# architect

Use this **before** committing to an implementation plan or editing code, so you never write 400 lines in the wrong direction or bolt a symptom-site band-aid onto legacy code you have not understood. Keep working notes in `$(git rev-parse --path-format=absolute --git-path assay-harness)/plan.md` (untracked; never committed).

## 1. Dissect (`how` and `why`)

- **How it works today**: trace the live path from entry point to state/IO boundary (callers, data shapes, invariants, and side effects). Delegate broad repo reads to a read-only sub-agent to keep your context lean.
- **Why it looks this way**: for every non-obvious branch, workaround, or constraint, check `git log -S` / `git log -L` / `git blame` and tests before assuming it is dead code. Separate intentional domain rules from historical accidents.

## 2. Compare (2-3 structural options)

Do not lock onto the first patch that comes to mind. Sketch **2 to 3 genuinely distinct shapes** (e.g. narrowing the boundary/model vs extracting a pure domain seam vs local patch) and compare each concisely:

- **Boundary & data shape**: where the invariant lives (pure domain vs SQL/HTTP/UI adapter) and whether duplicate enforcement collapses into one source of truth.
- **Blast radius & subtraction**: callers touched, legacy branches/shims deleted vs added, and migration risk.
- **Verification surface**: how the change is proven at the outer boundary without mocking your own domain.

Name **one recommended option** and the single assumption that would flip your recommendation.

## 3. Align (`grill-me` decision interview)

Stress-test the recommended plan branch by branch before coding:

- **Self-answer first**: never ask the person what reading code, running a command, or checking `git log` can settle.
- **Ask human-only branches together**: surface only choices the code cannot decide (business intent, unclear legacy quirks, irreversible schema/API/auth trade-offs, scope cuts) in one concise turn (using structured choice tools when available), **each with your recommended answer and why**.
- **Feed forward**: once aligned, pin legacy contracts or multi-condition rules with `brownfield` or `decision-table` if needed, and carry settled `[AUTO]` boundary choices and any deferred `[ASK]` into the `assay-harness` brief.
