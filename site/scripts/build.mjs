#!/usr/bin/env node
/**
 * Builds a clean, zero-dependency static production bundle under `dist/`
 * for GitHub Pages (or any static subpath host like `/assay-harness/`).
 *
 * Copies only public frontend assets and `.nojekyll` so deployed pages have
 * zero `node_modules/` paths, zero third-party CDN dependencies, zero 404s,
 * and zero dev/private files.
 */

import fs from 'node:fs';
import fsp from 'node:fs/promises';
import path from 'node:path';
import process from 'node:process';
import { fileURLToPath, pathToFileURL } from 'node:url';

const ROOT_DIR = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
export const DIST_DIR = path.join(ROOT_DIR, 'dist');

const STATIC_FILES = [
  'index.html',
  'styles.css',
  'app.js',
  'docs-data.js',
  'three-hero.js',
  'favicon.svg',
  'robots.txt',
];
const ASSET_FILES = ['assets/hero-lightfield.webp'];

export async function build() {
  await fsp.rm(DIST_DIR, { recursive: true, force: true });
  await fsp.mkdir(path.join(DIST_DIR, 'assets'), { recursive: true });
  await fsp.writeFile(path.join(DIST_DIR, '.nojekyll'), '');

  for (const rel of [...STATIC_FILES, ...ASSET_FILES]) {
    const src = path.join(ROOT_DIR, rel);
    const dst = path.join(DIST_DIR, rel);
    if (!fs.existsSync(src)) {
      throw new Error(`Missing required source file: ${rel}`);
    }
    await fsp.copyFile(src, dst);
  }

  console.log('Built static production bundle in dist/.');
  return DIST_DIR;
}

const isMain = process.argv[1] && import.meta.url === pathToFileURL(path.resolve(process.argv[1])).href;

if (isMain) {
  build().catch((err) => {
    console.error(err);
    process.exit(1);
  });
}
