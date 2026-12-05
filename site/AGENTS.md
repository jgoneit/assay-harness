# Repository instructions

Official documentation and showcase website for [assay-harness](https://github.com/jgoneit/assay-harness), built with Astro + Starlight and deployed to GitHub Pages at `https://jgoneit.github.io/assay-harness/`.

Read [`DESIGN.md`](DESIGN.md) before changing UI, tokens, or copy.

## 1. Source of truth for product facts

- Every command, flag, exit code, file path, line budget, skill contract, config key, hook JSON field, and Known Limit on this site MUST match the **assay-harness** product repository at its documented release (**v0.1.1**, 2026-12-01): specifically `README.md`, `README.ko.md`, `docs/design.md`, `internal/verify/brief.md`, and `plugin/skills/*/SKILL.md`.
- Never invent features, benchmarks, testimonials, logos, or flags.
- When updating the site for a new `assay-harness` release, update the version string consistently across `README.md`, `DESIGN.md`, `AGENTS.md`, `src/components/starlight/SiteTitle.astro`, `astro.config.mjs`, landing copy, and the changelog.
- Be honest about output language: v0.1.1 writes the facts line and the five brief headings in Korean. Show the real output and provide an English overlay or translation table rather than fabricating English binary output.

## 2. Visual & anti-slop rules

- Use only the `--ah-*` CSS custom properties in `src/styles/tokens.css` (and Starlight's mapped `--sl-*` variables). Never hardcode raw hex colors in components.
- Keep Ghostty slate-obsidian dark (`--ah-bg-canvas` in `src/styles/tokens.css`, with 4-tier ink and purposeful semantic roles `--ah-binary`, `--ah-pass`, `--ah-agent`, `--ah-ask`, `--ah-fail`) as the default theme for first-time visitors, sharing `localStorage['starlight-theme']` and `document.documentElement.dataset.theme` between landing pages and Starlight docs (with crisp Geist light as the alternate mode).
- Use `Geist Variable` + `JetBrains Mono Variable` + `Pretendard Variable` only — no decorative/display serifs, no abstract 3D hero objects, no purple/indigo gradients, glow blobs, glassmorphism cards, rainbow borders, sparkles/rockets, generic 3-card icon grids, fake screenshots, external CDNs, trackers, or buzzwords ("revolutionize", "supercharge", "seamless", "AI-powered magic").
- Keep binary facts (`--ah-bg-instrument`) and agent judgment visually distinct wherever a brief is shown.
- Preserve `:lang(ko)` typography (`word-break: keep-all`, `line-height: 1.7`), `tabular-nums` for SHAs/counts/exit codes, `prefers-reduced-motion: reduce`, WCAG AA contrast, and zero horizontal overflow at `390px` width.

## 3. Link & base-path convention

The site builds with `base: '/assay-harness'` and `trailingSlash: 'always'`, and `starlight-links-validator` fails the build on broken or malformed links.

- **In MDX (`src/content/docs/**`)**: Always write root-absolute paths that include the base prefix AND a trailing slash before any `#hash`. Never use relative `./` or `../` links.
  - English docs: `/assay-harness/docs/<section>/<page>/`
  - Korean docs: `/assay-harness/ko/docs/<section>/<page>/`
  - Landing pages: `/assay-harness/` and `/assay-harness/ko/`
  - Static files: `/assay-harness/llms.txt`, `/assay-harness/llms-full.txt`
- **In `src/pages/**` and `src/components/**`**: Normalize `const base = import.meta.env.BASE_URL.replace(/\/$/, '')`, then prefix routes with trailing slashes (`${base}/docs/.../`) and static assets without (`${base}/favicon.svg`, `${base}/llms.txt`).
- Keep English (`/docs/...`) and Korean (`/ko/docs/...`) slugs and `sidebar.order` symmetric.

## 4. Verification

Run before committing or opening a PR:

```sh
npm run check
```

(`npm run build` runs the static build, Pagefind indexing, `llms.txt` generation, and `starlight-links-validator`; `npm run check` runs `astro check && astro build`.)

Never commit `.local/`, `dist/`, `.astro/`, or `node_modules/`.
