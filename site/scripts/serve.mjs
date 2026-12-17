#!/usr/bin/env node
/**
 * Hardened zero-dependency local static preview server for assay-harness-docs.
 *
 * Enforces an explicit public frontend allowlist (blocking dotfiles like `.env`,
 * `.git/*`, and non-public repository files such as `scripts/*`, `work/*`,
 * `node_modules/*`, and `docs/*`), `realpath` symlink containment, and safe
 * IPv6 host URL handling.
 *
 * Exports `createStaticServer` for automated Playwright verification and can also
 * be launched directly via `npm start` or `npm run start:dist`
 * (defaults to http://127.0.0.1:8124).
 */

import fs from 'node:fs';
import fsp from 'node:fs/promises';
import http from 'node:http';
import path from 'node:path';
import process from 'node:process';
import { fileURLToPath, pathToFileURL } from 'node:url';

const DEFAULT_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');

export const MIME_TYPES = {
  '.html': 'text/html; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.mjs': 'text/javascript; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.webp': 'image/webp',
  '.png': 'image/png',
  '.jpg': 'image/jpeg',
  '.jpeg': 'image/jpeg',
  '.svg': 'image/svg+xml',
  '.ico': 'image/x-icon',
  '.txt': 'text/plain; charset=utf-8',
};

const PUBLIC_FILES = new Set([
  'index.html',
  'styles.css',
  'app.js',
  'three-hero.js',
  'docs-data.js',
  'favicon.svg',
  'robots.txt',
]);
const PUBLIC_PREFIXES = ['assets/'];

function isPublicRelativePath(relPosix) {
  if (!relPosix || relPosix.includes('\0')) return false;
  const segments = relPosix.split('/');
  if (segments.some((seg) => !seg || seg === '.' || seg === '..' || seg.startsWith('.'))) {
    return false;
  }
  if (PUBLIC_FILES.has(relPosix)) return true;
  return PUBLIC_PREFIXES.some((prefix) => relPosix.startsWith(prefix));
}

function formatHostForUrl(host) {
  if (host.includes(':') && !host.startsWith('[')) {
    return `[${host}]`;
  }
  return host;
}

export async function createStaticServer({ rootDir = DEFAULT_ROOT, host = '127.0.0.1', port = 0 } = {}) {
  const realRoot = await fsp.realpath(rootDir);

  return new Promise((resolve, reject) => {
    const server = http.createServer(async (req, res) => {
      try {
        const method = req.method || 'GET';
        if (method !== 'GET' && method !== 'HEAD') {
          res.writeHead(405, { Allow: 'GET, HEAD', 'Content-Type': 'text/plain; charset=utf-8' });
          res.end('Method Not Allowed');
          return;
        }

        let rawPathname;
        try {
          rawPathname = new URL(req.url || '/', 'http://localhost').pathname;
        } catch {
          res.writeHead(400, { 'Content-Type': 'text/plain; charset=utf-8' });
          res.end('Bad Request');
          return;
        }

        let decodedPathname;
        try {
          decodedPathname = decodeURIComponent(rawPathname);
        } catch {
          res.writeHead(400, { 'Content-Type': 'text/plain; charset=utf-8' });
          res.end('Bad Request');
          return;
        }

        if (decodedPathname.includes('\0') || decodedPathname.includes('\\')) {
          res.writeHead(400, { 'Content-Type': 'text/plain; charset=utf-8' });
          res.end('Bad Request');
          return;
        }

        const safeRel = decodedPathname === '/' ? 'index.html' : decodedPathname.replace(/^\/+/, '');
        if (!isPublicRelativePath(safeRel)) {
          res.writeHead(403, { 'Content-Type': 'text/plain; charset=utf-8' });
          res.end('Forbidden');
          return;
        }

        const fullPath = path.resolve(realRoot, safeRel);
        if (!fullPath.startsWith(realRoot + path.sep) && fullPath !== realRoot) {
          res.writeHead(403, { 'Content-Type': 'text/plain; charset=utf-8' });
          res.end('Forbidden');
          return;
        }

        let realFile;
        try {
          realFile = await fsp.realpath(fullPath);
        } catch {
          res.writeHead(404, { 'Content-Type': 'text/plain; charset=utf-8' });
          res.end('Not Found');
          return;
        }

        const resolvedRel = path.relative(realRoot, realFile).split(path.sep).join('/');
        if (
          (!realFile.startsWith(realRoot + path.sep) && realFile !== realRoot) ||
          !isPublicRelativePath(resolvedRel)
        ) {
          res.writeHead(403, { 'Content-Type': 'text/plain; charset=utf-8' });
          res.end('Forbidden');
          return;
        }

        let stat;
        try {
          stat = await fsp.stat(realFile);
        } catch {
          res.writeHead(404, { 'Content-Type': 'text/plain; charset=utf-8' });
          res.end('Not Found');
          return;
        }

        if (!stat.isFile()) {
          res.writeHead(404, { 'Content-Type': 'text/plain; charset=utf-8' });
          res.end('Not Found');
          return;
        }

        const ext = path.extname(realFile).toLowerCase();
        const headers = {
          'Content-Type': MIME_TYPES[ext] || 'application/octet-stream',
          'Content-Length': String(stat.size),
          'X-Content-Type-Options': 'nosniff',
        };

        if (method === 'HEAD') {
          res.writeHead(200, headers);
          res.end();
          return;
        }

        const stream = fs.createReadStream(realFile);
        res.on('close', () => {
          if (!res.writableEnded) stream.destroy();
        });
        stream.on('error', () => {
          if (!res.headersSent) {
            res.writeHead(500, { 'Content-Type': 'text/plain; charset=utf-8' });
            res.end('Read Error');
          } else {
            res.destroy();
          }
        });
        stream.on('open', () => {
          res.writeHead(200, headers);
          stream.pipe(res);
        });
      } catch {
        if (!res.headersSent) {
          res.writeHead(500, { 'Content-Type': 'text/plain; charset=utf-8' });
          res.end('Internal Server Error');
        }
      }
    });

    server.on('error', reject);
    server.listen(port, host, () => {
      const addr = server.address();
      const boundPort = typeof addr === 'object' && addr ? addr.port : port;
      resolve({
        server,
        url: `http://${formatHostForUrl(host)}:${boundPort}`,
        close: () =>
          new Promise((done) => {
            server.close(() => done());
          }),
      });
    });
  });
}

const isMain = process.argv[1] && import.meta.url === pathToFileURL(path.resolve(process.argv[1])).href;

if (isMain) {
  const port = Number(process.env.PORT || 8124);
  const useDist = process.argv.includes('--dist');
  const rootDir = useDist ? path.join(DEFAULT_ROOT, 'dist') : DEFAULT_ROOT;
  createStaticServer({ rootDir, port })
    .then(({ url }) => {
      console.log(`assay-harness-docs preview (${useDist ? 'dist' : 'source'}) running at ${url}`);
    })
    .catch((err) => {
      console.error(`Failed to start preview server: ${err.message}`);
      process.exit(1);
    });
}
