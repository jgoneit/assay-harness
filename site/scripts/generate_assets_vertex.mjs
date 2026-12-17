#!/usr/bin/env node
/**
 * Build-time visual asset pipeline using GCP Vertex AI Model Garden
 * (`gemini-nano-banana-3` on `locations/global`).
 *
 * Generates ONE minimalist abstract gallery-light optical refraction texture
 * (`assets/hero-lightfield.webp`) sampled by the restrained Three.js GLSL
 * masthead backdrop shader. Zero props, zero clutter, zero runtime API keys.
 *
 * Usage:
 *   GOOGLE_CLOUD_PROJECT=<project-id> node scripts/generate_assets_vertex.mjs --size 2K --force
 */

import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import fsp from 'node:fs/promises';
import os from 'node:os';
import path from 'node:path';
import process from 'node:process';
import { fileURLToPath } from 'node:url';
import { parseArgs } from 'node:util';
import { GoogleGenAI } from '@google/genai';
import sharp from 'sharp';

const ROOT_DIR = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const WORK_DIR = path.join(ROOT_DIR, 'work');
const ASSETS_DIR = path.join(ROOT_DIR, 'assets');

const DEFAULT_MODEL = process.env.VERTEX_IMAGE_MODEL || 'gemini-nano-banana-3';

const ASSET_SPECS = [
  {
    id: 'hero-lightfield',
    aspectRatio: '16:9',
    background: 'OPAQUE',
    prompt:
      'Architectural optical photography light study on crisp matte cool alabaster archival paper (#F7F8FA). ' +
      'Keep the entire left and lower-left 58 percent of the canvas pure, clean, unblemished luminous alabaster-white negative space (#F7F8FA to #FCFDFE) with zero grey grime and zero dark shadows so dark ink display typography sits effortlessly on top. ' +
      'Across the upper-right and right 42 percent of the frame, cast bold, razor-sharp diagonal light refraction bands of saturated cobalt-ultramarine (#1447E6), deep mineral sapphire (#1E3A8A), and crisp ice-cyan silver (#7DD3FC) as direct studio sunlight passes through precision-fluted optical flint glass onto the paper. ' +
      'High-contrast editorial daylight optics with crisp chromatic blue glass caustics and clean white negative space. ' +
      'Zero physical objects, zero 3D solids, zero glass blocks, zero frames, zero text, zero watermarks, pure light refraction on paper only.',
  },
];

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

function parseCoreProjectFromIni(content) {
  let inCore = false;
  for (const rawLine of content.split(/\r?\n/)) {
    const line = rawLine.trim();
    if (!line || line.startsWith('#') || line.startsWith(';')) continue;
    const secMatch = line.match(/^\[([^\]]+)\]$/);
    if (secMatch) {
      inCore = secMatch[1].trim() === 'core';
      continue;
    }
    if (inCore) {
      const projMatch = line.match(/^project\s*=\s*(\S+)\s*$/);
      if (projMatch?.[1]) return projMatch[1].trim();
    }
  }
  return null;
}

function resolveGcpProject() {
  const fromEnv =
    process.env.GOOGLE_CLOUD_PROJECT ||
    process.env.GCLOUD_PROJECT ||
    process.env.CLOUDSDK_CORE_PROJECT;
  if (fromEnv && fromEnv.trim()) return fromEnv.trim();

  try {
    const gcloudDir = process.env.CLOUDSDK_CONFIG?.trim() || path.join(os.homedir(), '.config', 'gcloud');
    const activePath = path.join(gcloudDir, 'active_config');
    const activeName =
      process.env.CLOUDSDK_ACTIVE_CONFIG_NAME?.trim() ||
      (fs.existsSync(activePath) ? fs.readFileSync(activePath, 'utf8').trim() || 'default' : 'default');
    const cfgPath = path.join(gcloudDir, 'configurations', `config_${activeName}`);
    if (fs.existsSync(cfgPath)) {
      const proj = parseCoreProjectFromIni(fs.readFileSync(cfgPath, 'utf8'));
      if (proj) return proj;
    }
  } catch {
    // Fall through to gcloud CLI lookup
  }

  try {
    const out = execFileSync('gcloud', ['config', 'get-value', 'project'], {
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'ignore'],
      timeout: 15_000,
    }).trim();
    if (out && out !== '(unset)') return out;
  } catch {
    // Handled below
  }

  throw new Error(
    'Could not determine GCP project ID. Export GOOGLE_CLOUD_PROJECT or run `gcloud config set project <PROJECT_ID>`.'
  );
}

function extractInlineImageBytes(payload) {
  const candidates = payload?.candidates || [];
  for (const cand of candidates) {
    const parts = cand?.content?.parts || [];
    for (const part of parts) {
      const data = part?.inlineData?.data ?? part?.inline_data?.data;
      if (data) return Buffer.from(data, 'base64');
    }
  }
  return null;
}

async function callVertexRestDirect({ projectId, model, parts, aspectRatio, imageSize, background }) {
  let token = '';
  try {
    token = execFileSync('gcloud', ['auth', 'application-default', 'print-access-token'], {
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'pipe'],
      timeout: 30_000,
    }).trim();
  } catch (err) {
    throw new Error(
      `Unable to obtain ADC access token via gcloud (${err.message}). Run \`gcloud auth application-default login\`.`
    );
  }
  if (!token) {
    throw new Error('Unable to obtain ADC access token. Run `gcloud auth application-default login`.');
  }

  const endpoint =
    `https://aiplatform.googleapis.com/v1/projects/${encodeURIComponent(projectId)}` +
    `/locations/global/publishers/google/models/${encodeURIComponent(model)}:generateContent`;

  const body = {
    contents: [{ role: 'user', parts }],
    generationConfig: {
      responseModalities: ['IMAGE'],
      imageConfig: { aspectRatio, imageSize, background },
    },
  };

  const res = await fetch(endpoint, {
    method: 'POST',
    headers: {
      Authorization: `Bearer ${token}`,
      'x-goog-user-project': projectId,
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(body),
  });

  const text = await res.text();
  if (!res.ok) {
    const err = new Error(`Vertex REST HTTP ${res.status}: ${text.slice(0, 600)}`);
    err.status = res.status;
    throw err;
  }
  return JSON.parse(text);
}

let preferDirectRest = false;

async function generateVertexNanoBanana(
  ai,
  { projectId, model, prompt, aspectRatio = '16:9', imageSize = '2K', background = 'OPAQUE' }
) {
  const parts = [{ text: prompt }];
  const backoffMs = [0, 5000, 15000, 30000];
  let lastErr = null;
  let useDirectRest = preferDirectRest;

  for (let attempt = 0; attempt < backoffMs.length; attempt++) {
    if (backoffMs[attempt] > 0) await sleep(backoffMs[attempt]);

    try {
      let response;
      if (!useDirectRest) {
        try {
          response = await ai.models.generateContent({
            model,
            contents: [{ role: 'user', parts }],
            config: {
              responseModalities: ['IMAGE'],
              imageConfig: { aspectRatio, imageSize, background },
            },
          });
        } catch (sdkErr) {
          const msg = String(sdkErr?.message || sdkErr);
          const status = sdkErr?.status ?? sdkErr?.statusCode;
          if ((status === 400 || status === undefined) && /background|imageConfig|unknown field|invalid/i.test(msg)) {
            console.warn(`  [SDK imageConfig fallback -> Vertex REST] ${msg.slice(0, 160)}`);
            useDirectRest = true;
            preferDirectRest = true;
            response = await callVertexRestDirect({ projectId, model, parts, aspectRatio, imageSize, background });
          } else {
            throw sdkErr;
          }
        }
      } else {
        response = await callVertexRestDirect({ projectId, model, parts, aspectRatio, imageSize, background });
      }

      const bytes = extractInlineImageBytes(response);
      if (bytes) return bytes;

      lastErr = new Error('Vertex AI response contained no inline image payload.');
      console.warn(`  [attempt ${attempt + 1}] ${lastErr.message}; retrying...`);
    } catch (err) {
      lastErr = err;
      const status = err?.status ?? err?.statusCode;
      if (status === 401 || status === 403 || status === 404) throw err;
      if (status >= 400 && status < 500 && status !== 408 && status !== 409 && status !== 429) throw err;
      if (attempt === backoffMs.length - 1) throw err;
      console.warn(`  [attempt ${attempt + 1}] transient error (${status ?? 'unknown'}): ${err.message}; retrying...`);
    }
  }

  throw lastErr || new Error('Failed to generate image from Vertex AI.');
}

async function main() {
  const { values } = parseArgs({
    options: {
      size: { type: 'string', default: '2K' },
      model: { type: 'string', default: DEFAULT_MODEL },
      force: { type: 'boolean', default: false },
      help: { type: 'boolean', short: 'h', default: false },
    },
    strict: true,
  });

  if (values.help) {
    console.log('Usage: node scripts/generate_assets_vertex.mjs [--size 1K|2K|4K] [--model <id>] [--force]');
    return;
  }

  const projectId = resolveGcpProject();
  const model = values.model;
  const imageSize = values.size;

  await fsp.mkdir(WORK_DIR, { recursive: true });
  await fsp.mkdir(ASSETS_DIR, { recursive: true });

  console.log(`Vertex AI Model Garden -> project=${projectId}, location=global, model=${model}, size=${imageSize}`);

  const ai = new GoogleGenAI({ vertexai: true, project: projectId, location: 'global' });

  for (const spec of ASSET_SPECS) {
    const rawPath = path.join(WORK_DIR, `${spec.id}_raw.png`);
    const outPath = path.join(ASSETS_DIR, `${spec.id}.webp`);

    if (!values.force && fs.existsSync(outPath)) {
      console.log(`[skip] ${spec.id} already exists at assets/${spec.id}.webp (pass --force to regenerate)`);
      continue;
    }

    console.log(`\n[generate] ${spec.id} (${spec.aspectRatio}, ${imageSize}, background=${spec.background})`);
    const rawBytes = await generateVertexNanoBanana(ai, {
      projectId,
      model,
      prompt: spec.prompt,
      aspectRatio: spec.aspectRatio,
      imageSize,
      background: spec.background,
    });

    await fsp.writeFile(rawPath, rawBytes);
    const meta = await sharp(rawPath).metadata();
    await sharp(rawPath).removeAlpha().webp({ quality: 90, effort: 4 }).toFile(outPath);
    console.log(`  exported opaque WebP -> assets/${spec.id}.webp (${meta.width}x${meta.height})`);
  }

  console.log('\nAbstract hero light-field asset generated successfully.');
}

main().catch((err) => {
  console.error(`\n[FATAL] ${err.message}`);
  if (err?.status || err?.statusCode) console.error(`HTTP status: ${err.status ?? err.statusCode}`);
  process.exit(1);
});
