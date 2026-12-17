#!/usr/bin/env node
/**
 * Builds a clean, self-contained static production bundle under `dist/`
 * for GitHub Pages (or any static subpath host like `/assay-harness/`).
 *
 * Copies only public frontend assets and bundles Three.js ES modules into
 * `dist/vendor/three/` (rewriting `three-hero.js` accordingly) so deployed
 * pages have zero `node_modules/` paths, zero 404s, and zero dev/private files.
 */

import fs from 'node:fs';
import fsp from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT_DIR = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const DIST_DIR = path.join(ROOT_DIR, 'dist');

const STATIC_FILES = ['index.html', 'styles.css', 'app.js', 'docs-data.js', 'favicon.svg', 'robots.txt'];
const ASSET_FILES = ['assets/hero-lightfield.webp'];
const THREE_FILES = [
  ['node_modules/three/build/three.module.js', 'vendor/three/three.module.js'],
  ['node_modules/three/build/three.core.js', 'vendor/three/three.core.js'],
];

async function build() {
  await fsp.rm(DIST_DIR, { recursive: true, force: true });
  await fsp.mkdir(path.join(DIST_DIR, 'assets'), { recursive: true });
  await fsp.mkdir(path.join(DIST_DIR, 'vendor', 'three'), { recursive: true });

  await fsp.writeFile(path.join(DIST_DIR, '.nojekyll'), '');

  for (const rel of [...STATIC_FILES, ...ASSET_FILES]) {
    const src = path.join(ROOT_DIR, rel);
    const dst = path.join(DIST_DIR, rel);
    if (!fs.existsSync(src)) {
      throw new Error(`Missing required source file: ${rel}`);
    }
    await fsp.copyFile(src, dst);
  }

  for (const [srcRel, dstRel] of THREE_FILES) {
    const src = path.join(ROOT_DIR, srcRel);
    const dst = path.join(DIST_DIR, dstRel);
    if (!fs.existsSync(src)) {
      throw new Error(`Missing Three.js runtime module: ${srcRel} (run \`npm ci --omit=dev\` first)`);
    }
    await fsp.copyFile(src, dst);
  }

  const heroSrc = await fsp.readFile(path.join(ROOT_DIR, 'three-hero.js'), 'utf8');
  const devImport = "'./node_modules/three/build/three.module.js'";
  const prodImport = "'./vendor/three/three.module.js'";
  if (!heroSrc.includes(devImport)) {
    throw new Error(`Expected ${devImport} in three-hero.js before rewriting for production dist`);
  }
  const heroDist = heroSrc.replace(devImport, prodImport);
  await fsp.writeFile(path.join(DIST_DIR, 'three-hero.js'), heroDist, 'utf8');

  console.log('Built static production bundle in dist/.');
}

build().catch((err) => {
  console.error(err);
  process.exit(1);
});
