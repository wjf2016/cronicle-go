import { SITE_CONFIG, TRANSLATIONS, WORKBENCH_EVENTS, WORKBENCH_KEYS } from './i18n.js';

const STORAGE_KEY_LANG = 'cronicle_website_lang';
const STORAGE_KEY_STARS = 'cronicle_github_stars_v1';
const STARS_CACHE_TTL_MS = 5 * 60 * 1000;

const state = {
  lang: detectInitialLang(),
  wbView: 'overview',
  wbEventId: WORKBENCH_EVENTS[0].id,
  wbTheme: 'light',
  wbSchedulerEnabled: true,
  wbSimProgress: 100,
  wbSimRunning: false,
  wbSimEventId: null,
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
    if (d.nav.starAria) {
      repoPill.setAttribute('aria-label', d.nav.starAria);
      repoPill.title = d.nav.starAria;
    }
  }

  document.querySelectorAll('[data-lang-block]').forEach((el) => {
    el.hidden = el.dataset.langBlock !== state.lang;
  });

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
    const tabCodeEl = panel.querySelector('pre code');
    tabCodeEl.dataset.lang = tabData.lang || 'text';
    tabCodeEl.dataset.rawCode = tabData.code;
    tabCodeEl.textContent = tabData.code;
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
    const deployCodeEl = card.querySelector('pre code');
    deployCodeEl.dataset.lang = cardData.lang || 'text';
    deployCodeEl.dataset.rawCode = cardData.code;
    deployCodeEl.textContent = cardData.code;
    const copyBtn = card.querySelector('.code-copy-btn');
    if (copyBtn) copyBtn.textContent = d.plugins.copy;
  });

  // Sync copy buttons in docs page
  document.querySelectorAll('.doc-block .code-copy-btn').forEach((btn) => {
    btn.textContent = d.plugins.copy;
  });

  highlightAllCodeBlocks();

  renderFooterLinks('footer-links-docs', d.footer.linksDocs);
  renderFooterLinks('footer-links-arch', d.footer.linksArch);
  renderFooterLinks('footer-links-project', d.footer.linksProject);
  renderFooterLinks('footer-links-opensource', d.footer.linksOpenSource);

  syncRotatorWord();
  syncPauseButton();
  renderWorkbench();
}

function renderFooterLinks(id, links) {
  const ul = document.getElementById(id);
  if (!ul || !Array.isArray(links)) return;
  ul.innerHTML = '';
  links.forEach((item) => {
    const li = document.createElement('li');
    const a = document.createElement('a');
    a.href = item.href;
    a.textContent = item.label;
    if (item.external) {
      a.target = '_blank';
      a.rel = 'noopener noreferrer';
    }
    li.appendChild(a);
    ul.appendChild(li);
  });
}

function formatStarCount(count) {
  if (typeof count !== 'number' || Number.isNaN(count) || count < 0) return '--';
  if (count >= 1000) {
    return `${(count / 1000).toFixed(1).replace(/\.0$/, '')}k`;
  }
  return String(count);
}

async function initGitHubStars() {
  const countEl = document.getElementById('gh-star-count');
  if (!countEl || !SITE_CONFIG.githubRepo) return;

  try {
    const cachedRaw = sessionStorage.getItem(STORAGE_KEY_STARS);
    if (cachedRaw) {
      const cached = JSON.parse(cachedRaw);
      if (
        cached &&
        typeof cached.count === 'number' &&
        Date.now() - Number(cached.ts || 0) < STARS_CACHE_TTL_MS
      ) {
        countEl.textContent = formatStarCount(cached.count);
        return;
      }
    }
  } catch {
    // ignore storage errors
  }

  try {
    const controller = new AbortController();
    const timer = window.setTimeout(() => controller.abort(), 5000);
    const resp = await fetch(`https://api.github.com/repos/${SITE_CONFIG.githubRepo}`, {
      headers: { Accept: 'application/vnd.github+json' },
      signal: controller.signal,
    });
    window.clearTimeout(timer);
    if (!resp.ok) return;
    const data = await resp.json();
    if (data && typeof data.stargazers_count === 'number') {
      countEl.textContent = formatStarCount(data.stargazers_count);
      try {
        sessionStorage.setItem(
          STORAGE_KEY_STARS,
          JSON.stringify({ count: data.stargazers_count, ts: Date.now() })
        );
      } catch {
        // ignore storage errors
      }
    }
  } catch {
    // offline or API blocked: keep graceful fallback
  }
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

// --- Authentic Cronicle Go Web Console Preview ---

function renderWorkbench() {
  const body = document.getElementById('wb-console-body');
  if (!body) return;
  const d = getDict();
  const isZh = state.lang === 'zh-CN';

  // Update URL bar & top nav selection
  const urlbar = document.getElementById('wb-urlbar');
  const routeMap = {
    overview: 'http://127.0.0.1:3012/#/',
    schedule: 'http://127.0.0.1:3012/#/schedule',
    history: 'http://127.0.0.1:3012/#/history',
    account: 'http://127.0.0.1:3012/#/account',
  };
  if (urlbar) urlbar.textContent = routeMap[state.wbView] || routeMap.overview;

  document.querySelectorAll('.cr-mock-nav-btn').forEach((btn) => {
    btn.setAttribute('aria-selected', String(btn.dataset.wbView === state.wbView));
  });

  const schedBtn = document.getElementById('wb-scheduler-btn');
  if (schedBtn) {
    schedBtn.textContent = state.wbSchedulerEnabled ? d.workbench.schedulerOn : d.workbench.schedulerOff;
    schedBtn.classList.toggle('paused', !state.wbSchedulerEnabled);
  }

  if (state.wbView === 'overview') {
    const simEv = WORKBENCH_EVENTS.find((e) => e.id === state.wbSimEventId);
    const activeCount = state.wbSimRunning ? 1 : 0;
    const stats = isZh
      ? [
          ['启用事件数', '3 / 4'],
          ['今日完成作业', '28'],
          ['今日失败作业', '0'],
          ['今日成功率', '100.0%'],
          ['进程 CPU', state.wbSimRunning ? '4.8%' : '1.4%'],
          ['进程内存', '21.2 MB'],
          ['运行时长', '14d 6h 12m'],
          ['分类总数 / 插件总数', '2 / 5'],
        ]
      : [
          ['Total Events', '3 / 4'],
          ['Completed Today', '28'],
          ['Failed Today', '0'],
          ['Success Rate', '100.0%'],
          ['CPU Usage', state.wbSimRunning ? '4.8%' : '1.4%'],
          ['Memory Usage', '21.2 MB'],
          ['Uptime', '14d 6h 12m'],
          ['Categories / Plugins', '2 / 5'],
        ];

    const statsHTML = stats
      .map(
        ([k, v]) => `
        <div class="cr-mock-stat-box">
          <div class="cr-mock-stat-label">${k}</div>
          <div class="cr-mock-stat-value">${v}</div>
        </div>`
      )
      .join('');

    const activeBody = state.wbSimRunning && simEv
      ? `
        <div style="display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap">
          <div>
            <strong>${isZh ? simEv.titleZh : simEv.titleEn}</strong>
            <span class="cr-tag cr-tag-info" style="margin-inline-start:8px">${simEv.plugin}</span>
          </div>
          <span class="mono cr-mock-muted">PID 18420 · ${state.wbSimProgress}%</span>
        </div>
        <div class="wb-progress-wrap">
          <div class="wb-progress-track"><div class="wb-progress-fill" style="inline-size:${state.wbSimProgress}%"></div></div>
          <button type="button" class="cr-btn-soft" id="wb-view-live-log">${isZh ? '查看日志' : 'View Log'}</button>
        </div>`
      : `<div class="cr-mock-muted">${isZh ? '当前没有正在运行的作业' : 'No active jobs currently running.'}</div>`;

    const upcomingRows = WORKBENCH_EVENTS.map((ev, idx) => {
      const nextTime = idx === 0 ? '2026/11/30 21:50:00' : idx === 1 ? '2026/11/30 17:25:00' : '--';
      const countdown = idx === 0 ? '4h 27m 40s' : idx === 1 ? '2m 40s' : '--';
      return `
        <tr>
          <td><span class="cr-link-text">${isZh ? ev.titleZh : ev.titleEn}</span></td>
          <td>${ev.category === 'general' ? (isZh ? '通用' : 'General') : 'Ops'}</td>
          <td>${ev.plugin}</td>
          <td>${isZh ? ev.timingZh : ev.timingEn}</td>
          <td class="mono">${nextTime}</td>
          <td class="mono">${countdown}</td>
          <td><button type="button" class="cr-btn-soft" data-run-ev="${ev.id}" ${state.wbSimRunning ? 'disabled' : ''}>${state.wbSimRunning && state.wbSimEventId === ev.id ? d.workbench.runningNow : d.workbench.runNow}</button></td>
        </tr>`;
    }).join('');

    body.innerHTML = `
      <div class="cr-mock-stats-grid">${statsHTML}</div>
      <div class="cr-mock-card">
        <div class="cr-mock-card-head">
          <div class="cr-mock-card-title">${isZh ? '活动作业' : 'Active Jobs'} (${activeCount})</div>
        </div>
        ${activeBody}
      </div>
      <div class="cr-mock-card">
        <div class="cr-mock-card-head">
          <div class="cr-mock-card-title">${isZh ? '即将执行事件' : 'Upcoming Events'}</div>
          <div class="cr-mock-filters">
            <span class="cr-mock-pill-input">${isZh ? '搜索事件名称...' : 'Search events...'}</span>
            <span class="cr-mock-pill-input">${isZh ? '全部分类' : 'All Categories'}</span>
            <span class="cr-mock-pill-input">${isZh ? '全部插件' : 'All Plugins'}</span>
          </div>
        </div>
        <div class="cr-mock-table-wrap">
          <table class="cr-mock-table">
            <thead>
              <tr>
                <th>${isZh ? '事件名称' : 'Event Title'}</th>
                <th>${isZh ? '分类' : 'Category'}</th>
                <th>${isZh ? '插件' : 'Plugin'}</th>
                <th>${isZh ? '时间规则' : 'Timing'}</th>
                <th>${isZh ? '下次执行时间' : 'Next Run'}</th>
                <th>${isZh ? '倒计时' : 'Countdown'}</th>
                <th>${isZh ? '操作' : 'Actions'}</th>
              </tr>
            </thead>
            <tbody>${upcomingRows}</tbody>
          </table>
        </div>
      </div>`;
  } else if (state.wbView === 'schedule') {
    const schedRows = WORKBENCH_EVENTS.map((ev, idx) => `
      <tr>
        <td><span class="cr-link-text">${isZh ? ev.titleZh : ev.titleEn}</span></td>
        <td>${ev.category === 'general' ? (isZh ? '通用' : 'General') : 'Ops'}</td>
        <td>${ev.plugin}</td>
        <td>${isZh ? ev.timingZh : ev.timingEn}</td>
        <td><span class="cr-tag ${idx === 3 ? 'cr-tag-warn' : 'cr-tag-green'}">${idx === 3 ? (isZh ? '按需' : 'On Demand') : (isZh ? '已启用' : 'Enabled')}</span></td>
        <td><span class="cr-tag cr-tag-green">${isZh ? '成功' : 'Success'}</span></td>
        <td>
          <button type="button" class="cr-btn-soft" data-run-ev="${ev.id}">${d.workbench.runNow}</button>
          <button type="button" class="cr-btn-soft" data-inspect-ev="${ev.id}" style="margin-inline-start:4px">${isZh ? '日志' : 'Log'}</button>
        </td>
      </tr>`).join('');

    body.innerHTML = `
      <div class="cr-mock-card">
        <div class="cr-mock-card-head">
          <div class="cr-mock-card-title">${isZh ? '调度计划' : 'Schedule'} (${WORKBENCH_EVENTS.length})</div>
          <div class="cr-mock-filters">
            <span class="cr-mock-pill-input">${isZh ? '导入 Crontab' : 'Import Crontab'}</span>
            <span class="cr-btn-solid">+ ${isZh ? '新建事件' : 'Add Event'}</span>
          </div>
        </div>
        <div class="cr-mock-table-wrap">
          <table class="cr-mock-table">
            <thead>
              <tr>
                <th>${isZh ? '事件标题' : 'Event Title'}</th>
                <th>${isZh ? '分类' : 'Category'}</th>
                <th>${isZh ? '插件' : 'Plugin'}</th>
                <th>${isZh ? '时间规则' : 'Timing'}</th>
                <th>${isZh ? '状态' : 'Status'}</th>
                <th>${isZh ? '上次结果' : 'Last Result'}</th>
                <th>${isZh ? '操作' : 'Actions'}</th>
              </tr>
            </thead>
            <tbody>${schedRows}</tbody>
          </table>
        </div>
      </div>`;
  } else if (state.wbView === 'history') {
    const selectedEv = WORKBENCH_EVENTS.find((e) => e.id === state.wbEventId) || WORKBENCH_EVENTS[0];
    const histRows = WORKBENCH_EVENTS.map((ev) => `
      <tr style="cursor:pointer" data-inspect-ev="${ev.id}">
        <td class="mono"><span class="cr-link-text">jm_${ev.id.slice(2, 8)}</span></td>
        <td>${isZh ? ev.titleZh : ev.titleEn}</td>
        <td>${ev.plugin}</td>
        <td><span class="cr-tag cr-tag-green">${isZh ? '成功 (0)' : 'Success (0)'}</span></td>
        <td class="mono">${ev.lastElapsed}</td>
      </tr>`).join('');

    body.innerHTML = `
      <div class="cr-mock-card">
        <div class="cr-mock-card-head">
          <div class="cr-mock-card-title">${isZh ? '历史记录' : 'Completed Jobs'}</div>
          <span class="cr-mock-muted">${isZh ? '点击任意行查看归档控制台日志' : 'Click any row to inspect console log'}</span>
        </div>
        <div class="cr-mock-table-wrap">
          <table class="cr-mock-table">
            <thead>
              <tr>
                <th>${isZh ? '作业 ID' : 'Job ID'}</th>
                <th>${isZh ? '事件名称' : 'Event'}</th>
                <th>${isZh ? '插件' : 'Plugin'}</th>
                <th>${isZh ? '结果' : 'Result'}</th>
                <th>${isZh ? '耗时' : 'Elapsed'}</th>
              </tr>
            </thead>
            <tbody>${histRows}</tbody>
          </table>
        </div>
      </div>
      <div class="cr-mock-card">
        <div class="cr-mock-card-head">
          <div class="cr-mock-card-title">${isZh ? '作业控制台日志' : 'Job Console Log'} · ${isZh ? selectedEv.titleZh : selectedEv.titleEn}</div>
          <span class="cr-tag cr-tag-info mono">StripANSI · UTF-8</span>
        </div>
        <div class="wb-log-box">${escapeHTML(selectedEv.logPreview)}</div>
      </div>`;
  } else {
    const keyRows = WORKBENCH_KEYS.map((k) => {
      const shown = state.revealedKeys.has(k.id);
      return `
        <tr>
          <td><strong>${k.title}</strong></td>
          <td class="mono">${shown ? k.raw : k.masked}</td>
          <td>${k.owner}</td>
          <td>${k.privs.map((p) => `<span class="cr-tag cr-tag-info mono" style="margin-inline-end:4px">${p}</span>`).join('')}</td>
          <td><button type="button" class="cr-btn-soft" data-toggle-key="${k.id}">${shown ? (isZh ? '隐藏' : 'Mask') : (isZh ? '显示' : 'Reveal')}</button></td>
        </tr>`;
    }).join('');

    body.innerHTML = `
      <div class="cr-mock-card">
        <div class="cr-mock-card-head">
          <div class="cr-mock-card-title">${isZh ? '个人 API 密钥管理' : 'Personal API Keys'}</div>
          <span class="cr-tag cr-tag-green">${isZh ? '单管理员强约束 · 禁止 Key 提权' : 'Single-Admin · Scoped Keys'}</span>
        </div>
        <div class="cr-mock-table-wrap">
          <table class="cr-mock-table">
            <thead>
              <tr>
                <th>${isZh ? '应用名称' : 'Title'}</th>
                <th>Key</th>
                <th>${isZh ? '所属用户' : 'Owner'}</th>
                <th>${isZh ? '生效权限 (与用户取交集)' : 'Effective Privileges'}</th>
                <th>${isZh ? '操作' : 'Action'}</th>
              </tr>
            </thead>
            <tbody>${keyRows}</tbody>
          </table>
        </div>
      </div>`;
  }

  // Bind dynamic actions inside console body
  body.querySelectorAll('[data-run-ev]').forEach((btn) => {
    btn.addEventListener('click', () => triggerSimulatedRun(btn.dataset.runEv));
  });
  body.querySelectorAll('[data-inspect-ev]').forEach((el) => {
    el.addEventListener('click', () => {
      state.wbEventId = el.dataset.inspectEv;
      state.wbView = 'history';
      renderWorkbench();
    });
  });
  body.querySelector('#wb-view-live-log')?.addEventListener('click', () => {
    state.wbEventId = state.wbSimEventId || WORKBENCH_EVENTS[0].id;
    state.wbView = 'history';
    renderWorkbench();
  });
  body.querySelectorAll('[data-toggle-key]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const id = btn.dataset.toggleKey;
      if (state.revealedKeys.has(id)) state.revealedKeys.delete(id);
      else state.revealedKeys.add(id);
      renderWorkbench();
    });
  });
}

function triggerSimulatedRun(eventId) {
  if (state.wbSimRunning) return;
  state.wbView = 'overview';
  state.wbSimRunning = true;
  state.wbSimEventId = eventId || WORKBENCH_EVENTS[0].id;
  state.wbEventId = state.wbSimEventId;
  state.wbSimProgress = 18;
  renderWorkbench();

  if (simTimer) window.clearInterval(simTimer);
  simTimer = window.setInterval(() => {
    state.wbSimProgress = Math.min(100, state.wbSimProgress + 28);
    if (state.wbSimProgress >= 100) {
      window.clearInterval(simTimer);
      simTimer = null;
      state.wbSimRunning = false;
    }
    renderWorkbench();
  }, 260);
}

function escapeHTML(str) {
  return str
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;');
}

// --- Lightweight Zero-Dependency Syntax Highlighter ---

const HIGHLIGHT_RULES = {
  python: /(?<cmt>#[^\n]*)|(?<str>(?:[frbuFRBU]{0,2})(?:"""[\s\S]*?"""|'''[\s\S]*?'''|"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'))|(?<num>\b\d+(?:\.\d+)?\b)|(?<kw>\b(?:import|from|as|def|return|try|except|finally|raise|if|elif|else|for|while|in|is|not|and|or|with|pass|break|continue|class|True|False|None)\b)|(?<fn>\b[A-Za-z_]\w*(?=\s*\())/g,
  javascript: /(?<cmt>\/\/[^\n]*|\/\*[\s\S]*?\*\/|#![^\n]*)|(?<str>`(?:\\.|[^`\\])*`|"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*')|(?<num>\b\d+(?:\.\d+)?\b)|(?<kw>\b(?:import|from|export|default|const|let|var|async|await|function|return|if|else|try|catch|finally|throw|new|true|false|null|undefined|of|in)\b)|(?<fn>\b[A-Za-z_$][\w$]*(?=\s*\())/g,
  go: /(?<cmt>\/\/[^\n]*|\/\*[\s\S]*?\*\/)|(?<var>`[^`]*`)|(?<str>"(?:\\.|[^"\\\n])*")|(?<num>\b\d+(?:\.\d+)?\b)|(?<kw>\b(?:package|import|func|var|const|type|struct|interface|map|chan|go|defer|return|if|else|for|range|switch|case|default|select|break|continue|string|int|int64|float64|byte|bool|any|error|nil|true|false)\b)|(?<fn>\b[A-Za-z_]\w*(?=\s*\())/g,
  yaml: /(?<cmt>#[^\n]*)|(?<str>"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*')|(?<key>^[ \t]*[A-Za-z_][\w.-]*(?=:))|(?<num>\b(?:true|false|null|\d+(?:\.\d+)?)\b)/gm,
  bash: /(?<cmt>#[^\n]*|^[ \t]*REM\b[^\n]*)|(?<var>%[A-Za-z_][\w]*%|\$\{?[A-Za-z_][\w]*\}?)|(?<str>"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*')|(?<key>\s--?[A-Za-z0-9-]+)|(?<kw>\b(?:echo|off|chcp|python3?|node|go|cd|npm|curl|run|build)\b|@echo\b)|(?<num>\b\d+(?:\.\d+)?%?\b)/gm,
  batch: /(?<cmt>#[^\n]*|^[ \t]*REM\b[^\n]*)|(?<var>%[A-Za-z_][\w]*%|\$\{?[A-Za-z_][\w]*\}?)|(?<str>"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*')|(?<key>\s--?[A-Za-z0-9-]+)|(?<kw>\b(?:echo|off|chcp|python3?|node|go|cd|npm|curl|run|build)\b|@echo\b)|(?<num>\b\d+(?:\.\d+)?%?\b)/gm,
  http: /(?<cmt>#[^\n]*)|(?<key>\b(?:GET|POST|PUT|DELETE|HEAD|PATCH)(?:\/(?:GET|POST|PUT|DELETE|HEAD|PATCH))*\b)|(?<str>\/(?:api|ws)[^\s]*)|(?<var>\([^)]*\))/g,
  cli: /(?<key>\s--?[a-zA-Z0-9-]+)|(?<kw>\b(?:cronicle|version)\b)|(?<str>\([^)]*\))|(?<num>\b\d+\b)/g,
};

function highlightCode(raw, lang) {
  const rule = HIGHLIGHT_RULES[lang];
  if (!rule) return escapeHTML(raw);

  const re = new RegExp(rule.source, rule.flags);
  let out = '';
  let lastIndex = 0;

  for (const match of raw.matchAll(re)) {
    const start = match.index;
    if (start > lastIndex) {
      out += escapeHTML(raw.slice(lastIndex, start));
    }
    const groups = match.groups || {};
    let tokClass = '';
    for (const [k, v] of Object.entries(groups)) {
      if (v !== undefined) {
        tokClass = `tok-${k}`;
        break;
      }
    }
    const text = escapeHTML(match[0]);
    out += tokClass ? `<span class="${tokClass}">${text}</span>` : text;
    lastIndex = start + match[0].length;
  }

  if (lastIndex < raw.length) {
    out += escapeHTML(raw.slice(lastIndex));
  }
  return out;
}

function highlightAllCodeBlocks() {
  document.querySelectorAll('.code-card pre code[data-lang]').forEach((codeEl) => {
    const lang = codeEl.dataset.lang;
    const raw = codeEl.dataset.rawCode !== undefined ? codeEl.dataset.rawCode : (codeEl.textContent || '');
    codeEl.dataset.rawCode = raw;
    codeEl.innerHTML = highlightCode(raw, lang);
  });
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

function toggleConsoleTheme() {
  const wb = document.getElementById('hero-workbench');
  if (!wb) return;
  state.wbTheme = state.wbTheme === 'light' ? 'dark' : 'light';
  wb.setAttribute('data-wb-theme', state.wbTheme);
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

  document.getElementById('wb-theme-btn')?.addEventListener('click', toggleConsoleTheme);
  document.getElementById('wb-header-theme-btn')?.addEventListener('click', toggleConsoleTheme);
  document.getElementById('wb-scheduler-btn')?.addEventListener('click', () => {
    state.wbSchedulerEnabled = !state.wbSchedulerEnabled;
    renderWorkbench();
  });

  document.querySelectorAll('.cr-mock-nav-btn').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.wbView = btn.dataset.wbView;
      renderWorkbench();
    });
  });

  initTabs();
  initMobileNav();
  initCopyButtons();
  renderI18n();
  initGitHubStars();
  initReveal();
  startRotator();
});
