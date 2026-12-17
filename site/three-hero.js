/**
 * Zero-dependency vanilla WebGL GLSL optical light-field shader for the Overview hero.
 *
 * Samples the single abstract Nano Banana 3 light-field texture (`assets/hero-lightfield.webp`)
 * on a full-bleed quad with subtle cursor-driven refraction and gentle luminance drift.
 * Automatically pauses when scrolled off-screen, when viewing Docs, or when reduced motion
 * is preferred, and falls back to the CSS gradient if WebGL is unavailable or context is lost.
 */

const VERTEX_SHADER = `
attribute vec2 aPosition;
varying vec2 vUv;
void main() {
  vUv = aPosition * 0.5 + 0.5;
  gl_Position = vec4(aPosition, 0.0, 1.0);
}
`;

const FRAGMENT_SHADER = `
precision highp float;

uniform sampler2D uTexture;
uniform vec2 uResolution;
uniform vec2 uPointer;
uniform vec4 uCopyRect;
uniform float uTime;
uniform float uHasTexture;

varying vec2 vUv;

void main() {
  vec2 uv = vUv;

  // Aspect-preserving cover UV mapping for the 16:9 Nano Banana 3 light-field texture
  float viewAspect = max(uResolution.x, 1.0) / max(uResolution.y, 1.0);
  float texAspect = 16.0 / 9.0;
  vec2 coverUv = uv;
  if (viewAspect > texAspect) {
    float scale = texAspect / viewAspect;
    coverUv.y = (uv.y - 0.5) * scale + 0.5;
  } else {
    float scale = viewAspect / texAspect;
    coverUv.x = (uv.x - 0.5) * scale + 0.5;
  }

  // Subtle architectural glass refraction driven gently by time and pointer
  vec2 pOffset = (uPointer - 0.5) * 0.022;
  float wave = sin(uv.x * 8.5 + uTime * 0.34 + uPointer.x * 2.1) * 0.0042;
  float wave2 = cos(uv.y * 6.0 - uTime * 0.24 + uPointer.y * 1.6) * 0.0032;
  vec2 sampleUv = clamp(coverUv + pOffset + vec2(wave, wave2), 0.002, 0.998);

  vec3 basePaper = vec3(0.969, 0.973, 0.980); // #F7F8FA architectural alabaster paper
  vec3 texCol = uHasTexture > 0.5 ? texture2D(uTexture, sampleUv).rgb : basePaper;

  // Crisp physical chromatic dispersion across the fluted optical glass bands
  vec3 texR = uHasTexture > 0.5 ? texture2D(uTexture, clamp(sampleUv + vec2(0.0032, 0.0008), 0.0, 1.0)).rgb : texCol;
  vec3 texB = uHasTexture > 0.5 ? texture2D(uTexture, clamp(sampleUv - vec2(0.0032, 0.0008), 0.0, 1.0)).rgb : texCol;
  vec3 refracted = vec3(texR.r, texCol.g, texB.b);

  // Subtle cursor-linked sapphire optical sheen along the right caustic beam
  float dist = distance(uv, vec2(0.72 + (uPointer.x - 0.5) * 0.24, 0.54 + (uPointer.y - 0.5) * 0.18));
  float sheen = (1.0 - smoothstep(0.0, 0.55, dist)) * 0.085;
  vec3 cobaltGlow = vec3(0.14, 0.36, 0.92);
  vec3 refractedWithSheen = mix(refracted, cobaltGlow, sheen);

  // Preserve immaculate alabaster clearing behind live .hero-copy DOM bounding box on EVERY viewport
  // (desktop, short landscape, narrow mobile) plus full 60px transparent top-nav band and bottom seam
  vec2 boxDist = max(max(uCopyRect.xy - uv, uv - uCopyRect.zw), vec2(0.0));
  float pxDist = length(boxDist * max(uResolution, vec2(1.0)));
  float copyClear = 1.0 - smoothstep(14.0, 140.0, pxDist);
  float pxFromTop = (1.0 - uv.y) * max(uResolution.y, 1.0);
  float topNavMist = 1.0 - smoothstep(64.0, 128.0, pxFromTop);
  float bottomSeam = 1.0 - smoothstep(0.0, 0.12, uv.y);
  float clearMask = clamp(max(copyClear, max(topNavMist, bottomSeam)), 0.0, 1.0);

  vec3 color = clamp(mix(refractedWithSheen, basePaper, clearMask), vec3(0.06, 0.12, 0.32), vec3(0.988, 0.992, 0.996));

  gl_FragColor = vec4(color, 1.0);
}
`;

function compileShader(gl, type, source) {
  const shader = gl.createShader(type);
  if (!shader) throw new Error('Failed to allocate WebGL shader');
  gl.shaderSource(shader, source);
  gl.compileShader(shader);
  if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) {
    const info = gl.getShaderInfoLog(shader) || 'Unknown shader compile error';
    gl.deleteShader(shader);
    throw new Error(info);
  }
  return shader;
}

function createProgram(gl, vertSrc, fragSrc) {
  const vs = compileShader(gl, gl.VERTEX_SHADER, vertSrc);
  const fs = compileShader(gl, gl.FRAGMENT_SHADER, fragSrc);
  const prog = gl.createProgram();
  if (!prog) {
    gl.deleteShader(vs);
    gl.deleteShader(fs);
    throw new Error('Failed to allocate WebGL program');
  }
  gl.attachShader(prog, vs);
  gl.attachShader(prog, fs);
  gl.linkProgram(prog);
  gl.deleteShader(vs);
  gl.deleteShader(fs);
  if (!gl.getProgramParameter(prog, gl.LINK_STATUS)) {
    const info = gl.getProgramInfoLog(prog) || 'Unknown program link error';
    gl.deleteProgram(prog);
    throw new Error(info);
  }
  return prog;
}

function loadImage(src) {
  return new Promise((resolve) => {
    const img = new Image();
    img.decoding = 'async';
    img.onload = () => resolve(img);
    img.onerror = () => resolve(null);
    img.src = src;
  });
}

export async function initHeroShader(canvas) {
  const params = new URLSearchParams(window.location.search);
  const isScreenshotMode = params.get('screenshot') === '1';
  const forceReducedMotion = params.get('reducedMotion') === '1';
  const motionQuery = window.matchMedia('(prefers-reduced-motion: reduce)');
  const isReducedMotion = () => forceReducedMotion || motionQuery.matches;

  const state = {
    mode: 'pending',
    ready: false,
    paused: false,
    frames: 0,
  };
  window.__HERO_SHADER_STATE__ = state;

  if (!canvas) {
    state.mode = 'fallback';
    document.documentElement.dataset.webgl = 'fallback';
    return { setActiveView() {} };
  }

  let gl = null;
  let program = null;
  let quadBuffer = null;
  let texture = null;
  let uniforms = null;
  let resizeObserver = null;
  let intersectionObserver = null;

  let disposed = false;
  let contextLost = false;
  let inViewport = true;
  let viewActive = document.documentElement.dataset.view !== 'docs';
  let rafId = 0;
  let clockTime = 0;
  let lastTs = 0;

  let resX = 1440;
  let resY = 900;
  let copyRect = [0.0, 0.0, 0.54, 0.64];
  let hasTexture = 0;

  let targetX = 0.5;
  let targetY = 0.48;
  let smoothX = 0.5;
  let smoothY = 0.48;

  const heroSection = canvas.closest('section') || canvas;
  const coarsePointer = window.matchMedia('(pointer: coarse)').matches;

  function pauseLoop() {
    if (rafId) {
      window.cancelAnimationFrame(rafId);
      rafId = 0;
    }
    state.paused = true;
  }

  function renderFrame(dt) {
    if (disposed || contextLost || !gl || !program || !uniforms) return;
    const reduced = isReducedMotion();
    if (!reduced) {
      clockTime += dt;
      smoothX = isScreenshotMode ? targetX : smoothX + (targetX - smoothX) * 0.07;
      smoothY = isScreenshotMode ? targetY : smoothY + (targetY - smoothY) * 0.07;
    } else {
      smoothX = 0.5;
      smoothY = 0.48;
    }

    gl.useProgram(program);
    gl.uniform2f(uniforms.uResolution, resX, resY);
    gl.uniform2f(uniforms.uPointer, smoothX, smoothY);
    gl.uniform4f(uniforms.uCopyRect, copyRect[0], copyRect[1], copyRect[2], copyRect[3]);
    gl.uniform1f(uniforms.uTime, clockTime);
    gl.uniform1f(uniforms.uHasTexture, hasTexture);
    gl.uniform1i(uniforms.uTexture, 0);
    gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
    state.frames += 1;
  }

  function loop(ts) {
    if (disposed || contextLost || !inViewport || !viewActive || isReducedMotion()) {
      pauseLoop();
      return;
    }
    const dt = lastTs ? Math.min(0.05, (ts - lastTs) / 1000) : 0.016;
    lastTs = ts;
    renderFrame(dt);
    rafId = window.requestAnimationFrame(loop);
  }

  function syncRunning() {
    if (disposed || contextLost) {
      pauseLoop();
      return;
    }
    if (!viewActive || !inViewport) {
      pauseLoop();
      return;
    }
    if (isReducedMotion()) {
      pauseLoop();
      renderFrame(0);
      return;
    }
    state.paused = false;
    if (!rafId) {
      lastTs = 0;
      rafId = window.requestAnimationFrame(loop);
    }
  }

  function resize() {
    if (disposed || contextLost || !gl || !program) return;
    const rect = canvas.getBoundingClientRect();
    if (rect.width < 2 || rect.height < 2) return;
    const w = Math.max(1, Math.floor(rect.width));
    const h = Math.max(1, Math.floor(rect.height));
    const dpr = Math.min(window.devicePixelRatio || 1, 1.5);
    const backingW = Math.max(1, Math.floor(w * dpr));
    const backingH = Math.max(1, Math.floor(h * dpr));
    if (canvas.width !== backingW || canvas.height !== backingH) {
      canvas.width = backingW;
      canvas.height = backingH;
    }
    gl.viewport(0, 0, canvas.width, canvas.height);
    resX = w;
    resY = h;

    const copyEl = heroSection.querySelector('.hero-copy');
    const copyBounds = copyEl?.getBoundingClientRect();
    if (copyBounds && copyBounds.width > 0 && copyBounds.height > 0) {
      const u0 = Math.max(0, Math.min(1, (copyBounds.left - rect.left) / rect.width));
      const u1 = Math.max(0, Math.min(1, (copyBounds.right - rect.left) / rect.width));
      const v0 = Math.max(0, Math.min(1, 1 - (copyBounds.bottom - rect.top) / rect.height));
      const v1 = Math.max(0, Math.min(1, 1 - (copyBounds.top - rect.top) / rect.height));
      copyRect = [u0, v0, u1, v1];
    }
    if (viewActive && inViewport) {
      renderFrame(0);
    }
  }

  const onPointerMove = (e) => {
    if (coarsePointer || isReducedMotion() || !viewActive) return;
    const rect = heroSection.getBoundingClientRect();
    if (!rect.width || !rect.height) return;
    targetX = Math.max(0, Math.min(1, (e.clientX - rect.left) / rect.width));
    targetY = Math.max(0, Math.min(1, 1 - (e.clientY - rect.top) / rect.height));
  };

  const onPointerLeave = () => {
    targetX = 0.5;
    targetY = 0.48;
  };

  function teardown() {
    if (disposed) return;
    disposed = true;
    pauseLoop();
    resizeObserver?.disconnect();
    intersectionObserver?.disconnect();
    heroSection.removeEventListener('pointermove', onPointerMove);
    heroSection.removeEventListener('pointerleave', onPointerLeave);
    canvas.removeEventListener('webglcontextlost', onContextLost);
    motionQuery.removeEventListener?.('change', syncRunning);
    window.removeEventListener('pagehide', onPageHide);
    window.removeEventListener('pageshow', onPageShow);
    if (gl && !contextLost && !gl.isContextLost()) {
      if (texture) gl.deleteTexture(texture);
      if (quadBuffer) gl.deleteBuffer(quadBuffer);
      if (program) gl.deleteProgram(program);
    }
    texture = null;
    quadBuffer = null;
    program = null;
    uniforms = null;
    gl = null;
    state.ready = false;
  }

  function enterFallback(reason) {
    teardown();
    state.mode = 'fallback';
    if (reason) state.error = String(reason);
    document.documentElement.dataset.webgl = 'fallback';
  }

  function onContextLost(e) {
    e.preventDefault();
    contextLost = true;
    enterFallback('webglcontextlost');
  }

  function onPageHide(e) {
    if (e.persisted) {
      pauseLoop();
      return;
    }
    teardown();
  }

  function onPageShow(e) {
    if (e.persisted && state.mode === 'webgl') {
      syncRunning();
    }
  }

  try {
    const contextAttrs = {
      alpha: false,
      antialias: false,
      depth: false,
      stencil: false,
      powerPreference: 'high-performance',
      preserveDrawingBuffer: isScreenshotMode,
    };
    gl = canvas.getContext('webgl2', contextAttrs) || canvas.getContext('webgl', contextAttrs);
    if (!gl) {
      throw new Error('WebGL context unavailable');
    }

    gl.disable(gl.DEPTH_TEST);
    gl.disable(gl.BLEND);

    program = createProgram(gl, VERTEX_SHADER, FRAGMENT_SHADER);
    gl.useProgram(program);

    quadBuffer = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, quadBuffer);
    gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 1, -1, -1, 1, 1, 1]), gl.STATIC_DRAW);

    const posLoc = gl.getAttribLocation(program, 'aPosition');
    gl.enableVertexAttribArray(posLoc);
    gl.vertexAttribPointer(posLoc, 2, gl.FLOAT, false, 0, 0);

    uniforms = {
      uTexture: gl.getUniformLocation(program, 'uTexture'),
      uResolution: gl.getUniformLocation(program, 'uResolution'),
      uPointer: gl.getUniformLocation(program, 'uPointer'),
      uCopyRect: gl.getUniformLocation(program, 'uCopyRect'),
      uTime: gl.getUniformLocation(program, 'uTime'),
      uHasTexture: gl.getUniformLocation(program, 'uHasTexture'),
    };

    // Register lifecycle guards before async image fetch so early context loss or pagehide tears down cleanly
    canvas.addEventListener('webglcontextlost', onContextLost, false);
    window.addEventListener('pagehide', onPageHide);
    window.addEventListener('pageshow', onPageShow);

    const img = await loadImage('assets/hero-lightfield.webp');
    if (disposed || contextLost || !gl || gl.isContextLost()) {
      return { setActiveView() {} };
    }

    if (img) {
      texture = gl.createTexture();
      gl.activeTexture(gl.TEXTURE0);
      gl.bindTexture(gl.TEXTURE_2D, texture);
      gl.pixelStorei(gl.UNPACK_FLIP_Y_WEBGL, true);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR);
      gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, img);
      hasTexture = 1;
    }

    heroSection.addEventListener('pointermove', onPointerMove, { passive: true });
    heroSection.addEventListener('pointerleave', onPointerLeave, { passive: true });
    motionQuery.addEventListener?.('change', syncRunning);

    resizeObserver = new ResizeObserver(resize);
    resizeObserver.observe(canvas);
    const copyEl = heroSection.querySelector('.hero-copy');
    if (copyEl) resizeObserver.observe(copyEl);
    document.fonts?.ready?.then(() => {
      if (!disposed && !contextLost) resize();
    });

    intersectionObserver = new IntersectionObserver(
      (entries) => {
        const latest = entries[entries.length - 1];
        if (!latest) return;
        inViewport = Boolean(latest.isIntersecting);
        syncRunning();
      },
      { threshold: 0.02 }
    );
    intersectionObserver.observe(heroSection);

    state.mode = 'webgl';
    state.ready = true;
    document.documentElement.dataset.webgl = 'ready';

    resize();
    syncRunning();
  } catch (err) {
    enterFallback(err?.message || err);
  }

  return {
    setActiveView(viewName) {
      viewActive = viewName === 'overview';
      if (viewActive) {
        const rect = heroSection.getBoundingClientRect();
        inViewport = rect.width > 0 && rect.height > 0 && rect.bottom > 0 && rect.top < window.innerHeight;
        resize();
      }
      syncRunning();
    },
  };
}
