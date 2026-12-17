# assay-harness site

Official introduction and 6-chapter guide documentation website for [assay-harness](https://github.com/jgoneit/assay-harness), deployed to GitHub Pages at `https://jgoneit.github.io/assay-harness/`.

## Architecture

- Static zero-bundler ES modules (`index.html`, `styles.css`, `app.js`, `docs-data.js`, `three-hero.js`)
- Single optical light-field texture (`assets/hero-lightfield.webp`) sampled by a restrained Three.js WebGL 2.0 GLSL shader confined to `#overview`'s opening hero
- Unboxed interactive PR brief vs. raw diff ledger (`#overview`) and 3-column 6-chapter Korean guide docs workspace (`#docs/<slug>`) with native `<dialog>` `Cmd/Ctrl+K` instant search

## Commands

```sh
# Install runtime dependencies only (used by GitHub Pages CI)
npm ci --omit=dev
npm run build

# Local preview server (http://127.0.0.1:8124)
npm start

# Full automated verification (Playwright + Sharp pixel & contrast audit)
npm ci
npm run verify
```
