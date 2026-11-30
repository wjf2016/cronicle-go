import { SITE_CONFIG, TRANSLATIONS, WORKBENCH_EVENTS, WORKBENCH_KEYS } from './i18n.js';

const STORAGE_KEY_LANG = 'cronicle_website_lang';

const state = {
  lang: detectInitialLang(),
  wbView: 'schedule',
  wbEventId: WORKBENCH_EVENTS[0].id,
  wbTheme: 'light',
  wbSimProgress: 100,
  wbSimRunning: false,
  revealedKeys: new Set(),
  rotatorPaused: false,
  rotatorIndex: 0,
};

let rotatorTimer = null;
let simTimer = null;

function detectInitialLang() {
  const params = new URLSearchParams(window.location.search);
  const qLang = params.get('lang');
  if (qLang === 'en' || qLang === 'zh-CN') return qLang;
  if (qLang === 'zh') return 'zh-CN';
  try {
    const saved = localStorage.getItem(STORAGE_KEY_LANG);
    if (saved === 'en' || saved === 'zh-CN') return saved;
  } catch {
    // ignore storage errors
  }
  return navigator.language && navigator.language.toLowerCase().startsWith('zh') ? 'zh-CN' : 'en';
}

function saveLang(lang) {
  try {
    localStorage.setItem(STORAGE_KEY_LANG, lang);
  } catch {
    // ignore
  }
}

function getDict() {
  return TRANSLATIONS[state.lang] || TRANSLATIONS['zh-CN'];
}

function renderI18n() {
  const d = getDict();
  document.documentElement.lang = state.lang;
  const pageType = document.body?.dataset?.page || 'home';
  document.title = pageType === 'docs' ? d.docsPage.metaTitle : d.meta.title;
  const metaDesc = document.querySelector('meta[name="description"]');
  if (metaDesc) metaDesc.setAttribute('content', d.meta.description);

  const repoPill = document.getElementById('repo-pill-link');
  if (repoPill && SITE_CONFIG.githubUrl) {
    repoPill.href = SITE_CONFIG.githubUrl;
    repoPill.target = '_blank';
    repoPill.rel = 'noopener noreferrer';
  }

  // Toggle bilingual blocks on docs page
  document.querySelectorAll('[data-lang-block]').forEach((el) => {
    el.hidden = el.dataset.langBlock !== state.lang;
  });

  // Simple text bindings
  document.querySelectorAll('[data-i18n]').forEach((el) => {
    const path = el.dataset.i18n.split('.');
    let cur = d;
    for (const seg of path) {
      if (cur == null) break;
      cur = cur[seg];
    }
    if (typeof cur === 'string') {
      el.textContent = cur;
    }
  });

  // Aria-label bindings
  const langBtn = document.getElementById('lang-switch-btn');
  if (langBtn) {
    langBtn.setAttribute('aria-label', d.nav.langAria);
    langBtn.setAttribute('lang', state.lang === 'zh-CN' ? 'en' : 'zh-CN');
  }
  const mobileLangBtn = document.getElementById('mobile-lang-switch');
  if (mobileLangBtn) {
    mobileLangBtn.textContent = state.lang === 'zh-CN' ? 'English' : '简体中文';
  }

  const wbThemeBtn = document.getElementById('wb-theme-btn');
  if (wbThemeBtn) wbThemeBtn.setAttribute('aria-label', d.workbench.themeAria);

  // Feature cards
  const featGrid = document.getElementById('feature-grid');
  if (featGrid) {
    const cards = featGrid.querySelectorAll('.feature-cell');
    d.features.items.forEach((item, idx) => {
      const card = cards[idx];
      if (!card) return;
      card.querySelector('h3').textContent = item.title;
      card.querySelector('p').textContent = item.desc;
      card.querySelector('.feature-tag').textContent = item.tag;
    });
  }

  // Comparison table
  const cmpTable = document.getElementById('cmp-table');
  if (cmpTable) {
    cmpTable.style.setProperty('--col-old', `"${d.comparison.colOld}"`);
    cmpTable.style.setProperty('--col-new', `"${d.comparison.colNew}"`);
    const tbody = cmpTable.querySelector('tbody');
    if (tbody) {
      tbody.innerHTML = '';
      d.comparison.rows.forEach((row) => {
        const tr = document.createElement('tr');
        const th = document.createElement('th');
        th.scope = 'row';
        th.textContent = row.dim;
        const tdOld = document.createElement('td');
        tdOld.textContent = row.old;
        const tdNew = document.createElement('td');
        tdNew.className = 'col-new';
        tdNew.textContent = row.neu;
        tr.append(th, tdOld, tdNew);
        tbody.appendChild(tr);
      });
    }
  }

  // Plugin tabs & panels
  const tabBtns = document.querySelectorAll('#plugin-tablist [role="tab"]');
  const tabPanels = document.querySelectorAll('#plugins [role="tabpanel"]');
  d.plugins.tabs.forEach((tabData, idx) => {
    const btn = tabBtns[idx];
    if (btn) btn.textContent = tabData.label;
    const panel = tabPanels[idx];
    if (!panel) return;
    panel.querySelector('h3').textContent = tabData.title;
    panel.querySelector('.panel-desc').textContent = tabData.desc;
    const ul = panel.querySelector('.panel-bullets');
    ul.innerHTML = '';
    tabData.bullets.forEach((b) => {
      const li = document.createElement('li');
      li.textContent = b;
      ul.appendChild(li);
    });
    panel.querySelector('.code-title').textContent = tabData.codeTitle;
    panel.querySelector('pre code').textContent = tabData.code;
    const copyBtn = panel.querySelector('.code-copy-btn');
    if (copyBtn) copyBtn.textContent = d.plugins.copy;
  });

  // Deploy cards
  const deployCards = document.querySelectorAll('#deploy .deploy-card');
  d.deploy.cards.forEach((cardData, idx) => {
    const card = deployCards[idx];
    if (!card) return;
    card.querySelector('h3').textContent = cardData.title;
    card.querySelector('.deploy-badge').textContent = cardData.badge;
    card.querySelector('p').textContent = cardData.desc;
    card.querySelector('.code-title').textContent = cardData.codeTitle;
    card.querySelector('pre code').textContent = cardData.code;
    const copyBtn = card.querySelector('.code-copy-btn');
    if (copyBtn) copyBtn.textContent = d.plugins.copy;
  });

  // Footer link columns
  renderFooterLinks('footer-links-docs', d.footer.linksDocs);
  renderFooterLinks('footer-links-arch', d.footer.linksArch);
  renderFooterLinks('footer-links-project', d.footer.linksProject);

  // Hero rotator current word & pause button label
  syncRotatorWord();
  syncPauseButton();

  // Re-render workbench
  renderWorkbench();
}

function renderFooterLinks(id, links) {
  const ul = document.getElementById(id);
  if (!ul) return;
  ul.innerHTML = '';
  links.forEach((item) => {
    const li = document.createElement('li');
    const a = document.createElement('a');
    a.href = item.href;
    a.textContent = item.label;
    li.appendChild(a);
    ul.appendChild(li);
  });
}

// --- Hero Word Rotator ---

function syncRotatorWord() {
  const slot = document.getElementById('rotator-word');
  if (!slot) return;
  const words = getDict().hero.rotatingWords;
  slot.textContent = words[state.rotatorIndex % words.length];
}

function syncPauseButton() {
  const btn = document.getElementById('rotator-pause-btn');
  if (!btn) return;
  const d = getDict();
  btn.textContent = state.rotatorPaused ? d.hero.playBtn : d.hero.pauseBtn;
}

function startRotator() {
  stopRotator();
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches || state.rotatorPaused) {
    return;
  }
  rotatorTimer = window.setInterval(() => {
    const slot = document.getElementById('rotator-word');
    if (!slot) return;
    slot.style.opacity = '0';
    slot.style.transform = 'translateY(4px)';
    window.setTimeout(() => {
      state.rotatorIndex = (state.rotatorIndex + 1) % getDict().hero.rotatingWords.length;
      syncRotatorWord();
      slot.style.opacity = '1';
      slot.style.transform = 'translateY(0)';
    }, 180);
  }, 2800);
}

function stopRotator() {
  if (rotatorTimer !== null) {
    window.clearInterval(rotatorTimer);
    rotatorTimer = null;
  }
}

// --- Interactive Workbench ---

function renderWorkbench() {
  const d = getDict();
  const isZh = state.lang === 'zh-CN';
  const listTitle = document.getElementById('wb-list-title');
  const listBadge = document.getElementById('wb-list-badge');
  const detailTitle = document.getElementById('wb-detail-title');
  const listWrap = document.getElementById('wb-row-list');
  const detailWrap = document.getElementById('wb-detail-body');
  const runBtn = document.getElementById('wb-run-btn');
  if (!listWrap || !detailWrap) return;

  // Rail selection state
  document.querySelectorAll('.wb-rail-btn').forEach((btn) => {
    const active = btn.dataset.wbView === state.wbView;
    btn.setAttribute('aria-selected', String(active));
    btn.title = btn.dataset.wbView === 'schedule'
      ? d.workbench.railSchedule
      : btn.dataset.wbView === 'job'
        ? d.workbench.railJob
        : d.workbench.railKeys;
    btn.setAttribute('aria-label', btn.title);
  });

  if (state.wbView === 'keys') {
    listTitle.textContent = d.workbench.paneTitleKeys;
    listBadge.textContent = 'RBAC';
    listBadge.className = 'wb-pill';
    detailTitle.textContent = isZh ? '密钥权限与安全边界' : 'Key Scope & Security Boundary';
    runBtn.hidden = true;

    listWrap.innerHTML = '';
    WORKBENCH_KEYS.forEach((k) => {
      const btn = document.createElement('button');
      btn.type = 'button';
      btn.className = 'wb-row';
      btn.setAttribute('aria-selected', String(state.revealedKeys.has(k.id)));
      const secretVal = state.revealedKeys.has(k.id) ? k.raw : k.masked;
      btn.innerHTML = `
        <div>
          <div class="wb-row-title">${k.title}</div>
          <div class="wb-row-sub">${secretVal}</div>
        </div>
        <span class="wb-pill">${k.owner}</span>
        <span class="wb-pill ok">${state.revealedKeys.has(k.id) ? (isZh ? '已显式' : 'Shown') : (isZh ? '脱敏' : 'Masked')}</span>
      `;
      btn.addEventListener('click', () => {
        if (state.revealedKeys.has(k.id)) state.revealedKeys.delete(k.id);
        else state.revealedKeys.add(k.id);
        renderWorkbench();
      });
      listWrap.appendChild(btn);
    });

    detailWrap.innerHTML = `
      <div class="wb-kv-grid">
        <div class="wb-kv">
          <div class="wb-kv-k">${isZh ? '单管理员强约束' : 'Single-Admin Isolation'}</div>
          <div class="wb-kv-v">${isZh ? '系统仅允许唯一 admin' : 'Strictly 1 Admin'}</div>
        </div>
        <div class="wb-kv">
          <div class="wb-kv-k">${isZh ? 'API Key 权限计算' : 'Effective Key Scope'}</div>
          <div class="wb-kv-v">${isZh ? 'Key 权限 ∩ 用户实时权限' : 'Key ∩ Owner Live Privs'}</div>
        </div>
      </div>
      <div class="wb-log-box">${WORKBENCH_KEYS.map((k) => `• ${k.title} (${k.privs.join(', ')})\n  ${isZh ? k.noteZh : k.noteEn}`).join('\n\n')}</div>
    `;
    return;
  }

  // Schedule or Live Job view
  const selectedEv = WORKBENCH_EVENTS.find((e) => e.id === state.wbEventId) || WORKBENCH_EVENTS[0];
  listTitle.textContent = d.workbench.paneTitleSchedule;
  listBadge.textContent = d.workbench.paneBadgeSchedule;
  listBadge.className = 'wb-pill ok';
  runBtn.hidden = false;
  runBtn.textContent = state.wbSimRunning ? d.workbench.runningNow : d.workbench.runNow;
  runBtn.disabled = state.wbSimRunning;

  listWrap.innerHTML = '';
  WORKBENCH_EVENTS.forEach((ev) => {
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'wb-row';
    btn.setAttribute('aria-selected', String(ev.id === selectedEv.id));
    btn.innerHTML = `
      <div>
        <div class="wb-row-title">${isZh ? ev.titleZh : ev.titleEn}</div>
        <div class="wb-row-sub">${isZh ? ev.timingZh : ev.timingEn}</div>
      </div>
      <span class="wb-pill">${ev.plugin}</span>
      <span class="wb-pill ${ev.statusClass}">${ev.status}</span>
    `;
    btn.addEventListener('click', () => {
      state.wbEventId = ev.id;
      renderWorkbench();
    });
    listWrap.appendChild(btn);
  });

  if (state.wbView === 'job') {
    detailTitle.textContent = d.workbench.paneTitleLogs;
    const statusText = state.wbSimRunning
      ? `${state.wbSimProgress}%`
      : d.workbench.runSimDone;
    detailWrap.innerHTML = `
      <div class="wb-progress-wrap">
        <div class="wb-progress-track" role="progressbar" aria-valuenow="${state.wbSimProgress}" aria-valuemin="0" aria-valuemax="100">
          <div class="wb-progress-fill" style="inline-size: ${state.wbSimProgress}%"></div>
        </div>
        <span class="mono" style="font-size:12px;font-weight:600">${statusText}</span>
      </div>
      <div class="wb-kv-grid">
        <div class="wb-kv">
          <div class="wb-kv-k">${isZh ? '作业事件' : 'Event'}</div>
          <div class="wb-kv-v">${isZh ? selectedEv.titleZh : selectedEv.titleEn}</div>
        </div>
        <div class="wb-kv">
          <div class="wb-kv-k">${isZh ? '最近耗时 / 编码处理' : 'Elapsed / Log Processing'}</div>
          <div class="wb-kv-v">${selectedEv.lastElapsed} · StripANSI</div>
        </div>
      </div>
      <div class="wb-log-box">${escapeHTML(selectedEv.logPreview)}</div>
    `;
  } else {
    detailTitle.textContent = d.workbench.paneTitleInspector;
    detailWrap.innerHTML = `
      <div class="wb-kv-grid">
        <div class="wb-kv">
          <div class="wb-kv-k">${isZh ? '事件 ID / 分类' : 'Event ID / Category'}</div>
          <div class="wb-kv-v">${selectedEv.id} · ${selectedEv.category}</div>
        </div>
        <div class="wb-kv">
          <div class="wb-kv-k">${isZh ? '调度规则' : 'Timing'}</div>
          <div class="wb-kv-v">${isZh ? selectedEv.timingZh : selectedEv.timingEn}</div>
        </div>
        <div class="wb-kv">
          <div class="wb-kv-k">${isZh ? '并发与队列策略' : 'Concurrency & Queue'}</div>
          <div class="wb-kv-v">${isZh ? selectedEv.concurrencyZh : selectedEv.concurrencyEn}</div>
        </div>
        <div class="wb-kv">
          <div class="wb-kv-k">${isZh ? '链式反应 / 报告' : 'Chain / Reports'}</div>
          <div class="wb-kv-v">${isZh ? selectedEv.chainZh : selectedEv.chainEn}</div>
        </div>
      </div>
      <div class="wb-log-box">${escapeHTML(selectedEv.logPreview)}</div>
    `;
  }
}

function triggerSimulatedRun() {
  if (state.wbSimRunning) return;
  state.wbView = 'job';
  state.wbSimRunning = true;
  state.wbSimProgress = 12;
  renderWorkbench();

  if (simTimer) window.clearInterval(simTimer);
  simTimer = window.setInterval(() => {
    state.wbSimProgress = Math.min(100, state.wbSimProgress + 22);
    if (state.wbSimProgress >= 100) {
      window.clearInterval(simTimer);
      simTimer = null;
      state.wbSimRunning = false;
    }
    renderWorkbench();
  }, 220);
}

function escapeHTML(str) {
  return str
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;');
}

// --- Accessible Tabs (selection follows focus + hidden="until-found" + beforematch) ---

function initTabs() {
  const tablist = document.getElementById('plugin-tablist');
  if (!tablist) return;
  const tabs = Array.from(tablist.querySelectorAll('[role="tab"]'));
  const panels = Array.from(document.querySelectorAll('#plugins [role="tabpanel"]'));

  function selectTab(targetTab, moveFocus = false) {
    const idx = tabs.indexOf(targetTab);
    if (idx === -1) return;
    tabs.forEach((t, i) => {
      const selected = i === idx;
      t.setAttribute('aria-selected', String(selected));
      t.tabIndex = selected ? 0 : -1;
    });
    panels.forEach((p, i) => {
      if (i === idx) {
        p.removeAttribute('hidden');
        p.tabIndex = 0;
      } else {
        p.setAttribute('hidden', 'until-found');
        p.removeAttribute('tabindex');
      }
    });
    if (moveFocus) targetTab.focus();
  }

  tabs.forEach((tab) => {
    tab.addEventListener('click', () => selectTab(tab));
    tab.addEventListener('keydown', (e) => {
      const idx = tabs.indexOf(tab);
      let next = null;
      if (e.key === 'ArrowRight') next = tabs[(idx + 1) % tabs.length];
      else if (e.key === 'ArrowLeft') next = tabs[(idx - 1 + tabs.length) % tabs.length];
      else if (e.key === 'Home') next = tabs[0];
      else if (e.key === 'End') next = tabs[tabs.length - 1];
      if (next) {
        e.preventDefault();
        selectTab(next, true);
      }
    });
  });

  // Sync tab selection when find-in-page matches content inside a hidden="until-found" panel
  panels.forEach((panel, idx) => {
    panel.addEventListener('beforematch', () => {
      if (tabs[idx]) selectTab(tabs[idx]);
    });
  });
}

// --- Mobile Navigation ---

function initMobileNav() {
  const header = document.querySelector('.site-header');
  const toggle = document.getElementById('menu-toggle');
  const nav = document.getElementById('mobile-nav');
  if (!header || !toggle || !nav) return;

  function closeMenu() {
    const d = getDict();
    toggle.setAttribute('aria-expanded', 'false');
    toggle.setAttribute('aria-label', d.nav.menuOpen);
    nav.hidden = true;
  }

  toggle.addEventListener('click', () => {
    const d = getDict();
    const expanded = toggle.getAttribute('aria-expanded') === 'true';
    toggle.setAttribute('aria-expanded', String(!expanded));
    toggle.setAttribute('aria-label', expanded ? d.nav.menuOpen : d.nav.menuClose);
    nav.hidden = expanded;
  });

  nav.querySelectorAll('a').forEach((link) => {
    link.addEventListener('click', closeMenu);
  });

  document.addEventListener('pointerdown', (e) => {
    if (!nav.hidden && !header.contains(e.target)) {
      closeMenu();
    }
  });

  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape' && !nav.hidden) {
      closeMenu();
      toggle.focus();
    }
  });

  window.matchMedia('(min-width: 761px)').addEventListener('change', (e) => {
    if (e.matches) closeMenu();
  });
}

// --- Copy Buttons ---

function initCopyButtons() {
  document.addEventListener('click', async (e) => {
    const btn = e.target.closest('[data-copy-target]');
    if (!btn) return;
    const selector = btn.dataset.copyTarget;
    const target = selector ? document.querySelector(selector) : btn.closest('.code-card')?.querySelector('pre code');
    if (!target) return;
    try {
      await navigator.clipboard.writeText(target.textContent || '');
      const d = getDict();
      const orig = btn.textContent;
      btn.textContent = btn.classList.contains('copy-mini-btn') ? d.hero.copiedBtn : d.plugins.copied;
      window.setTimeout(() => {
        btn.textContent = orig;
      }, 1500);
    } catch {
      // clipboard unavailable
    }
  });

  // Also wire .code-copy-btn inside .code-card without needing unique IDs
  document.addEventListener('click', async (e) => {
    const btn = e.target.closest('.code-copy-btn');
    if (!btn || btn.dataset.copyTarget) return;
    const codeEl = btn.closest('.code-card')?.querySelector('pre code');
    if (!codeEl) return;
    try {
      await navigator.clipboard.writeText(codeEl.textContent || '');
      const d = getDict();
      btn.textContent = d.plugins.copied;
      window.setTimeout(() => {
        btn.textContent = getDict().plugins.copy;
      }, 1500);
    } catch {
      // ignore
    }
  });
}

// --- Scroll Reveal (prefers-reduced-motion safe) ---

function initReveal() {
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
  if (!('IntersectionObserver' in window)) return;
  document.documentElement.classList.add('reveal-ready');
  const io = new IntersectionObserver(
    (entries) => {
      entries.forEach((entry) => {
        if (entry.isIntersecting) {
          entry.target.setAttribute('data-reveal', 'visible');
          io.unobserve(entry.target);
        }
      });
    },
    { threshold: 0.08 }
  );
  document.querySelectorAll('[data-reveal]').forEach((el) => io.observe(el));
}

// --- Bootstrap ---

function toggleLanguage() {
  state.lang = state.lang === 'zh-CN' ? 'en' : 'zh-CN';
  saveLang(state.lang);
  renderI18n();
}

document.addEventListener('DOMContentLoaded', () => {
  document.getElementById('lang-switch-btn')?.addEventListener('click', toggleLanguage);
  document.getElementById('mobile-lang-switch')?.addEventListener('click', () => {
    toggleLanguage();
    const nav = document.getElementById('mobile-nav');
    const toggle = document.getElementById('menu-toggle');
    if (nav && toggle) {
      nav.hidden = true;
      toggle.setAttribute('aria-expanded', 'false');
    }
  });

  document.getElementById('rotator-pause-btn')?.addEventListener('click', () => {
    state.rotatorPaused = !state.rotatorPaused;
    syncPauseButton();
    if (state.rotatorPaused) stopRotator();
    else startRotator();
  });

  document.getElementById('wb-theme-btn')?.addEventListener('click', () => {
    const wb = document.getElementById('hero-workbench');
    if (!wb) return;
    state.wbTheme = state.wbTheme === 'light' ? 'dark' : 'light';
    wb.setAttribute('data-wb-theme', state.wbTheme);
  });

  document.querySelectorAll('.wb-rail-btn').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.wbView = btn.dataset.wbView;
      renderWorkbench();
    });
  });

  document.getElementById('wb-run-btn')?.addEventListener('click', triggerSimulatedRun);

  initTabs();
  initMobileNav();
  initCopyButtons();
  renderI18n();
  initReveal();
  startRotator();
});
