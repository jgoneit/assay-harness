---
schema: design.md/v1
project: assay-harness site
product_version: v0.1.2
theme: ghostty-vercel-semantic-terminal
color_space: oklch
modes: [dark, light]
default_mode: dark
storage_key: starlight-theme
tokens:
  dark:
    --ah-bg-canvas: "oklch(0.135 0.014 258)"     # Deep Ghostty slate-obsidian (#080b12)
    --ah-bg-surface: "oklch(0.172 0.016 258)"    # Elevated panel (#0f141f)
    --ah-bg-elevated: "oklch(0.212 0.018 258)"   # Chrome / interactive hover (#171e2d)
    --ah-bg-instrument: "oklch(0.112 0.014 258)" # Recessed Ghostty terminal cavity (#05080f)
    --ah-border-hairline: "oklch(0.275 0.018 258)" # 1px Geist structural gridline
    --ah-border-strong: "oklch(0.40 0.022 258)"  # Crosshair (+) & active border
    --ah-ink: "oklch(0.985 0.004 255)"           # Crisp headline & bold lead ink
    --ah-ink-body: "oklch(0.845 0.014 255)"      # Comfortable body ink
    --ah-ink-muted: "oklch(0.675 0.018 255)"     # Secondary metadata ink
    --ah-binary: "oklch(0.76 0.135 225)"         # Sky/Cyan (binary, Git SHAs, paths, links)
    --ah-pass: "oklch(0.78 0.155 162)"           # Emerald (exit 0 / pass / fresh / +additions)
    --ah-agent: "oklch(0.74 0.145 275)"          # Indigo (agent judgment & isolated review)
    --ah-ask: "oklch(0.82 0.155 80)"             # Amber ([ASK] / Track 2 / caveats / limits)
    --ah-fail: "oklch(0.71 0.185 18)"            # Rose/Coral (exit != 0 / -deletions)
  light:
    --ah-bg-canvas: "oklch(0.995 0.002 250)"     # Crisp Geist light canvas (#fcfdff)
    --ah-bg-surface: "oklch(0.968 0.005 250)"    # Secondary neutral band (#f4f6fa)
    --ah-bg-elevated: "oklch(0.942 0.007 250)"   # Hover / control fill (#eaedf4)
    --ah-bg-instrument: "oklch(0.13 0.016 258)"  # Dark terminal & facts bar contrast (#080b13)
    --ah-border-hairline: "oklch(0.885 0.01 252)" # 1px Geist hairline (#dbe0ea)
    --ah-border-strong: "oklch(0.71 0.016 252)"  # Crosshair (+) & hover border (#9aa4b8)
    --ah-ink: "oklch(0.15 0.015 258)"            # Crisp headline & bold lead ink (#0b101b)
    --ah-ink-body: "oklch(0.32 0.018 258)"       # Comfortable body ink (#333e52)
    --ah-ink-muted: "oklch(0.47 0.018 256)"      # Secondary metadata ink (#57647a)
    --ah-binary: "oklch(0.49 0.145 235)"         # AA Vercel Blue (binary, paths, links)
    --ah-pass: "oklch(0.47 0.135 160)"           # AA emerald on light
    --ah-agent: "oklch(0.48 0.165 275)"          # AA indigo on light
    --ah-ask: "oklch(0.52 0.145 58)"             # AA amber on light
    --ah-fail: "oklch(0.52 0.195 18)"            # AA rose/red on light
typography:
  --ah-font-display: "'Geist Variable', 'Geist', 'Geist Fallback', 'Pretendard Variable', -apple-system, BlinkMacSystemFont, sans-serif"
  --ah-font-sans: "'Geist Variable', 'Geist', 'Geist Fallback', 'Pretendard Variable', -apple-system, BlinkMacSystemFont, sans-serif"
  --ah-font-mono: "'JetBrains Mono Variable', 'JetBrains Mono', ui-monospace, SFMono-Regular, Menlo, monospace"
  --ah-radius-sm: "4px"
  --ah-radius-md: "6px"
  --ah-radius-panel: "10px"
budgets:
  lcp_ms: 1500
  cls_max: 0.05
  landing_island_js_kb_gzip: 25
---

# DESIGN.md — assay-harness Official Docs & Showcase

## 1. Visual Theme & Atmosphere

**Ghostty × Vercel Geist**: deep slate-obsidian architectural precision paired with a real, selectable terminal medium and purposeful semantic color hierarchy.
First-time visitors land on the deep Ghostty slate-obsidian dark theme (`--ah-bg-canvas`) by default; a shared toggle (`starlight-theme` in `localStorage` and `data-theme` on `<html>`) switches both the landing pages and Starlight docs cleanly between dark (`dark`) and crisp Geist light (`light`).

## 2. Color Palette & Roles

All colors live in `src/styles/tokens.css` as OKLCH custom properties with a 4-tier ink scale (`--ah-ink`, `--ah-ink-body`, `--ah-ink-muted`, `--ah-ink-subtle`) and five disciplined semantic roles, mapped onto Starlight's `--sl-color-*` variables. Never hardcode raw color literals in components or styles, and use `color-mix(in oklab, ...)` rather than `in oklch` when mixing with neutrals.

- Surfaces stay deep slate-obsidian in dark mode (`--ah-bg-canvas`, `--ah-bg-surface`, `--ah-bg-elevated`) and crisp cool-white in light mode, framed by `1px` `--ah-border-hairline` gridlines.
- Primary CTAs use high-contrast inverted monochrome (`--ah-cta-bg` / `--ah-cta-ink`: white button on dark, slate-black button on light) — never decorative brand gradients.
- `--ah-binary` (Sky/Cyan) marks binary metadata, Git SHAs, file paths, links, and tinted inline code pills (`--ah-code-*`).
- `--ah-pass` (Terminal Emerald) marks verified `exit 0` states, `통과` / `리뷰 최신` signals, `+additions`, and terminal prompts.
- `--ah-agent` (Indigo/Periwinkle) marks agent-written judgment slots (`01`–`04`) and isolated cross-model review surfaces.
- `--ah-ask` (Terminal Amber) marks human-decision `[ASK]` items, `리뷰 낡음` warnings, Track 2 highlights, and Known Limits.
- `--ah-fail` (Rose/Coral) marks `exit != 0`, `-deletions`, deleted tests, and unmentioned changed files.
- Terminal surfaces and deterministic `<!-- assay-harness:facts -->` blocks use `.ah-instrument` (`--ah-bg-instrument` + `color-scheme: dark` + `--ah-instrument-*` tokens) so binary facts stay visually separated from agent judgment in both themes.

## 3. Typography Rules

All fonts are self-hosted via npm (`src/styles/fonts.css`): `@fontsource-variable/geist`, `@fontsource-variable/jetbrains-mono`, and `pretendard` dynamic subset (`pretendardvariable-dynamic-subset.css`). **No decorative or display serifs.**

- English Hero H1: `var(--ah-font-display)` (`Geist Variable`) SemiBold (`600`), `clamp(2.25rem, 4.1vw, 3.35rem)`, `line-height: 1.06`, `letter-spacing: -0.04em`, `text-wrap: balance`.
- Section H2: `Geist Variable` SemiBold (`600`), `letter-spacing: -0.032em`, `line-height: 1.14`.
- Korean headings (`:lang(ko)`): `var(--ah-font-sans)` SemiBold (`600`), `letter-spacing: -0.028em`, `line-height: 1.18` on `h1`, `word-break: keep-all`.
- Korean body (`:lang(ko)`): `line-height: 1.7`, `word-break: keep-all`, `overflow-wrap: break-word`.
- All SHAs, exit codes, line counts, durations, Track numbers, and section indices (`01 / 60-SECOND BRIEF INSPECTOR`) use `var(--ah-font-mono)` with `font-variant-numeric: tabular-nums` and `font-variant-ligatures: none`.
- Placing `'Geist Variable'` ahead of `'Pretendard Variable'` with dynamic `unicode-range` subsetting ensures English pages fetch only the glyphs actually rendered on the page.

## 4. Component Stylings

- Borders: `1px solid var(--ah-border-hairline)` everywhere. Radii stay strictly between `4px` (`--ah-radius-sm`), `6px` (`--ah-radius-md`), and `10px` (`--ah-radius-panel`).
- Badges & tokens (`[ASK]`, `[AUTO]`, `exit 0`, `Track 2`): `4px` radius, `1px` border, exact token text in monospace.
- Code blocks: Starlight Expressive Code with dual `github-dark` / `github-light` themes, `4px` radius, hairline border, and `var(--ah-font-mono)`.

## 5. Layout Principles & Depth

- Vercel-style architectural `1px` grid framing the `1200px` main container with continuous vertical rails, `1px` horizontal section dividers, and subtle `+` coordinate crosshairs pinned to rail intersections (desktop `≥1220px`).
- Hero backdrop uses a faint blueprint grid masked softly around the top frame — zero glow blobs or garish SaaS gradients.
- Depth comes from `1px` hairlines, subtle `1px` inner top highlights on terminal bezels, and tonal surface steps — never heavy blurred drop shadows.
- Docs measure follows Starlight's readable three-column layout.

## 6. Interactive Surfaces & Motion

- **Ultra-Minimal Single-Screen Cover → 3-Column Docs (0 KB landing island JS)**: The landing page (`/`, `/ko/`) ships pure HTML + CSS with a minimal header, plain user-value headline & 1-sentence summary, primary `Read the Docs →` / `Quickstart` buttons straight into Starlight's 3-column docs, three quiet value cues, and a single-line footer. All detailed guides, install commands, flags, exit codes, schemas, and Known Limits live in Starlight's three-column documentation pages.
- **Docs interactive widgets (`src/components/docs/`)**: bilingual (`lang="en" | "ko"`) islands (`TrackPicker`, `FactsLineDecoder`, `ExitCodeExplorer`), loaded lazily with `client:visible`. Static pages ship 0 KB island JS.
- Transitions stay within `150ms`–`200ms`, `cubic-bezier(0.2, 0, 0, 1)`.
- Strict `prefers-reduced-motion: reduce`: disables transitions/animations cleanly.

## 7. Do's and Don'ts (Anti-AI-Slop Guardrails)

- **DO**: Lead with verifiable numbers from `assay-harness` v0.1.2 (`≤1,200 LOC Go`, `0 external deps`, `exit 0`, `2 commands`) and disclose all seven Known Limits openly.
- **DO**: Show the real Korean facts line and five Korean headings emitted by v0.1.2, with an English translation overlay where helpful — never pretend v0.1.2 emits English headings.
- **DO**: Keep binary facts and agent judgment visually distinct wherever a brief appears.
- **DO**: Expose `/llms.txt`, `/llms-full.txt`, and `/llms-small.txt` (canonical EN docs only; do not mix EN and KO in one corpus) plus Pagefind search across both locales.
- **DO NOT**: Add decorative 3D objects, display serifs, warm beige paper washes, purple/indigo gradients, glow blobs, rainbow borders, or frosted glassmorphism cards.
- **DO NOT**: Use generic equal-height 3-column Lucide icon cards for feature lists.
- **DO NOT**: Use sparkles (`✨`), rockets (`🚀`), or buzzwords ("revolutionize", "supercharge", "seamless", "AI-powered magic").
- **DO NOT**: Embed fake screenshots, multi-megabyte GIFs, WebGL canvases, external font CDNs, analytics, or smooth-scroll hijacking.

## 8. Responsive Behavior & Verification Gate

- Check `/` and `/ko/` plus key EN and KO docs pages at `1440×900` and `390×844` in both dark and light modes.
- Hard gates: `scrollWidth <= innerWidth` (no horizontal overflow at `390px`), `document.fonts.status === 'loaded'`, WCAG AA contrast, zero console errors, zero failed (4xx/5xx) network requests, LCP `< 1.5s`, CLS `< 0.05`, and passing `npm run check`.
