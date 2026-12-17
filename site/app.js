/**
 * Dual-view controller for assay-harness Overview (#overview) and
 * 3-column Guide Docs (#docs/<slug>), plus Cmd/Ctrl+K tokenized instant search.
 *
 * Binds all DOM controls synchronously before initializing the subtle
 * vanilla WebGL hero GLSL shader so interactive controls never block on WebGL/network.
 */

import { DOC_CHAPTERS, INSTALL_COMMANDS, PR_WORKBENCH } from './docs-data.js';
import { initHeroShader } from './three-hero.js';

const CHAPTER_MAP = new Map(DOC_CHAPTERS.map((ch) => [ch.slug, ch]));
const DEFAULT_TITLE = 'assay-harness: 기준선 대조와 브리프 한 장으로 1분 안에 결정하는 에이전트 검수 가이드';

function stripInlineFormatting(text) {
  return String(text || '')
    .replace(/\[([^\]]+)\]\((?:https?:\/\/|#)[^)\s]+\)/g, '$1')
    .replace(/\*\*([^*]+)\*\*/g, '$1')
    .replace(/`([^`]+)`/g, '$1');
}

function appendFormattedText(parent, text) {
  const source = String(text || '');
  const pattern = /(\*\*[^*]+\*\*|`[^`]+`|\[[^\]]+\]\((?:https?:\/\/|#)[^)\s]+\))/g;
  let lastIndex = 0;
  for (const match of source.matchAll(pattern)) {
    const start = match.index ?? 0;
    if (start > lastIndex) {
      parent.appendChild(document.createTextNode(source.slice(lastIndex, start)));
    }
    const token = match[0];
    if (token.startsWith('**') && token.endsWith('**')) {
      const strong = document.createElement('strong');
      appendFormattedText(strong, token.slice(2, -2));
      parent.appendChild(strong);
    } else if (token.startsWith('`') && token.endsWith('`')) {
      const code = document.createElement('code');
      code.className = 'inline-code';
      code.textContent = token.slice(1, -1);
      parent.appendChild(code);
    } else if (token.startsWith('[')) {
      const splitIdx = token.indexOf('](');
      const label = token.slice(1, splitIdx);
      const href = token.slice(splitIdx + 2, -1);
      const a = document.createElement('a');
      a.className = 'inline-link';
      a.href = href;
      a.textContent = label;
      if (href.startsWith('http://') || href.startsWith('https://')) {
        a.target = '_blank';
        a.rel = 'noopener';
      }
      parent.appendChild(a);
    }
    lastIndex = start + token.length;
  }
  if (lastIndex < source.length) {
    parent.appendChild(document.createTextNode(source.slice(lastIndex)));
  }
}

function bindRovingKeyboard(container, selector, onActivate) {
  if (!container) return;
  const items = Array.from(container.querySelectorAll(selector));
  if (items.length === 0) return;

  container.addEventListener('keydown', (e) => {
    const idx = items.indexOf(document.activeElement);
    if (idx === -1) return;

    const isRadioGroup = container.getAttribute('role') === 'radiogroup';
    const prevKeys = isRadioGroup ? ['ArrowLeft', 'ArrowUp'] : ['ArrowLeft'];
    const nextKeys = isRadioGroup ? ['ArrowRight', 'ArrowDown'] : ['ArrowRight'];

    let nextIdx = -1;
    if (nextKeys.includes(e.key)) {
      nextIdx = (idx + 1) % items.length;
    } else if (prevKeys.includes(e.key)) {
      nextIdx = (idx - 1 + items.length) % items.length;
    } else if (e.key === 'Home') {
      nextIdx = 0;
    } else if (e.key === 'End') {
      nextIdx = items.length - 1;
    }

    if (nextIdx !== -1) {
      e.preventDefault();
      items[nextIdx].focus();
      onActivate(items[nextIdx]);
    }
  });
}

async function copyTextSafe(text) {
  if (navigator.clipboard && typeof navigator.clipboard.writeText === 'function') {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch {
      // Fall through to execCommand fallback
    }
  }
  const ta = document.createElement('textarea');
  ta.value = text;
  ta.setAttribute('readonly', '');
  ta.style.position = 'fixed';
  ta.style.top = '-9999px';
  ta.style.left = '-9999px';
  document.body.appendChild(ta);
  ta.select();
  let ok = false;
  try {
    ok = document.execCommand('copy');
  } catch {
    ok = false;
  }
  document.body.removeChild(ta);
  return ok;
}

const copyTimers = new WeakMap();

function wireCopyButton(btn, getText) {
  btn.addEventListener('click', async () => {
    const text = getText().trim();
    if (!text) return;
    const ok = await copyTextSafe(text);
    if (!ok) return;

    const prevTimer = copyTimers.get(btn);
    if (prevTimer) window.clearTimeout(prevTimer);

    btn.dataset.copied = 'true';
    btn.textContent = '복사됨';
    const timer = window.setTimeout(() => {
      delete btn.dataset.copied;
      btn.textContent = '복사';
    }, 2000);
    copyTimers.set(btn, timer);
  });
}

function buildCodeShell({ caption, body }) {
  const wrap = document.createElement('div');
  wrap.className = 'terminal-box';

  const head = document.createElement('div');
  head.className = 'terminal-head';

  const cap = document.createElement('span');
  cap.className = 'terminal-caption';
  cap.textContent = caption;

  const btn = document.createElement('button');
  btn.type = 'button';
  btn.className = 'btn-copy';
  btn.textContent = '복사';

  head.append(cap, btn);

  const pre = document.createElement('pre');
  pre.className = 'code-block';
  const code = document.createElement('code');
  code.textContent = body;
  pre.appendChild(code);

  wireCopyButton(btn, () => body);
  wrap.append(head, pre);
  return wrap;
}

function buildTable({ headers, rows }) {
  const wrap = document.createElement('div');
  wrap.className = 'table-wrap';
  const table = document.createElement('table');
  table.className = 'doc-table';

  const thead = document.createElement('thead');
  const headTr = document.createElement('tr');
  for (const h of headers) {
    const th = document.createElement('th');
    th.scope = 'col';
    th.textContent = h;
    headTr.appendChild(th);
  }
  thead.appendChild(headTr);

  const tbody = document.createElement('tbody');
  for (const row of rows) {
    const tr = document.createElement('tr');
    for (const cell of row) {
      const td = document.createElement('td');
      appendFormattedText(td, cell);
      tr.appendChild(td);
    }
    tbody.appendChild(tr);
  }

  table.append(thead, tbody);
  wrap.appendChild(table);
  return wrap;
}

function renderGroupedNav(container, activeSlug, onSelect) {
  if (!container) return;
  const groups = new Map();
  for (const ch of DOC_CHAPTERS) {
    if (!groups.has(ch.group)) groups.set(ch.group, []);
    groups.get(ch.group).push(ch);
  }

  const frag = document.createDocumentFragment();
  for (const [groupName, chapters] of groups.entries()) {
    const groupEl = document.createElement('div');
    groupEl.className = 'docs-nav-group';

    const label = document.createElement('p');
    label.className = 'docs-nav-group-label';
    label.textContent = groupName;
    groupEl.appendChild(label);

    const ul = document.createElement('ul');
    ul.className = 'docs-nav-items';
    for (const ch of chapters) {
      const li = document.createElement('li');
      const a = document.createElement('a');
      a.className = 'docs-nav-link';
      if (ch.slug === activeSlug) {
        a.classList.add('is-active');
        a.setAttribute('aria-current', 'page');
      }
      a.href = `#docs/${ch.slug}`;
      a.textContent = ch.title;
      a.addEventListener('click', () => onSelect?.());
      li.appendChild(a);
      ul.appendChild(li);
    }
    groupEl.appendChild(ul);
    frag.appendChild(groupEl);
  }
  container.replaceChildren(frag);
}

function renderOverviewChapterGateway() {
  const grid = document.getElementById('overview-chapter-grid');
  if (!grid) return;
  const frag = document.createDocumentFragment();
  for (const ch of DOC_CHAPTERS) {
    const a = document.createElement('a');
    a.className = 'gateway-item';
    a.href = `#docs/${ch.slug}`;

    const grp = document.createElement('span');
    grp.className = 'gateway-group';
    grp.textContent = ch.group;

    const h3 = document.createElement('h3');
    h3.textContent = ch.title;

    const desc = document.createElement('p');
    desc.className = 'gateway-desc';
    desc.textContent = ch.shortDesc;

    a.append(grp, h3, desc);
    frag.appendChild(a);
  }
  grid.replaceChildren(frag);
}

function buildSearchIndex() {
  const entries = [];
  for (const ch of DOC_CHAPTERS) {
    const plainSummary = stripInlineFormatting(ch.summary);
    entries.push({
      slug: ch.slug,
      sectionId: null,
      group: ch.group,
      title: ch.title,
      titleLower: ch.title.toLowerCase(),
      snippet: ch.shortDesc,
      haystack: `${ch.group} ${ch.title} ${ch.shortDesc} ${plainSummary}`.toLowerCase(),
    });
    for (const sec of ch.sections) {
      const textParts = [
        sec.heading,
        ...(sec.paragraphs || []).map(stripInlineFormatting),
        ...(sec.extraParagraphs || []).map(stripInlineFormatting),
        ...(sec.bullets || []).map(stripInlineFormatting),
        sec.code?.body || '',
        sec.extraCode?.body || '',
        ...(sec.table?.rows?.flat() || []).map(stripInlineFormatting),
      ];
      entries.push({
        slug: ch.slug,
        sectionId: sec.id,
        group: ch.title,
        title: sec.heading,
        titleLower: `${ch.title} ${sec.heading}`.toLowerCase(),
        snippet: stripInlineFormatting(sec.paragraphs?.[0] || ch.shortDesc).slice(0, 96),
        haystack: `${ch.title} ${textParts.join(' ')}`.toLowerCase(),
      });
    }
  }
  return entries;
}

async function initApp() {
  const header = document.getElementById('site-header');
  const viewOverview = document.getElementById('view-overview');
  const viewDocs = document.getElementById('view-docs');
  const navModeLinks = Array.from(document.querySelectorAll('[data-nav-view]'));

  const docsSidebarNav = document.getElementById('docs-sidebar-nav');
  const docsMobileNav = document.getElementById('docs-mobile-nav');
  const docsMobileNavList = document.getElementById('docs-mobile-nav-list');
  const docsArticle = document.getElementById('docs-article');
  const docsPager = document.getElementById('docs-pager');
  const docsTocList = document.getElementById('docs-toc-list');

  let heroShader = null;
  let currentView = 'overview';
  let currentSlug = 'quickstart';
  let tocObserver = null;

  const params = new URLSearchParams(window.location.search);
  const isScreenshotMode = params.get('screenshot') === '1';
  const forceReducedMotion = params.get('reducedMotion') === '1';
  const motionQuery = window.matchMedia('(prefers-reduced-motion: reduce)');
  const isReducedMotion = () => forceReducedMotion || motionQuery.matches;

  // 1. Header scroll state (borderless transparent at y=0 on Overview, frosted surface once scrolled)
  const syncHeaderScroll = () => {
    const scrolled = window.scrollY > 16;
    header?.classList.toggle('is-scrolled', scrolled);
    document.documentElement.dataset.scrolled = scrolled ? 'true' : 'false';
  };
  syncHeaderScroll();
  window.addEventListener('scroll', syncHeaderScroll, { passive: true });

  // 2. Render Overview 6-chapter docs gateway
  renderOverviewChapterGateway();

  // 3. Overview PR Brief vs Raw Diff Workbench
  const wbMeta = document.getElementById('wb-meta');
  const wbBody = document.getElementById('wb-body');
  const wbTabs = Array.from(document.querySelectorAll('[data-wb-mode]'));
  const wbPanes = Array.from(document.querySelectorAll('[data-wb-pane]'));
  const wbAuthor = document.getElementById('wb-inspect-author');
  const wbTitle = document.getElementById('wb-inspect-title');
  const wbInspectBody = document.getElementById('wb-inspect-body');
  const wbCheck = document.getElementById('wb-inspect-check');

  let currentWbMode = 'clean';

  function updateInspector(mode, key) {
    const spec = PR_WORKBENCH[mode];
    const item = spec?.items?.[key] || spec?.items?.[spec.defaultKey];
    if (!item) return;

    if (wbAuthor) wbAuthor.textContent = item.author;
    if (wbTitle) wbTitle.textContent = item.title;
    if (wbInspectBody) wbInspectBody.textContent = item.body;
    if (wbCheck) wbCheck.textContent = item.check;

    const activePane = wbPanes.find((p) => p.dataset.wbPane === mode);
    activePane?.querySelectorAll('[data-wb-inspect]').forEach((el) => {
      const selected = el.dataset.wbInspect === key;
      el.classList.toggle('is-selected', selected);
      if (el.getAttribute('role') === 'button') {
        el.setAttribute('aria-pressed', String(selected));
      }
    });
  }

  function selectWbMode(tabBtn) {
    const mode = tabBtn.dataset.wbMode;
    const spec = PR_WORKBENCH[mode];
    if (!spec) return;
    currentWbMode = mode;

    wbTabs.forEach((btn) => {
      const active = btn === tabBtn;
      btn.classList.toggle('is-active', active);
      btn.setAttribute('aria-selected', String(active));
      btn.tabIndex = active ? 0 : -1;
    });
    wbPanes.forEach((pane) => {
      pane.hidden = pane.dataset.wbPane !== mode;
    });
    if (wbMeta) wbMeta.textContent = spec.meta;
    if (wbBody) wbBody.setAttribute('aria-labelledby', tabBtn.id);
    updateInspector(mode, spec.defaultKey);
  }

  wbTabs.forEach((btn) => btn.addEventListener('click', () => selectWbMode(btn)));
  bindRovingKeyboard(wbTabs[0]?.parentElement, '[data-wb-mode]', selectWbMode);

  wbPanes.forEach((pane) => {
    const mode = pane.dataset.wbPane;
    pane.querySelectorAll('[data-wb-inspect]').forEach((el) => {
      const activate = () => {
        if (currentWbMode === mode) {
          updateInspector(mode, el.dataset.wbInspect);
        }
      };
      el.addEventListener('click', activate);
      el.addEventListener('keydown', (e) => {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault();
          activate();
        }
      });
    });
  });

  // 4. Overview Quick Install Strip
  const ovInstTabs = Array.from(document.querySelectorAll('[data-ov-install]'));
  const ovInstPanel = document.getElementById('ov-inst-panel');
  const ovInstCaption = document.getElementById('ov-inst-caption');
  const ovInstCode = document.getElementById('ov-inst-code');

  function selectOvInstall(btn) {
    const key = btn.dataset.ovInstall;
    const spec = INSTALL_COMMANDS[key];
    if (!spec) return;

    ovInstTabs.forEach((t) => {
      const active = t === btn;
      t.classList.toggle('is-active', active);
      t.setAttribute('aria-selected', String(active));
      t.tabIndex = active ? 0 : -1;
    });
    if (ovInstCaption) ovInstCaption.textContent = spec.caption;
    if (ovInstPanel) ovInstPanel.setAttribute('aria-labelledby', btn.id);
    const codeEl = ovInstCode?.querySelector('code');
    if (codeEl) codeEl.textContent = spec.command;
  }

  ovInstTabs.forEach((btn) => btn.addEventListener('click', () => selectOvInstall(btn)));
  bindRovingKeyboard(ovInstTabs[0]?.parentElement, '[data-ov-install]', selectOvInstall);

  document.querySelectorAll('.btn-copy[data-copy-target]').forEach((btn) => {
    wireCopyButton(btn, () => document.getElementById(btn.dataset.copyTarget)?.textContent || '');
  });

  // 5. Docs Workspace Renderer + Scroll-Spy TOC
  function renderDocChapter(slug, targetSectionId = null) {
    const chapter = CHAPTER_MAP.get(slug) || DOC_CHAPTERS[0];
    currentSlug = chapter.slug;
    document.title = `${chapter.title} · assay-harness 가이드`;

    const closeMobile = () => {
      if (docsMobileNav) docsMobileNav.open = false;
    };
    renderGroupedNav(docsSidebarNav, chapter.slug, null);
    renderGroupedNav(docsMobileNavList, chapter.slug, closeMobile);

    // Article body
    const frag = document.createDocumentFragment();
    const head = document.createElement('header');
    head.className = 'docs-article-head';

    const h1 = document.createElement('h1');
    h1.id = 'docs-page-heading';
    h1.className = 'docs-title';
    h1.textContent = chapter.title;
    const summary = document.createElement('p');
    appendFormattedText(summary, chapter.summary);
    head.append(h1, summary);
    frag.appendChild(head);

    const tocFrag = document.createDocumentFragment();
    const sectionNodes = [];

    for (const sec of chapter.sections) {
      const secEl = document.createElement('section');
      secEl.className = 'docs-section';
      secEl.id = sec.id;

      const h2 = document.createElement('h2');
      h2.className = 'docs-section-heading';
      h2.textContent = sec.heading;
      secEl.appendChild(h2);

      for (const pText of sec.paragraphs || []) {
        const p = document.createElement('p');
        appendFormattedText(p, pText);
        secEl.appendChild(p);
      }

      if (sec.code) secEl.appendChild(buildCodeShell(sec.code));

      if (sec.table) secEl.appendChild(buildTable(sec.table));

      if (sec.bullets?.length) {
        const ul = document.createElement('ul');
        ul.className = 'docs-list';
        for (const item of sec.bullets) {
          const li = document.createElement('li');
          appendFormattedText(li, item);
          ul.appendChild(li);
        }
        secEl.appendChild(ul);
      }

      for (const pText of sec.extraParagraphs || []) {
        const p = document.createElement('p');
        appendFormattedText(p, pText);
        secEl.appendChild(p);
      }

      if (sec.extraCode) secEl.appendChild(buildCodeShell(sec.extraCode));

      frag.appendChild(secEl);
      sectionNodes.push(secEl);

      // TOC anchor
      const tocA = document.createElement('a');
      tocA.className = 'toc-link';
      tocA.href = `#docs/${chapter.slug}/${sec.id}`;
      tocA.dataset.tocId = sec.id;
      tocA.textContent = sec.heading;
      tocA.addEventListener('click', (e) => {
        e.preventDefault();
        secEl.scrollIntoView({ behavior: isReducedMotion() ? 'instant' : 'smooth', block: 'start' });
        history.replaceState(null, '', `#docs/${chapter.slug}/${sec.id}`);
      });
      tocFrag.appendChild(tocA);
    }

    docsArticle?.replaceChildren(frag);
    docsTocList?.replaceChildren(tocFrag);

    // Prev / Next chapter pager
    const idx = DOC_CHAPTERS.findIndex((c) => c.slug === chapter.slug);
    const pagerFrag = document.createDocumentFragment();
    if (idx > 0) {
      const prev = DOC_CHAPTERS[idx - 1];
      const a = document.createElement('a');
      a.className = 'pager-link';
      a.href = `#docs/${prev.slug}`;
      const dir = document.createElement('span');
      dir.className = 'pager-dir';
      dir.textContent = '← 이전 문서';
      const title = document.createElement('span');
      title.className = 'pager-title';
      title.textContent = prev.title;
      a.append(dir, title);
      pagerFrag.appendChild(a);
    }
    if (idx < DOC_CHAPTERS.length - 1) {
      const next = DOC_CHAPTERS[idx + 1];
      const a = document.createElement('a');
      a.className = 'pager-link pager-next';
      a.href = `#docs/${next.slug}`;
      const dir = document.createElement('span');
      dir.className = 'pager-dir';
      dir.textContent = '다음 문서 →';
      const title = document.createElement('span');
      title.className = 'pager-title';
      title.textContent = next.title;
      a.append(dir, title);
      pagerFrag.appendChild(a);
    }
    docsPager?.replaceChildren(pagerFrag);

    // Scroll-spy for Right TOC
    tocObserver?.disconnect();
    const tocLinks = Array.from(docsTocList?.querySelectorAll('.toc-link') || []);
    const setActiveToc = (id) => {
      tocLinks.forEach((l) => l.classList.toggle('is-active', l.dataset.tocId === id));
    };
    if (tocLinks.length > 0) setActiveToc(tocLinks[0].dataset.tocId);

    tocObserver = new IntersectionObserver(
      (entries) => {
        const visible = entries.find((e) => e.isIntersecting);
        if (visible?.target?.id) setActiveToc(visible.target.id);
      },
      { rootMargin: '-80px 0px -65% 0px', threshold: 0 }
    );
    sectionNodes.forEach((n) => tocObserver.observe(n));

    if (targetSectionId) {
      const targetEl = document.getElementById(targetSectionId);
      if (targetEl) {
        targetEl.scrollIntoView({ behavior: 'instant', block: 'start' });
        setActiveToc(targetSectionId);
        return;
      }
    }
    window.scrollTo({ top: 0, behavior: 'instant' });
  }

  // 6. Dual-View Hash Router (#overview, #overview-*, vs #docs/<slug>[/<section>])
  function applyRouteFromHash() {
    const raw = (window.location.hash || '#overview').replace(/^#/, '');
    if (raw.startsWith('docs')) {
      const parts = raw.split('/').filter(Boolean);
      const slug = CHAPTER_MAP.has(parts[1]) ? parts[1] : 'quickstart';
      const sectionId = parts[2] || null;
      currentView = 'docs';
      document.documentElement.dataset.view = 'docs';
      if (viewOverview) viewOverview.hidden = true;
      if (viewDocs) viewDocs.hidden = false;
      renderDocChapter(slug, sectionId);
    } else {
      currentView = 'overview';
      document.documentElement.dataset.view = 'overview';
      document.title = DEFAULT_TITLE;
      if (viewOverview) viewOverview.hidden = false;
      if (viewDocs) viewDocs.hidden = true;
      const anchorEl = raw && raw !== 'overview' && raw.startsWith('overview-') ? document.getElementById(raw) : null;
      if (anchorEl) {
        anchorEl.scrollIntoView({
          behavior: isScreenshotMode || isReducedMotion() ? 'instant' : 'smooth',
          block: 'start',
        });
      } else {
        window.scrollTo({ top: 0, behavior: 'instant' });
      }
    }

    navModeLinks.forEach((link) => {
      const active = link.dataset.navView === currentView;
      link.classList.toggle('is-active', active);
      if (active) link.setAttribute('aria-current', 'page');
      else link.removeAttribute('aria-current');
    });

    heroShader?.setActiveView(currentView);
    syncHeaderScroll();
  }

  function onHashChange() {
    const raw = (window.location.hash || '#overview').replace(/^#/, '');
    const stayingInOverviewAnchor = currentView === 'overview' && raw.startsWith('overview-');
    if (
      !stayingInOverviewAnchor &&
      !isScreenshotMode &&
      !isReducedMotion() &&
      typeof document.startViewTransition === 'function'
    ) {
      document.startViewTransition(() => {
        applyRouteFromHash();
      });
    } else {
      applyRouteFromHash();
    }
  }

  window.addEventListener('hashchange', onHashChange);
  applyRouteFromHash();

  // 7. Native Cmd/Ctrl + K Instant Docs Search Dialog
  const searchDialog = document.getElementById('search-dialog');
  const openSearchBtn = document.getElementById('open-search-btn');
  const closeSearchBtn = document.getElementById('close-search-btn');
  const searchInput = document.getElementById('search-input');
  const searchResults = document.getElementById('search-results');

  const searchIndex = buildSearchIndex();
  let activeResultIdx = 0;
  let currentMatches = [];

  function navigateToSearchEntry(entry) {
    if (!entry) return;
    searchDialog?.close();
    const targetHash = entry.sectionId ? `#docs/${entry.slug}/${entry.sectionId}` : `#docs/${entry.slug}`;
    if (window.location.hash === targetHash) {
      applyRouteFromHash();
    } else {
      window.location.hash = targetHash;
    }
  }

  function renderSearchResults(query) {
    if (!searchResults) return;
    const tokens = query.trim().toLowerCase().split(/\s+/).filter(Boolean);
    if (tokens.length > 0) {
      currentMatches = searchIndex
        .filter((e) => tokens.every((t) => e.haystack.includes(t)))
        .sort((a, b) => {
          const score = (e) =>
            tokens.reduce((acc, t) => acc + (e.titleLower.includes(t) ? 3 : 0), 0) + (e.sectionId === null ? 1 : 0);
          return score(b) - score(a);
        })
        .slice(0, 12);
    } else {
      currentMatches = searchIndex.filter((e) => e.sectionId === null);
    }
    activeResultIdx = 0;

    if (currentMatches.length === 0) {
      const li = document.createElement('li');
      li.className = 'search-empty';
      li.textContent = '일치하는 문서 항목이 없습니다.';
      searchResults.replaceChildren(li);
      return;
    }

    const frag = document.createDocumentFragment();
    currentMatches.forEach((entry, idx) => {
      const li = document.createElement('li');
      li.role = 'option';
      li.setAttribute('aria-selected', String(idx === 0));

      const btn = document.createElement('button');
      btn.type = 'button';
      btn.className = 'search-result-btn';
      if (idx === 0) btn.classList.add('is-active');

      const meta = document.createElement('span');
      meta.className = 'search-result-meta';
      meta.textContent = entry.group;

      const title = document.createElement('strong');
      title.textContent = entry.title;

      const snippet = document.createElement('span');
      snippet.className = 'search-result-snippet';
      snippet.textContent = entry.snippet;

      btn.append(meta, title, snippet);
      btn.addEventListener('click', () => navigateToSearchEntry(entry));
      li.appendChild(btn);
      frag.appendChild(li);
    });
    searchResults.replaceChildren(frag);
  }

  function openSearchModal() {
    if (!searchDialog || searchDialog.open) return;
    searchDialog.showModal();
    if (searchInput) {
      searchInput.value = '';
      renderSearchResults('');
      searchInput.focus();
    }
  }

  openSearchBtn?.addEventListener('click', openSearchModal);
  closeSearchBtn?.addEventListener('click', () => searchDialog?.close());
  // Progressive-enhancement fallback for browsers without native <dialog closedby="any">
  if (searchDialog && !('closedBy' in HTMLDialogElement.prototype)) {
    searchDialog.addEventListener('click', (e) => {
      if (e.target !== searchDialog) return;
      const rect = searchDialog.getBoundingClientRect();
      const inside =
        rect.top <= e.clientY &&
        e.clientY <= rect.top + rect.height &&
        rect.left <= e.clientX &&
        e.clientX <= rect.left + rect.width;
      if (!inside) searchDialog.close();
    });
  }

  searchInput?.addEventListener('input', () => renderSearchResults(searchInput.value));
  searchInput?.addEventListener('keydown', (e) => {
    if (e.isComposing || e.keyCode === 229) return;
    if (currentMatches.length === 0) return;
    const btns = Array.from(searchResults?.querySelectorAll('.search-result-btn') || []);
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      activeResultIdx = (activeResultIdx + 1) % currentMatches.length;
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      activeResultIdx = (activeResultIdx - 1 + currentMatches.length) % currentMatches.length;
    } else if (e.key === 'Enter') {
      e.preventDefault();
      navigateToSearchEntry(currentMatches[activeResultIdx]);
      return;
    } else {
      return;
    }
    btns.forEach((b, i) => {
      b.classList.toggle('is-active', i === activeResultIdx);
      b.parentElement?.setAttribute('aria-selected', String(i === activeResultIdx));
    });
    btns[activeResultIdx]?.scrollIntoView({ block: 'nearest' });
  });

  window.addEventListener('keydown', (e) => {
    if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
      e.preventDefault();
      if (searchDialog?.open) searchDialog.close();
      else openSearchModal();
    }
  });

  // 8. Initialize zero-dependency vanilla WebGL hero light-field shader asynchronously (non-blocking)
  heroShader = await initHeroShader(document.getElementById('hero-webgl'));
  heroShader.setActiveView(currentView);

  // 9. Deterministic screenshot readiness signal (?screenshot=1)
  if (isScreenshotMode) {
    await document.fonts.ready;
    await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)));
    document.body.id = 'screenshot-ready';
  }
}

initApp();
