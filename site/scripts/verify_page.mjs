#!/usr/bin/env node
/**
 * Automated verification & multi-viewport screenshot QA for the dual-view
 * assay-harness Overview (#overview) and 3-column Guide Docs (#docs/*).
 *
 * Builds the production `dist/` bundle first and runs every security, bundle,
 * contrast, WebGL pixel, and interactive assertion directly against `dist/`.
 */

import fs from 'node:fs';
import fsp from 'node:fs/promises';
import net from 'node:net';
import path from 'node:path';
import process from 'node:process';
import { fileURLToPath } from 'node:url';
import { chromium } from 'playwright';
import sharp from 'sharp';
import { build, DIST_DIR } from './build.mjs';
import { DOC_CHAPTERS } from '../docs-data.js';
import { createStaticServer } from './serve.mjs';

const ROOT_DIR = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const QA_DIR = path.join(ROOT_DIR, 'work', 'qa');

const REMOVED_PROP_ASSETS = [
  'assets/nb3-basalt-stage.webp',
  'assets/nb3-touchstone-plinth-rgba.webp',
  'assets/nb3-optical-frame-rgba.webp',
  'assets/nb3-facts-split.webp',
  'assets/nb3-snapshot-vault-rgba.webp',
  'assets/nb3-skills-kit-rgba.webp',
  'assets/hero-backdrop.webp',
  'assets/hero-prism-rgba.webp',
  'assets/facts-vs-judgment.webp',
  'assets/snapshot-isolation-rgba.webp',
  'assets/skills-instruments-rgba.webp',
  'three-stage.js',
];

const EXPECTED_CHAPTERS = [
  { slug: 'quickstart', title: '설치와 첫 실행', hasCode: true, hasTable: true },
  { slug: 'brief', title: '브리프 규격과 1분 검수법', hasCode: false, hasTable: true },
  { slug: 'skills', title: '핵심 스킬과 선택 스킬 3종', hasCode: false, hasTable: true },
  { slug: 'verify', title: 'baseline · verify · brief', hasCode: true, hasTable: true },
  { slug: 'review', title: 'review · review import · Track', hasCode: true, hasTable: true },
  { slug: 'hooks-and-limits', title: '외부 관측 훅 · 설계 예산 · 알려진 한계', hasCode: true, hasTable: true },
];

const failures = [];
const assert = (cond, msg) => {
  if (!cond) {
    failures.push(msg);
    console.error(`  [FAIL] ${msg}`);
  } else {
    console.log(`  [PASS] ${msg}`);
  }
};

function attachPageErrorListeners(page, baseUrl) {
  const pageErrors = [];
  const consoleErrors = [];
  const httpErrors = [];

  page.on('pageerror', (err) => pageErrors.push(err.message));
  page.on('console', (msg) => {
    if (msg.type() !== 'error') return;
    const loc = msg.location()?.url || '';
    if (loc && !loc.startsWith(baseUrl) && /fonts\.googleapis\.com|fonts\.gstatic\.com/.test(loc)) {
      return;
    }
    consoleErrors.push(msg.text());
  });
  page.on('response', (resp) => {
    if (resp.url().startsWith(baseUrl) && resp.status() >= 400) {
      httpErrors.push(`${resp.status()} ${resp.url()}`);
    }
  });

  return { pageErrors, consoleErrors, httpErrors };
}

async function verifyAssetsAndStaticHygiene() {
  console.log('\n1. Verifying dist/ bundle hygiene, single light-field asset, zero Three.js & CSS rules...');
  for (const oldPath of REMOVED_PROP_ASSETS) {
    assert(!fs.existsSync(path.join(ROOT_DIR, oldPath)), `removed legacy/prop artifact: ${oldPath}`);
  }

  assert(!fs.existsSync(path.join(DIST_DIR, 'vendor')), 'dist/ contains zero vendor/ directory');
  assert(fs.existsSync(path.join(DIST_DIR, '.nojekyll')), 'dist/.nojekyll exists');

  const distTextFiles = ['index.html', 'styles.css', 'app.js', 'docs-data.js', 'three-hero.js'];
  let totalCodeBytes = 0;
  for (const rel of distTextFiles) {
    const fp = path.join(DIST_DIR, rel);
    const stat = await fsp.stat(fp);
    totalCodeBytes += stat.size;
    const content = await fsp.readFile(fp, 'utf8');
    assert(!/node_modules\//.test(content), `dist/${rel} contains zero node_modules/ references`);
    assert(!/cdn\.jsdelivr\.net/.test(content), `dist/${rel} contains zero cdn.jsdelivr.net references`);
  }
  assert(
    totalCodeBytes < 150 * 1024,
    `dist/ HTML+CSS+JS total size stays under 150 KB (${(totalCodeBytes / 1024).toFixed(1)} KB)`
  );

  const lightfieldPath = path.join(DIST_DIR, 'assets/hero-lightfield.webp');
  assert(fs.existsSync(lightfieldPath), 'dist/assets/hero-lightfield.webp exists');
  if (fs.existsSync(lightfieldPath)) {
    const meta = await sharp(lightfieldPath).metadata();
    assert(
      meta.format === 'webp' && meta.width >= 1000 && meta.height >= 800,
      `dist/assets/hero-lightfield.webp valid WebP (${meta.width}x${meta.height})`
    );
  }

  const css = await fsp.readFile(path.join(DIST_DIR, 'styles.css'), 'utf8');
  assert(!/transition\s*:\s*all\b/i.test(css), 'styles.css contains zero `transition: all`');
  assert(
    /@media\s*\(\s*prefers-reduced-motion\s*:\s*reduce\s*\)/i.test(css),
    'styles.css honors prefers-reduced-motion'
  );
  assert(!/#(?:000000|ffffff)\b/i.test(css), 'styles.css contains zero pure black or pure white hex tokens');

  // Regression guard: GLSL ES smoothstep(edge0, edge1, x) requires edge0 < edge1
  const shaderSrc = await fsp.readFile(path.join(DIST_DIR, 'three-hero.js'), 'utf8');
  const smoothstepCalls = [...shaderSrc.matchAll(/smoothstep\(\s*([\d.]+)\s*,\s*([\d.]+)\s*,/g)];
  assert(
    smoothstepCalls.length > 0 && smoothstepCalls.every((m) => Number(m[1]) < Number(m[2])),
    `dist/three-hero.js GLSL smoothstep calls strictly satisfy edge0 < edge1 (${smoothstepCalls.length} checked)`
  );

  // Regression guard: every code block containing a shebang (#!/) must start with it at byte 0
  let shebangChecked = 0;
  for (const ch of DOC_CHAPTERS) {
    for (const sec of ch.sections) {
      for (const block of [sec.code, sec.extraCode].filter(Boolean)) {
        if (block.body.includes('#!/')) {
          shebangChecked += 1;
          assert(
            block.body.startsWith('#!/'),
            `docs-data.js (${ch.slug}/${sec.id}) executable shebang starts at index 0`
          );
        }
      }
    }
  }
  assert(shebangChecked >= 1, `checked ${shebangChecked} executable shebang block(s) in docs-data.js`);
}

async function verifyStaticServerSecurity(baseUrl) {
  console.log('\n2. Verifying static preview server path allowlist & IPv6 handling on dist/...');
  for (const blockedPath of ['/.env', '/.git/HEAD', '/scripts/serve.mjs', '/package.json', '/node_modules/three/build/three.module.js']) {
    const resp = await fetch(`${baseUrl}${blockedPath}`);
    assert(resp.status === 403, `static server blocks ${blockedPath} with 403 (got ${resp.status})`);
  }
  const badUrlResp = await fetch(`${baseUrl}/%E0%A4%A`);
  assert(badUrlResp.status === 400, `static server returns 400 for malformed URI (got ${badUrlResp.status})`);

  const postResp = await fetch(`${baseUrl}/`, { method: 'POST' });
  assert(postResp.status === 405, `static server rejects POST with 405 (got ${postResp.status})`);

  // Regression test: aborting a transfer mid-flight must destroy the fs.ReadStream
  const capturedStreams = [];
  const origCreateReadStream = fs.createReadStream;
  fs.createReadStream = function (...args) {
    const s = origCreateReadStream.apply(this, args);
    capturedStreams.push(s);
    return s;
  };
  try {
    const parsed = new URL(baseUrl);
    await new Promise((resolve, reject) => {
      const sock = net.connect(Number(parsed.port), parsed.hostname, () => {
        sock.write(`GET /assets/hero-lightfield.webp HTTP/1.1\r\nHost: ${parsed.host}\r\n\r\n`);
      });
      sock.once('data', () => {
        sock.destroy();
        setTimeout(resolve, 180);
      });
      sock.once('error', reject);
    });
  } finally {
    fs.createReadStream = origCreateReadStream;
  }
  assert(
    capturedStreams.length >= 1 && capturedStreams.every((s) => s.destroyed === true),
    `static server destroys ReadStream on mid-transfer client abort (streams=${capturedStreams.length}, destroyed=${capturedStreams.map((s) => s.destroyed).join(',')})`
  );

  try {
    const v6 = await createStaticServer({ rootDir: DIST_DIR, host: '::1', port: 0 });
    try {
      assert(v6.url.startsWith('http://[::1]:'), `IPv6 static server formats bracketed URL (${v6.url})`);
      const v6Resp = await fetch(`${v6.url}/`);
      assert(v6Resp.status === 200, `IPv6 static server serves GET / with 200 (got ${v6Resp.status})`);
    } finally {
      await v6.close();
    }
  } catch (err) {
    if (err?.code === 'EAFNOSUPPORT' || err?.code === 'EADDRNOTAVAIL') {
      console.log(`  [SKIP] IPv6 loopback unavailable (${err.code})`);
    } else {
      assert(false, `IPv6 static server failed unexpectedly: ${err.message}`);
    }
  }
}

async function verifyHeroShaderPixels(page) {
  const snapshot = await page.evaluate(() => {
    const c = document.getElementById('hero-webgl');
    if (!c || c.width === 0 || c.height === 0) return null;
    let dataUrl = null;
    try {
      dataUrl = c.toDataURL('image/png');
    } catch {
      return null;
    }
    const cr = c.getBoundingClientRect();
    const parseColor = (str) => {
      const m = String(str).match(/rgba?\(\s*([\d.]+),\s*([\d.]+),\s*([\d.]+)/);
      return m ? [Number(m[1]), Number(m[2]), Number(m[3])] : [13, 18, 28];
    };
    const targets = [
      { sel: '.hero-title', min: 12.0 },
      { sel: '.hero-subtitle', min: 4.5 },
      { sel: '.btn-secondary', min: 4.5 },
      { sel: '.nav-brand', min: 12.0 },
      { sel: '.mode-link.is-active', min: 12.0 },
      { sel: '.mode-link', min: 4.5 },
      { sel: '.search-trigger', min: 4.5 },
      { sel: '.search-trigger kbd', min: 4.5 },
      { sel: '.header-ext', min: 4.5 },
    ];
    const overlayBoxes = [];
    for (const { sel, min } of targets) {
      for (const el of document.querySelectorAll(sel)) {
        const cs = getComputedStyle(el);
        if (cs.display === 'none' || cs.visibility === 'hidden' || parseFloat(cs.opacity) === 0) continue;
        const r = el.getBoundingClientRect();
        if (r.width <= 0 || r.height <= 0) continue;
        const left = Math.max(r.left, cr.left);
        const top = Math.max(r.top, cr.top);
        const right = Math.min(r.right, cr.right);
        const bottom = Math.min(r.bottom, cr.bottom);
        if (right <= left || bottom <= top) continue;
        overlayBoxes.push({
          sel,
          min,
          fg: parseColor(cs.color),
          u0: (left - cr.left) / cr.width,
          v0: (top - cr.top) / cr.height,
          u1: (right - cr.left) / cr.width,
          v1: (bottom - cr.top) / cr.height,
        });
      }
    }
    return { dataUrl, overlayBoxes };
  });

  if (!snapshot || !snapshot.dataUrl || !snapshot.dataUrl.startsWith('data:image/png;base64,')) {
    return { ok: false, spread: 0, overlayFailures: ['canvas-unavailable'] };
  }
  const pngBuf = Buffer.from(snapshot.dataUrl.slice('data:image/png;base64,'.length), 'base64');
  const { data, info } = await sharp(pngBuf).removeAlpha().raw().toBuffer({ resolveWithObject: true });
  const { width, height } = info;
  const relLuma = (r, g, b) =>
    [r, g, b]
      .map((v) => {
        const c = v / 255;
        return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
      })
      .reduce((acc, v, i) => acc + v * [0.2126, 0.7152, 0.0722][i], 0);
  const contrastRatio = (fg, bg) => {
    const l1 = relLuma(fg[0], fg[1], fg[2]);
    const l2 = relLuma(bg[0], bg[1], bg[2]);
    return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
  };

  let minLuma = 255;
  let maxLuma = 0;
  let maxChroma = 0;
  for (let y = 0; y < height; y += 3) {
    for (let x = 0; x < width; x += 5) {
      const idx = (y * width + x) * 3;
      const r = data[idx];
      const g = data[idx + 1];
      const b = data[idx + 2];
      const l = Math.round(0.2126 * r + 0.7152 * g + 0.0722 * b);
      if (l < minLuma) minLuma = l;
      if (l > maxLuma) maxLuma = l;
      const chroma = Math.max(r, g, b) - Math.min(r, g, b);
      if (chroma > maxChroma) maxChroma = chroma;
    }
  }

  let worstOverlayRatio = 21;
  const overlayFailures = [];
  for (const box of snapshot.overlayBoxes) {
    const x0 = Math.max(0, Math.floor(box.u0 * width));
    const x1 = Math.min(width - 1, Math.ceil(box.u1 * width));
    const y0 = Math.max(0, Math.floor(box.v0 * height));
    const y1 = Math.min(height - 1, Math.ceil(box.v1 * height));
    let minBoxRatio = 21;
    let worstRgb = [247, 248, 250];
    const stepX = Math.max(1, Math.floor((x1 - x0) / 36));
    const stepY = Math.max(1, Math.floor((y1 - y0) / 18));
    for (let y = y0; y <= y1; y += stepY) {
      for (let x = x0; x <= x1; x += stepX) {
        const idx = (y * width + x) * 3;
        const rgb = [data[idx], data[idx + 1], data[idx + 2]];
        const rVal = contrastRatio(box.fg, rgb);
        if (rVal < minBoxRatio) {
          minBoxRatio = rVal;
          worstRgb = rgb;
        }
      }
    }
    const rounded = Number(minBoxRatio.toFixed(2));
    if (rounded < worstOverlayRatio) worstOverlayRatio = rounded;
    if (minBoxRatio < box.min) {
      overlayFailures.push(`${box.sel}=${rounded}:1 (<${box.min}:1, worstBg=rgb(${worstRgb.join(',')}))`);
    }
  }

  const spread = maxLuma - minLuma;
  return {
    ok: spread >= 30 && maxChroma >= 18 && snapshot.overlayBoxes.length >= 4 && overlayFailures.length === 0,
    spread,
    minLuma,
    maxLuma,
    maxChroma,
    overlayChecked: snapshot.overlayBoxes.length,
    worstOverlayRatio,
    overlayFailures,
  };
}

async function inspectViewMetrics(page, { checkHeroRules = false, contrastSelectors = [] }) {
  return page.evaluate(
    ({ checkHeroRules: chkHero, contrastSelectors: cSels }) => {
      const overflow = document.documentElement.scrollWidth > window.innerWidth;
      const bodyText = document.body.innerText || '';
      const hasDash = bodyText.includes('\u2014') || bodyText.includes('\u2013');

      const bodySizes = new Map();
      const tinyAboveFold = [];
      const vh = window.innerHeight;
      let visibleH1Count = 0;

      for (const h1 of document.querySelectorAll('h1')) {
        if (h1.closest('[hidden]')) continue;
        const cs = getComputedStyle(h1);
        if (cs.display === 'none' || cs.visibility === 'hidden') continue;
        visibleH1Count += 1;
      }

      for (const el of document.querySelectorAll('body *')) {
        if (el.closest('script, style, noscript, svg, [hidden], dialog:not([open])')) continue;
        const cs = getComputedStyle(el);
        if (cs.display === 'none' || cs.visibility === 'hidden' || parseFloat(cs.opacity) === 0) continue;
        const hasDirectText = Array.from(el.childNodes).some(
          (n) => n.nodeType === Node.TEXT_NODE && n.textContent.trim().length > 0
        );
        if (!hasDirectText) continue;

        const r = el.getBoundingClientRect();
        if (r.width === 0 || r.height === 0) continue;
        const px = Math.round(parseFloat(cs.fontSize) * 10) / 10;

        if (r.top >= 0 && r.top < vh && px < 13) {
          tinyAboveFold.push(`${el.tagName.toLowerCase()}(${px}px): ${el.textContent.trim().slice(0, 24)}`);
        }
        if (el.closest('.hero-title, .docs-title, .nav-brand')) continue;
        const bucket = Math.round(px);
        if (!bodySizes.has(bucket)) {
          bodySizes.set(bucket, `${el.tagName.toLowerCase()}.${el.className || ''}`);
        }
      }

      const parseRgb = (str) => {
        const m = String(str).match(/rgba?\(\s*([\d.]+),\s*([\d.]+),\s*([\d.]+)(?:,\s*([\d.]+))?\)/);
        if (!m) return [245, 247, 250, 1];
        return [Number(m[1]), Number(m[2]), Number(m[3]), m[4] === undefined ? 1 : Number(m[4])];
      };
      const luma = ([r, g, b]) => {
        const ch = [r, g, b].map((v) => {
          const c = v / 255;
          return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
        });
        return 0.2126 * ch[0] + 0.7152 * ch[1] + 0.0722 * ch[2];
      };
      const ratio = (c1, c2) => {
        const l1 = luma(c1);
        const l2 = luma(c2);
        return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
      };
      const effectiveBg = (el) => {
        let cur = el;
        while (cur && cur.nodeType === 1) {
          const bg = parseRgb(getComputedStyle(cur).backgroundColor);
          if (bg[3] >= 0.85) return bg;
          cur = cur.parentElement;
        }
        return [245, 247, 250, 1];
      };

      const contrastResults = cSels.map(({ sel, min }) => {
        const el = document.querySelector(sel);
        if (!el) return { sel, ok: false, ratio: 0, min };
        const fg = parseRgb(getComputedStyle(el).color);
        const bg = effectiveBg(el);
        const val = ratio(fg, bg);
        return { sel, ok: val >= min, ratio: Number(val.toFixed(2)), min };
      });

      let heroInfo = null;
      if (chkHero) {
        const sub = (document.querySelector('.hero-subtitle')?.textContent || '').trim();
        heroInfo = {
          subtitleWords: sub ? sub.split(/\s+/).length : 0,
          ctaCount: document.querySelectorAll('.hero-copy a, .hero-copy button').length,
        };
      }

      return {
        overflow,
        scrollWidth: document.documentElement.scrollWidth,
        innerWidth: window.innerWidth,
        hasDash,
        visibleH1Count,
        bodySizeEntries: Array.from(bodySizes.entries()),
        tinyAboveFold,
        contrastResults,
        heroInfo,
      };
    },
    { checkHeroRules, contrastSelectors }
  );
}

async function auditViewport(
  browser,
  baseUrl,
  {
    name,
    width,
    height,
    query = '?screenshot=1',
    reducedMotion = false,
    assertFrozenFrames = false,
    runInteractions = false,
    captureSet = null,
  }
) {
  console.log(`\n3. Auditing viewport ${name} (${width}x${height}${reducedMotion ? ', OS reduced-motion' : ''})...`);
  const context = await browser.newContext({
    viewport: { width, height },
    deviceScaleFactor: 1,
    reducedMotion: reducedMotion ? 'reduce' : 'no-preference',
    permissions: ['clipboard-read', 'clipboard-write'],
  });
  const page = await context.newPage();
  const { pageErrors, consoleErrors, httpErrors } = attachPageErrorListeners(page, baseUrl);

  await page.goto(`${baseUrl}/${query}`, { waitUntil: 'networkidle', timeout: 30_000 });
  await page.waitForFunction(() => document.body.id === 'screenshot-ready', undefined, { timeout: 15_000 });
  await page.evaluate(() => document.fonts.ready);

  const shaderState = await page.evaluate(() => window.__HERO_SHADER_STATE__ || null);
  assert(
    Boolean(shaderState && shaderState.mode === 'webgl' && shaderState.ready),
    `${name}: Vanilla WebGL hero light-field shader booted (${JSON.stringify(shaderState)})`
  );

  const px = await verifyHeroShaderPixels(page);
  assert(
    px.ok,
    `${name}: #hero-webgl renders vivid cobalt caustics and passes real pixel-backed contrast behind hero & top nav (spread=${px.spread}, range=${px.minLuma}..${px.maxLuma}, maxChroma=${px.maxChroma}, checked=${px.overlayChecked}, worst=${px.worstOverlayRatio}:1, failures=${JSON.stringify(px.overlayFailures)})`
  );

  if (assertFrozenFrames) {
    const before = await page.evaluate(() => ({
      paused: window.__HERO_SHADER_STATE__?.paused,
      frames: window.__HERO_SHADER_STATE__?.frames,
    }));
    await page.waitForTimeout(220);
    const after = await page.evaluate(() => window.__HERO_SHADER_STATE__?.frames);
    assert(
      before.paused === true && after === before.frames,
      `${name}: reduced motion freezes on-screen hero shader RAF (${before.frames}->${after})`
    );
  } else {
    const f0 = await page.evaluate(() => ({
      paused: window.__HERO_SHADER_STATE__?.paused,
      frames: window.__HERO_SHADER_STATE__?.frames,
    }));
    await page.waitForTimeout(180);
    const f1 = await page.evaluate(() => window.__HERO_SHADER_STATE__?.frames);
    assert(
      f0.paused === false && f1 > f0.frames,
      `${name}: normal-motion hero shader RAF actively advances at scrollY=0 (${f0.frames}->${f1})`
    );
  }

  await page.click('a[data-nav-view="docs"]');
  await page.waitForFunction(() => document.documentElement.dataset.view === 'docs', undefined, { timeout: 5000 });
  const docsStateAtSwitch = await page.evaluate(() => ({
    paused: window.__HERO_SHADER_STATE__?.paused,
    frames: window.__HERO_SHADER_STATE__?.frames,
  }));
  await page.waitForTimeout(180);
  const docsFramesAfter = await page.evaluate(() => window.__HERO_SHADER_STATE__?.frames);
  assert(
    docsStateAtSwitch.paused === true && docsFramesAfter === docsStateAtSwitch.frames,
    `${name} [docs]: switching from scrollY=0 immediately pauses and halts hero WebGL shader RAF (${docsStateAtSwitch.frames}->${docsFramesAfter})`
  );

  await page.click('a[data-nav-view="overview"]');
  await page.waitForFunction(() => document.documentElement.dataset.view === 'overview', undefined, { timeout: 5000 });
  await page.waitForFunction(
    () => {
      const h = document.getElementById('site-header');
      if (!h) return false;
      const cs = getComputedStyle(h);
      return cs.backgroundColor === 'rgba(0, 0, 0, 0)' && cs.borderBottomColor === 'rgba(0, 0, 0, 0)';
    },
    undefined,
    { timeout: 1000 }
  ).catch(() => {});
  if (!assertFrozenFrames) {
    const resumeBefore = await page.evaluate(() => ({
      paused: window.__HERO_SHADER_STATE__?.paused,
      frames: window.__HERO_SHADER_STATE__?.frames,
    }));
    await page.waitForTimeout(180);
    const resumeAfter = await page.evaluate(() => window.__HERO_SHADER_STATE__?.frames);
    assert(
      resumeBefore.paused === false && resumeAfter > resumeBefore.frames,
      `${name} [overview]: returning from Docs resumes hero shader RAF (${resumeBefore.frames}->${resumeAfter})`
    );
  }

  const ovDiag = await inspectViewMetrics(page, {
    checkHeroRules: true,
    contrastSelectors: [
      { sel: '.hero-title', min: 12.0 },
      { sel: '.hero-subtitle', min: 4.5 },
      { sel: '.btn-primary', min: 4.5 },
      { sel: '.btn-secondary', min: 4.5 },
      { sel: '.workbench-meta', min: 4.5 },
      { sel: '.pr-section p', min: 4.5 },
      { sel: '#wb-inspect-body', min: 4.5 },
      { sel: '#ov-arch-heading', min: 3.0 },
      { sel: '.pillar p', min: 4.5 },
      { sel: '.pillar .inline-code', min: 4.5 },
      { sel: '.site-footer p', min: 4.5 },
    ],
  });

  const antiSlopTop = await page.evaluate(() => {
    const header = document.getElementById('site-header');
    const hcs = header ? getComputedStyle(header) : null;
    const h1 = document.querySelector('.hero-title');
    const firstInspectorChild = document.querySelector('.wb-inspector > :first-child');
    const wbRect = document.querySelector('.workbench')?.getBoundingClientRect();
    const factsRect = document.querySelector('[data-wb-pane="clean"] .pr-facts-bar')?.getBoundingClientRect();
    const prRowRects = Array.from(document.querySelectorAll('[data-wb-pane="clean"] .pr-section')).map((el) => el.getBoundingClientRect());
    const prLabelRects = Array.from(document.querySelectorAll('[data-wb-pane="clean"] .pr-section > h3')).map((el) => el.getBoundingClientRect());
    const prRowsAligned = Boolean(
      wbRect &&
        factsRect &&
        prRowRects.length > 0 &&
        prLabelRects.length > 0 &&
        prRowRects.every((r) => r.left >= wbRect.left - 0.5 && r.right <= wbRect.right + 0.5) &&
        prLabelRects.every((r) => Math.abs(r.left - factsRect.left) <= 1.0)
    );
    return {
      headerTransparentAtTop: hcs ? hcs.backgroundColor === 'rgba(0, 0, 0, 0)' && hcs.borderBottomColor === 'rgba(0, 0, 0, 0)' : false,
      headerControlCount: header ? header.querySelectorAll('a, button').length : 99,
      hasQuickLinks: Boolean(document.querySelector('.quick-links')),
      heroFontSize: h1 ? parseFloat(getComputedStyle(h1).fontSize) : 0,
      hasMutedLeadSplit: Boolean(document.querySelector('.hero-lead-muted')),
      inspectorStartsWithH3: Boolean(firstInspectorChild && firstInspectorChild.tagName === 'H3' && firstInspectorChild.id === 'wb-inspect-title'),
      prRowsAligned,
    };
  });
  assert(
    antiSlopTop.headerTransparentAtTop,
    `${name} [overview]: header is transparent and borderless at y=0 (${JSON.stringify(antiSlopTop)})`
  );
  assert(
    antiSlopTop.headerControlCount <= 5 && !antiSlopTop.hasQuickLinks,
    `${name} [overview]: header stays compact without quick-links clutter (controls=${antiSlopTop.headerControlCount})`
  );
  if (width >= 1200) {
    assert(
      antiSlopTop.heroFontSize >= 48 && !antiSlopTop.hasMutedLeadSplit,
      `${name} [overview]: monumental single-color display h1 (size=${antiSlopTop.heroFontSize}px)`
    );
  }
  assert(
    antiSlopTop.inspectorStartsWithH3,
    `${name} [overview]: workbench inspector opens directly with h3 (zero pre-heading eyebrow)`
  );
  assert(
    antiSlopTop.prRowsAligned,
    `${name} [overview]: unboxed .pr-section rows and labels stay flush at x=0 inside .workbench`
  );

  if (captureSet === 'desktop') {
    for (const [rw, rh, tag] of [
      [1440, 650, 'short-desktop-1440x650'],
      [568, 320, 'narrow-landscape-568x320'],
    ]) {
      await page.setViewportSize({ width: rw, height: rh });
      await page.waitForTimeout(160);
      const edgePx = await verifyHeroShaderPixels(page);
      assert(
        edgePx.ok,
        `${tag}: live DOM uCopyRect preserves >= 12:1 contrast behind h1 & top nav (spread=${edgePx.spread}, maxChroma=${edgePx.maxChroma}, checked=${edgePx.overlayChecked}, worst=${edgePx.worstOverlayRatio}:1, failures=${JSON.stringify(edgePx.overlayFailures)})`
      );
    }
    await page.setViewportSize({ width, height });
    await page.waitForTimeout(160);
  }

  assert(!ovDiag.overflow, `${name} [overview]: zero horizontal overflow (${ovDiag.scrollWidth}<= ${ovDiag.innerWidth})`);
  assert(ovDiag.visibleH1Count === 1, `${name} [overview]: exactly 1 visible h1 (${ovDiag.visibleH1Count})`);
  assert(!ovDiag.hasDash, `${name} [overview]: zero em/en-dashes on load`);
  assert(ovDiag.heroInfo.subtitleWords <= 25, `${name} [overview]: hero subtitle <= 25 words (${ovDiag.heroInfo.subtitleWords})`);
  assert(
    ovDiag.heroInfo.ctaCount >= 1 && ovDiag.heroInfo.ctaCount <= 2,
    `${name} [overview]: hero has 1-2 CTAs (${ovDiag.heroInfo.ctaCount})`
  );
  assert(ovDiag.tinyAboveFold.length === 0, `${name} [overview]: zero < 13px above fold (${ovDiag.tinyAboveFold.join(', ')})`);
  assert(
    ovDiag.bodySizeEntries.length <= 3,
    `${name} [overview]: strict 3-size body scale (${ovDiag.bodySizeEntries.map(([s, e]) => `${s}px:${e}`).join(', ')})`
  );
  for (const cr of ovDiag.contrastResults) {
    assert(cr.ok, `${name} [overview]: contrast ${cr.sel} = ${cr.ratio}:1 (>= ${cr.min}:1)`);
  }

  const expectedHrefs = EXPECTED_CHAPTERS.map((c) => `#docs/${c.slug}`);
  const gatewayHrefs = await page.evaluate(() =>
    Array.from(document.querySelectorAll('#overview-chapter-grid a.gateway-item')).map((a) => a.getAttribute('href'))
  );
  assert(
    JSON.stringify(gatewayHrefs) === JSON.stringify(expectedHrefs),
    `${name} [overview]: chapter gateway order matches canonical grouped order`
  );

  if (captureSet === 'desktop') {
    await fsp.mkdir(QA_DIR, { recursive: true });
    await page.evaluate(() => window.scrollTo({ top: 0, behavior: 'instant' }));
    await page.waitForTimeout(160);
    await page.screenshot({ path: path.join(QA_DIR, 'desktop-overview-hero.png') });

    await page.evaluate(() => document.getElementById('overview-workbench')?.scrollIntoView({ behavior: 'instant', block: 'start' }));
    await page.waitForTimeout(160);
    await page.screenshot({ path: path.join(QA_DIR, 'desktop-overview-workbench.png') });

    await page.evaluate(() => document.getElementById('ov-arch-heading')?.scrollIntoView({ behavior: 'instant', block: 'start' }));
    await page.waitForTimeout(160);
    await page.screenshot({ path: path.join(QA_DIR, 'desktop-overview-architecture.png') });

    await page.evaluate(() => document.getElementById('ov-start-heading')?.scrollIntoView({ behavior: 'instant', block: 'start' }));
    await page.waitForTimeout(180);
    await page.screenshot({ path: path.join(QA_DIR, 'desktop-overview-start.png') });

    const scrolledHeader = await page.evaluate(() => {
      const h = document.getElementById('site-header');
      const bg = h ? getComputedStyle(h).backgroundColor : 'rgba(0, 0, 0, 0)';
      return { scrolledAttr: document.documentElement.dataset.scrolled, bg, ok: document.documentElement.dataset.scrolled === 'true' && bg !== 'rgba(0, 0, 0, 0)' };
    });
    assert(scrolledHeader.ok, `${name}: scrolled header gains frosted surface separation (${JSON.stringify(scrolledHeader)})`);

    const offscreen = await page.evaluate(() => ({
      heroBottom: document.getElementById('overview-hero')?.getBoundingClientRect().bottom ?? 999,
      paused: window.__HERO_SHADER_STATE__?.paused,
      frames: window.__HERO_SHADER_STATE__?.frames,
    }));
    await page.waitForTimeout(180);
    const offscreenAfter = await page.evaluate(() => window.__HERO_SHADER_STATE__?.frames);
    assert(
      offscreen.heroBottom <= 0 && offscreen.paused === true && offscreenAfter === offscreen.frames,
      `${name}: scrolling hero off-screen pauses RAF via IntersectionObserver (${offscreen.frames}->${offscreenAfter})`
    );

    await page.evaluate(() => window.scrollTo({ top: 0, behavior: 'instant' }));
    await page.waitForTimeout(160);
    const scrolledBackBefore = await page.evaluate(() => ({
      paused: window.__HERO_SHADER_STATE__?.paused,
      frames: window.__HERO_SHADER_STATE__?.frames,
    }));
    await page.waitForTimeout(180);
    const scrolledBackAfter = await page.evaluate(() => window.__HERO_SHADER_STATE__?.frames);
    assert(
      scrolledBackBefore.paused === false && scrolledBackAfter > scrolledBackBefore.frames,
      `${name}: scrolling back to hero resumes RAF (${scrolledBackBefore.frames}->${scrolledBackAfter})`
    );
  } else if (captureSet === 'mobile') {
    await fsp.mkdir(QA_DIR, { recursive: true });
    await page.evaluate(() => window.scrollTo({ top: 0, behavior: 'instant' }));
    await page.waitForTimeout(160);
    await page.screenshot({ path: path.join(QA_DIR, 'mobile-overview.png') });
  }

  await page.click('a[data-nav-view="docs"]');
  await page.waitForFunction(() => document.documentElement.dataset.view === 'docs', undefined, { timeout: 5000 });

  const sidebarHrefs = await page.evaluate(() =>
    Array.from(document.querySelectorAll('#docs-sidebar-nav a.docs-nav-link')).map((a) => a.getAttribute('href'))
  );
  assert(
    JSON.stringify(sidebarHrefs) === JSON.stringify(expectedHrefs),
    `${name} [docs]: grouped sidebar order matches gateway & pager order`
  );

  for (const ch of EXPECTED_CHAPTERS) {
    await page.evaluate((slug) => {
      window.location.hash = `#docs/${slug}`;
    }, ch.slug);
    await page.waitForFunction(
      (expectedTitle) => (document.getElementById('docs-page-heading')?.textContent || '').trim() === expectedTitle,
      ch.title,
      { timeout: 5000 }
    );

    const navState = await page.evaluate(() => ({
      heading: (document.getElementById('docs-page-heading')?.textContent || '').trim(),
      docTitle: document.title,
      sidebarActiveHref: document.querySelector('#docs-sidebar-nav a.docs-nav-link.is-active')?.getAttribute('href'),
      mobileActiveHref: document.querySelector('#docs-mobile-nav-list a.docs-nav-link.is-active')?.getAttribute('href'),
    }));
    assert(
      navState.heading === ch.title &&
        navState.docTitle.includes(ch.title) &&
        navState.sidebarActiveHref === `#docs/${ch.slug}` &&
        navState.mobileActiveHref === `#docs/${ch.slug}`,
      `${name} [docs/${ch.slug}]: exact title, document.title & active nav match ("${navState.heading}")`
    );

    const contrastSelectors = [
      { sel: '#docs-page-heading', min: 3.0 },
      { sel: '#docs-article h2', min: 3.0 },
      { sel: '.docs-article-head p', min: 4.5 },
      { sel: '.docs-section p', min: 4.5 },
      { sel: '#docs-article .inline-code', min: 4.5 },
      { sel: '.pager-title', min: 4.5 },
    ];
    if (ch.hasCode) contrastSelectors.push({ sel: '#docs-article .code-block', min: 4.5 });
    if (ch.hasTable) contrastSelectors.push({ sel: '#docs-article .doc-table td', min: 4.5 });

    const docsDiag = await inspectViewMetrics(page, { checkHeroRules: false, contrastSelectors });
    const rawMarkupLeak = await page.evaluate(() =>
      Array.from(document.querySelectorAll('#docs-article p, #docs-article li, #docs-article td')).some((el) =>
        /`|\*\*|\]\((?:https?:\/\/|#)/.test(el.textContent || '')
      )
    );
    const docsTitleWeight = await page.evaluate(() => parseInt(getComputedStyle(document.getElementById('docs-page-heading')).fontWeight, 10));
    assert(
      docsTitleWeight === 700,
      `${name} [docs/${ch.slug}]: .docs-title uses loaded IBM Plex Sans KR weight 700 (got ${docsTitleWeight})`
    );
    assert(!rawMarkupLeak, `${name} [docs/${ch.slug}]: zero raw backtick/bold/link markdown tokens leaked in DOM`);
    assert(docsDiag.visibleH1Count === 1, `${name} [docs/${ch.slug}]: exactly 1 visible h1 (${docsDiag.visibleH1Count})`);
    assert(
      !docsDiag.overflow,
      `${name} [docs/${ch.slug}]: zero horizontal overflow (${docsDiag.scrollWidth}<= ${docsDiag.innerWidth})`
    );
    assert(!docsDiag.hasDash, `${name} [docs/${ch.slug}]: zero em/en-dashes`);
    assert(
      docsDiag.tinyAboveFold.length === 0,
      `${name} [docs/${ch.slug}]: zero < 13px above fold (${docsDiag.tinyAboveFold.join(', ')})`
    );
    assert(
      docsDiag.bodySizeEntries.length <= 3,
      `${name} [docs/${ch.slug}]: strict 3-size body scale (${docsDiag.bodySizeEntries.map(([s, e]) => `${s}px:${e}`).join(', ')})`
    );
    for (const cr of docsDiag.contrastResults) {
      assert(cr.ok, `${name} [docs/${ch.slug}]: contrast ${cr.sel} = ${cr.ratio}:1 (>= ${cr.min}:1)`);
    }

    if (ch.slug === 'quickstart') {
      const linkCount = await page.evaluate(
        () => document.querySelectorAll('#docs-article a.inline-link[href^="https://"]').length
      );
      assert(linkCount >= 2, `${name} [docs/quickstart]: inline markdown links render as clickable <a> elements (${linkCount})`);
    }

    if (captureSet === 'desktop' && ['quickstart', 'brief', 'verify'].includes(ch.slug)) {
      await page.waitForTimeout(120);
      await page.screenshot({ path: path.join(QA_DIR, `desktop-docs-${ch.slug}.png`) });
    } else if (captureSet === 'mobile' && ch.slug === 'quickstart') {
      await page.waitForTimeout(120);
      await page.screenshot({ path: path.join(QA_DIR, 'mobile-docs.png') });
    }
  }

  if (runInteractions) {
    console.log('\n4. Auditing Overview workbench, secondary CTA, install tabs, Cmd/Ctrl+K search, IME guard, pager & clipboard...');
    const assertNoDashes = async (label) => {
      const ok = await page.evaluate(() => {
        const txt = document.body.innerText || '';
        return !txt.includes('\u2014') && !txt.includes('\u2013');
      });
      assert(ok, `Zero em/en-dashes in rendered DOM during state: ${label}`);
    };

    await page.click('a[data-nav-view="overview"]');
    await page.waitForFunction(() => document.documentElement.dataset.view === 'overview', undefined, { timeout: 5000 });

    // Secondary Hero CTA (#overview-workbench) keeps Overview active and scrolls to workbench
    await page.click('.btn-secondary[href="#overview-workbench"]');
    await page.waitForTimeout(120);
    const anchorResult = await page.evaluate(() => ({
      view: document.documentElement.dataset.view,
      scrollY: window.scrollY,
    }));
    assert(
      anchorResult.view === 'overview' && anchorResult.scrollY > 100,
      `Secondary CTA #overview-workbench keeps Overview view and scrolls (${JSON.stringify(anchorResult)})`
    );

    for (const mode of ['warning', 'diff', 'clean']) {
      await page.click(`[data-wb-mode="${mode}"]`);
      const sel = await page.getAttribute(`[data-wb-mode="${mode}"]`, 'aria-selected');
      assert(sel === 'true', `PR workbench switches to "${mode}" mode`);
      await assertNoDashes(`wb-mode-${mode}`);
    }
    await page.focus('#wb-tab-clean');
    await page.keyboard.press('ArrowRight');
    const wbMoved = await page.getAttribute('#wb-tab-warning', 'aria-selected');
    assert(wbMoved === 'true', 'PR workbench tablist ArrowRight moves focus and selection');
    await page.click('#wb-tab-clean');

    for (const key of ['facts-pass', 'facts-baseline', 'facts-tests', 'facts-review', 'sec-ask', 'sec-look']) {
      await page.click(`[data-wb-pane="clean"] [data-wb-inspect="${key}"]`);
      const title = await page.textContent('#wb-inspect-title');
      assert(title.trim().length > 4, `Marginalia inspector updates for "${key}"`);
      await assertNoDashes(`wb-inspect-${key}`);
    }

    for (const detailsId of ['overview-cmd-details', 'overview-evidence-details']) {
      const summary = page.locator(`#${detailsId} > summary`);
      await summary.click();
      const opened = await page.evaluate((id) => document.getElementById(id).open, detailsId);
      await assertNoDashes(`${detailsId}-open`);
      await summary.click();
      const closed = await page.evaluate((id) => document.getElementById(id).open, detailsId);
      assert(opened === true && closed === false, `<details id="${detailsId}"> toggles cleanly`);
    }

    for (const key of ['release', 'claude', 'codex', 'agy', 'go']) {
      await page.click(`[data-ov-install="${key}"]`);
      const selected = await page.getAttribute(`[data-ov-install="${key}"]`, 'aria-selected');
      assert(selected === 'true', `Overview install tab "${key}" updates terminal`);
      await assertNoDashes(`ov-install-${key}`);
    }
    await page.click('[data-ov-install="release"]');
    const expectedCmd = (await page.textContent('#ov-inst-code')).trim();
    const copyBtn = page.locator('.btn-copy[data-copy-target="ov-inst-code"]');

    await page.focus('#ov-inst-release');
    await page.keyboard.press('Tab');
    const copyFocusCheck = await page.evaluate(() => {
      const btn = document.querySelector('.btn-copy[data-copy-target="ov-inst-code"]');
      const head = btn?.closest('.terminal-head');
      if (!btn || !head) return { ok: false, ratio: 0, focused: false };
      const cs = getComputedStyle(btn);
      const parse = (s) => {
        const m = String(s).match(/rgba?\(\s*([\d.]+),\s*([\d.]+),\s*([\d.]+)/);
        return m ? [Number(m[1]), Number(m[2]), Number(m[3])] : [0, 0, 0];
      };
      const lum = ([r, g, b]) =>
        [r, g, b]
          .map((v) => {
            const c = v / 255;
            return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
          })
          .reduce((acc, v, i) => acc + v * [0.2126, 0.7152, 0.0722][i], 0);
      const l1 = lum(parse(cs.outlineColor));
      const l2 = lum(parse(getComputedStyle(head).backgroundColor));
      const ratio = Number(((Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05)).toFixed(2));
      const hasOutline = cs.outlineStyle !== 'none' && parseFloat(cs.outlineWidth) >= 1;
      return { focused: document.activeElement === btn, hasOutline, ratio, ok: document.activeElement === btn && hasOutline && ratio >= 3.0 };
    });
    assert(
      copyFocusCheck.ok,
      `Keyboard focus outline on dark .terminal-head .btn-copy meets >= 3:1 contrast (${JSON.stringify(copyFocusCheck)})`
    );

    await page.click('[data-wb-mode="diff"]');
    await page.focus('#wb-tab-diff');
    await page.evaluate(() => document.querySelector('.diff-viewer')?.setAttribute('tabindex', '0'));
    await page.keyboard.press('Tab');
    const diffFocusCheck = await page.evaluate(() => {
      const pre = document.querySelector('.diff-viewer');
      if (!pre) return { ok: false };
      const cs = getComputedStyle(pre);
      const parse = (s) => {
        const m = String(s).match(/rgba?\(\s*([\d.]+),\s*([\d.]+),\s*([\d.]+)/);
        return m ? [Number(m[1]), Number(m[2]), Number(m[3])] : [0, 0, 0];
      };
      const lum = ([r, g, b]) =>
        [r, g, b]
          .map((v) => {
            const c = v / 255;
            return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
          })
          .reduce((acc, v, i) => acc + v * [0.2126, 0.7152, 0.0722][i], 0);
      const l1 = lum(parse(cs.outlineColor));
      const l2 = lum(parse(cs.backgroundColor));
      const ratio = Number(((Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05)).toFixed(2));
      const offset = parseFloat(cs.outlineOffset);
      const hasOutline = cs.outlineStyle !== 'none' && parseFloat(cs.outlineWidth) >= 1;
      const focused = document.activeElement === pre;
      pre.removeAttribute('tabindex');
      return { focused, hasOutline, offset, ratio, ok: focused && hasOutline && offset <= -2 && ratio >= 3.0 };
    });
    assert(
      diffFocusCheck.ok,
      `Keyboard focus outline on .diff-viewer stays inset inside dark surface at >= 3:1 contrast (${JSON.stringify(diffFocusCheck)})`
    );
    await page.click('[data-wb-mode="clean"]');

    await copyBtn.click();
    await page.waitForFunction(
      () => document.querySelector('.btn-copy[data-copy-target="ov-inst-code"]')?.dataset.copied === 'true',
      undefined,
      { timeout: 3000 }
    );
    const clipVal = await page.evaluate(() => navigator.clipboard.readText());
    assert(clipVal.trim() === expectedCmd, 'Overview install copy button copies exact SHA256SUMS command');

    await page.keyboard.press('Control+k');
    const openedByCtrlK = await page.evaluate(() => document.getElementById('search-dialog').open);
    assert(openedByCtrlK === true, 'Ctrl+K shortcut opens native <dialog id="search-dialog">');

    await page.keyboard.press('Meta+k');
    const closedByMetaK = await page.evaluate(() => !document.getElementById('search-dialog').open);
    assert(closedByMetaK === true, 'Cmd+K shortcut toggles <dialog id="search-dialog"> closed');

    await page.keyboard.press('Meta+k');
    const reopenedByMetaK = await page.evaluate(() => document.getElementById('search-dialog').open);
    assert(reopenedByMetaK === true, 'Cmd+K shortcut reopens <dialog id="search-dialog">');

    await page.fill('#search-input', '존재하지않는검색어xyz');
    const emptyText = (await page.textContent('#search-results .search-empty'))?.trim();
    await page.keyboard.press('Enter');
    const stillOpenOnEmpty = await page.evaluate(() => document.getElementById('search-dialog').open);
    assert(
      emptyText === '일치하는 문서 항목이 없습니다.' && stillOpenOnEmpty === true,
      'Search dialog renders empty-state message and ignores Enter on zero matches'
    );

    // Tokenized multi-keyword search (baseline worktree -> verify chapter)
    await page.fill('#search-input', 'baseline worktree');
    const multiTokenMatches = await page.evaluate(
      () => document.querySelectorAll('#search-results li[role="option"]').length
    );
    assert(multiTokenMatches >= 1, `Tokenized multi-keyword search ("baseline worktree") matches (${multiTokenMatches})`);

    await page.fill('#search-input', '');
    await page.keyboard.press('ArrowDown');
    const afterDown = await page.evaluate(() => {
      const opts = Array.from(document.querySelectorAll('#search-results li[role="option"]'));
      return {
        selectedIdx: opts.findIndex((li) => li.getAttribute('aria-selected') === 'true'),
        activeBtnIdx: opts.findIndex((li) => li.querySelector('.search-result-btn')?.classList.contains('is-active')),
      };
    });
    assert(
      afterDown.selectedIdx === 1 && afterDown.activeBtnIdx === 1,
      `Search ArrowDown moves active selection to index 1 (${JSON.stringify(afterDown)})`
    );

    await page.keyboard.press('ArrowUp');
    const afterUp = await page.evaluate(() => {
      const opts = Array.from(document.querySelectorAll('#search-results li[role="option"]'));
      return opts.findIndex((li) => li.getAttribute('aria-selected') === 'true');
    });
    assert(afterUp === 0, `Search ArrowUp restores active selection to index 0 (got ${afterUp})`);

    await page.fill('#search-input', '스냅샷 격리');
    await assertNoDashes('search-results-snapshot');
    const searchMarkupLeak = await page.evaluate(() =>
      /`|\*\*|\]\((?:https?:\/\/|#)/.test(document.getElementById('search-results')?.textContent || '')
    );
    assert(!searchMarkupLeak, 'Search snippets contain zero raw backtick/bold/link markdown tokens');
    const stillOpenDuringIme = await page.evaluate(() => {
      const input = document.getElementById('search-input');
      const ev = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true, isComposing: true });
      input.dispatchEvent(ev);
      return document.getElementById('search-dialog').open;
    });
    assert(stillOpenDuringIme === true, 'IME composing Enter does not close search dialog or navigate prematurely');

    await page.keyboard.press('Enter');
    await page.waitForFunction(() => window.location.hash.startsWith('#docs/review'), undefined, { timeout: 5000 });
    const closedAfterNav = await page.evaluate(() => !document.getElementById('search-dialog').open);
    assert(closedAfterNav, 'Enter on search result closes dialog and navigates directly to #docs/review');

    await page.click('.pager-next');
    await page.waitForFunction(
      () =>
        window.location.hash === '#docs/hooks-and-limits' &&
        (document.getElementById('docs-page-heading')?.textContent || '').trim() ===
          '외부 관측 훅 · 설계 예산 · 알려진 한계',
      undefined,
      { timeout: 5000 }
    );
    const nextHeading = (await page.textContent('#docs-page-heading')).trim();
    assert(
      nextHeading === '외부 관측 훅 · 설계 예산 · 알려진 한계',
      `Next chapter pager navigates from #docs/review to #docs/hooks-and-limits ("${nextHeading}")`
    );

    await page.click('.pager-link:not(.pager-next)');
    await page.waitForFunction(
      () =>
        window.location.hash === '#docs/review' &&
        (document.getElementById('docs-page-heading')?.textContent || '').trim() ===
          'review · review import · Track',
      undefined,
      { timeout: 5000 }
    );
    const prevHeading = (await page.textContent('#docs-page-heading')).trim();
    assert(
      prevHeading === 'review · review import · Track',
      `Previous chapter pager navigates back to #docs/review ("${prevHeading}")`
    );
  }

  assert(pageErrors.length === 0, `${name}: zero pageerror post-interactions (${pageErrors.join('; ')})`);
  assert(consoleErrors.length === 0, `${name}: zero console.error post-interactions (${consoleErrors.join('; ')})`);
  assert(httpErrors.length === 0, `${name}: zero same-origin HTTP >= 400 post-interactions (${httpErrors.join('; ')})`);

  await context.close();
}

async function verifyWebglContextLoss(browser, baseUrl) {
  console.log('\n5. Auditing WebGL context-loss fallback at scrollY=0...');
  const context = await browser.newContext({ viewport: { width: 1280, height: 800 } });
  const page = await context.newPage();
  const { pageErrors, consoleErrors, httpErrors } = attachPageErrorListeners(page, baseUrl);

  await page.goto(`${baseUrl}/?screenshot=1`, { waitUntil: 'networkidle', timeout: 30_000 });
  await page.waitForFunction(() => document.body.id === 'screenshot-ready', undefined, { timeout: 15_000 });

  const preLoss = await page.evaluate(() => ({
    datasetWebgl: document.documentElement.dataset.webgl,
    mode: window.__HERO_SHADER_STATE__?.mode,
    ready: window.__HERO_SHADER_STATE__?.ready,
    frames: window.__HERO_SHADER_STATE__?.frames ?? 0,
    canvasDisplay: getComputedStyle(document.getElementById('hero-webgl')).display,
    fallbackDisplay: getComputedStyle(document.querySelector('.hero-fallback-glow')).display,
  }));
  await page.waitForTimeout(160);
  const preFramesAfter = await page.evaluate(() => window.__HERO_SHADER_STATE__?.frames ?? 0);
  assert(
    preLoss.datasetWebgl === 'ready' &&
      preLoss.mode === 'webgl' &&
      preLoss.ready === true &&
      preLoss.canvasDisplay !== 'none' &&
      preLoss.fallbackDisplay === 'none' &&
      preFramesAfter > preLoss.frames,
    `pre-context-loss WebGL active & advancing (${JSON.stringify(preLoss)}, frames->${preFramesAfter})`
  );

  await page.evaluate(() => {
    document.getElementById('hero-webgl')?.dispatchEvent(new Event('webglcontextlost', { cancelable: true }));
  });
  const afterLoss = await page.evaluate(() => {
    const fbStyle = getComputedStyle(document.querySelector('.hero-fallback-glow'));
    return {
      datasetWebgl: document.documentElement.dataset.webgl,
      mode: window.__HERO_SHADER_STATE__?.mode,
      frames: window.__HERO_SHADER_STATE__?.frames,
      canvasDisplay: getComputedStyle(document.getElementById('hero-webgl')).display,
      fallbackDisplay: fbStyle.display,
      fallbackOpacity: parseFloat(fbStyle.opacity),
    };
  });
  await page.waitForTimeout(200);
  const afterWait = await page.evaluate(() => window.__HERO_SHADER_STATE__?.frames);

  assert(
    afterLoss.datasetWebgl === 'fallback' &&
      afterLoss.mode === 'fallback' &&
      afterLoss.canvasDisplay === 'none' &&
      afterLoss.fallbackDisplay !== 'none' &&
      afterLoss.fallbackOpacity > 0,
    `webglcontextlost flips dataset.webgl, hides canvas, and shows CSS fallback glow (${JSON.stringify(afterLoss)})`
  );
  assert(
    afterWait === afterLoss.frames,
    `webglcontextlost permanently halts on-screen hero RAF (${afterLoss.frames}->${afterWait})`
  );

  await page.click('a[data-nav-view="docs"]');
  await page.waitForFunction(() => document.documentElement.dataset.view === 'docs', undefined, { timeout: 5000 });
  await page.click('a[data-nav-view="overview"]');
  await page.waitForFunction(() => document.documentElement.dataset.view === 'overview', undefined, { timeout: 5000 });
  await page.waitForFunction(
    () => {
      const h = document.getElementById('site-header');
      if (!h) return false;
      const cs = getComputedStyle(h);
      return cs.backgroundColor === 'rgba(0, 0, 0, 0)' && cs.borderBottomColor === 'rgba(0, 0, 0, 0)';
    },
    undefined,
    { timeout: 1000 }
  ).catch(() => {});
  const postSwitchMode = await page.evaluate(() => ({
    datasetWebgl: document.documentElement.dataset.webgl,
    mode: window.__HERO_SHADER_STATE__?.mode,
  }));
  assert(
    postSwitchMode.datasetWebgl === 'fallback' && postSwitchMode.mode === 'fallback',
    `fallback state persists cleanly across Docs -> Overview switch (${JSON.stringify(postSwitchMode)})`
  );
  assert(pageErrors.length === 0, `context-loss page: zero pageerror (${pageErrors.join('; ')})`);
  assert(consoleErrors.length === 0, `context-loss page: zero console.error (${consoleErrors.join('; ')})`);
  assert(httpErrors.length === 0, `context-loss page: zero HTTP >= 400 (${httpErrors.join('; ')})`);

  await context.close();
}

async function main() {
  await build();
  await verifyAssetsAndStaticHygiene();

  const { url, close } = await createStaticServer({ rootDir: DIST_DIR, port: 0 });
  await verifyStaticServerSecurity(url);
  const browser = await chromium.launch({ headless: true });

  try {
    await auditViewport(browser, url, {
      name: 'desktop-1440',
      width: 1440,
      height: 900,
      runInteractions: true,
      captureSet: 'desktop',
    });
    await auditViewport(browser, url, {
      name: 'desktop-1366',
      width: 1366,
      height: 768,
      runInteractions: false,
      captureSet: null,
    });
    await auditViewport(browser, url, {
      name: 'desktop-reduced-motion-query',
      width: 1440,
      height: 900,
      query: '?screenshot=1&reducedMotion=1',
      reducedMotion: false,
      assertFrozenFrames: true,
      runInteractions: false,
      captureSet: null,
    });
    await auditViewport(browser, url, {
      name: 'desktop-reduced-motion-os',
      width: 1440,
      height: 900,
      query: '?screenshot=1',
      reducedMotion: true,
      assertFrozenFrames: true,
      runInteractions: false,
      captureSet: null,
    });
    await auditViewport(browser, url, {
      name: 'mobile-390',
      width: 390,
      height: 844,
      runInteractions: false,
      captureSet: 'mobile',
    });
    await verifyWebglContextLoss(browser, url);
  } finally {
    await browser.close();
    await close();
  }

  console.log('\n=== VERIFICATION SUMMARY ===');
  if (failures.length > 0) {
    console.error(`FAILED with ${failures.length} error(s):`);
    for (const f of failures) console.error(` - ${f}`);
    process.exit(1);
  }
  console.log('ALL CHECKS PASSED. QA screenshots saved under work/qa/.');
}

main().catch((err) => {
  console.error(`Fatal verification error: ${err.message}`);
  process.exit(1);
});
