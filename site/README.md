# assay-harness site

Official documentation and interactive landing site for [**assay-harness**](https://github.com/jgoneit/assay-harness) (currently documenting **v0.1.2**, 2026-12-02).

- **Live site (GitHub Pages):** https://jgoneit.github.io/assay-harness/
- **Product repository:** https://github.com/jgoneit/assay-harness
- **Languages:** English (canonical at `/`, `/docs/...`) and Korean (`/ko/`, `/ko/docs/...`)

## Stack

- **Astro + Starlight** — static HTML output, Pagefind bilingual search, and Expressive Code syntax highlighting.
- **`@astrojs/react`** — isolated client islands only inside documentation pages where interactivity helps learning (`TrackPicker`, `FactsLineDecoder`, `ExitCodeExplorer`). Landing pages ship 0 KB island JS.
- **Self-hosted fonts from npm** — Geist Variable, JetBrains Mono Variable, and Pretendard Variable (dynamic subset). No external CDNs, analytics, or runtime trackers.
- **Validation & LLM endpoints** — `starlight-links-validator` checks internal links at build time; `starlight-llms-txt` emits `/llms.txt`, `/llms-full.txt`, and `/llms-small.txt` from the canonical English docs.

## Local development

Requires Node.js `>=22.23.4` (Node 24 LTS recommended).

```sh
npm install
npm run dev
```

The dev server serves the site under the configured base path:

- English landing: `http://localhost:4321/assay-harness/`
- Korean landing: `http://localhost:4321/assay-harness/ko/`
- English docs: `http://localhost:4321/assay-harness/docs/getting-started/introduction/`
- Korean docs: `http://localhost:4321/assay-harness/ko/docs/getting-started/introduction/`

## Verification

```sh
npm run check
```

Runs `astro check` (TypeScript and Astro diagnostics) followed by `astro build` (static build, Pagefind indexing, `llms.txt` generation, and `starlight-links-validator`).

To inspect the built site locally:

```sh
npm run preview
```

## Deployment

Pushes touching `site/**` on `main` (or manual `workflow_dispatch`) trigger [`.github/workflows/pages.yml`](../.github/workflows/pages.yml), which builds the static site with `withastro/action` (`path: site`) and publishes it to GitHub Pages via `actions/deploy-pages`.

In GitHub repository settings (**Settings → Pages**), set **Source** to **GitHub Actions**.

## Design & agent rules

- Visual tokens, typography, and anti-slop guardrails: [`DESIGN.md`](DESIGN.md)
- Maintenance rules for coding agents: [`AGENTS.md`](AGENTS.md)

## License

MIT — matching the [assay-harness](https://github.com/jgoneit/assay-harness) repository.
