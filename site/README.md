# assay-harness site

Official introduction and 6-chapter Korean guide documentation website for [assay-harness](https://github.com/jgoneit/assay-harness) (`v0.3.0`, zero-code Markdown skills), deployed to GitHub Pages at `https://jgoneit.github.io/assay-harness/`.

## Architecture

- Zero-bundler, zero-runtime-dependency ES modules (`index.html`, `styles.css`, `app.js`, `docs-data.js`, `three-hero.js`)
- Single optical light-field texture (`assets/hero-lightfield.webp`) sampled by a vanilla WebGL GLSL shader confined to `#overview`'s opening hero
- Unboxed interactive PR brief vs. raw diff ledger (`#overview`) and 3-column 6-chapter Korean guide docs workspace (`#docs/<slug>`) with native `<dialog>` `Cmd/Ctrl+K` tokenized instant search

## Commands

```sh
# Build static production bundle into dist/ (zero runtime dependencies needed)
npm run build

# Local preview server (source or built dist/, http://127.0.0.1:8124)
npm start
npm run start:dist

# Full automated verification against dist/ (Playwright + Sharp pixel & contrast audit)
npm ci
npm run verify
```
