const token = document.querySelector('meta[name="sb-token"]').content;

const ICO = {
  folder: '<svg class="ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M1.8 4.2a1.2 1.2 0 011.2-1.2h3.2l1.4 1.5h5.4a1.2 1.2 0 011.2 1.2v6.1a1.2 1.2 0 01-1.2 1.2H3a1.2 1.2 0 01-1.2-1.2V4.2z"/></svg>',
  chev: '<svg class="chev" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M6 3.5l4.5 4.5L6 12.5"/></svg>',
  trash: '<svg class="ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2.5 4.2h11M6 4.2V2.7h4v1.5M4.5 4.2l.6 8.8a1 1 0 001 .9h3.8a1 1 0 001-.9l.6-8.8"/></svg>',
  arrowLeft: '<svg class="ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12.5 8H3.5M7 4.5L3.5 8 7 11.5"/></svg>',
  arrowRight: '<svg class="ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3.5 8h9M9 4.5L12.5 8 9 11.5"/></svg>',
  arrowUp: '<svg class="ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M8 12.5v-9M4.5 7L8 3.5 11.5 7"/></svg>',
  warn: '<svg class="ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M8 2.2L1.8 13.2h12.4L8 2.2zM8 6.4v3.2M8 11.6h.01"/></svg>',
  ok: '<svg class="ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="8" cy="8" r="6"/><path d="M5.2 8.2l2 2 3.8-4.2"/></svg>',
  danger: '<svg class="ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="8" cy="8" r="6"/><path d="M8 4.8v3.6M8 11h.01"/></svg>',
  inbox: '<svg class="ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2.2 9.5l1.6-6h8.4l1.6 6v3a1 1 0 01-1 1H3.2a1 1 0 01-1-1v-3z"/><path d="M2.2 9.5h3.3l1 1.8h3l1-1.8h3.3"/></svg>',
  cloud: '<svg class="ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4.5 12.5h7.2a2.8 2.8 0 00.4-5.57A4.2 4.2 0 004 6.2a3.1 3.1 0 00.5 6.3z"/></svg>',
  history: '<svg class="ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2.5 8a5.5 5.5 0 101.4-3.7M2.5 2.8v2.7h2.7M8 5v3.2l2.1 1.2"/></svg>',
  sliders: '<svg class="ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2.5 4.5h11M2.5 8h11M2.5 11.5h11"/><circle cx="5.5" cy="4.5" r="1.4" fill="var(--surface)"/><circle cx="10.5" cy="8" r="1.4" fill="var(--surface)"/><circle cx="6.5" cy="11.5" r="1.4" fill="var(--surface)"/></svg>',
  refresh: '<svg class="ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M13.2 8a5.2 5.2 0 11-1.5-3.7M13.2 2.6v2.9h-2.9"/></svg>',
  shieldCheck: '<svg class="ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M8 1.8l5 2v4.1c0 3.3-2.1 5.6-5 6.5-2.9-.9-5-3.2-5-6.5V3.8l5-2z"/><path d="M5.6 8.2l1.7 1.7 3.2-3.4"/></svg>',
  clean: '<svg class="ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2.5 4h11M4.5 8h7M6.5 12h3"/></svg>',
  download: '<svg class="ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M8 2.5v8M4.8 7.3L8 10.5l3.2-3.2M2.5 11.5v1.2a1 1 0 001 1h9a1 1 0 001-1v-1.2"/></svg>',
  power: '<svg class="ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" aria-hidden="true"><path d="M8 2.2v4.6M4.9 4a5.2 5.2 0 106.2 0"/></svg>',
};

function setBtnLabel(btn, text) {
  if (!btn) return;
  const lbl = btn.querySelector('.btn-label');
  if (lbl) lbl.textContent = text;
  else btn.textContent = text;
}

const state = {
  os: null,
  config: null,
  secrets: null,
  appState: null,
  profiles: [],
  running: {},
  knownFolders: [],
  backupSessions: [],
  backupSelected: new Set(),
  backupOpen: new Set(),
  backupFilterApp: '',
  backupShowNoise: false,
  restoreSource: 'local',
  localArchives: [],
  remoteArchives: [],
  currentArchive: null,
  archiveSessions: [],
  restoreSelected: new Set(),
  restoreOpen: new Set(),
  restoreFilterApp: '',
  destTargets: {},
  defaultTargets: {},
  conflictChoices: {},
};

const backupSessionByKey = new Map();
const backupDom = createTreeDomIndex();
const restoreDom = createTreeDomIndex();
let currentBackupGroups = [];
let currentRestoreGroups = [];
let prevRunningCount = null;
let procSettleTimer = null;

function createTreeDomIndex() {
  return {
    groupRows: new Map(),
    groupChks: new Map(),
    groupKids: new Map(),
    groupItems: new Map(),
    sessRows: new Map(),
    sessChks: new Map(),
    sessDelBtns: new Map(),
    itemToGroup: new Map(),
  };
}

function resetTreeDomIndex(dom) {
  dom.groupRows.clear();
  dom.groupChks.clear();
  dom.groupKids.clear();
  dom.groupItems.clear();
  dom.sessRows.clear();
  dom.sessChks.clear();
  dom.sessDelBtns.clear();
  dom.itemToGroup.clear();
}

function prefersReducedMotion() {
  return !!(window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches);
}

function rafDebounce(fn) {
  let rafId = 0;
  return () => {
    if (rafId) cancelAnimationFrame(rafId);
    rafId = requestAnimationFrame(() => {
      rafId = 0;
      fn();
    });
  };
}

async function api(url, opts = {}) {
  const headers = Object.assign({ 'X-SB-Token': token }, opts.headers || {});
  if (opts.body && typeof opts.body !== 'string') {
    headers['Content-Type'] = 'application/json';
    opts.body = JSON.stringify(opts.body);
  }
  const res = await fetch(url, Object.assign({}, opts, { headers }));
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    const err = data.error || { summary: res.statusText };
    const msg = err.hint ? `${err.summary}\n\n${err.hint}` : err.summary;
    const e = new Error(msg);
    e.friendly = err;
    throw e;
  }
  return data;
}

function fmtSize(n) {
  if (!n) return '0 B';
  if (n >= 1 << 30) return (n / (1 << 30)).toFixed(1) + ' GB';
  if (n >= 1 << 20) return (n / (1 << 20)).toFixed(1) + ' MB';
  if (n >= 1 << 10) return Math.round(n >> 10) + ' KB';
  return n + ' B';
}

function fmtDate(s) {
  if (!s) return '';
  return new Date(s).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });
}

function appPretty(p) {
  return ({
    'claude-desktop': 'Claude Desktop',
    'claude-code': 'Claude Code',
    'antigravity': 'Antigravity',
    'antigravity-ide': 'Antigravity IDE',
    'antigravity-cli': 'Antigravity CLI',
  })[p] || p;
}

// Abstract app marks (not vendor logos): a chat bubble for Claude apps, an orbit for Antigravity.
const APP_MARK = {
  claude: '<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2.5 3.5h11v7.2H7.6L4.5 13.2v-2.5h-2z"/></svg>',
  ag: '<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" aria-hidden="true"><circle cx="8" cy="8" r="1.9"/><ellipse cx="8" cy="8" rx="6.2" ry="2.7" transform="rotate(-32 8 8)"/></svg>',
};

// Group header content: tinted app tag, then the project name as the row's heading.
function groupTitleHTML(profile, label) {
  const app = appPretty(profile);
  const project = label.startsWith(app + ' · ') ? label.slice(app.length + 3) : label;
  const cls = appClass(profile);
  return `<span class="app-tag ${cls}">${APP_MARK[cls === 'app-claude' ? 'claude' : 'ag']}${esc(app)}</span><span class="proj-name" title="${esc(project)}">${esc(project)}</span>`;
}

// File name only; the full path stays available on hover.
function pathCell(p) {
  const name = String(p || '').split(/[\\/]/).pop();
  return `<code class="path-tail" title="${esc(p)}">${esc(name)}</code>`;
}

const EMPTY_ART = `<svg class="empty-art" viewBox="0 0 132 72" fill="none" aria-hidden="true">
  <path d="M4 60h28M100 60h28" stroke="var(--border-strong)" stroke-width="2" stroke-linecap="round"/>
  <path d="M8 66h20M104 66h20" stroke="var(--border)" stroke-width="2" stroke-linecap="round"/>
  <path d="M30 60C42 24 90 24 102 60" stroke="var(--accent-border)" stroke-width="2" stroke-dasharray="3 6" stroke-linecap="round"/>
  <circle cx="30" cy="60" r="3.5" fill="var(--surface)" stroke="var(--muted)" stroke-width="1.5"/>
  <circle cx="102" cy="60" r="3.5" fill="var(--surface)" stroke="var(--muted)" stroke-width="1.5"/>
</svg>`;

function appClass(p) {
  return p && p.startsWith('claude') ? 'app-claude' : 'app-ag';
}

function esc(s) {
  return String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
}

function renderEmptyState(icon, title, hint, actionHtml = '') {
  return `<div class="empty-state">
    <div class="empty-figure">${EMPTY_ART}${icon}</div>
    <div class="empty-title">${esc(title)}</div>
    <div class="empty-hint">${hint}</div>
    ${actionHtml}
  </div>`;
}

function notify(msg, kind = 'ok') {
  const region = document.getElementById('toastRegion');
  const el = document.createElement('div');
  const tagCls = kind === 'ok' ? 'tag-ok' : (kind === 'warn' ? 'tag-warn' : 'tag-err');
  const tagTxt = kind === 'ok' ? 'OK' : (kind === 'warn' ? 'Wait' : 'Error');
  el.className = `toast toast-${kind}`;
  el.innerHTML = `<span class="tag ${tagCls}">${tagTxt}</span><span>${esc(msg)}</span>`;
  region.appendChild(el);
  const removeNow = () => { if (el.isConnected) el.remove(); };
  setTimeout(() => {
    if (!el.isConnected) return;
    if (prefersReducedMotion()) {
      removeNow();
      return;
    }
    el.classList.add('toast-leaving');
    el.addEventListener('animationend', removeNow, { once: true });
    setTimeout(removeNow, 220);
  }, 4600);
}

// ---- Navigation & Theme

document.querySelectorAll('.nav-item').forEach(btn => {
  btn.addEventListener('click', () => switchView(btn.dataset.view));
});

function switchView(name) {
  document.querySelectorAll('.nav-item').forEach(b => {
    const active = b.dataset.view === name;
    b.classList.toggle('active', active);
    if (active) b.setAttribute('aria-current', 'page');
    else b.removeAttribute('aria-current');
  });
  document.querySelectorAll('.view').forEach(v => v.classList.toggle('active', v.id === 'view-' + name));
  if (name === 'restore') loadArchives();
  if (name === 'remote') loadRemoteList();
  if (name === 'history') loadHistory();
  if (name === 'settings') renderSettings();
}

const THEMES = [
  { id: 'dark', name: 'Slate Dark', desc: 'Cool slate & teal', swatches: ['#0f1216', '#161a20', '#0f766e'] },
  { id: 'light', name: 'Daylight', desc: 'Clean crisp paper', swatches: ['#f3f5f8', '#ffffff', '#0f766e'] },
  { id: 'editorial', name: 'Warm Editorial', desc: 'Cream paper, vermilion & serif', swatches: ['#f6f1e7', '#fdfaf4', '#b84323'] },
  { id: 'midnight', name: 'Midnight Brass', desc: 'Obsidian & burnished brass', swatches: ['#0b0a10', '#14121b', '#c98a1f'] },
  { id: 'moss', name: 'Nordic Moss', desc: 'Deep pine & eucalyptus', swatches: ['#0e1613', '#15201c', '#237a57'] },
];

function setThemePopoverOpen(open) {
  const btn = document.getElementById('themeBtn');
  const pop = document.getElementById('themePopover');
  if (!btn || !pop) return;
  if (open) setProcPopoverOpen(false);
  pop.classList.toggle('hidden', !open);
  btn.setAttribute('aria-expanded', open ? 'true' : 'false');
}

function renderThemePopover(activeId) {
  const pop = document.getElementById('themePopover');
  if (!pop) return;
  pop.innerHTML = THEMES.map(t => {
    const active = t.id === activeId;
    return `<button class="theme-opt${active ? ' active' : ''}" type="button" role="menuitemradio" aria-checked="${active ? 'true' : 'false'}" data-theme-id="${esc(t.id)}">
      <span class="theme-swatch" aria-hidden="true">${t.swatches.map(c => `<span style="background:${c}"></span>`).join('')}</span>
      <span class="theme-opt-meta">
        <span class="theme-opt-name">${esc(t.name)}</span>
        <span class="theme-opt-desc">${esc(t.desc)}</span>
      </span>
      <span class="theme-opt-check" aria-hidden="true">${ICO.ok}</span>
    </button>`;
  }).join('');
}

function applyTheme(theme) {
  const def = THEMES.find(t => t.id === theme) || THEMES[0];
  document.body.setAttribute('data-theme', def.id);
  const lbl = document.getElementById('themeBtnLabel');
  if (lbl) lbl.textContent = def.name;
  renderThemePopover(def.id);
  try { localStorage.setItem('sb-theme', def.id); } catch {}
}

try {
  const savedTheme = localStorage.getItem('sb-theme');
  applyTheme(savedTheme || 'dark');
} catch {
  applyTheme('dark');
}

document.getElementById('themeBtn').addEventListener('click', e => {
  e.stopPropagation();
  const pop = document.getElementById('themePopover');
  if (!pop) return;
  setThemePopoverOpen(pop.classList.contains('hidden'));
});

document.getElementById('themePopover')?.addEventListener('click', e => {
  const opt = e.target.closest('.theme-opt[data-theme-id]');
  if (!opt) return;
  applyTheme(opt.dataset.themeId);
  setThemePopoverOpen(false);
});

document.getElementById('switchTuiBtn').addEventListener('click', () => {
  showModal('Switch to Terminal UI', '<p>Open the Bubble Tea Terminal UI in your terminal window?</p>', [
    { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
    { label: 'Switch Once', cls: 'btn-secondary', onClick: () => doSwitchTUI(false) },
    { label: 'Switch & Set Default', cls: 'btn-primary', onClick: () => doSwitchTUI(true) },
  ]);
});

async function doSwitchTUI(persist) {
  await api('/api/ui/switch-tui', { method: 'POST', body: { persist } }).catch(() => {});
  showModal('Switching to Terminal UI', '<p>SessionBridge is opening the Bubble Tea Terminal UI in your terminal. You may close this window.</p>', []);
}

async function bootstrap() {
  const data = await api('/api/bootstrap');
  state.os = data.os;
  state.config = data.config;
  state.secrets = data.secrets;
  state.appState = data.state;
  state.profiles = data.profiles || [];
  state.running = data.running || {};
  state.knownFolders = data.known_folders || [];

  const osTxt = document.getElementById('osBadgeText');
  if (osTxt) osTxt.textContent = `${data.os.pretty_label} · ${data.os.host}`;
  renderProcBadge();
  populateBackupControls();
  renderRemoteForm();
  renderSettings();
  const buildEl = document.getElementById('buildLabel');
  if (buildEl) buildEl.textContent = data.build || '';
  const startView = new URLSearchParams(location.search).get('view');
  if (startView && document.getElementById('view-' + startView)) switchView(startView);
  if (Array.isArray(data.sessions)) {
    applyBackupSessions(data.sessions);
  } else {
    await loadBackupSessions();
  }
  renderHome();
  loadSyncStatus();
  loadAutoSyncStatus();
  loadHomeAuto();
  checkForUpdatesQuiet();
  setInterval(pollProcesses, 2500);
}

async function checkForUpdatesQuiet() {
  try {
    const { status: st } = await api('/api/update/check', { method: 'POST' });
    const updBtn = document.getElementById('updateBtn');
    if (updBtn) {
      updBtn.classList.toggle('hidden', !(st && st.available && !st.blocked));
    }
  } catch {}
}

async function pollProcesses() {
  if (document.hidden) return;
  try {
    const res = await api('/api/processes');
    state.running = res.running || {};
    renderProcBadge();
    if (!document.getElementById('restoreStepPlan').classList.contains('hidden')) {
      const hasBlocked = document.getElementById('preflightCard').dataset.blocked === 'true';
      if (hasBlocked && Object.keys(state.running).length === 0) {
        runPreflightAndPlan();
      }
    }
  } catch {}
}

document.addEventListener('visibilitychange', () => {
  if (!document.hidden) pollProcesses();
});

function setProcPopoverOpen(open) {
  const badge = document.getElementById('procBadge');
  const pop = document.getElementById('procPopover');
  if (!badge || !pop) return;
  if (open) setThemePopoverOpen(false);
  pop.classList.toggle('hidden', !open);
  badge.setAttribute('aria-expanded', open ? 'true' : 'false');
}

function renderProcBadge() {
  const badge = document.getElementById('procBadge');
  const txt = document.getElementById('procBadgeText');
  const pop = document.getElementById('procPopover');
  const keys = Object.keys(state.running);
  badge.dataset.count = String(keys.length);
  if (keys.length === 0) {
    badge.className = 'status-chip status-ok';
    txt.textContent = 'All apps closed';
    badge.title = 'All supported AI apps are closed';
    if (prevRunningCount !== null && prevRunningCount > 0 && !prefersReducedMotion()) {
      badge.classList.add('status-settled');
      clearTimeout(procSettleTimer);
      procSettleTimer = setTimeout(() => badge.classList.remove('status-settled'), 700);
    }
  } else {
    clearTimeout(procSettleTimer);
    badge.className = 'status-chip status-warn';
    txt.textContent = keys.length === 1 ? `${appPretty(keys[0])} open` : `${keys.length} apps open`;
    badge.title = 'Open: ' + keys.map(appPretty).join(', ');
  }
  if (pop) {
    if (keys.length === 0) {
      pop.innerHTML = `
        <div class="proc-pop-head proc-pop-ok">
          <span class="status-dot" aria-hidden="true"></span>
          <strong>All supported AI apps are closed</strong>
        </div>
        <p class="proc-pop-note">Safe to restore chats without file locks.</p>`;
    } else {
      pop.innerHTML = `
        <div class="proc-pop-head">
          <strong>Running apps (${keys.length})</strong>
        </div>
        <ul class="proc-pop-list">
          ${keys.map(k => `<li><span class="tool-dot ${appClass(k)}" aria-hidden="true"></span><span>${esc(appPretty(k))}</span></li>`).join('')}
        </ul>
        <p class="proc-pop-note">Close these apps before restoring so their databases aren't locked.</p>`;
    }
  }
  prevRunningCount = keys.length;
  renderRestoreKillBar();
}

function isKillTargetRunning(profileName, runningMap = state.running) {
  if (!runningMap) return false;
  if (profileName === 'antigravity') {
    return ['antigravity', 'antigravity-ide', 'antigravity-cli'].some(k => (runningMap[k] || []).length > 0);
  }
  return (runningMap[profileName] || []).length > 0;
}

function killTargetLabel(profileName) {
  if (profileName === 'claude-code') return 'Claude Code';
  if (profileName === 'antigravity') return 'Antigravity';
  return appPretty(profileName);
}

function resetKillButtonState(btn, running) {
  if (!btn) return;
  if (btn._armTimer) {
    clearTimeout(btn._armTimer);
    btn._armTimer = 0;
  }
  const profileName = btn.dataset.killProfile;
  const label = killTargetLabel(profileName);
  const isBarBtn = btn.closest('.restore-kill-bar') !== null;
  delete btn.dataset.armed;
  btn.classList.remove('btn-danger', 'is-armed', 'is-busy');
  if (running) {
    btn.disabled = false;
    if (isBarBtn) {
      btn.classList.remove('is-closed');
      btn.classList.add('is-running');
    } else {
      btn.classList.add('btn-danger-ghost');
    }
    setBtnLabel(btn, `Force Kill ${label}`);
    btn.title = `Force close ${label}`;
  } else {
    btn.disabled = true;
    if (isBarBtn) {
      btn.classList.remove('is-running');
      btn.classList.add('is-closed');
      setBtnLabel(btn, `${label} closed`);
    } else {
      setBtnLabel(btn, `${label} closed`);
    }
    btn.title = `${label} is not running`;
  }
}

function renderKillBars() {
  document.querySelectorAll('.restore-kill-bar .kill-app-btn').forEach(btn => {
    if (btn.classList.contains('is-busy') || btn.dataset.armed === '1') return;
    resetKillButtonState(btn, isKillTargetRunning(btn.dataset.killProfile));
  });
}

function renderRestoreKillBar() {
  renderKillBars();
}

async function handleForceKillClick(btn) {
  if (!btn || btn.disabled) return;
  const profileName = btn.dataset.killProfile;
  const label = killTargetLabel(profileName);

  if (btn.dataset.armed !== '1') {
    btn.dataset.armed = '1';
    btn.classList.remove('btn-danger-ghost', 'is-running', 'is-closed');
    btn.classList.add('btn-danger', 'is-armed');
    setBtnLabel(btn, `Confirm Kill ${label}`);
    btn.title = `Click again to force close ${label}`;
    clearTimeout(btn._armTimer);
    btn._armTimer = setTimeout(() => {
      resetKillButtonState(btn, isKillTargetRunning(profileName));
    }, 4000);
    return;
  }

  clearTimeout(btn._armTimer);
  btn._armTimer = 0;
  delete btn.dataset.armed;
  btn.disabled = true;
  btn.classList.remove('is-armed');
  btn.classList.add('is-busy');
  setBtnLabel(btn, 'Closing…');

  try {
    const res = await api('/api/processes/kill', { method: 'POST', body: { profile: profileName } });
    state.running = res.running || {};
    const stillRunning = isKillTargetRunning(profileName);
    resetKillButtonState(btn, stillRunning);
    renderProcBadge();
    if (res.killed > 0 && !stillRunning) {
      notify(`Closed ${label} (${res.killed} ${res.killed === 1 ? 'process' : 'processes'}).`, 'ok');
    } else if (res.killed > 0) {
      notify(`Sent stop signal to ${label}, waiting for background worker to exit…`, 'warn');
    } else {
      notify(`${label} is already closed.`, 'ok');
    }
    const stepPlan = document.getElementById('restoreStepPlan');
    if (stepPlan && !stepPlan.classList.contains('hidden')) {
      runPreflightAndPlan();
    }
  } catch (err) {
    resetKillButtonState(btn, isKillTargetRunning(profileName));
    notify(err.message, 'err');
  }
}

document.querySelectorAll('.restore-kill-bar').forEach(bar => {
  bar.addEventListener('click', e => {
    const btn = e.target.closest('.kill-app-btn');
    if (btn) handleForceKillClick(btn);
  });
});

document.getElementById('procBadge').addEventListener('click', e => {
  e.stopPropagation();
  const pop = document.getElementById('procPopover');
  if (!pop) return;
  setProcPopoverOpen(pop.classList.contains('hidden'));
});

document.addEventListener('click', e => {
  const wrap = document.getElementById('procBadgeWrap');
  const pop = document.getElementById('procPopover');
  if (wrap && pop && !pop.classList.contains('hidden') && !wrap.contains(e.target)) {
    setProcPopoverOpen(false);
  }
  const tWrap = document.getElementById('themePickerWrap');
  const tPop = document.getElementById('themePopover');
  if (tWrap && tPop && !tPop.classList.contains('hidden') && !tWrap.contains(e.target)) {
    setThemePopoverOpen(false);
  }
});

document.addEventListener('keydown', e => {
  if (e.key !== 'Escape') return;
  const backdrop = document.getElementById('modalBackdrop');
  if (backdrop && !backdrop.classList.contains('hidden')) return;
  const pop = document.getElementById('procPopover');
  if (pop && !pop.classList.contains('hidden')) {
    setProcPopoverOpen(false);
    document.getElementById('procBadge').focus();
  }
  const tPop = document.getElementById('themePopover');
  if (tPop && !tPop.classList.contains('hidden')) {
    setThemePopoverOpen(false);
    document.getElementById('themeBtn').focus();
  }
});

// ---- Accessible Modal (Focus Trap + Restore) & SSE Job Runner

let modalDismissible = true;
let lastModalTrigger = null;

function getModalFocusable() {
  const card = document.getElementById('modalCard');
  if (!card) return [];
  return Array.from(card.querySelectorAll('a[href], button:not([disabled]):not(.hidden), input:not([disabled]):not([type="hidden"]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'))
    .filter(el => !el.closest('.hidden') && el.offsetParent !== null);
}

function showModal(title, html, buttons, opts = {}) {
  const backdrop = document.getElementById('modalBackdrop');
  const wasHidden = backdrop.classList.contains('hidden');
  if (wasHidden && document.activeElement instanceof HTMLElement) {
    lastModalTrigger = document.activeElement;
  }

  document.getElementById('modalTitle').textContent = title;
  document.getElementById('modalBody').innerHTML = html;
  const card = document.getElementById('modalCard');
  card.classList.toggle('modal-danger', !!opts.danger);
  card.classList.toggle('modal-wide', !!opts.wide);
  card.classList.remove('modal-escalate');
  if (opts.escalate && !prefersReducedMotion()) {
    void card.offsetWidth;
    card.classList.add('modal-escalate');
  }

  const foot = document.getElementById('modalFoot');
  foot.innerHTML = '';
  for (const b of buttons) {
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'btn ' + (b.cls || 'btn-secondary');
    btn.textContent = b.label;
    if (b.id) btn.id = b.id;
    if (b.disabled) btn.disabled = true;
    btn.onclick = b.onClick;
    foot.appendChild(btn);
  }
  modalDismissible = buttons.length > 0;
  document.getElementById('modalCloseBtn').classList.toggle('hidden', !modalDismissible);
  backdrop.classList.remove('hidden');

  let initialTarget = null;
  if (opts.initialFocus) {
    initialTarget = typeof opts.initialFocus === 'string' ? card.querySelector(opts.initialFocus) : opts.initialFocus;
  }
  if (!initialTarget) {
    const bodyFocusable = document.getElementById('modalBody').querySelector('input:not([disabled]), select:not([disabled]), button:not([disabled])');
    initialTarget = bodyFocusable || getModalFocusable()[0] || card;
  }
  if (initialTarget && typeof initialTarget.focus === 'function') {
    initialTarget.focus();
  }
}

function closeModal() {
  const backdrop = document.getElementById('modalBackdrop');
  backdrop.classList.add('hidden');
  const card = document.getElementById('modalCard');
  card.classList.remove('modal-danger', 'modal-escalate', 'modal-wide');
  if (lastModalTrigger && lastModalTrigger.isConnected && typeof lastModalTrigger.focus === 'function') {
    lastModalTrigger.focus();
  }
  lastModalTrigger = null;
}

document.getElementById('modalCloseBtn').addEventListener('click', closeModal);
document.addEventListener('keydown', e => {
  const backdrop = document.getElementById('modalBackdrop');
  if (backdrop.classList.contains('hidden')) return;
  if (e.key === 'Escape' && modalDismissible) {
    closeModal();
    return;
  }
  if (e.key === 'Tab') {
    const focusables = getModalFocusable();
    if (!focusables.length) {
      e.preventDefault();
      document.getElementById('modalCard').focus();
      return;
    }
    const first = focusables[0];
    const last = focusables[focusables.length - 1];
    if (e.shiftKey && (document.activeElement === first || !document.getElementById('modalCard').contains(document.activeElement))) {
      e.preventDefault();
      last.focus();
    } else if (!e.shiftKey && document.activeElement === last) {
      e.preventDefault();
      first.focus();
    }
  }
});

function runJobModal(title, endpoint, payload, onSuccess) {
  showModal(title, `
    <div id="jobStage" class="muted">Starting…</div>
    <div class="progress-track"><div id="jobBar" class="progress-fill is-active"></div></div>
    <div id="jobDetail" class="muted mono num"></div>
  `, []);

  api(endpoint, { method: 'POST', body: payload }).then(({ job_id }) => {
    const es = new EventSource(`/api/jobs/${encodeURIComponent(job_id)}/events`);
    es.onmessage = ev => {
      const snap = JSON.parse(ev.data);
      const p = snap.progress || {};
      const stageEl = document.getElementById('jobStage');
      const barEl = document.getElementById('jobBar');
      const detEl = document.getElementById('jobDetail');
      if (stageEl) stageEl.textContent = p.stage ? `${p.stage}${p.label ? ' · ' + p.label : ''}` : 'Working…';
      if (barEl) {
        let pct = 35;
        if (p.bytes_total > 0) pct = Math.min(100, Math.round((p.bytes_done * 100) / p.bytes_total));
        else if (p.total > 0) pct = Math.min(100, Math.round((p.index * 100) / p.total));
        barEl.style.width = pct + '%';
      }
      if (detEl && p.bytes_total > 0) {
        detEl.textContent = `${fmtSize(p.bytes_done)} / ${fmtSize(p.bytes_total)}`;
      } else if (detEl && p.total > 0) {
        detEl.textContent = `${p.index} / ${p.total}`;
      }
      if (snap.done) {
        es.close();
        if (barEl) barEl.classList.remove('is-active');
        if (snap.error) {
          showModal('Operation Failed', `
            <div class="danger-banner">${ICO.danger}<div>${esc(snap.error.summary)}</div></div>
            ${snap.error.hint ? `<p class="muted">${esc(snap.error.hint)}</p>` : ''}
          `, [{ label: 'Close', cls: 'btn-primary', onClick: closeModal }]);
          return;
        }
        onSuccess(snap.result);
      }
    };
    es.onerror = () => {
      es.close();
      const barEl = document.getElementById('jobBar');
      if (barEl) barEl.classList.remove('is-active');
      showModal('Connection Interrupted', `
        <div class="danger-banner">${ICO.danger}<div>Lost progress stream for background job. Check History &amp; Undo to verify status.</div></div>
      `, [{ label: 'Close', cls: 'btn-primary', onClick: closeModal }]);
    };
  }).catch(err => {
    showModal('Error', `<div class="danger-banner">${ICO.danger}<div>${esc(err.message)}</div></div>`, [{ label: 'Close', cls: 'btn-primary', onClick: closeModal }]);
  });
}

// ---- Folder Picker (Native OS dialog + built-in fallback)

async function pickFolder(initial, onSelect) {
  try {
    const res = await api('/api/fs/pick', { method: 'POST', body: { title: 'Select Folder', initial: initial || '' } });
    if (!res.unavailable) {
      if (!res.cancelled && res.path) onSelect(res.path);
      return;
    }
  } catch {}
  openBuiltinBrowser(initial || '', onSelect);
}

async function openBuiltinBrowser(startDir, onSelect) {
  let cur = startDir || '';
  async function load(path) {
    let res;
    try {
      res = await api('/api/fs/browse?path=' + encodeURIComponent(path));
    } catch {
      res = await api('/api/fs/browse?path=');
    }
    cur = res.current;
    const rows = (res.entries || []).map(e =>
      `<div class="dir-row" tabindex="0" data-path="${esc(e.path)}">
        <span class="dir-row-name">${ICO.folder}<span>${esc(e.name)}</span></span>
        <span class="muted">${esc(e.tag || '')}</span>
      </div>`
    ).join('') || '<div class="dir-row muted">No subfolders</div>';

    showModal('Choose Folder', `
      <div class="input-group fb-bar">
        <button id="fbUpBtn" class="btn btn-ghost" type="button">${ICO.arrowUp}<span>Up</span></button>
        <input id="fbPathInput" type="text" value="${esc(cur)}" aria-label="Folder path">
        <button id="fbGoBtn" class="btn btn-secondary" type="button">Open</button>
      </div>
      <div class="dir-list">${rows}</div>
    `, [
      { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
      { label: 'Use Folder', cls: 'btn-primary', onClick: () => {
        const chosen = document.getElementById('fbPathInput').value.trim();
        closeModal();
        if (chosen) onSelect(chosen);
      } },
    ], { initialFocus: '#fbPathInput' });

    document.querySelectorAll('.dir-row[data-path]').forEach(el => {
      el.ondblclick = () => load(el.dataset.path);
      el.onclick = () => { document.getElementById('fbPathInput').value = el.dataset.path; };
      el.onkeydown = e => { if (e.key === 'Enter') load(el.dataset.path); };
    });
    document.getElementById('fbGoBtn').onclick = () => load(document.getElementById('fbPathInput').value.trim());
    document.getElementById('fbUpBtn').onclick = () => {
      if (!cur) return;
      const sep = cur.includes('\\') ? '\\' : '/';
      const parts = cur.replace(/[\\/]+$/, '').split(/[\\/]/);
      parts.pop();
      load(parts.join(sep) || sep);
    };
  }
  await load(cur);
}

// ---- DOUBLE-WARNING DELETE SESSION FLOW (Single + Batch)

function summarizeSessionSelection(sessions) {
  const toolCounts = new Map();
  const pathSet = new Set();
  let totalBytes = 0;
  let totalMsgs = 0;
  let knownMsgSessions = 0;

  for (const s of sessions) {
    toolCounts.set(s.Profile, (toolCounts.get(s.Profile) || 0) + 1);
    const p = s.PrimaryPath || s.ProjectPath;
    if (p) pathSet.add(p);
    totalBytes += s.Size || 0;
    if (s.MessageCount > 0) {
      totalMsgs += s.MessageCount;
      knownMsgSessions += 1;
    }
  }
  return {
    toolCounts,
    paths: Array.from(pathSet),
    totalBytes,
    totalMsgs,
    knownMsgSessions,
  };
}

function promptDeleteStep1(input) {
  const sessions = Array.isArray(input) ? input : [input];
  if (!sessions.length) return;

  const isBatch = sessions.length > 1;
  const sum = summarizeSessionSelection(sessions);
  const osLabel = state.os ? `${state.os.pretty_label} (${state.os.host})` : 'Local system';
  const toolPills = Array.from(sum.toolCounts.entries())
    .map(([prof, cnt]) => `<span class="tool-pill ${appClass(prof)}">${esc(appPretty(prof))}${isBatch ? ` (${cnt})` : ''}</span>`)
    .join(' ');

  const title = isBatch
    ? `Delete ${sessions.length} Sessions — Warning 1 of 2`
    : 'Delete Session — Warning 1 of 2';

  let dossierRows = '';
  if (!isBatch) {
    const s = sessions[0];
    const pathVal = s.PrimaryPath || s.ProjectPath || '—';
    const msgs = s.MessageCount ? `${s.MessageCount} messages` : 'Unknown message count';
    dossierRows = `
      <tr><th>Session Title</th><td><strong>${esc(s.Title)}</strong></td></tr>
      <tr><th>Target Tool</th><td>${toolPills}</td></tr>
      <tr><th>Source OS / Path</th><td>${esc(osLabel)}<div class="mono">${esc(pathVal)}</div></td></tr>
      <tr><th>Messages &amp; Size</th><td>${esc(msgs)} · ${fmtSize(s.Size)}</td></tr>
    `;
  } else {
    const itemsHtml = sessions.map(s =>
      `<li><span><strong>${esc(s.Title)}</strong> <span class="${appClass(s.Profile)}">(${esc(appPretty(s.Profile))})</span></span><span class="mono muted">${fmtSize(s.Size)}</span></li>`
    ).join('');
    const pathsHtml = sum.paths.length
      ? sum.paths.slice(0, 6).map(p => `<div class="mono">${esc(p)}</div>`).join('') + (sum.paths.length > 6 ? `<div class="muted">+ ${sum.paths.length - 6} more path(s)</div>` : '')
      : '<div>—</div>';
    const msgSummary = sum.knownMsgSessions > 0 ? `${sum.totalMsgs} known messages` : 'Message counts unavailable';
    dossierRows = `
      <tr><th>Sessions (${sessions.length})</th><td><ul class="dossier-list">${itemsHtml}</ul></td></tr>
      <tr><th>Target Tools</th><td>${toolPills}</td></tr>
      <tr><th>Source OS / Paths</th><td>${esc(osLabel)}${pathsHtml}</td></tr>
      <tr><th>Messages &amp; Size</th><td>${esc(msgSummary)} · ${fmtSize(sum.totalBytes)} total</td></tr>
    `;
  }

  const warnText = isBatch
    ? `You are about to permanently remove <strong>${sessions.length} sessions</strong> from local storage across ${sum.toolCounts.size} tool profile(s).`
    : `You are about to permanently remove this session from <strong>${esc(appPretty(sessions[0].Profile))}</strong> local storage.`;

  showModal(title, `
    <div class="warn-banner">${ICO.warn}<div>${warnText}</div></div>
    <table class="meta-table"><tbody>${dossierRows}</tbody></table>
  `, [
    { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
    { label: 'Continue to Final Warning', cls: 'btn-danger', onClick: () => promptDeleteStep2(sessions) },
  ]);
}

function promptDeleteStep2(input) {
  const sessions = Array.isArray(input) ? input : [input];
  const isBatch = sessions.length > 1;
  const sum = summarizeSessionSelection(sessions);
  const toolsList = Array.from(sum.toolCounts.keys()).map(appPretty).join(', ');

  const title = isBatch
    ? `Confirm Permanent Deletion (${sessions.length} Sessions) — Warning 2 of 2`
    : 'Confirm Permanent Deletion — Warning 2 of 2';

  const summaryPara = isBatch
    ? `Deleting <strong>${sessions.length} sessions</strong> across <strong>${esc(toolsList)}</strong> (${fmtSize(sum.totalBytes)} total).`
    : `Deleting <strong>${esc(sessions[0].Title)}</strong> (${esc(appPretty(sessions[0].Profile))} · ${fmtSize(sessions[0].Size)}).`;

  showModal(title, `
    <div class="danger-banner">${ICO.danger}<div>
      <strong>This action is permanent and irreversible.</strong><br>
      Deleted sessions bypass restore quarantine and are <em>not</em> saved to <code>.sessionbridge-prerestore-*</code>. Unless you have a backup archive, these conversations cannot be recovered.
    </div></div>
    <p>${summaryPara}</p>
    <div class="confirm-phrase-wrap">
      <label class="field-label" for="deleteConfirmInput">Type <code>DELETE</code> exactly to unlock permanent removal:</label>
      <input id="deleteConfirmInput" type="text" autocomplete="off" spellcheck="false" placeholder="DELETE">
    </div>
  `, [
    { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
    { label: 'Delete Permanently', id: 'confirmDeleteFinalBtn', cls: 'btn-danger', disabled: true, onClick: () => executeDeleteSessions(sessions) },
  ], { danger: true, escalate: true, initialFocus: '#deleteConfirmInput' });

  const inp = document.getElementById('deleteConfirmInput');
  const btn = document.getElementById('confirmDeleteFinalBtn');
  const syncArmed = () => {
    const armed = inp.value === 'DELETE';
    btn.disabled = !armed;
    inp.classList.toggle('is-armed', armed);
    btn.classList.toggle('is-armed', armed);
  };
  inp.addEventListener('input', syncArmed);
  inp.addEventListener('keydown', e => {
    if (e.key === 'Enter' && inp.value === 'DELETE') {
      executeDeleteSessions(sessions);
    }
  });
}

async function executeDeleteSessions(sessions) {
  const btn = document.getElementById('confirmDeleteFinalBtn');
  if (btn) {
    btn.disabled = true;
    btn.textContent = 'Deleting…';
  }
  try {
    let msg = '';
    let warnings = [];
    if (sessions.length === 1) {
      const target = sessions[0];
      const res = await api('/api/sessions/delete', {
        method: 'POST',
        body: { key: target.Key, confirm_step: 2, confirm_text: 'DELETE' },
      });
      state.backupSelected.delete(target.Key);
      msg = `Deleted "${res.title}" (${res.files_removed} file(s)${res.db_rows_removed ? ', ' + res.db_rows_removed + ' index row(s)' : ''}).`;
      warnings = res.warnings || [];
    } else {
      const keys = sessions.map(s => s.Key);
      const res = await api('/api/sessions/delete-batch', {
        method: 'POST',
        body: { keys, confirm_step: 2, confirm_text: 'DELETE' },
      });
      for (const k of keys) state.backupSelected.delete(k);
      const deletedCount = (res.deleted && res.deleted.length) || keys.length;
      msg = `Deleted ${deletedCount} session(s) (${res.files_removed} file(s)${res.db_rows_removed ? ', ' + res.db_rows_removed + ' index row(s)' : ''}).`;
      warnings = res.warnings || [];
    }
    closeModal();
    await loadBackupSessions();
    notify(msg, 'ok');
    if (warnings.length) {
      notify('Warnings: ' + warnings.join('; '), 'err');
    }
  } catch (err) {
    const msgLower = (err.message || '').toLowerCase();
    const blockers = [];
    if (msgLower.includes('claude-code')) blockers.push('claude-code');
    if (msgLower.includes('antigravity')) blockers.push('antigravity');
    const buttons = blockers.map(kp => ({
      label: `Force Kill ${killTargetLabel(kp)}`,
      cls: 'btn-danger',
      onClick: async () => {
        try {
          const res = await api('/api/processes/kill', { method: 'POST', body: { profile: kp } });
          state.running = res.running || {};
          renderProcBadge();
          closeModal();
          notify(`Closed ${killTargetLabel(kp)}. You can delete the session now.`, 'ok');
        } catch (kerr) {
          notify(kerr.message, 'err');
        }
      },
    }));
    buttons.push({ label: 'Close', cls: 'btn-primary', onClick: closeModal });
    showModal('Could Not Delete Session', `
      <div class="danger-banner">${ICO.danger}<div>${esc(err.message)}</div></div>
    `, buttons, { danger: true });
  }
}

// ---- BACKUP VIEW

function populateBackupControls() {
  document.getElementById('backupDestInput').value = state.config.dest || '';
  document.getElementById('backupOptional').checked = !!state.config.optional;
  document.getElementById('backupAutoVerify').checked = state.config.auto_verify !== false;
  document.getElementById('backupUploadVPC').checked = !!(state.config.remote && state.config.remote.enabled);

  const recSel = document.getElementById('recentDestsSelect');
  const recents = (state.appState && state.appState.recent_dests) || [];
  recSel.innerHTML = `<option value="">Recent…</option>` + recents.map(d => `<option value="${esc(d)}">${esc(d)}</option>`).join('');
  recSel.onchange = () => { if (recSel.value) document.getElementById('backupDestInput').value = recSel.value; };

  const bar = document.getElementById('backupPresetBar');
  const presets = Object.values((state.config && state.config.presets) || {});
  bar.innerHTML = presets.map(p => `<button class="btn btn-secondary btn-sm" type="button" data-preset="${esc(p.name)}">Run ${esc(p.name)}</button>`).join('');
  bar.querySelectorAll('[data-preset]').forEach(btn => {
    btn.onclick = () => runJobModal(`Running Preset: ${btn.dataset.preset}`, '/api/presets/run', { name: btn.dataset.preset }, showBackupResult);
  });

  renderAppChips('backupAppChips', state.backupFilterApp, val => {
    state.backupFilterApp = val;
    renderBackupTree();
  });
}

function renderAppChips(containerId, active, onChange) {
  const el = document.getElementById(containerId);
  const apps = [
    ['', 'All'],
    ['claude-desktop', 'Claude Desktop'],
    ['claude-code', 'Claude Code'],
    ['antigravity', 'Antigravity'],
    ['antigravity-ide', 'IDE'],
    ['antigravity-cli', 'CLI'],
  ];
  el.innerHTML = apps.map(([k, lbl]) => {
    const isAct = active === k;
    return `<button class="seg-btn ${isAct ? 'active' : ''}" type="button" role="tab" aria-selected="${isAct}" data-app="${k}">${lbl}</button>`;
  }).join('');
  el.querySelectorAll('.seg-btn').forEach(c => {
    c.onclick = () => {
      renderAppChips(containerId, c.dataset.app, onChange);
      onChange(c.dataset.app);
    };
  });
}

function attachSearchHaystacks(sessions) {
  for (const s of sessions) {
    const label = `${appPretty(s.Profile)} · ${s.Project}`;
    s._groupLabel = label;
    s._searchHaystack = `${s.Title || ''}\n${label}\n${s.ProjectPath || ''}`.toLowerCase();
    s._updatedMs = s.Updated ? new Date(s.Updated).getTime() : 0;
  }
}

function applyBackupSessions(sessions) {
  state.backupSessions = sessions || [];
  attachSearchHaystacks(state.backupSessions);

  backupSessionByKey.clear();
  for (const s of state.backupSessions) backupSessionByKey.set(s.Key, s);
  for (const k of Array.from(state.backupSelected)) {
    if (!backupSessionByKey.has(k)) state.backupSelected.delete(k);
  }

  if (state.backupOpen.size === 0 && state.backupSessions.length > 0) {
    state.backupOpen.add(state.backupSessions[0]._groupLabel);
  }
  renderBackupTree();
}

async function loadBackupSessions() {
  const res = await api('/api/sessions');
  applyBackupSessions(res.sessions || []);
}

function groupSessions(sessions, appFilter, textFilter, sortMode) {
  const q = (textFilter || '').trim().toLowerCase();
  const map = new Map();
  for (const s of sessions) {
    if (appFilter && s.Profile !== appFilter) continue;
    const label = s._groupLabel || `${appPretty(s.Profile)} · ${s.Project}`;
    if (q) {
      const hay = s._searchHaystack || `${s.Title}\n${label}`.toLowerCase();
      if (!hay.includes(q)) continue;
    }
    if (!map.has(label)) map.set(label, { label, profile: s.Profile, items: [], latest: 0, size: 0 });
    const g = map.get(label);
    g.items.push(s);
    g.size += s.Size || 0;
    const t = s._updatedMs || new Date(s.Updated).getTime();
    if (t > g.latest) g.latest = t;
  }
  const groups = Array.from(map.values());
  for (const g of groups) {
    if (sortMode === 'largest') g.items.sort((a, b) => (b.Size || 0) - (a.Size || 0));
    else if (sortMode === 'name') g.items.sort((a, b) => a.Title.localeCompare(b.Title));
    else g.items.sort((a, b) => (b._updatedMs || 0) - (a._updatedMs || 0));
  }
  if (sortMode === 'largest') groups.sort((a, b) => b.size - a.size);
  else if (sortMode === 'name') groups.sort((a, b) => a.label.localeCompare(b.label));
  else groups.sort((a, b) => b.latest - a.latest);
  return groups;
}

function buildSessionRowElement(it, selectedSet, dom, withDelete) {
  const isSel = selectedSet.has(it.Key);
  const row = document.createElement('div');
  row.className = `sess-row${withDelete ? '' : ' sess-row-readonly'}${isSel ? ' selected' : ''}`;
  row.dataset.k = it.Key;

  const mainLbl = document.createElement('label');
  mainLbl.className = 'sess-main';
  const chk = document.createElement('input');
  chk.type = 'checkbox';
  chk.className = withDelete ? 'sess-chk' : 'r-sess-chk';
  chk.dataset.k = it.Key;
  chk.checked = isSel;

  const titleSpan = document.createElement('span');
  titleSpan.className = 'sess-title';
  titleSpan.textContent = `${it.Title}${it.Format === 'pb' ? ' (.pb)' : ''}`;
  mainLbl.append(chk, titleSpan);
  if (withDelete && it.NoiseReason) {
    const nTag = document.createElement('span');
    nTag.className = 'tag tag-noise';
    nTag.textContent = noiseLabel(it.NoiseReason);
    mainLbl.append(nTag);
  }

  const meta = document.createElement('div');
  meta.className = 'sess-meta';
  if (withDelete) {
    const vpsSlot = document.createElement('span');
    applySessionVPSTag(vpsSlot, it.Key);
    const msgSpan = document.createElement('span');
    msgSpan.className = 'msg-count';
    msgSpan.textContent = it.MessageCount ? `${it.MessageCount} msgs` : '—';
    meta.append(vpsSlot, msgSpan);
  }
  const dateSpan = document.createElement('span');
  dateSpan.textContent = fmtDate(it.Updated);
  const sizeSpan = document.createElement('span');
  sizeSpan.textContent = fmtSize(it.Size);
  meta.append(dateSpan, sizeSpan);

  row.append(mainLbl, meta);

  if (withDelete) {
    const delBtn = document.createElement('button');
    delBtn.type = 'button';
    delBtn.className = `btn-del-row${isSel ? ' is-selected' : ''}`;
    delBtn.dataset.delKey = it.Key;
    delBtn.setAttribute('aria-label', `Delete session ${it.Title}`);
    delBtn.innerHTML = `${ICO.trash}<span>Delete</span>`;
    row.appendChild(delBtn);
    dom.sessDelBtns.set(it.Key, delBtn);
  }

  dom.sessRows.set(it.Key, row);
  dom.sessChks.set(it.Key, chk);
  return row;
}

function mountGroupKidsIfNeeded(gLabel, dom, selectedSet, withDelete) {
  const kidsEl = dom.groupKids.get(gLabel);
  if (!kidsEl || kidsEl.dataset.populated === '1') return;
  const items = dom.groupItems.get(gLabel) || [];
  const frag = document.createDocumentFragment();
  for (const it of items) {
    frag.appendChild(buildSessionRowElement(it, selectedSet, dom, withDelete));
  }
  kidsEl.appendChild(frag);
  kidsEl.dataset.populated = '1';
}

function syncGroupCheckboxInPlace(gLabel, dom, selectedSet) {
  const chk = dom.groupChks.get(gLabel);
  const items = dom.groupItems.get(gLabel) || [];
  if (!chk || !items.length) return;
  let selCount = 0;
  for (const it of items) if (selectedSet.has(it.Key)) selCount += 1;
  chk.checked = selCount === items.length;
  chk.indeterminate = selCount > 0 && selCount < items.length;
}

function syncItemRowInPlace(key, dom, selectedSet) {
  const isSel = selectedSet.has(key);
  const row = dom.sessRows.get(key);
  if (row) row.classList.toggle('selected', isSel);
  const chk = dom.sessChks.get(key);
  if (chk && chk.checked !== isSel) chk.checked = isSel;
  const delBtn = dom.sessDelBtns.get(key);
  if (delBtn) delBtn.classList.toggle('is-selected', isSel);
}

function noiseLabel(reason) {
  return ({
    'empty': 'Empty',
    'sidechain': 'Subagent',
    'temp-workspace': 'Temp folder',
    'probe': 'Probe',
  })[reason] || '';
}

function classifyArchiveSessionNoise(s) {
  if (!s) return '';
  if (s.noise_reason) return s.noise_reason;
  const proj = String(s.project || pathBaseName(s.project_path) || '').trim().toLowerCase();
  const normPath = String(s.project_path || '').trim().replace(/\\/g, '/').replace(/\/+$/, '').toLowerCase();
  if (
    proj === 'observer-sessions' ||
    proj.startsWith('scratch-') ||
    proj === 'tmp' ||
    proj === 'temp' ||
    normPath === '/tmp' ||
    normPath === '/var/tmp' ||
    normPath === '/private/tmp'
  ) {
    return 'temp-workspace';
  }
  const titleNorm = String(s.title || '').trim().toLowerCase().replace(/[.!?]+$/, '');
  if (
    titleNorm === 'reply with exactly ok' ||
    titleNorm === 'read readme.md and reply with its first line only' ||
    titleNorm === 'say ok' ||
    titleNorm === 'respond with ok' ||
    titleNorm === 'ping'
  ) {
    return 'probe';
  }
  const rawTitle = String(s.title || '').trim();
  if (!rawTitle || rawTitle.startsWith('(untitled ')) {
    return 'empty';
  }
  return '';
}

function renderBackupTree() {
  const wrap = document.getElementById('backupTreeWrap');
  const whole = document.getElementById('backupWholeProfiles').checked;
  const skipNoiseEl = document.getElementById('backupSkipNoise');
  const skipNoise = skipNoiseEl ? skipNoiseEl.checked : true;
  const noiseToggleBtn = document.getElementById('backupNoiseToggleBtn');
  resetTreeDomIndex(backupDom);

  if (whole) {
    if (noiseToggleBtn) noiseToggleBtn.classList.add('hidden');
    currentBackupGroups = [];
    wrap.innerHTML = state.profiles.map(p => `<div class="group-row">
      <span class="${appClass(p.name)}">${esc(appPretty(p.name))}</span>
      <span class="group-meta mono">${esc(p.roots.map(r => r.path || '(not detected)').join(' · '))}</span>
    </div>`).join('');
    syncBackupSelectionUI();
    return;
  }

  const noiseTotal = state.backupSessions.filter(s => !!s.NoiseReason).length;
  if (noiseToggleBtn) {
    if (noiseTotal > 0 && skipNoise) {
      noiseToggleBtn.classList.remove('hidden');
      setBtnLabel(noiseToggleBtn, state.backupShowNoise ? `Hide ${noiseTotal} noise` : `Show ${noiseTotal} noise`);
    } else {
      noiseToggleBtn.classList.add('hidden');
    }
  }

  const searchQ = document.getElementById('backupSearch').value;
  const sortMode = document.getElementById('backupSort').value;
  const pool = (skipNoise && !state.backupShowNoise)
    ? state.backupSessions.filter(s => !s.NoiseReason)
    : state.backupSessions;
  const groups = groupSessions(pool, state.backupFilterApp, searchQ, sortMode);
  currentBackupGroups = groups;

  if (!groups.length) {
    if (!state.backupSessions.length) {
      wrap.innerHTML = renderEmptyState(
        ICO.inbox,
        'No local sessions detected',
        'SessionBridge found no conversations in default app folders. Check Paths &amp; Presets to set custom profile overrides.'
      );
    } else {
      wrap.innerHTML = renderEmptyState(
        ICO.inbox,
        'No matching sessions',
        'Adjust your tool filter or clear the search query to see detected conversations.',
        '<button id="clearBackupFiltersBtn" class="btn btn-secondary btn-sm" type="button">Reset Filters</button>'
      );
      const clr = document.getElementById('clearBackupFiltersBtn');
      if (clr) {
        clr.onclick = () => {
          state.backupFilterApp = '';
          document.getElementById('backupSearch').value = '';
          renderAppChips('backupAppChips', '', val => {
            state.backupFilterApp = val;
            renderBackupTree();
          });
          renderBackupTree();
        };
      }
    }
    syncBackupSelectionUI();
    return;
  }

  const frag = document.createDocumentFragment();
  const forceOpen = searchQ.trim() !== '';

  for (const g of groups) {
    const open = state.backupOpen.has(g.label) || forceOpen;
    backupDom.groupItems.set(g.label, g.items);
    for (const it of g.items) backupDom.itemToGroup.set(it.Key, g.label);

    const hdr = document.createElement('div');
    hdr.className = 'group-row';
    hdr.tabIndex = 0;
    hdr.setAttribute('aria-expanded', open ? 'true' : 'false');
    hdr.dataset.g = g.label;

    hdr.innerHTML = `${ICO.chev}`;
    hdr.querySelector('.chev').classList.toggle('open', open);

    const gChk = document.createElement('input');
    gChk.type = 'checkbox';
    gChk.className = 'grp-chk';
    gChk.dataset.g = g.label;
    gChk.setAttribute('aria-label', `Select ${g.label}`);

    const gTitle = document.createElement('span');
    gTitle.className = 'group-title';
    gTitle.innerHTML = groupTitleHTML(g.profile, g.label);

    const gMeta = document.createElement('span');
    gMeta.className = 'group-meta';
    gMeta.textContent = `${g.items.length} ${g.items.length === 1 ? 'session' : 'sessions'} · ${fmtSize(g.size)}`;

    hdr.append(gChk, gTitle, gMeta);

    const kidsEl = document.createElement('div');
    kidsEl.className = `group-kids${open ? '' : ' hidden'}`;
    kidsEl.dataset.g = g.label;
    kidsEl.dataset.populated = '0';

    backupDom.groupRows.set(g.label, hdr);
    backupDom.groupChks.set(g.label, gChk);
    backupDom.groupKids.set(g.label, kidsEl);

    syncGroupCheckboxInPlace(g.label, backupDom, state.backupSelected);
    if (open) mountGroupKidsIfNeeded(g.label, backupDom, state.backupSelected, true);

    frag.append(hdr, kidsEl);
  }

  wrap.replaceChildren(frag);
  syncBackupSelectionUI();
}

function toggleBackupGroup(gLabel) {
  const hdr = backupDom.groupRows.get(gLabel);
  const kidsEl = backupDom.groupKids.get(gLabel);
  if (!hdr || !kidsEl) return;
  const nextOpen = kidsEl.classList.contains('hidden');
  if (nextOpen) {
    state.backupOpen.add(gLabel);
    mountGroupKidsIfNeeded(gLabel, backupDom, state.backupSelected, true);
  } else {
    state.backupOpen.delete(gLabel);
  }
  kidsEl.classList.toggle('hidden', !nextOpen);
  hdr.setAttribute('aria-expanded', nextOpen ? 'true' : 'false');
  const chev = hdr.querySelector('.chev');
  if (chev) chev.classList.toggle('open', nextOpen);
}

// Single delegated listener on #backupTreeWrap (zero DOM teardown on selection/disclosure)
const backupTreeWrapEl = document.getElementById('backupTreeWrap');
backupTreeWrapEl.addEventListener('change', e => {
  const t = e.target;
  if (!(t instanceof HTMLInputElement)) return;
  if (t.classList.contains('sess-chk')) {
    const key = t.dataset.k;
    if (t.checked) state.backupSelected.add(key);
    else state.backupSelected.delete(key);
    syncItemRowInPlace(key, backupDom, state.backupSelected);
    const gLabel = backupDom.itemToGroup.get(key);
    if (gLabel) syncGroupCheckboxInPlace(gLabel, backupDom, state.backupSelected);
    syncBackupSelectionUI();
    return;
  }
  if (t.classList.contains('grp-chk')) {
    const gLabel = t.dataset.g;
    const items = backupDom.groupItems.get(gLabel) || [];
    for (const it of items) {
      if (t.checked) state.backupSelected.add(it.Key);
      else state.backupSelected.delete(it.Key);
      syncItemRowInPlace(it.Key, backupDom, state.backupSelected);
    }
    t.indeterminate = false;
    syncBackupSelectionUI();
  }
});

backupTreeWrapEl.addEventListener('click', e => {
  const target = e.target;
  if (!(target instanceof Element)) return;
  const delBtn = target.closest('.btn-del-row');
  if (delBtn) {
    e.stopPropagation();
    const s = backupSessionByKey.get(delBtn.dataset.delKey);
    if (s) promptDeleteStep1([s]);
    return;
  }
  const groupRow = target.closest('.group-row');
  if (groupRow && groupRow.dataset.g) {
    if (target.closest('input[type="checkbox"]')) return;
    toggleBackupGroup(groupRow.dataset.g);
  }
});

backupTreeWrapEl.addEventListener('keydown', e => {
  const target = e.target;
  if (!(target instanceof Element)) return;
  if (target.classList.contains('group-row') && target.dataset.g) {
    if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault();
      toggleBackupGroup(target.dataset.g);
    }
  }
});

function getSelectedBackupSessions() {
  return state.backupSessions.filter(s => state.backupSelected.has(s.Key));
}

function syncBackupSelectionUI() {
  const whole = document.getElementById('backupWholeProfiles').checked;
  const uploadVPC = document.getElementById('backupUploadVPC').checked;
  const meter = document.getElementById('backupSummaryMeter');
  const delSlot = document.getElementById('deleteSelectedSlot');
  const delBtn = document.getElementById('deleteSelectedBtn');
  const runBtn = document.getElementById('runBackupBtn');
  const selAllBtn = document.getElementById('backupSelectAllBtn');
  const remDir = (state.config && state.config.remote && state.config.remote.enabled && state.config.remote.remote_dir) || '';

  if (whole) {
    meter.innerHTML = `<span class="meter-primary">Whole app profiles selected</span><span class="meter-detail">${uploadVPC && remDir ? `Same-OS only · saves locally + uploads to ${esc(remDir)}` : 'Same-OS backup &amp; restore only'}</span>`;
    delSlot.classList.remove('is-visible');
    delBtn.disabled = true;
    delBtn.tabIndex = -1;
    delBtn.setAttribute('aria-hidden', 'true');
    selAllBtn.disabled = true;
    setBtnLabel(runBtn, uploadVPC ? 'Back Up All & Upload' : 'Back Up All Profiles');
    return;
  }

  selAllBtn.disabled = false;
  let count = 0;
  let bytes = 0;
  const byTool = new Map();
  for (const s of state.backupSessions) {
    if (!state.backupSelected.has(s.Key)) continue;
    count += 1;
    bytes += s.Size || 0;
    byTool.set(s.Profile, (byTool.get(s.Profile) || 0) + 1);
  }

  if (count === 0) {
    meter.innerHTML = '<span class="meter-primary">0 sessions selected</span><span class="meter-detail">Select sessions above to back up or permanently delete</span>';
    setBtnLabel(runBtn, uploadVPC ? 'Back Up & Upload' : 'Create Backup Archive');
  } else {
    const breakdown = Array.from(byTool.entries())
      .map(([prof, n]) => `${n} ${appPretty(prof)}`)
      .join(' · ');
    const destNote = uploadVPC && remDir ? ` · saves locally + uploads to ${remDir}` : '';
    meter.innerHTML = `<span class="meter-primary"><strong>${count}</strong> ${count === 1 ? 'session' : 'sessions'} selected · ${fmtSize(bytes)}</span><span class="meter-breakdown">${esc(breakdown + destNote)}</span>`;
    setBtnLabel(runBtn, uploadVPC ? `Back Up & Upload (${count})` : `Back Up Locally (${count})`);
  }

  const showDel = count >= 1;
  setBtnLabel(delBtn, `Delete Selected (${count})`);
  delSlot.classList.toggle('is-visible', showDel);
  delBtn.disabled = !showDel;
  delBtn.tabIndex = showDel ? 0 : -1;
  delBtn.setAttribute('aria-hidden', showDel ? 'false' : 'true');

  const visibleKeys = currentBackupGroups.flatMap(g => g.items.map(i => i.Key));
  const allVisibleSel = visibleKeys.length > 0 && visibleKeys.every(k => state.backupSelected.has(k));
  setBtnLabel(selAllBtn, allVisibleSel ? 'Deselect All' : 'Select All');
}

document.getElementById('backupWholeProfiles').onchange = renderBackupTree;
document.getElementById('backupSkipNoise').onchange = () => {
  const skip = document.getElementById('backupSkipNoise').checked;
  if (skip) {
    for (const s of state.backupSessions) {
      if (s.NoiseReason) state.backupSelected.delete(s.Key);
    }
  }
  renderBackupTree();
};
document.getElementById('backupNoiseToggleBtn').onclick = () => {
  state.backupShowNoise = !state.backupShowNoise;
  renderBackupTree();
};
document.getElementById('backupUploadVPC').onchange = syncBackupSelectionUI;
document.getElementById('backupSearch').addEventListener('input', rafDebounce(renderBackupTree));
document.getElementById('backupSort').onchange = renderBackupTree;
document.getElementById('backupRescanBtn').onclick = loadBackupSessions;
document.getElementById('browseBackupDestBtn').onclick = () => pickFolder(document.getElementById('backupDestInput').value, p => { document.getElementById('backupDestInput').value = p; });

document.getElementById('backupSelectAllBtn').onclick = () => {
  const skipNoise = document.getElementById('backupSkipNoise').checked;
  const allKeys = currentBackupGroups
    .flatMap(g => g.items)
    .filter(i => !skipNoise || !i.NoiseReason)
    .map(i => i.Key);
  if (!allKeys.length) return;
  const allSelected = allKeys.every(k => state.backupSelected.has(k));
  for (const k of allKeys) {
    if (allSelected) state.backupSelected.delete(k);
    else state.backupSelected.add(k);
    syncItemRowInPlace(k, backupDom, state.backupSelected);
  }
  for (const g of currentBackupGroups) {
    syncGroupCheckboxInPlace(g.label, backupDom, state.backupSelected);
  }
  syncBackupSelectionUI();
};

document.getElementById('deleteSelectedBtn').onclick = () => {
  if (document.getElementById('backupWholeProfiles').checked) return;
  const selected = getSelectedBackupSessions();
  if (!selected.length) return;
  promptDeleteStep1(selected);
};

document.getElementById('runBackupBtn').onclick = () => {
  const whole = document.getElementById('backupWholeProfiles').checked;
  const sessions = whole ? [] : Array.from(state.backupSelected);
  if (!whole && sessions.length === 0) {
    notify('Select at least one session or enable Whole app profiles.', 'err');
    return;
  }
  const payload = {
    sessions,
    dest: document.getElementById('backupDestInput').value.trim(),
    optional: document.getElementById('backupOptional').checked,
    verify: document.getElementById('backupAutoVerify').checked,
    upload: document.getElementById('backupUploadVPC').checked,
  };
  runJobModal('Creating Backup Archive', '/api/backup', payload, showBackupResult);
};

function showBackupResult(sum) {
  loadSyncStatus();
  const vpcBanner = sum.remote_uploaded
    ? `<div class="ok-banner">${ICO.ok}<div><strong>Backed up &amp; uploaded to your server</strong><br><code>${esc(sum.remote_uploaded)}</code></div></div>`
    : '';
  showModal('Backup Complete', `
    ${vpcBanner}
    <div class="summary-strip">
      <div class="stat-pair"><strong>${sum.sessions_count}</strong><span class="muted">sessions</span></div>
      <div class="stat-pair"><strong>${sum.files_count}</strong><span class="muted">files</span></div>
      <div class="stat-pair"><strong>${fmtSize(sum.size_bytes)}</strong><span class="muted">compressed</span></div>
      <div class="stat-pair"><strong>${sum.redacted_count}</strong><span class="muted">secrets redacted</span></div>
    </div>
    <p><strong>Local archive:</strong> <code>${esc(sum.archive_path)}</code></p>
    <p>${sum.verified ? '<span class="tag tag-ok">Checked ✓</span>' : ''}</p>
    <p class="muted num">Completed in ${(sum.elapsed_ms / 1000).toFixed(1)}s</p>
  `, [{ label: 'Done', cls: 'btn-primary', onClick: closeModal }]);
}

// ---- RESTORE VIEW

document.getElementById('srcLocalBtn').onclick = () => { state.restoreSource = 'local'; toggleSourceTabs(); loadArchives(); };
document.getElementById('srcRemoteBtn').onclick = () => { state.restoreSource = 'remote'; toggleSourceTabs(); loadArchives(); };
document.getElementById('refreshArchivesBtn').onclick = () => loadArchives(true);

function toggleSourceTabs() {
  const isLoc = state.restoreSource === 'local';
  const locBtn = document.getElementById('srcLocalBtn');
  const remBtn = document.getElementById('srcRemoteBtn');
  locBtn.classList.toggle('active', isLoc);
  remBtn.classList.toggle('active', !isLoc);
  locBtn.setAttribute('aria-selected', isLoc ? 'true' : 'false');
  remBtn.setAttribute('aria-selected', !isLoc ? 'true' : 'false');
  document.getElementById('archiveSourceLabel').textContent = isLoc ? 'Local backup archives' : 'Backups on your server';
}

const RESTORE_STEP_ORDER = ['restoreStepArchive', 'restoreStepSessions', 'restoreStepDest', 'restoreStepPlan'];

function showRestoreStep(step) {
  const activeIdx = RESTORE_STEP_ORDER.indexOf(step);
  RESTORE_STEP_ORDER.forEach(id => {
    document.getElementById(id).classList.toggle('hidden', id !== step);
  });
  document.querySelectorAll('#restoreStepper .step-item').forEach(el => {
    const idx = RESTORE_STEP_ORDER.indexOf(el.dataset.step);
    el.classList.toggle('active', idx === activeIdx);
    el.classList.toggle('done', idx >= 0 && idx < activeIdx);
  });
  if (step === 'restoreStepPlan') {
    renderRestoreKillBar();
  }
}

const expandedArchiveRows = new Set();
const archivePreviewState = new Map();
const archiveManifestByKey = new Map();

function pathBaseName(p) {
  if (!p) return '';
  const parts = String(p).split(/[\\/]/).filter(Boolean);
  return parts.length ? parts[parts.length - 1] : p;
}

function getArchivePreviewState(archKey) {
  let st = archivePreviewState.get(archKey);
  if (!st) {
    st = { app: '', project: '', query: '' };
    archivePreviewState.set(archKey, st);
  }
  return st;
}

function archiveToolDotsHTML(mf) {
  if (!mf) return '';
  const seen = new Set();
  const list = [];
  const addProfile = prof => {
    if (!prof) return;
    const fam = prof.startsWith('claude') ? 'claude' : 'ag';
    if (seen.has(fam)) return;
    seen.add(fam);
    list.push({
      cls: fam === 'claude' ? 'app-claude' : 'app-ag',
      label: fam === 'claude' ? 'Claude' : 'Antigravity',
    });
  };
  for (const s of (mf.sessions || [])) addProfile(s.profile);
  for (const p of (mf.profiles || [])) addProfile(p.name);
  if (!list.length) return '';
  return `<span class="archive-tool-dots">${list.map(t => `<span class="tool-dot ${t.cls}" title="${esc(t.label)}" aria-label="${esc(t.label)}"></span>`).join('')}</span>`;
}

function computeArchivePreviewParts(archKey, mf) {
  const sessions = mf.sessions || [];
  const st = getArchivePreviewState(archKey);

  const appCounts = new Map();
  for (const s of sessions) {
    appCounts.set(s.profile, (appCounts.get(s.profile) || 0) + 1);
  }
  if (st.app && !appCounts.has(st.app)) st.app = '';

  const pillsHTML = [
    `<button class="arch-filter-pill${st.app === '' ? ' active' : ''}" type="button" data-app="">All <span class="num">${sessions.length}</span></button>`,
    ...Array.from(appCounts.entries()).map(([prof, cnt]) => {
      const cls = appClass(prof);
      return `<button class="arch-filter-pill${st.app === prof ? ' active' : ''}" type="button" data-app="${esc(prof)}"><span class="tool-dot ${cls}" aria-hidden="true"></span><span>${esc(appPretty(prof))}</span><span class="num">${cnt}</span></button>`;
    }),
  ].join('');

  const q = (st.query || '').trim().toLowerCase();
  const appAndQuerySessions = [];
  const projMap = new Map();
  const allProjKeys = new Set();

  for (const s of sessions) {
    const proj = s.project || pathBaseName(s.project_path) || 'Workspace / Global';
    const projKey = `${s.profile}::${proj}`;
    allProjKeys.add(projKey);
    if (st.app && s.profile !== st.app) continue;
    if (q) {
      const hay = `${s.title || ''}\n${s.id || ''}\n${proj}\n${appPretty(s.profile)}`.toLowerCase();
      if (!hay.includes(q)) continue;
    }
    appAndQuerySessions.push({ s, proj, projKey });
    let g = projMap.get(projKey);
    if (!g) {
      g = { key: projKey, profile: s.profile, project: proj, count: 0, latest: 0 };
      projMap.set(projKey, g);
    }
    g.count += 1;
    const t = s.updated ? new Date(s.updated).getTime() : 0;
    if (t > g.latest) g.latest = t;
  }

  const projects = Array.from(projMap.values()).sort((a, b) => (b.count - a.count) || (b.latest - a.latest) || a.project.localeCompare(b.project));
  if (st.project && !projMap.has(st.project)) st.project = '';

  const railHTML = [
    `<button class="arch-proj-btn${st.project === '' ? ' active' : ''}" type="button" data-proj=""><span class="arch-proj-name">All projects</span><span class="arch-proj-count num">${appAndQuerySessions.length}</span></button>`,
    ...projects.map(g => `<button class="arch-proj-btn${st.project === g.key ? ' active' : ''}" type="button" data-proj="${esc(g.key)}" title="${esc(appPretty(g.profile) + ' · ' + g.project)}"><span class="tool-dot ${appClass(g.profile)}" aria-hidden="true"></span><span class="arch-proj-name">${esc(g.project)}</span><span class="arch-proj-count num">${g.count}</span></button>`),
  ].join('');

  const visibleSessions = st.project
    ? appAndQuerySessions.filter(x => x.projKey === st.project)
    : appAndQuerySessions;

  visibleSessions.sort((a, b) => {
    const ta = a.s.updated ? new Date(a.s.updated).getTime() : 0;
    const tb = b.s.updated ? new Date(b.s.updated).getTime() : 0;
    return tb - ta;
  });

  const showProjTag = st.project === '';
  let listHTML = '';
  if (!visibleSessions.length) {
    listHTML = '<div class="arch-chat-empty muted">No matching chats in this filter.</div>';
  } else {
    listHTML = visibleSessions.map(({ s, proj }) => {
      const title = s.title || s.id || '(Untitled)';
      const updated = s.updated ? fmtDate(s.updated) : '';
      return `<div class="arch-chat-row">
        <span class="tool-dot ${appClass(s.profile)}" aria-hidden="true"></span>
        <span class="arch-chat-title" title="${esc(title)}">${esc(title)}</span>
        ${showProjTag ? `<span class="arch-chat-proj" title="${esc(proj)}">${esc(proj)}</span>` : ''}
        <span class="arch-chat-meta num">${updated ? `<span>${esc(updated)}</span>` : ''}<span>${fmtSize(s.size || 0)}</span></span>
      </div>`;
    }).join('');
  }

  return {
    pillsHTML,
    railHTML,
    listHTML,
    projectCount: allProjKeys.size,
    chatCount: sessions.length,
  };
}

function renderArchivePreviewHTML(archKey, mf, isRemote) {
  if (!mf) {
    return '<div class="archive-drawer-empty muted">Preview is unavailable until this archive is downloaded or scanned locally.</div>';
  }
  const sessions = mf.sessions || [];
  const profiles = (mf.profiles || []).map(p => appPretty(p.name));
  if (!sessions.length) {
    return `<div class="archive-drawer-empty muted">Whole-profile backup covering ${esc(profiles.join(', ') || 'configured tools')}.</div>`;
  }

  const st = getArchivePreviewState(archKey);
  const host = mf.host || 'Unknown device';
  const os = mf.os || '';
  const arch = mf.arch ? ` (${mf.arch})` : '';
  const parts = computeArchivePreviewParts(archKey, mf);

  return `
    <div class="archive-drawer-bar">
      <div class="archive-filter-pills" role="group" aria-label="Filter archive by app">${parts.pillsHTML}</div>
      <input type="search" class="archive-drawer-search" value="${esc(st.query)}" placeholder="Filter chats or projects…" aria-label="Filter chats in archive">
    </div>
    <div class="archive-explorer">
      <div class="archive-proj-rail" role="listbox" aria-label="Projects in archive">${parts.railHTML}</div>
      <div class="archive-chat-list">${parts.listHTML}</div>
    </div>
    <div class="archive-drawer-foot">
      <span class="archive-drawer-summary muted num">Device: <strong>${esc(host)}</strong> · ${esc(os + arch)} · ${parts.projectCount} ${parts.projectCount === 1 ? 'project' : 'projects'} · ${parts.chatCount} ${parts.chatCount === 1 ? 'chat' : 'chats'}</span>
      <div class="drawer-foot-actions">
        <button class="btn btn-sm btn-ghost drawer-clean-btn" type="button">${ICO.clean}<span>Clean…</span></button>
        <button class="btn btn-sm btn-secondary drawer-open-btn" type="button"><span>${isRemote ? 'Download & Open' : 'Open for Restore'}</span>${ICO.arrowRight}</button>
      </div>
    </div>`;
}

function refreshArchiveDrawerInPlace(itemEl) {
  const key = itemEl.dataset.archKey;
  const mf = archiveManifestByKey.get(key);
  if (!mf || !mf.sessions || !mf.sessions.length) return;
  const parts = computeArchivePreviewParts(key, mf);
  const pillsEl = itemEl.querySelector('.archive-filter-pills');
  const railEl = itemEl.querySelector('.archive-proj-rail');
  const listEl = itemEl.querySelector('.archive-chat-list');
  if (pillsEl) pillsEl.innerHTML = parts.pillsHTML;
  if (railEl) railEl.innerHTML = parts.railHTML;
  if (listEl) listEl.innerHTML = parts.listHTML;
}

function wireArchiveExpandRows(wrap) {
  wrap.querySelectorAll('.archive-item').forEach(itemEl => {
    const key = itemEl.dataset.archKey;
    const row = itemEl.querySelector('.archive-row');
    const btn = itemEl.querySelector('.btn-expand-row');
    const drawer = itemEl.querySelector('.archive-drawer');
    const toggle = () => {
      const opening = !itemEl.classList.contains('is-open');
      itemEl.classList.toggle('is-open', opening);
      if (btn) btn.setAttribute('aria-expanded', opening ? 'true' : 'false');
      if (drawer) drawer.setAttribute('aria-hidden', opening ? 'false' : 'true');
      if (opening) expandedArchiveRows.add(key);
      else expandedArchiveRows.delete(key);
    };
    if (btn) {
      btn.onclick = e => {
        e.stopPropagation();
        toggle();
      };
    }
    if (row) {
      row.onclick = e => {
        if (e.target.closest('button, a, input, label')) return;
        toggle();
      };
    }

    const pillsEl = itemEl.querySelector('.archive-filter-pills');
    if (pillsEl) {
      pillsEl.addEventListener('click', e => {
        const pill = e.target.closest('.arch-filter-pill');
        if (!pill) return;
        const st = getArchivePreviewState(key);
        st.app = pill.dataset.app || '';
        refreshArchiveDrawerInPlace(itemEl);
      });
    }

    const railEl = itemEl.querySelector('.archive-proj-rail');
    if (railEl) {
      railEl.addEventListener('click', e => {
        const pBtn = e.target.closest('.arch-proj-btn');
        if (!pBtn) return;
        const st = getArchivePreviewState(key);
        st.project = pBtn.dataset.proj || '';
        refreshArchiveDrawerInPlace(itemEl);
      });
    }

    const searchInp = itemEl.querySelector('.archive-drawer-search');
    if (searchInp) {
      searchInp.addEventListener('input', () => {
        const st = getArchivePreviewState(key);
        st.query = searchInp.value;
        refreshArchiveDrawerInPlace(itemEl);
      });
    }

    const drawerCleanBtn = itemEl.querySelector('.drawer-clean-btn');
    if (drawerCleanBtn) {
      drawerCleanBtn.addEventListener('click', () => {
        const rowClean = itemEl.querySelector('.clean-loc-btn, .clean-rem-btn');
        if (rowClean) rowClean.click();
      });
    }

    const drawerOpenBtn = itemEl.querySelector('.drawer-open-btn');
    if (drawerOpenBtn) {
      drawerOpenBtn.addEventListener('click', () => {
        const rowPrimary = itemEl.querySelector('.open-loc-btn, .dl-rem-btn');
        if (rowPrimary) rowPrimary.click();
      });
    }
  });
}

function openCleanArchiveModal(arch, isRemote) {
  const mf = arch && arch.manifest;
  if (!mf || !mf.sessions || !mf.sessions.length) {
    notify('This archive has no selectable sessions to clean.', 'err');
    return;
  }
  const items = mf.sessions.map(s => ({
    s,
    reason: classifyArchiveSessionNoise(s),
    proj: s.project || pathBaseName(s.project_path) || 'Workspace / Global',
  }));
  const removeSet = new Set(items.filter(x => x.reason).map(x => x.s.key));
  const countsByReason = { empty: 0, 'temp-workspace': 0, probe: 0, sidechain: 0 };
  for (const x of items) {
    if (x.reason && countsByReason[x.reason] !== undefined) countsByReason[x.reason] += 1;
  }
  const totalNoise = items.filter(x => !!x.reason).length;
  const canReplaceRemote = !!(isRemote || arch.on_vps || (state.config && state.config.remote && state.config.remote.enabled));
  let filterMode = totalNoise > 0 ? 'flagged' : 'all';
  let query = '';

  const categoryDefs = [
    ['empty', 'Empty'],
    ['temp-workspace', 'Temp folder'],
    ['probe', 'Probe'],
    ['sidechain', 'Subagent'],
  ].filter(([k]) => countsByReason[k] > 0);

  const chipHTML = [
    totalNoise > 0 ? `<button class="btn btn-sm btn-secondary clean-chip" type="button" data-chip="all-noise">Flagged noise (${totalNoise})</button>` : '',
    ...categoryDefs.map(([k, lbl]) => `<button class="btn btn-sm btn-ghost clean-chip" type="button" data-chip="${k}">${lbl} (${countsByReason[k]})</button>`),
    `<button class="btn btn-sm btn-ghost clean-chip" type="button" data-chip="clear">Clear</button>`,
  ].filter(Boolean).join('');

  const remoteCheckHTML = canReplaceRemote ? `
    <label class="check-inline clean-remote-opt">
      <input type="checkbox" id="cleanReplaceRemoteChk" checked>
      <span>Re-upload cleaned archive to your server (replaces <code>${esc(isRemote ? arch.name : (arch.remote_name || arch.name))}</code>)</span>
    </label>` : '';

  const bodyHTML = `
    <div class="clean-impact-strip num">
      <div class="stat-pair"><strong id="cleanRemCount">0</strong><span class="muted">removing</span></div>
      <div class="stat-pair"><strong id="cleanKeepCount">0</strong><span class="muted">keeping</span></div>
      <div class="stat-pair"><strong id="cleanSaveBytes">0 B</strong><span class="muted">session data dropped</span></div>
    </div>
    <div class="clean-chips" role="group" aria-label="Quick select noise categories">${chipHTML}</div>
    <div class="clean-filter-bar">
      <div class="seg-group" id="cleanFilterTabs" role="tablist" aria-label="Filter sessions">
        <button class="seg-btn${filterMode === 'all' ? ' active' : ''}" type="button" data-mode="all">All (${items.length})</button>
        <button class="seg-btn${filterMode === 'flagged' ? ' active' : ''}" type="button" data-mode="flagged">Flagged (${totalNoise})</button>
        <button class="seg-btn" type="button" data-mode="removing">Removing</button>
      </div>
      <input id="cleanSearchInput" type="search" placeholder="Filter chats or projects…" aria-label="Filter sessions in archive">
    </div>
    <div id="cleanReviewList" class="clean-review-list"></div>
    ${remoteCheckHTML}
    <p class="muted">Live chats on this computer are untouched. The cleaned archive is SHA-256 verified before replacing the old file.</p>`;

  const submitClean = () => {
    const replaceChk = document.getElementById('cleanReplaceRemoteChk');
    const replaceRemote = !!(replaceChk && replaceChk.checked);
    const payload = {
      path: isRemote ? '' : (arch.path || ''),
      remote_name: isRemote ? arch.name : (arch.remote_name || ''),
      remove_keys: Array.from(removeSet),
      replace_remote: replaceRemote,
    };
    runJobModal('Cleaning Backup Archive', '/api/archives/clean', payload, showCleanArchiveResult);
  };

  showModal(`Clean Archive · ${pathBaseName(arch.rel || arch.name)}`, bodyHTML, [
    { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
    { label: canReplaceRemote ? 'Clean & Replace on Server' : 'Clean Local Archive', id: 'cleanConfirmBtn', cls: 'btn-primary', onClick: submitClean },
  ], { wide: true });

  const listEl = document.getElementById('cleanReviewList');
  const remCountEl = document.getElementById('cleanRemCount');
  const keepCountEl = document.getElementById('cleanKeepCount');
  const saveBytesEl = document.getElementById('cleanSaveBytes');
  const confirmBtn = document.getElementById('cleanConfirmBtn');
  const replaceChk = document.getElementById('cleanReplaceRemoteChk');

  const syncImpactAndButton = () => {
    let remBytes = 0;
    for (const x of items) {
      if (removeSet.has(x.s.key)) remBytes += x.s.size || 0;
    }
    const remCount = removeSet.size;
    const keepCount = items.length - remCount;
    if (remCountEl) remCountEl.textContent = String(remCount);
    if (keepCountEl) keepCountEl.textContent = String(keepCount);
    if (saveBytesEl) saveBytesEl.textContent = fmtSize(remBytes);
    if (confirmBtn) {
      const willUpload = !!(replaceChk && replaceChk.checked);
      confirmBtn.textContent = willUpload ? `Clean & Replace on Server (${remCount})` : `Clean Local Archive (${remCount})`;
      confirmBtn.disabled = remCount === 0 || keepCount === 0;
    }
  };

  const renderRows = () => {
    const q = query.trim().toLowerCase();
    const visible = items.filter(({ s, reason, proj }) => {
      if (filterMode === 'flagged' && !reason) return false;
      if (filterMode === 'removing' && !removeSet.has(s.key)) return false;
      if (q) {
        const hay = `${s.title || ''}\n${s.id || ''}\n${proj}\n${appPretty(s.profile)}`.toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });
    if (!visible.length) {
      listEl.innerHTML = '<div class="arch-chat-empty muted">No sessions match this filter.</div>';
      syncImpactAndButton();
      return;
    }
    listEl.innerHTML = visible.map(({ s, reason, proj }) => {
      const checked = removeSet.has(s.key);
      const title = s.title || s.id || '(Untitled)';
      return `<label class="clean-row${checked ? ' is-removing' : ''}">
        <input type="checkbox" class="clean-row-chk" data-k="${esc(s.key)}"${checked ? ' checked' : ''}>
        <span class="tool-dot ${appClass(s.profile)}" aria-hidden="true"></span>
        <span class="clean-row-title" title="${esc(title)}">${esc(title)}</span>
        <span class="arch-chat-proj" title="${esc(proj)}">${esc(proj)}</span>
        ${reason ? `<span class="tag tag-noise">${esc(noiseLabel(reason))}</span>` : ''}
        <span class="clean-row-size num muted">${fmtSize(s.size || 0)}</span>
      </label>`;
    }).join('');
    syncImpactAndButton();
  };

  listEl.addEventListener('change', e => {
    const t = e.target;
    if (!(t instanceof HTMLInputElement) || !t.classList.contains('clean-row-chk')) return;
    if (t.checked) removeSet.add(t.dataset.k);
    else removeSet.delete(t.dataset.k);
    const row = t.closest('.clean-row');
    if (row) row.classList.toggle('is-removing', t.checked);
    syncImpactAndButton();
  });

  document.querySelectorAll('.clean-chip').forEach(btn => {
    btn.addEventListener('click', () => {
      const kind = btn.dataset.chip;
      if (kind === 'clear') {
        removeSet.clear();
      } else if (kind === 'all-noise') {
        for (const x of items) if (x.reason) removeSet.add(x.s.key);
      } else {
        for (const x of items) if (x.reason === kind) removeSet.add(x.s.key);
      }
      renderRows();
    });
  });

  document.querySelectorAll('#cleanFilterTabs .seg-btn').forEach(btn => {
    btn.addEventListener('click', () => {
      filterMode = btn.dataset.mode;
      document.querySelectorAll('#cleanFilterTabs .seg-btn').forEach(b => b.classList.toggle('active', b === btn));
      renderRows();
    });
  });

  const searchEl = document.getElementById('cleanSearchInput');
  if (searchEl) {
    searchEl.addEventListener('input', () => {
      query = searchEl.value;
      renderRows();
    });
  }
  if (replaceChk) {
    replaceChk.addEventListener('change', syncImpactAndButton);
  }
  renderRows();
}

function showCleanArchiveResult(res) {
  loadArchives();
  loadSyncStatus();
  if (document.getElementById('view-remote').classList.contains('active')) {
    loadRemoteList();
  }
  const remoteBanner = res.remote_uploaded
    ? `<div class="ok-banner">${ICO.ok}<div><strong>Cleaned &amp; replaced on your server</strong><br><code>${esc(res.remote_uploaded)}</code></div></div>`
    : '';
  showModal('Archive Cleaned', `
    ${remoteBanner}
    <div class="summary-strip">
      <div class="stat-pair"><strong>${res.before_sessions} → ${res.after_sessions}</strong><span class="muted">chats kept</span></div>
      <div class="stat-pair"><strong>${res.removed_sessions}</strong><span class="muted">removed</span></div>
      <div class="stat-pair"><strong>${fmtSize(res.before_bytes)} → ${fmtSize(res.after_bytes)}</strong><span class="muted">archive size</span></div>
    </div>
    <p><strong>Archive:</strong> <code>${esc(res.path)}</code></p>
    <p>${res.verified ? '<span class="tag tag-ok">Verified ✓</span>' : ''}</p>
    <p class="muted num">Completed in ${(res.elapsed_ms / 1000).toFixed(1)}s</p>
  `, [{ label: 'Done', cls: 'btn-primary', onClick: closeModal }]);
}

function openDeleteLocalArchiveModal(a) {
  const mf = a.manifest || {};
  const deviceLabel = [mf.host, mf.os].filter(Boolean).join(' / ') || 'Unknown source';
  const vpsNotice = a.on_vps
    ? `<div class="warn-banner">${ICO.warn}<div><strong>Also stored on your server:</strong> <code>${esc(a.remote_name || a.name)}</code>. Do you also want to delete the remote copy from your server?</div></div>`
    : '';

  const runDelete = async (deleteRemote) => {
    const footBtns = document.querySelectorAll('#modalFoot button');
    footBtns.forEach(b => { b.disabled = true; });
    try {
      const res = await api('/api/archives/delete', {
        method: 'POST',
        body: {
          path: a.path,
          delete_remote: !!deleteRemote,
          remote_name: a.remote_name || '',
        },
      });
      closeModal();
      const msg = res.remote_deleted
        ? `Deleted ${a.name} locally and on your server`
        : `Deleted local archive ${a.name}`;
      notify(msg, 'ok');
      await loadArchives();
      loadSyncStatus();
    } catch (err) {
      footBtns.forEach(b => { b.disabled = false; });
      notify(err.message, 'err');
      loadArchives();
    }
  };

  const buttons = [{ label: 'Cancel', cls: 'btn-ghost', onClick: closeModal }];
  if (a.on_vps) {
    buttons.push(
      { label: 'Delete Local Only', cls: 'btn-secondary', onClick: () => runDelete(false) },
      { label: 'Delete here and on server', cls: 'btn-danger', onClick: () => runDelete(true) }
    );
  } else {
    buttons.push({ label: 'Delete Archive', cls: 'btn-danger', onClick: () => runDelete(false) });
  }

  showModal('Delete Backup Archive', `
    ${vpsNotice}
    <p>Delete <code>${esc(a.rel || a.name)}</code> (${esc(deviceLabel)} · ${a.sessions} conversation(s) · ${fmtSize(a.size)})?</p>
    <p class="muted">Your live AI conversations on this device will stay intact; only the backup file is removed.</p>
  `, buttons, { danger: true });
}

async function loadArchives(explicitRefresh = false) {
  const wrap = document.getElementById('archivesList');
  const hasWarmLocal = state.restoreSource === 'local' && state.localArchives.length > 0 && !explicitRefresh;
  if (!hasWarmLocal) {
    wrap.innerHTML = '<div class="archive-loading muted">Loading archives…</div>';
  }
  try {
    if (state.restoreSource === 'local') {
      const dest = document.getElementById('backupDestInput').value.trim() || state.config.dest;
      const q = '/api/archives?source=local&dest=' + encodeURIComponent(dest) + (explicitRefresh ? '&refresh=1' : '');
      const res = await api(q);
      archiveManifestByKey.clear();
      state.localArchives = res.local || [];
      if (!state.localArchives.length) {
        wrap.innerHTML = renderEmptyState(
          ICO.inbox,
          'No local backup archives found',
          `Looked inside <code>${esc(dest || '~/sessionbridge-backups')}</code>. Create a backup archive first or browse to another archive folder.`
        );
        return;
      }
      const rowsHTML = state.localArchives.map((a, idx) => {
        const archKey = a.path || a.name;
        const isOpen = expandedArchiveRows.has(archKey);
        const mf = a.manifest || {};
        archiveManifestByKey.set(archKey, mf);
        const shortName = pathBaseName(a.rel || a.name);
        const noiseCount = (mf.sessions || []).filter(s => !!classifyArchiveSessionNoise(s)).length;
        return `<div class="archive-item${isOpen ? ' is-open' : ''}" data-arch-key="${esc(archKey)}">
          <div class="archive-row">
            <button class="btn-expand-row" type="button" aria-expanded="${isOpen ? 'true' : 'false'}" aria-label="Show conversations in ${esc(a.name)}">${ICO.chev}</button>
            <div class="archive-col-main">
              <div class="archive-main-top">
                <span class="archive-date num">${fmtDate(mf.created_utc)}</span>
                ${a.verified ? '<span class="tag tag-ok">Verified</span>' : ''}
                ${a.on_vps ? '<span class="tag tag-accent">On server</span>' : ''}
                ${noiseCount > 0 ? `<span class="tag tag-warn-quiet">${noiseCount} noise</span>` : ''}
              </div>
              <code class="archive-filename" title="${esc(a.rel || a.name)}">${esc(shortName)}</code>
            </div>
            <div class="archive-col-source">
              <span class="archive-source-host">${esc(mf.host || '—')}</span>
              <span class="archive-source-sub muted">${esc(mf.os || '')}${archiveToolDotsHTML(mf)}</span>
            </div>
            <div class="archive-col-chats num" data-label="Chats">${a.sessions}</div>
            <div class="archive-col-size num" data-label="Size">${fmtSize(a.size)}</div>
            <div class="archive-col-actions">
              <button class="btn btn-sm btn-ghost btn-icon-only btn-danger-ghost del-loc-btn" type="button" data-idx="${idx}" title="Delete archive" aria-label="Delete ${esc(a.name)}">${ICO.trash}</button>
              <span class="act-sep" aria-hidden="true"></span>
              <button class="btn btn-sm btn-ghost verify-loc-btn" type="button" data-idx="${idx}">${ICO.shieldCheck}<span>Verify</span></button>
              ${a.sessions > 0 ? `<button class="btn btn-sm btn-secondary clean-loc-btn" type="button" data-idx="${idx}">${ICO.clean}<span>Clean…</span></button>` : ''}
              <button class="btn btn-sm btn-primary open-loc-btn" type="button" data-idx="${idx}"><span>Open</span>${ICO.arrowRight}</button>
            </div>
          </div>
          <div class="archive-drawer" aria-hidden="${isOpen ? 'false' : 'true'}">
            <div class="archive-drawer-inner">${renderArchivePreviewHTML(archKey, mf, false)}</div>
          </div>
        </div>`;
      }).join('');

      wrap.innerHTML = `<div class="archive-list">
        <div class="archive-list-head">
          <span></span>
          <span>Archive</span>
          <span>Source</span>
          <span class="num-col">Chats</span>
          <span class="num-col">Size</span>
          <span class="act-col">Actions</span>
        </div>
        ${rowsHTML}
      </div>`;
      wireArchiveExpandRows(wrap);
      wrap.querySelectorAll('.clean-loc-btn').forEach(b => {
        b.onclick = () => openCleanArchiveModal(state.localArchives[b.dataset.idx], false);
      });
      wrap.querySelectorAll('.verify-loc-btn').forEach(b => {
        b.onclick = () => {
          const a = state.localArchives[b.dataset.idx];
          runJobModal('Verifying Archive', '/api/verify', { path: a.path }, () => {
            showModal('Backup checked', `<p>Every file checked out in <code>${esc(a.name)}</code>.</p>`, [{ label: 'OK', cls: 'btn-primary', onClick: () => { closeModal(); loadArchives(); } }]);
          });
        };
      });
      wrap.querySelectorAll('.open-loc-btn').forEach(b => {
        b.onclick = () => openArchiveForRestore(state.localArchives[b.dataset.idx]);
      });
      wrap.querySelectorAll('.del-loc-btn').forEach(b => {
        b.onclick = () => openDeleteLocalArchiveModal(state.localArchives[b.dataset.idx]);
      });
      return;
    }

    const res = await api('/api/archives?source=remote');
    state.remoteArchives = res.remote || [];
    if (!state.remoteArchives.length) {
      wrap.innerHTML = renderEmptyState(
        ICO.cloud,
        'No backups on your server yet',
        'Turn on “Upload to your server” when backing up, or upload a backup from Back up chats.'
      );
      return;
    }
    const rowsHTML = state.remoteArchives.map((a, idx) => {
      const archKey = 'vps:' + a.name;
      const isOpen = expandedArchiveRows.has(archKey);
      const mf = a.manifest || null;
      if (mf) archiveManifestByKey.set(archKey, mf);
      const shortName = pathBaseName(a.name);
      const noiseCount = (mf && mf.sessions) ? mf.sessions.filter(s => !!classifyArchiveSessionNoise(s)).length : 0;
      const hasSessions = !!(mf && mf.sessions && mf.sessions.length > 0);
      return `<div class="archive-item${isOpen ? ' is-open' : ''}" data-arch-key="${esc(archKey)}">
        <div class="archive-row">
          <button class="btn-expand-row" type="button" aria-expanded="${isOpen ? 'true' : 'false'}" aria-label="Show conversations in ${esc(a.name)}">${ICO.chev}</button>
          <div class="archive-col-main">
            <div class="archive-main-top">
              <span class="archive-date num">${fmtDate(mf ? mf.created_utc : a.mod_time)}</span>
              ${a.encrypted ? '<span class="tag tag-accent">Encrypted</span>' : ''}
              ${noiseCount > 0 ? `<span class="tag tag-warn-quiet">${noiseCount} noise</span>` : ''}
            </div>
            <code class="archive-filename" title="${esc(a.name)}">${esc(shortName)}</code>
          </div>
          <div class="archive-col-source">
            <span class="archive-source-host">${mf ? esc(mf.host || '—') : '—'}</span>
            <span class="archive-source-sub muted">${mf ? esc(mf.os || '') : 'Server backup'}${mf ? archiveToolDotsHTML(mf) : ''}</span>
          </div>
          <div class="archive-col-chats num" data-label="Chats">${hasSessions ? mf.sessions.length : '?'}</div>
          <div class="archive-col-size num" data-label="Size">${fmtSize(a.size)}</div>
          <div class="archive-col-actions">
            <button class="btn btn-sm btn-ghost btn-icon-only btn-danger-ghost del-rem-btn" type="button" data-idx="${idx}" title="Delete remote archive" aria-label="Delete ${esc(a.name)}">${ICO.trash}</button>
            ${hasSessions ? `<span class="act-sep" aria-hidden="true"></span><button class="btn btn-sm btn-secondary clean-rem-btn" type="button" data-idx="${idx}">${ICO.clean}<span>Clean…</span></button>` : ''}
            <button class="btn btn-sm btn-primary dl-rem-btn" type="button" data-idx="${idx}">${ICO.download}<span>Download &amp; Open</span></button>
          </div>
        </div>
        <div class="archive-drawer" aria-hidden="${isOpen ? 'false' : 'true'}">
          <div class="archive-drawer-inner">${renderArchivePreviewHTML(archKey, mf, true)}</div>
        </div>
      </div>`;
    }).join('');

    wrap.innerHTML = `<div class="archive-list">
      <div class="archive-list-head">
        <span></span>
        <span>Archive</span>
        <span>Source</span>
        <span class="num-col">Chats</span>
        <span class="num-col">Size</span>
        <span class="act-col">Actions</span>
      </div>
      ${rowsHTML}
    </div>`;
    wireArchiveExpandRows(wrap);
    wrap.querySelectorAll('.clean-rem-btn').forEach(b => {
      b.onclick = () => openCleanArchiveModal(state.remoteArchives[b.dataset.idx], true);
    });
    wrap.querySelectorAll('.dl-rem-btn').forEach(b => {
      b.onclick = () => {
        const ra = state.remoteArchives[b.dataset.idx];
        runJobModal('Downloading from your server', '/api/remote/download', { name: ra.name }, res => {
          closeModal();
          openArchiveForRestore({ path: res.local_path, manifest: res.manifest, name: ra.name });
        });
      };
    });
    wrap.querySelectorAll('.del-rem-btn').forEach(b => {
      b.onclick = () => {
        const ra = state.remoteArchives[b.dataset.idx];
        showModal('Delete Remote Archive', `<p>Remove <code>${esc(ra.name)}</code> from your server?</p>`, [
          { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
          { label: 'Delete Remote File', cls: 'btn-danger', onClick: async () => {
            await api('/api/remote/delete', { method: 'POST', body: { name: ra.name } });
            closeModal();
            notify(`Deleted remote archive ${ra.name}`, 'ok');
            loadArchives();
            loadSyncStatus();
          } },
        ], { danger: true });
      };
    });
  } catch (err) {
    wrap.innerHTML = `<div class="danger-banner panel-notice">${ICO.danger}<div>${esc(err.message)}</div></div>`;
  }
}

function openArchiveForRestore(arch) {
  state.currentArchive = arch;
  state.restoreSelected.clear();
  state.restoreOpen.clear();
  state.destTargets = {};
  state.conflictChoices = {};
  state.restoreFilterApp = '';

  const m = arch.manifest;
  state.archiveSessions = (m.sessions || []).map(s => ({
    Key: s.key,
    Profile: s.profile,
    Title: s.title,
    Project: s.project,
    ProjectPath: s.project_path,
    Format: s.format,
    Updated: s.updated,
    Size: s.size,
  }));
  attachSearchHaystacks(state.archiveSessions);
  if (state.archiveSessions.length > 0) {
    state.restoreOpen.add(state.archiveSessions[0]._groupLabel);
  }

  const cross = m.os !== state.os.os;
  const dirBadge = document.getElementById('restoreDirectionBadge');
  dirBadge.innerHTML = cross
    ? `<span>${esc(m.os)}</span>${ICO.arrowRight}<span>${esc(state.os.os)}</span>`
    : `<span>Same OS (${esc(state.os.os)})</span>`;
  document.getElementById('restoreArchiveName').textContent = arch.name || arch.path;
  document.getElementById('restoreSearch').value = '';

  renderAppChips('restoreAppChips', '', val => {
    state.restoreFilterApp = val;
    renderRestoreTree();
  });
  showRestoreStep('restoreStepSessions');
  renderRestoreTree();
}

function renderRestoreTree() {
  const wrap = document.getElementById('restoreTreeWrap');
  resetTreeDomIndex(restoreDom);

  const searchQ = document.getElementById('restoreSearch').value;
  const groups = groupSessions(state.archiveSessions, state.restoreFilterApp, searchQ, 'newest');
  currentRestoreGroups = groups;

  if (!groups.length) {
    if (!state.archiveSessions.length) {
      wrap.innerHTML = renderEmptyState(
        ICO.inbox,
        'No selectable sessions in archive',
        'This archive is a whole-profile backup without a per-session index. Use CLI <code>--profile</code> on the same OS.'
      );
    } else {
      wrap.innerHTML = renderEmptyState(
        ICO.inbox,
        'No matching archive sessions',
        'Adjust the tool filter or search text to view archived sessions.'
      );
    }
    syncRestoreSelectionUI();
    return;
  }

  const frag = document.createDocumentFragment();
  const forceOpen = searchQ.trim() !== '';

  for (const g of groups) {
    const open = state.restoreOpen.has(g.label) || forceOpen;
    restoreDom.groupItems.set(g.label, g.items);
    for (const it of g.items) restoreDom.itemToGroup.set(it.Key, g.label);

    const hdr = document.createElement('div');
    hdr.className = 'group-row';
    hdr.tabIndex = 0;
    hdr.setAttribute('aria-expanded', open ? 'true' : 'false');
    hdr.dataset.g = g.label;

    hdr.innerHTML = `${ICO.chev}`;
    hdr.querySelector('.chev').classList.toggle('open', open);

    const gChk = document.createElement('input');
    gChk.type = 'checkbox';
    gChk.className = 'r-grp-chk';
    gChk.dataset.g = g.label;
    gChk.setAttribute('aria-label', `Select ${g.label}`);

    const gTitle = document.createElement('span');
    gTitle.className = 'group-title';
    gTitle.innerHTML = groupTitleHTML(g.profile, g.label);

    const gMeta = document.createElement('span');
    gMeta.className = 'group-meta';
    gMeta.textContent = `${g.items.length} · ${fmtSize(g.size)}`;

    hdr.append(gChk, gTitle, gMeta);

    const kidsEl = document.createElement('div');
    kidsEl.className = `group-kids${open ? '' : ' hidden'}`;
    kidsEl.dataset.g = g.label;
    kidsEl.dataset.populated = '0';

    restoreDom.groupRows.set(g.label, hdr);
    restoreDom.groupChks.set(g.label, gChk);
    restoreDom.groupKids.set(g.label, kidsEl);

    syncGroupCheckboxInPlace(g.label, restoreDom, state.restoreSelected);
    if (open) mountGroupKidsIfNeeded(g.label, restoreDom, state.restoreSelected, false);

    frag.append(hdr, kidsEl);
  }

  wrap.replaceChildren(frag);
  syncRestoreSelectionUI();
}

function toggleRestoreGroup(gLabel) {
  const hdr = restoreDom.groupRows.get(gLabel);
  const kidsEl = restoreDom.groupKids.get(gLabel);
  if (!hdr || !kidsEl) return;
  const nextOpen = kidsEl.classList.contains('hidden');
  if (nextOpen) {
    state.restoreOpen.add(gLabel);
    mountGroupKidsIfNeeded(gLabel, restoreDom, state.restoreSelected, false);
  } else {
    state.restoreOpen.delete(gLabel);
  }
  kidsEl.classList.toggle('hidden', !nextOpen);
  hdr.setAttribute('aria-expanded', nextOpen ? 'true' : 'false');
  const chev = hdr.querySelector('.chev');
  if (chev) chev.classList.toggle('open', nextOpen);
}

const restoreTreeWrapEl = document.getElementById('restoreTreeWrap');
restoreTreeWrapEl.addEventListener('change', e => {
  const t = e.target;
  if (!(t instanceof HTMLInputElement)) return;
  if (t.classList.contains('r-sess-chk')) {
    const key = t.dataset.k;
    if (t.checked) state.restoreSelected.add(key);
    else state.restoreSelected.delete(key);
    syncItemRowInPlace(key, restoreDom, state.restoreSelected);
    const gLabel = restoreDom.itemToGroup.get(key);
    if (gLabel) syncGroupCheckboxInPlace(gLabel, restoreDom, state.restoreSelected);
    syncRestoreSelectionUI();
    return;
  }
  if (t.classList.contains('r-grp-chk')) {
    const gLabel = t.dataset.g;
    const items = restoreDom.groupItems.get(gLabel) || [];
    for (const it of items) {
      if (t.checked) state.restoreSelected.add(it.Key);
      else state.restoreSelected.delete(it.Key);
      syncItemRowInPlace(it.Key, restoreDom, state.restoreSelected);
    }
    t.indeterminate = false;
    syncRestoreSelectionUI();
  }
});

restoreTreeWrapEl.addEventListener('click', e => {
  const target = e.target;
  if (!(target instanceof Element)) return;
  const groupRow = target.closest('.group-row');
  if (groupRow && groupRow.dataset.g) {
    if (target.closest('input[type="checkbox"]')) return;
    toggleRestoreGroup(groupRow.dataset.g);
  }
});

restoreTreeWrapEl.addEventListener('keydown', e => {
  const target = e.target;
  if (!(target instanceof Element)) return;
  if (target.classList.contains('group-row') && target.dataset.g) {
    if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault();
      toggleRestoreGroup(target.dataset.g);
    }
  }
});

function syncRestoreSelectionUI() {
  const meter = document.getElementById('restoreSelectionMeter');
  const selAllBtn = document.getElementById('restoreSelectAllBtn');
  let count = 0;
  let bytes = 0;
  const byTool = new Map();
  for (const s of state.archiveSessions) {
    if (!state.restoreSelected.has(s.Key)) continue;
    count += 1;
    bytes += s.Size || 0;
    byTool.set(s.Profile, (byTool.get(s.Profile) || 0) + 1);
  }
  if (count === 0) {
    meter.innerHTML = '<span class="meter-primary">0 sessions selected</span><span class="meter-detail">Check archived sessions to map destinations</span>';
  } else {
    const breakdown = Array.from(byTool.entries())
      .map(([prof, n]) => `${n} ${appPretty(prof)}`)
      .join(' · ');
    meter.innerHTML = `<span class="meter-primary"><strong>${count}</strong> ${count === 1 ? 'session' : 'sessions'} selected · ${fmtSize(bytes)}</span><span class="meter-breakdown">${esc(breakdown)}</span>`;
  }
  const visibleKeys = currentRestoreGroups.flatMap(g => g.items.map(i => i.Key));
  const allSel = visibleKeys.length > 0 && visibleKeys.every(k => state.restoreSelected.has(k));
  setBtnLabel(selAllBtn, allSel ? 'Deselect All' : 'Select All');
}

document.getElementById('restoreSearch').addEventListener('input', rafDebounce(renderRestoreTree));
document.getElementById('backToArchivesBtn').onclick = () => showRestoreStep('restoreStepArchive');
document.getElementById('restoreSelectAllBtn').onclick = () => {
  const keys = currentRestoreGroups.flatMap(g => g.items.map(i => i.Key));
  if (!keys.length) return;
  const allSel = keys.every(k => state.restoreSelected.has(k));
  for (const k of keys) {
    if (allSel) state.restoreSelected.delete(k);
    else state.restoreSelected.add(k);
    syncItemRowInPlace(k, restoreDom, state.restoreSelected);
  }
  for (const g of currentRestoreGroups) {
    syncGroupCheckboxInPlace(g.label, restoreDom, state.restoreSelected);
  }
  syncRestoreSelectionUI();
};

document.getElementById('toDestMapBtn').onclick = async () => {
  if (state.restoreSelected.size === 0) {
    notify('Select at least one session to restore.', 'err');
    return;
  }
  const sessions = Array.from(state.restoreSelected);
  const res = await api('/api/restore/preflight', { method: 'POST', body: { archive: state.currentArchive.path, sessions } }).catch(() => ({ default_targets: {} }));
  state.defaultTargets = res.default_targets || {};
  document.getElementById('conflictPolicySelect').value = state.config.on_conflict || 'smart';
  renderDestMapper();
  showRestoreStep('restoreStepDest');
};

function renderDestMapper() {
  const m = state.currentArchive.manifest;
  const cross = m.os !== state.os.os;
  const chosen = (m.sessions || []).filter(s => state.restoreSelected.has(s.key));
  const wrap = document.getElementById('destMapWrap');
  wrap.innerHTML = `<table class="tbl"><thead><tr><th>Tool</th><th>Session</th><th>Source Project</th><th>Target Folder</th><th>Batch</th></tr></thead><tbody>` +
    chosen.map(s => {
      const val = state.destTargets[s.key] ?? state.defaultTargets[s.key] ?? '';
      return `<tr>
        <td data-label="Tool"><span class="${appClass(s.profile)}">${esc(appPretty(s.profile))}</span></td>
        <td data-label="Session">${esc(s.title)}</td>
        <td data-label="Source Project"><code>${esc(s.project_path || '—')}</code></td>
        <td data-label="Target Folder"><div class="input-group">
          <input type="text" class="dest-inp" data-k="${esc(s.key)}" value="${esc(val)}" placeholder="Select folder…">
          <button class="btn btn-sm btn-secondary dest-browse-btn" type="button" data-k="${esc(s.key)}">Browse</button>
        </div></td>
        <td data-label="Batch"><div class="cell-actions">
          <button class="btn btn-sm btn-ghost same-proj-btn" type="button" data-k="${esc(s.key)}" data-src="${esc(s.project_path || '')}">Same Project</button>
          <button class="btn btn-sm btn-ghost all-proj-btn" type="button" data-k="${esc(s.key)}">All</button>
          ${cross && s.project_path ? `<button class="btn btn-sm btn-ghost save-pm-btn" type="button" data-k="${esc(s.key)}" data-src="${esc(s.project_path)}">Save as matching folder</button>` : ''}
        </div></td>
      </tr>`;
    }).join('') + '</tbody></table>';

  wrap.querySelectorAll('.dest-inp').forEach(inp => {
    inp.onchange = () => { state.destTargets[inp.dataset.k] = inp.value.trim(); };
  });
  wrap.querySelectorAll('.dest-browse-btn').forEach(btn => {
    btn.onclick = () => {
      const cur = state.destTargets[btn.dataset.k] ?? state.defaultTargets[btn.dataset.k] ?? '';
      pickFolder(cur, p => {
        state.destTargets[btn.dataset.k] = p;
        renderDestMapper();
      });
    };
  });
  wrap.querySelectorAll('.same-proj-btn').forEach(btn => {
    btn.onclick = () => {
      const target = state.destTargets[btn.dataset.k] ?? state.defaultTargets[btn.dataset.k] ?? '';
      const src = btn.dataset.src;
      if (!target || !src) return;
      for (const s of chosen) if (s.project_path === src) state.destTargets[s.key] = target;
      renderDestMapper();
    };
  });
  wrap.querySelectorAll('.all-proj-btn').forEach(btn => {
    btn.onclick = () => {
      const target = state.destTargets[btn.dataset.k] ?? state.defaultTargets[btn.dataset.k] ?? '';
      if (!target) return;
      for (const s of chosen) state.destTargets[s.key] = target;
      renderDestMapper();
    };
  });
  wrap.querySelectorAll('.save-pm-btn').forEach(btn => {
    btn.onclick = async () => {
      const target = state.destTargets[btn.dataset.k] ?? state.defaultTargets[btn.dataset.k] ?? '';
      if (!target) return;
      const pair = state.os.os === 'windows' ? { windows: target, linux: btn.dataset.src } : { windows: btn.dataset.src, linux: target };
      const res = await api('/api/pathmap', { method: 'POST', body: pair });
      state.config.pathmap = res.pathmap;
      btn.textContent = 'Saved';
      notify('Matching folders saved.', 'ok');
    };
  });
}

document.getElementById('backToRestoreSessionsBtn').onclick = () => showRestoreStep('restoreStepSessions');
document.getElementById('backToDestBtn').onclick = () => showRestoreStep('restoreStepDest');
document.getElementById('runPreflightPlanBtn').onclick = () => { showRestoreStep('restoreStepPlan'); runPreflightAndPlan(); };
document.getElementById('recheckPreflightBtn').onclick = runPreflightAndPlan;

async function runPreflightAndPlan() {
  const preHeading = document.getElementById('preflightHeading');
  const planHeading = document.getElementById('planHeading');
  const preEl = document.getElementById('preflightCard');
  const planEl = document.getElementById('planSummaryCard');
  const applyBtn = document.getElementById('applyRestoreBtn');
  preHeading.textContent = 'Pre-flight Checks';
  planHeading.textContent = 'Dry-Run Plan';
  preEl.innerHTML = '<p class="muted">Running pre-flight checks…</p>';
  planEl.innerHTML = '';
  applyBtn.disabled = true;

  const payload = {
    archive: state.currentArchive.path,
    sessions: Array.from(state.restoreSelected),
    targets: Object.assign({}, state.defaultTargets, state.destTargets),
    policy: document.getElementById('conflictPolicySelect').value,
    conflict_choices: state.conflictChoices,
  };

  try {
    const { preflight } = await api('/api/restore/preflight', { method: 'POST', body: payload });
    preEl.dataset.blocked = preflight.can_proceed ? 'false' : 'true';
    preHeading.textContent = `Pre-flight Checks (${preflight.direction_label})`;
    const killTargets = [];
    const seenKill = new Set();
    for (const rp of (preflight.running_procs || [])) {
      let killProf = '';
      if (rp.profile === 'claude-code') killProf = 'claude-code';
      else if (rp.profile && rp.profile.startsWith('antigravity')) killProf = 'antigravity';
      if (killProf && !seenKill.has(killProf)) {
        seenKill.add(killProf);
        killTargets.push(killProf);
      }
    }

    preEl.innerHTML = preflight.checks.map(c => {
      const cls = c.status === 'ok' ? 'tag-ok' : (c.status === 'warn' ? 'tag-warn' : 'tag-err');
      const actionsHtml = (c.name === 'Running Apps' && c.status === 'block' && killTargets.length)
        ? `<div class="check-item-actions preflight-kill-actions">${killTargets.map(kp => {
            const lbl = killTargetLabel(kp);
            const dotCls = kp === 'claude-code' ? 'app-claude' : 'app-ag';
            return `<button class="btn btn-sm btn-danger-ghost preflight-kill-btn" type="button" data-kill-profile="${esc(kp)}" title="Force close ${esc(lbl)}"><span class="tool-dot ${dotCls}" aria-hidden="true"></span>${ICO.power}<span class="btn-label">Force Kill ${esc(lbl)}</span></button>`;
          }).join('')}</div>`
        : '';
      return `<div class="check-item">
        <div class="check-item-main">
          <span class="tag ${cls}">${esc(c.status.toUpperCase())}</span>
          <div><strong>${esc(c.name)}</strong>: ${esc(c.detail)}${c.hint ? `<div class="muted">${esc(c.hint)}</div>` : ''}</div>
        </div>
        ${actionsHtml}
      </div>`;
    }).join('');
    preEl.querySelectorAll('.preflight-kill-btn').forEach(btn => {
      btn.onclick = () => handleForceKillClick(btn);
    });

    if (!preflight.can_proceed) {
      planEl.innerHTML = '<p class="muted">Resolve the blocked check above (auto-rechecks when running apps close).</p>';
      return;
    }

    const sum = await api('/api/restore/plan', { method: 'POST', body: payload });
    renderRestorePlan(sum);
  } catch (err) {
    planEl.innerHTML = `<div class="danger-banner">${ICO.danger}<div>${esc(err.message)}</div></div>`;
  }
}

function currentRestorePayload() {
  return {
    archive: state.currentArchive.path,
    sessions: Array.from(state.restoreSelected),
    targets: Object.assign({}, state.defaultTargets, state.destTargets),
    policy: document.getElementById('conflictPolicySelect').value,
    conflict_choices: state.conflictChoices,
  };
}

async function refreshRestorePlanOnly() {
  const planEl = document.getElementById('planSummaryCard');
  try {
    const sum = await api('/api/restore/plan', { method: 'POST', body: currentRestorePayload() });
    renderRestorePlan(sum);
  } catch (err) {
    planEl.innerHTML = `<div class="danger-banner">${ICO.danger}<div>${esc(err.message)}</div></div>`;
  }
}

function renderRestorePlan(sum) {
  const planHeading = document.getElementById('planHeading');
  const planEl = document.getElementById('planSummaryCard');
  const applyBtn = document.getElementById('applyRestoreBtn');
  applyBtn.disabled = false;
  planHeading.textContent = `Dry-Run Plan (${sum.policy})`;

  const sessByKey = new Map((state.archiveSessions || []).map(s => [s.Key, s]));
  const conflicts = sum.conflicts || [];
  const conflictCounts = { live: 0, archive: 0, overrides: 0 };
  for (const c of conflicts) {
    const ch = state.conflictChoices[c.rel] || c.choice || '';
    if (ch) conflictCounts.overrides++;
    const eff = ch || (c.suggested === 'replace' ? 'archive' : 'live');
    conflictCounts[eff]++;
  }

  const fmtConflictDate = iso => {
    if (!iso) return '—';
    const d = new Date(iso);
    if (Number.isNaN(d.getTime()) || d.getUTCFullYear() <= 1970) return '—';
    return d.toLocaleString(undefined, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' });
  };

  const shortConflictReason = c => {
    const r = c.reason || '';
    if (r.includes('live copy is newer, but archive has more turns')) return 'Live is newer, but archive has more turns';
    if (r.includes('archive appears newer, but live copy has more turns')) return 'Archive is newer, but live has more turns';
    return r;
  };

  const allLive = conflicts.length > 0 && conflicts.every(c => (state.conflictChoices[c.rel] || c.choice || '') === 'live');
  const allArchive = conflicts.length > 0 && conflicts.every(c => (state.conflictChoices[c.rel] || c.choice || '') === 'archive');

  const conflictsHtml = !conflicts.length ? '' : `
    <div class="conflicts-section">
      <div class="conflicts-head">
        <div class="conflicts-title-group">
          <h3 class="sub-heading">Diverged Conflicts (${conflicts.length})</h3>
          <span class="conflicts-summary muted num">${conflictCounts.live} keep live · ${conflictCounts.archive} use archive</span>
        </div>
        <div class="conflicts-bulk-actions" role="group" aria-label="Bulk conflict decisions">
          <button id="conflictAllLiveBtn" class="btn btn-sm btn-secondary" type="button" ${allLive ? 'disabled' : ''}>Keep Live for all</button>
          <button id="conflictAllArchiveBtn" class="btn btn-sm btn-secondary" type="button" ${allArchive ? 'disabled' : ''}>Use Archive for all</button>
          <button id="conflictResetBtn" class="btn btn-sm btn-ghost" type="button" ${conflictCounts.overrides === 0 ? 'disabled' : ''}>Reset to Default</button>
        </div>
      </div>
      <div class="conflict-list">
        ${conflicts.map(c => {
          const sess = c.session_key ? sessByKey.get(c.session_key) : null;
          const prof = c.profile || (sess && sess.Profile) || '';
          const title = c.title || (sess && sess.Title) || pathBaseName(c.rel);
          const proj = c.project || (sess && sess.Project) || '';
          const activeChoice = state.conflictChoices[c.rel] || c.choice || '';
          const liveTurns = c.live_turns || 0;
          const archTurns = c.archive_turns || 0;
          const liveRicher = liveTurns > archTurns;
          const archRicher = archTurns > liveTurns;
          const suggestedLabel = c.suggested === 'replace' ? 'Use Archive' : 'Keep Live';
          const metaParts = [];
          if (prof) metaParts.push(`<span>${esc(appPretty(prof))}</span>`);
          if (proj) metaParts.push(`<span class="conflict-proj" title="${esc(proj)}">${esc(proj)}</span>`);
          metaParts.push(`<code class="conflict-file" title="${esc(c.rel)}">${esc(pathBaseName(c.rel))}</code>`);
          return `<div class="conflict-row${activeChoice ? ' is-overridden' : ''}" data-rel="${esc(c.rel)}">
            <div class="conflict-ident">
              <div class="conflict-title-line">
                ${prof ? `<span class="tool-dot ${appClass(prof)}" aria-hidden="true"></span>` : ''}
                <strong class="conflict-title" title="${esc(title)}">${esc(title)}</strong>
              </div>
              <div class="conflict-meta muted">${metaParts.join('<span aria-hidden="true">·</span>')}</div>
              <div class="conflict-reason muted">${esc(shortConflictReason(c))}</div>
            </div>
            <div class="conflict-compare">
              <div class="conflict-side${liveRicher ? ' is-richer' : ''}">
                <span class="conflict-side-label">Live</span>
                <span class="conflict-turns num">${liveTurns ? `${liveTurns} ${liveTurns === 1 ? 'turn' : 'turns'}` : '?'}</span>
                <span class="conflict-time muted num">${esc(fmtConflictDate(c.live_time))}</span>
              </div>
              <div class="conflict-side${archRicher ? ' is-richer' : ''}">
                <span class="conflict-side-label">Archive</span>
                <span class="conflict-turns num">${archTurns ? `${archTurns} ${archTurns === 1 ? 'turn' : 'turns'}` : '?'}</span>
                <span class="conflict-time muted num">${esc(fmtConflictDate(c.archive_time))}</span>
              </div>
            </div>
            <div class="conflict-decision">
              <div class="seg-group conflict-seg" role="group" aria-label="Decision for ${esc(title)}">
                <button class="seg-btn conflict-seg-btn${activeChoice === '' ? ' active' : ''}" type="button" data-rel="${esc(c.rel)}" data-choice="" aria-pressed="${activeChoice === '' ? 'true' : 'false'}" title="Use suggested default (${esc(suggestedLabel)})">Default</button>
                <button class="seg-btn conflict-seg-btn is-live${activeChoice === 'live' ? ' active' : ''}" type="button" data-rel="${esc(c.rel)}" data-choice="live" aria-pressed="${activeChoice === 'live' ? 'true' : 'false'}">Keep Live</button>
                <button class="seg-btn conflict-seg-btn is-archive${activeChoice === 'archive' ? ' active' : ''}" type="button" data-rel="${esc(c.rel)}" data-choice="archive" aria-pressed="${activeChoice === 'archive' ? 'true' : 'false'}">Use Archive</button>
              </div>
            </div>
          </div>`;
        }).join('')}
      </div>
    </div>`;

  const rootsHtml = (sum.plan || []).map(rp => `<div class="plan-root-row">
    <strong>${esc(appPretty(rp.Profile))}</strong>
    ${ICO.arrowRight}
    <code>${esc(rp.Dir)}</code>
    <span class="muted num">(+${(rp.Add || []).length} add, ${(rp.Replace || []).length} update, ${(rp.Identical || []).length} identical, ${(rp.Kept || []).length} kept)</span>
  </div>`).join('');

  planEl.innerHTML = `
    <div class="summary-strip">
      <div class="stat-pair"><strong>+${sum.added}</strong><span class="muted">add</span></div>
      <div class="stat-pair"><strong>${sum.updated}</strong><span class="muted">update</span></div>
      <div class="stat-pair"><strong>${sum.identical}</strong><span class="muted">identical</span></div>
      <div class="stat-pair"><strong>${sum.kept}</strong><span class="muted">kept live</span></div>
    </div>
    ${rootsHtml}
    ${conflictsHtml}`;

  planEl.querySelectorAll('.conflict-seg-btn').forEach(btn => {
    btn.onclick = () => {
      const rel = btn.dataset.rel;
      const ch = btn.dataset.choice;
      if (ch) state.conflictChoices[rel] = ch;
      else delete state.conflictChoices[rel];
      refreshRestorePlanOnly();
    };
  });

  const bulkSet = ch => {
    for (const c of conflicts) {
      if (ch) state.conflictChoices[c.rel] = ch;
      else delete state.conflictChoices[c.rel];
    }
    refreshRestorePlanOnly();
  };
  document.getElementById('conflictAllLiveBtn')?.addEventListener('click', () => bulkSet('live'));
  document.getElementById('conflictAllArchiveBtn')?.addEventListener('click', () => bulkSet('archive'));
  document.getElementById('conflictResetBtn')?.addEventListener('click', () => bulkSet(''));
}

document.getElementById('applyRestoreBtn').onclick = () => {
  const payload = {
    archive: state.currentArchive.path,
    sessions: Array.from(state.restoreSelected),
    targets: Object.assign({}, state.defaultTargets, state.destTargets),
    policy: document.getElementById('conflictPolicySelect').value,
    conflict_choices: state.conflictChoices,
  };
  runJobModal('Applying Restore', '/api/restore/apply', payload, sum => {
    showModal('Restore Complete', `
      <div class="summary-strip">
        <div class="stat-pair"><strong>+${sum.added}</strong><span class="muted">added</span></div>
        <div class="stat-pair"><strong>${sum.updated}</strong><span class="muted">updated</span></div>
        <div class="stat-pair"><strong>${sum.identical}</strong><span class="muted">identical</span></div>
        <div class="stat-pair"><strong>${sum.kept}</strong><span class="muted">kept live</span></div>
      </div>
      ${sum.journal ? `<p><strong>Undo record:</strong> <code>${esc(sum.journal)}</code></p>` : ''}
      ${(sum.quarantine && sum.quarantine.length) ? `<p><strong>Kept aside:</strong> <code>${esc(sum.quarantine.join(', '))}</code></p>` : ''}
      <p class="muted num">Completed in ${(sum.elapsed_ms / 1000).toFixed(1)}s</p>
    `, [{ label: 'Done', cls: 'btn-primary', onClick: () => { closeModal(); showRestoreStep('restoreStepArchive'); } }]);
  });
};

// ---- HOSTTIER server VIEW

function syncRemoteFieldVisibility() {
  const auth = document.getElementById('remAuth').value;
  const keyField = document.getElementById('remKeyField');
  const pwField = document.getElementById('remPwField');
  if (keyField) keyField.classList.toggle('hidden', auth !== 'key');
  if (pwField) pwField.classList.toggle('hidden', auth === 'key');

  const enc = document.getElementById('remEncrypt').checked;
  const passInput = document.getElementById('remArchPass');
  const passWrap = document.getElementById('remArchPassWrap');
  if (passInput) passInput.disabled = !enc;
  if (passWrap) passWrap.classList.toggle('is-dimmed', !enc);
}

function clearRemoteValidation() {
  document.querySelectorAll('#view-remote .is-invalid').forEach(el => el.classList.remove('is-invalid'));
  const errEl = document.getElementById('remoteFormError');
  if (errEl) {
    errEl.classList.add('hidden');
    errEl.innerHTML = '';
  }
}

function setRemoteFieldError(el, msg) {
  if (el) {
    el.classList.add('is-invalid');
    if (typeof el.focus === 'function') el.focus();
  }
  const errEl = document.getElementById('remoteFormError');
  if (errEl) {
    errEl.innerHTML = `${ICO.danger}<span>${esc(msg)}</span>`;
    errEl.classList.remove('hidden');
  }
}

function validateRemoteForm(requireHost) {
  clearRemoteValidation();
  const enabled = document.getElementById('remEnabled').checked;
  const hostEl = document.getElementById('remHost');
  const portEl = document.getElementById('remPort');
  const userEl = document.getElementById('remUser');
  const dirEl = document.getElementById('remDir');
  const auth = document.getElementById('remAuth').value;
  const keyEl = document.getElementById('remKeyPath');
  const enc = document.getElementById('remEncrypt').checked;
  const archPassEl = document.getElementById('remArchPass');
  const keepEl = document.getElementById('remKeepLast');

  const portRaw = portEl.value.trim();
  const port = parseInt(portRaw, 10);
  if (!portRaw || Number.isNaN(port) || port < 1 || port > 65535) {
    setRemoteFieldError(portEl, 'SSH port must be between 1 and 65535.');
    return false;
  }
  const keepRaw = keepEl.value.trim();
  const keepLast = parseInt(keepRaw, 10);
  if (keepRaw !== '' && (Number.isNaN(keepLast) || keepLast < 0)) {
    setRemoteFieldError(keepEl, 'Retention must be 0 or a positive number.');
    return false;
  }
  if (requireHost || enabled) {
    if (!hostEl.value.trim()) {
      setRemoteFieldError(hostEl, 'Enter your server Host / IP address.');
      return false;
    }
    if (!userEl.value.trim()) {
      setRemoteFieldError(userEl, 'Enter the SSH username for your server.');
      return false;
    }
    if (!dirEl.value.trim()) {
      setRemoteFieldError(dirEl, 'Enter the remote shared folder path.');
      return false;
    }
    if (auth === 'key' && !keyEl.value.trim()) {
      setRemoteFieldError(keyEl, 'Enter your SSH private key path.');
      return false;
    }
  }
  if (enc) {
    const hasSavedArchPw = !!(state.secrets && state.secrets.has_archive_passphrase);
    if (!archPassEl.value && !hasSavedArchPw) {
      setRemoteFieldError(archPassEl, 'Enter an archive passphrase to enable .tar.zst.enc encryption.');
      return false;
    }
  }
  return true;
}

function renderRemoteForm() {
  const r = (state.config && state.config.remote) || {};
  document.getElementById('remEnabled').checked = !!r.enabled;
  document.getElementById('remHost').value = r.host || '';
  document.getElementById('remPort').value = r.port || 22;
  document.getElementById('remUser').value = r.user || '';
  document.getElementById('remAuth').value = r.auth || 'password';
  document.getElementById('remKeyPath').value = r.key_path || '';
  document.getElementById('remDir').value = r.remote_dir || '/backups/sessionbridge';
  document.getElementById('remEncrypt').checked = !!r.encrypt;
  document.getElementById('remKeepLast').value = r.keep_last || 0;
  document.getElementById('remPwSaved').classList.toggle('hidden', !(state.secrets && state.secrets.has_remote_password));
  document.getElementById('remArchPwSaved').classList.toggle('hidden', !(state.secrets && state.secrets.has_archive_passphrase));
  clearRemoteValidation();
  syncRemoteFieldVisibility();
}

document.getElementById('remAuth').addEventListener('change', () => {
  clearRemoteValidation();
  syncRemoteFieldVisibility();
});
document.getElementById('remEncrypt').addEventListener('change', () => {
  clearRemoteValidation();
  syncRemoteFieldVisibility();
});
document.getElementById('view-remote').addEventListener('input', e => {
  if (e.target instanceof Element && e.target.classList.contains('is-invalid')) {
    e.target.classList.remove('is-invalid');
  }
});

async function saveRemoteConfig() {
  const cfg = Object.assign({}, state.config);
  cfg.remote = {
    enabled: document.getElementById('remEnabled').checked,
    provider: 'HOSTTIER',
    protocol: 'sftp',
    host: document.getElementById('remHost').value.trim(),
    port: parseInt(document.getElementById('remPort').value, 10) || 22,
    user: document.getElementById('remUser').value.trim(),
    auth: document.getElementById('remAuth').value,
    key_path: document.getElementById('remKeyPath').value.trim(),
    remote_dir: document.getElementById('remDir').value.trim() || '/backups/sessionbridge',
    encrypt: document.getElementById('remEncrypt').checked,
    keep_last: parseInt(document.getElementById('remKeepLast').value, 10) || 0,
  };
  const body = { config: cfg };
  const pw = document.getElementById('remPassword').value;
  const apw = document.getElementById('remArchPass').value;
  if (pw) body.remote_password = pw;
  if (apw) body.archive_passphrase = apw;
  const res = await api('/api/config', { method: 'POST', body });
  state.config = res.config;
  state.secrets = res.secrets;
  document.getElementById('remPassword').value = '';
  document.getElementById('remArchPass').value = '';
  renderRemoteForm();
  loadSyncStatus();
}

document.getElementById('saveRemoteBtn').onclick = async () => {
  if (!validateRemoteForm(false)) return;
  const btn = document.getElementById('saveRemoteBtn');
  const badge = document.getElementById('remoteTestBadge');
  btn.disabled = true;
  setBtnLabel(btn, 'Saving…');
  try {
    await saveRemoteConfig();
    badge.innerHTML = '<span class="tag tag-ok">Settings saved</span>';
    notify('Server settings saved.', 'ok');
  } catch (err) {
    setRemoteFieldError(null, err.message);
  } finally {
    btn.disabled = false;
    setBtnLabel(btn, 'Save server settings');
  }
};

document.getElementById('testRemoteBtn').onclick = async () => {
  if (!validateRemoteForm(true)) return;
  const btn = document.getElementById('testRemoteBtn');
  const badge = document.getElementById('remoteTestBadge');
  btn.disabled = true;
  setBtnLabel(btn, 'Testing…');
  badge.innerHTML = '<span class="tag">Testing connection…</span>';
  try {
    await saveRemoteConfig();
    const res = await api('/api/remote/test', { method: 'POST' });
    badge.innerHTML = `<span class="tag tag-ok num">Connected · ${res.latency_ms} ms · ${res.writable ? 'writable' : 'read-only'}</span>`;
    loadRemoteList();
  } catch (err) {
    badge.innerHTML = `<span class="tag tag-err">${esc(err.message)}</span>`;
  } finally {
    btn.disabled = false;
    setBtnLabel(btn, 'Test Connection');
  }
};

document.getElementById('refreshRemoteListBtn').onclick = loadRemoteList;

async function loadRemoteList() {
  const el = document.getElementById('remoteArchivesTable');
  const refreshBtn = document.getElementById('refreshRemoteListBtn');
  if (!state.config || !state.config.remote || !state.config.remote.host) {
    el.innerHTML = renderEmptyState(
      ICO.cloud,
      'Your server is not set up yet',
      'Enter your server address, username and credentials above, then click Test Connection.'
    );
    return;
  }
  if (refreshBtn) refreshBtn.disabled = true;
  el.innerHTML = '<div class="archive-loading muted">Listing backups on your server…</div>';
  try {
    const res = await api('/api/archives?source=remote');
    const list = res.remote || [];
    state.remoteArchives = list;
    if (!list.length) {
      el.innerHTML = renderEmptyState(
        ICO.cloud,
        'No remote archives yet',
        'Enable “Upload to your server” when backing up to sync archives to your shared remote folder.'
      );
      return;
    }
    const rowsHTML = list.map((r, idx) => {
      const mf = r.manifest || null;
      const sessions = (mf && mf.sessions) || [];
      const hasSessions = sessions.length > 0;
      const noiseCount = sessions.filter(s => !!classifyArchiveSessionNoise(s)).length;
      return `<div class="remote-arch-row">
        <div class="remote-arch-name">
          <code class="archive-filename" title="${esc(r.name)}">${esc(r.name)}</code>
          ${noiseCount > 0 ? `<span class="tag tag-warn-quiet">${noiseCount} noise</span>` : ''}
        </div>
        <div class="remote-arch-chats num" data-label="Chats">${hasSessions ? sessions.length : '—'}</div>
        <div class="remote-arch-size num" data-label="Size">${fmtSize(r.size)}</div>
        <div class="remote-arch-date num" data-label="Modified">${fmtDate(mf ? mf.created_utc : r.mod_time)}</div>
        <div class="remote-arch-enc" data-label="Encryption">${r.encrypted ? '<span class="tag tag-accent">Encrypted</span>' : '<span class="tag tag-noise">Plain</span>'}</div>
        <div class="remote-arch-actions">
          <button class="btn btn-sm btn-ghost btn-icon-only btn-danger-ghost rem-del-btn" type="button" data-idx="${idx}" title="Delete remote archive" aria-label="Delete ${esc(r.name)}">${ICO.trash}</button>
          ${hasSessions ? `<span class="act-sep" aria-hidden="true"></span><button class="btn btn-sm btn-secondary rem-clean-btn" type="button" data-idx="${idx}">${ICO.clean}<span>Clean…</span></button>` : ''}
        </div>
      </div>`;
    }).join('');

    el.innerHTML = `<div class="remote-arch-list">
      <div class="remote-arch-head">
        <span>Archive</span>
        <span class="num-col">Chats</span>
        <span class="num-col">Size</span>
        <span>Modified</span>
        <span>Format</span>
        <span class="act-col">Actions</span>
      </div>
      ${rowsHTML}
    </div>`;

    el.querySelectorAll('.rem-clean-btn').forEach(b => {
      b.onclick = () => openCleanArchiveModal(state.remoteArchives[b.dataset.idx], true);
    });
    el.querySelectorAll('.rem-del-btn').forEach(b => {
      b.onclick = () => {
        const ra = state.remoteArchives[b.dataset.idx];
        showModal('Delete Remote Archive', `<p>Remove <code>${esc(ra.name)}</code> from your server?</p>`, [
          { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
          { label: 'Delete Remote File', cls: 'btn-danger', onClick: async () => {
            await api('/api/remote/delete', { method: 'POST', body: { name: ra.name } });
            closeModal();
            notify(`Deleted remote archive ${ra.name}`, 'ok');
            loadRemoteList();
            loadSyncStatus();
          } },
        ], { danger: true });
      };
    });
  } catch (err) {
    el.innerHTML = `<div class="danger-banner panel-notice">
      ${ICO.danger}
      <div class="remote-err-body">
        <div>${esc(err.message)}</div>
        <button id="retryRemoteListBtn" class="btn btn-sm btn-secondary" type="button">Try again</button>
      </div>
    </div>`;
    const retry = document.getElementById('retryRemoteListBtn');
    if (retry) retry.onclick = loadRemoteList;
  } finally {
    if (refreshBtn) refreshBtn.disabled = false;
  }
}

// ---- HISTORY & ROLLBACK VIEW

document.getElementById('refreshHistoryBtn').onclick = loadHistory;
document.getElementById('cleanQuarantineBtn').onclick = async () => {
  const preview = await api('/api/clean', { method: 'POST', body: { older_than_days: 7, yes: false } });
  if (!preview.items || !preview.items.length) {
    notify('No undo files older than 7 days.', 'ok');
    return;
  }
  showModal('Clear old undo files', `<p>Delete ${preview.items.length} undo file set(s) older than 7 days, freeing <strong>${fmtSize(preview.total_bytes)}</strong>?</p>`, [
    { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
    { label: 'Delete Permanently', cls: 'btn-danger', onClick: async () => {
      const done = await api('/api/clean', { method: 'POST', body: { older_than_days: 7, yes: true } });
      closeModal();
      notify(`Removed ${done.removed} item(s).`, 'ok');
      loadHistory();
    } },
  ], { danger: true });
};

async function loadHistory() {
  const res = await api('/api/history');
  const jEl = document.getElementById('journalsList');
  const hEl = document.getElementById('historyTable');

  const journals = res.journals || [];
  jEl.innerHTML = !journals.length
    ? renderEmptyState(ICO.history, 'Nothing to undo yet', 'Every restore you run can be undone from here.')
    : `<table class="tbl"><thead><tr><th>Time</th><th>Archive</th><th>Changes</th><th>Action</th></tr></thead><tbody>` +
      journals.map(j => `<tr>
        <td data-label="Time">${fmtDate(j.timestamp)}</td>
        <td data-label="Archive">${pathCell(j.archive)}</td>
        <td data-label="Changes">${j.moves} moves · ${j.added} added · ${j.db_restores} DB(s)</td>
        <td data-label="Action"><button class="btn btn-sm btn-secondary rb-btn" type="button" data-j="${esc(j.path)}">Undo…</button></td>
      </tr>`).join('') + '</tbody></table>';

  jEl.querySelectorAll('.rb-btn').forEach(btn => {
    btn.onclick = async () => {
      const dry = await api('/api/rollback', { method: 'POST', body: { journal: btn.dataset.j, yes: false } });
      showModal('Undo this restore', `
        <p>Reverse the restore recorded in <code>${esc(btn.dataset.j)}</code>?</p>
        <div class="summary-strip">
          <div class="stat-pair"><strong>${dry.moves_undone}</strong><span class="muted">moves to undo</span></div>
          <div class="stat-pair"><strong>${dry.added_moved}</strong><span class="muted">added to move aside</span></div>
          <div class="stat-pair"><strong>${dry.dbs_restored}</strong><span class="muted">DB snapshots</span></div>
        </div>
      `, [
        { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
        { label: 'Undo restore', cls: 'btn-primary', onClick: () => {
          runJobModal('Undoing restore', '/api/rollback', { journal: btn.dataset.j, yes: true }, r => {
            showModal('Restore undone', `<p>Reversed ${r.moves_undone} move(s) and restored ${r.dbs_restored} database snapshot(s).</p>`, [{ label: 'OK', cls: 'btn-primary', onClick: () => { closeModal(); loadHistory(); } }]);
          });
        } },
      ]);
    };
  });

  const ents = res.entries || [];
  const clearBtn = document.getElementById('clearHistoryBtn');
  if (clearBtn) clearBtn.disabled = !ents.length;
  hEl.innerHTML = !ents.length
    ? renderEmptyState(ICO.history, 'No operation log entries', 'Backups, restores, verifications, and session deletions will appear here.')
    : `<table class="tbl"><thead><tr><th>Time</th><th>Operation</th><th>Status</th><th>Target</th><th>Details</th></tr></thead><tbody>` +
      ents.map(e => `<tr>
        <td data-label="Time">${fmtDate(e.timestamp)}</td>
        <td data-label="Operation">${esc(e.kind)}</td>
        <td data-label="Status"><span class="tag ${e.status === 'ok' ? 'tag-ok' : 'tag-err'}">${esc(e.status)}</span></td>
        <td data-label="Target">${pathCell(e.archive || e.remote || e.journal || '')}</td>
        <td data-label="Details" class="muted">${e.error ? esc(e.error) : (e.size_bytes ? fmtSize(e.size_bytes) : '')}</td>
      </tr>`).join('') + '</tbody></table>';
}

const clearHistoryBtn = document.getElementById('clearHistoryBtn');
if (clearHistoryBtn) {
  clearHistoryBtn.onclick = () => {
    showModal('Clear Operation Log', `
      <p>Clear all recorded entries from your operation log?</p>
      <p class="muted">Your local archives, AI conversations, and undo records will not be affected.</p>
    `, [
      { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
      { label: 'Clear Log', id: 'confirmClearHistoryBtn', cls: 'btn-danger', onClick: async () => {
        const btn = document.getElementById('confirmClearHistoryBtn');
        btn.disabled = true;
        btn.textContent = 'Clearing…';
        try {
          await api('/api/history/clear', { method: 'POST', body: {} });
          closeModal();
          notify('Operation log cleared', 'ok');
          await loadHistory();
        } catch (err) {
          btn.disabled = false;
          btn.textContent = 'Clear Log';
          notify(err.message, 'err');
        }
      } },
    ], { danger: true });
  };
}

// ---- PATHS & PRESETS VIEW

function renderSettings() {
  if (!state.config) return;
  document.getElementById('prefUIMode').value = state.config.ui_mode || 'gui';
  document.getElementById('prefTempDir').value = state.config.temp_dir || '';

  const rootsEl = document.getElementById('rootsList');
  rootsEl.innerHTML = `<div class="roots-stack">${state.profiles.map(p => p.roots.map(r => {
    const key = `${p.name}.${r.id}`;
    const ov = (state.config.overrides && state.config.overrides[key]) || '';
    return `<div class="dest-row">
      <label class="field-label">${esc(appPretty(p.name))} (${esc(r.id)})</label>
      <div class="input-group grow">
        <input type="text" class="ov-inp" data-key="${esc(key)}" value="${esc(ov)}" placeholder="${esc(r.path || '(not detected)')}">
        <button class="btn btn-sm btn-secondary ov-browse" type="button" data-key="${esc(key)}">Browse</button>
      </div>
    </div>`;
  }).join('')).join('')}</div>`;

  rootsEl.querySelectorAll('.ov-browse').forEach(btn => {
    btn.onclick = () => {
      const inp = btn.closest('.dest-row')?.querySelector('.ov-inp');
      if (inp) pickFolder(inp.value || inp.placeholder, p => { inp.value = p; });
    };
  });

  const pmEl = document.getElementById('pathMapList');
  const pairs = state.config.pathmap || [];
  pmEl.innerHTML = !pairs.length
    ? renderEmptyState(ICO.sliders, 'No matching folders yet', 'Tell SessionBridge that a folder on Windows is the same project as a folder on Linux, so chats land in the right place.')
    : `<table class="tbl"><thead><tr><th>Windows</th><th>Omarchy Linux</th><th>Action</th></tr></thead><tbody>` +
      pairs.map((p, i) => `<tr>
        <td data-label="Windows"><code>${esc(p.windows)}</code></td>
        <td data-label="Omarchy Linux"><code>${esc(p.linux)}</code></td>
        <td data-label="Action"><button class="btn btn-sm btn-ghost pm-del" type="button" data-i="${i}">Remove</button></td>
      </tr>`).join('') +
      '</tbody></table>';
  pmEl.querySelectorAll('.pm-del').forEach(btn => {
    btn.onclick = async () => {
      const next = (state.config.pathmap || []).filter((_, i) => i !== Number(btn.dataset.i));
      const res = await api('/api/pathmap', { method: 'POST', body: { replace: true, pairs: next } });
      state.config.pathmap = res.pathmap;
      renderSettings();
    };
  });

  const prEl = document.getElementById('presetsList');
  const presets = Object.values(state.config.presets || {});
  prEl.innerHTML = !presets.length
    ? renderEmptyState(ICO.sliders, 'No saved presets yet', 'Save a named backup preset below to add one-click run buttons to the Sessions &amp; Back up header.')
    : presets.map(p => `<div class="check-item">
      <div class="check-item-main">
        <div><strong>${esc(p.name)}</strong> · ${p.upload ? 'This computer + your server' : 'Local'} · ${p.verify ? 'Verify' : 'No verify'}</div>
      </div>
      <div class="check-item-actions">
        <button class="btn btn-sm btn-primary pr-run" type="button" data-name="${esc(p.name)}">Run</button>
        <button class="btn btn-sm btn-ghost pr-del" type="button" data-name="${esc(p.name)}">Delete</button>
      </div>
    </div>`).join('');
  prEl.querySelectorAll('.pr-run').forEach(b => {
    b.onclick = () => runJobModal(`Running Preset: ${b.dataset.name}`, '/api/presets/run', { name: b.dataset.name }, showBackupResult);
  });
  prEl.querySelectorAll('.pr-del').forEach(b => {
    b.onclick = async () => {
      const res = await api('/api/presets', { method: 'POST', body: { delete: b.dataset.name } });
      state.config.presets = res.presets;
      populateBackupControls();
      renderSettings();
    };
  });
}

document.getElementById('addPathMapBtn').onclick = async () => {
  const windows = document.getElementById('pmWin').value.trim();
  const linux = document.getElementById('pmLin').value.trim();
  if (!windows || !linux) return;
  const res = await api('/api/pathmap', { method: 'POST', body: { windows, linux } });
  state.config.pathmap = res.pathmap;
  document.getElementById('pmWin').value = '';
  document.getElementById('pmLin').value = '';
  renderSettings();
  notify('Matching folders added.', 'ok');
};

document.getElementById('addPresetBtn').onclick = async () => {
  const name = document.getElementById('presetName').value.trim();
  if (!name) return;
  const preset = {
    name,
    direction: 'backup',
    dest: document.getElementById('backupDestInput').value.trim() || state.config.dest,
    upload: document.getElementById('presetUpload').checked,
    verify: document.getElementById('presetVerify').checked,
  };
  const res = await api('/api/presets', { method: 'POST', body: { preset } });
  state.config.presets = res.presets;
  document.getElementById('presetName').value = '';
  populateBackupControls();
  renderSettings();
  notify(`Preset "${name}" saved.`, 'ok');
};

document.getElementById('saveSettingsBtn').onclick = async () => {
  const cfg = Object.assign({}, state.config);
  cfg.ui_mode = document.getElementById('prefUIMode').value;
  cfg.temp_dir = document.getElementById('prefTempDir').value.trim();
  cfg.dest = document.getElementById('backupDestInput').value.trim() || cfg.dest;
  const overrides = {};
  document.querySelectorAll('.ov-inp').forEach(inp => {
    const v = inp.value.trim();
    if (v) overrides[inp.dataset.key] = v;
  });
  cfg.overrides = overrides;
  const res = await api('/api/config', { method: 'POST', body: { config: cfg } });
  state.config = res.config;
  notify('Settings saved.', 'ok');
};

// ---- CROSS-DEVICE SYNC & AUTO-PUSH QoL

let latestSyncStatus = null;

function applySessionVPSTag(el, key) {
  if (!el) return;
  if (!latestSyncStatus || !latestSyncStatus.configured || !latestSyncStatus.folder_live) {
    el.className = 'sess-vps-placeholder';
    el.textContent = '';
    return;
  }
  const stMap = latestSyncStatus.backed_up_status || {};
  const status = stMap[key];
  if (status === 'synced') {
    el.className = 'tag tag-ok sess-vps-tag';
    el.textContent = 'On server';
  } else if (status === 'outdated') {
    el.className = 'tag tag-warn sess-vps-tag';
    el.textContent = 'Updated';
  } else {
    el.className = 'tag sess-vps-tag sess-vps-local';
    el.textContent = 'Local only';
  }
}

function refreshSessionVPSTags() {
  for (const [key, row] of backupDom.sessRows.entries()) {
    const slot = row.querySelector('.sess-vps-tag, .sess-vps-placeholder');
    applySessionVPSTag(slot, key);
  }
}

// Every status refresh also refreshes Home, which reads latestSyncStatus.
async function loadSyncStatus(showToastOnDone = false) {
  try {
    await loadSyncStatusBar(showToastOnDone);
  } finally {
    renderHome();
  }
}

async function loadSyncStatusBar(showToastOnDone = false) {
  const bar = document.getElementById('syncStatusBar');
  const pill = document.getElementById('syncLivePill');
  const pillTxt = document.getElementById('syncLiveText');
  const folderEl = document.getElementById('syncFolderPath');
  const detEl = document.getElementById('syncStatusDetail');
  const syncBtn = document.getElementById('syncNowBtn');
  if (!bar) return;

  const rem = state.config && state.config.remote;
  if (!rem || !rem.host || !rem.enabled) {
    bar.classList.add('hidden');
    latestSyncStatus = null;
    refreshSessionVPSTags();
    syncBackupSelectionUI();
    return;
  }
  bar.classList.remove('hidden');
  pill.className = 'status-chip status-warn';
  pillTxt.textContent = 'Checking…';
  folderEl.textContent = `${rem.host} · ${rem.remote_dir || '/backups/sessionbridge'}`;
  detEl.textContent = 'Verifying live folder & archive index…';

  try {
    const st = await api('/api/sync/status');
    latestSyncStatus = st;
    if (!st.configured) {
      bar.classList.add('hidden');
      refreshSessionVPSTags();
      return;
    }

    const rdir = st.remote_dir || rem.remote_dir || '/backups/sessionbridge';
    folderEl.textContent = st.folder_live
      ? `${st.remote_host} · ${rdir} (${st.latency_ms} ms)`
      : `${st.remote_host} · ${rdir}`;

    if (!st.folder_live) {
      pill.className = 'status-chip status-err';
      pillTxt.textContent = 'Server offline';
      detEl.textContent = st.error || 'Could not reach your server.';
    } else if (!st.folder_writable) {
      pill.className = 'status-chip status-warn';
      pillTxt.textContent = 'Read-Only';
      detEl.textContent = 'Connected to folder, but write check failed.';
    } else {
      pill.className = 'status-chip status-ok';
      pillTxt.textContent = 'Server online';

      const backed = st.backed_up_count || 0;
      const total = st.total_local || 0;
      const pullN = (st.remote_newer || []).length;
      const parts = [];
      if (st.remote_archives > 0 && st.latest_backup_at) {
        parts.push(`Last backup: ${fmtDate(st.latest_backup_at)}`);
        parts.push(`${backed} of ${total} local sessions on your server`);
      } else {
        parts.push('No backups in this folder yet');
        parts.push(`0 of ${total} local sessions on your server`);
      }
      if (pullN > 0) parts.push(`${pullN} update(s) ready from another device`);
      detEl.textContent = parts.join(' · ');

      if (pullN > 0) {
        syncBtn.className = 'btn btn-sm btn-primary';
        syncBtn.textContent = `Pull ${pullN} Update(s)`;
      } else {
        syncBtn.className = 'btn btn-sm btn-secondary';
        syncBtn.textContent = 'Sync…';
      }
    }
    refreshSessionVPSTags();
    syncBackupSelectionUI();
    if (showToastOnDone) notify('Server status updated.', 'ok');
  } catch (err) {
    latestSyncStatus = null;
    pill.className = 'status-chip status-err';
    pillTxt.textContent = 'Server offline';
    detEl.textContent = err.message;
    refreshSessionVPSTags();
  }
}

document.getElementById('renameRemoteDirBtn').onclick = () => {
  const curDir = (state.config && state.config.remote && state.config.remote.remote_dir) || '/home/deploy/sessionbridge-backups';
  showModal('Rename server backup folder', `
    <p>Move your backup folder on <code>${esc(state.config?.remote?.host || '')}</code> to a new path and update SessionBridge settings automatically.</p>
    <div class="confirm-phrase-wrap">
      <label class="field-label" for="renameRemoteDirInput">New remote folder path</label>
      <input id="renameRemoteDirInput" type="text" value="${esc(curDir)}" placeholder="/home/deploy/SessionBridge">
    </div>
  `, [
    { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
    { label: 'Rename on server', id: 'confirmRenameDirBtn', cls: 'btn-primary', onClick: async () => {
      const inp = document.getElementById('renameRemoteDirInput');
      const btn = document.getElementById('confirmRenameDirBtn');
      const newDir = inp.value.trim();
      if (!newDir) return;
      btn.disabled = true;
      btn.textContent = 'Renaming…';
      try {
        const res = await api('/api/remote/rename-dir', { method: 'POST', body: { new_dir: newDir } });
        state.config = res.config;
        renderRemoteForm();
        closeModal();
        notify(`Server folder set to ${res.remote_dir}`, 'ok');
        await loadSyncStatus();
      } catch (err) {
        btn.disabled = false;
        btn.textContent = 'Rename on server';
        notify(err.message, 'err');
      }
    } },
  ]);
  const inp = document.getElementById('renameRemoteDirInput');
  if (inp) {
    inp.focus();
    inp.select();
  }
};

document.getElementById('checkSyncBtn').onclick = () => loadSyncStatus(true);

document.getElementById('syncNowBtn').onclick = async () => {
  if (!latestSyncStatus) await loadSyncStatus();
  const st = latestSyncStatus;
  if (!st || !st.configured) {
    notify('Set up your server first, on the Your server page.', 'err');
    return;
  }
  const pullList = st.remote_newer || [];
  const pushList = st.local_newer || [];
  const selectedList = getSelectedBackupSessions();
  const hasSelected = selectedList.length > 0;
  const selectedBytes = selectedList.reduce((acc, s) => acc + (s.Size || 0), 0);

  const runningWarn = (st.running_apps && st.running_apps.length && pullList.length)
    ? `<div class="warn-banner">${ICO.warn}<div><strong>Running apps are skipped when downloading:</strong> ${esc(st.running_apps.map(appPretty).join(', '))}. Close them to include their sessions. Everything else still syncs, and uploading stays safe while open.</div></div>`
    : '';

  const pullPreview = pullList.length
    ? `<ul class="sync-preview-list">${pullList.slice(0, 5).map(d => {
        const badge = d.needs_map ? 'Pick folder' : (d.reason === 'newer_on_vps' ? 'Updated on server' : 'New on server');
        return `<li><span><strong>${esc(d.title)}</strong> <span class="muted">(${esc(appPretty(d.profile))})</span></span><span class="muted">${esc(badge)}</span></li>`;
      }).join('')}${pullList.length > 5 ? `<li class="muted">+${pullList.length - 5} more on your server</li>` : ''}</ul>`
    : '';

  const renderPushPreview = (items, isSelectedList) => {
    if (!items.length) return '';
    return items.slice(0, 5).map(s => {
      const title = isSelectedList ? s.Title : s.title;
      const profile = isSelectedList ? s.Profile : s.profile;
      const right = isSelectedList ? fmtSize(s.Size || 0) : (s.reason === 'newer_locally' ? 'Newer here' : 'Not on server yet');
      return `<li><span><strong>${esc(title)}</strong> <span class="muted">(${esc(appPretty(profile))})</span></span><span class="muted">${esc(right)}</span></li>`;
    }).join('') + (items.length > 5 ? `<li class="muted">+${items.length - 5} more</li>` : '');
  };

  const canPull = pullList.length > 0;
  const canPush = hasSelected || pushList.length > 0;

  const scopeHTML = hasSelected
    ? `<div class="sync-scope-group">
        <label class="check-inline"><input type="radio" name="syncPushScope" value="selected" checked> Upload the <strong>${selectedList.length} selected</strong> conversation(s) (${fmtSize(selectedBytes)})</label>
        ${pushList.length ? `<label class="check-inline"><input type="radio" name="syncPushScope" value="all"> Upload all <strong>${pushList.length} unsynced</strong> local conversation(s)</label>` : ''}
      </div>`
    : '';

  showModal('Sync with your server', `
    ${runningWarn}
    <div class="sync-card">
      <div class="sync-card-head">
        <label class="check-inline">
          <input type="checkbox" id="syncPullChk" ${canPull ? 'checked' : 'disabled'}>
          <span><strong>From your server to this computer</strong></span>
        </label>
        <span class="tag ${canPull ? 'tag-accent' : ''}">${canPull ? `${pullList.length} update${pullList.length === 1 ? '' : 's'}` : 'Up to date'}</span>
      </div>
      <p class="sync-card-sub">${canPull ? 'Download new or updated conversations stored on your server.' : 'No newer conversations waiting on your server.'}</p>
      ${pullPreview}
    </div>
    <div class="sync-card">
      <div class="sync-card-head">
        <label class="check-inline">
          <input type="checkbox" id="syncPushChk" ${canPush ? 'checked' : 'disabled'}>
          <span><strong>From this computer to your server</strong></span>
        </label>
        <span class="tag ${canPush ? 'tag-ok' : ''}">${hasSelected ? `${selectedList.length} selected` : (pushList.length ? `${pushList.length} not on your server` : 'Backed up')}</span>
      </div>
      <p class="sync-card-sub">${canPush ? 'Save a checked backup here and upload it to your server.' : 'Every conversation on this computer is already on your server.'}</p>
      ${scopeHTML}
      ${canPush ? `<ul id="syncPushPreviewList" class="sync-preview-list">${renderPushPreview(hasSelected ? selectedList : pushList, hasSelected)}</ul>` : ''}
    </div>
  `, [
    { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
    { label: 'Upload', id: 'confirmSyncRunBtn', cls: 'btn-primary', onClick: () => {
      const pull = document.getElementById('syncPullChk').checked;
      const push = document.getElementById('syncPushChk').checked;
      if (!pull && !push) return;
      const scopeEl = document.querySelector('input[name="syncPushScope"]:checked');
      const useSelected = push && hasSelected && (!scopeEl || scopeEl.value === 'selected');
      const payload = { pull, push };
      if (useSelected) {
        payload.sessions = selectedList.map(s => s.Key);
      }
      runJobModal('Syncing with your server', '/api/sync/run', payload, async res => {
        await loadBackupSessions();
        await loadSyncStatus();
        const pmNote = res.pathmap ? `${res.pathmap.added_local} pulled / ${res.pathmap.added_remote} shared` : '';
        const warnHtml = (res.warnings && res.warnings.length)
          ? `<div class="warn-banner">${ICO.warn}<div>${res.warnings.map(esc).join('<br>')}</div></div>`
          : '';
        showModal('Sync Complete', `
          ${warnHtml}
          <div class="summary-strip">
            <div class="stat-pair"><strong>${res.pulled_sessions}</strong><span class="muted">downloaded</span></div>
            <div class="stat-pair"><strong>${res.pulled_added + res.pulled_updated}</strong><span class="muted">files updated</span></div>
            <div class="stat-pair"><strong>${res.pushed ? res.pushed_sessions : 0}</strong><span class="muted">uploaded</span></div>
          </div>
          ${res.pushed_archive ? `<p><strong>Saved to your server:</strong> <code>${esc(res.pushed_archive)}</code></p>` : ''}
          ${pmNote && (res.pathmap.added_local || res.pathmap.added_remote) ? `<p class="muted">Folder mappings synced (${esc(pmNote)})</p>` : ''}
          <p class="muted num">Completed in ${(res.elapsed_ms / 1000).toFixed(1)}s</p>
        `, [{ label: 'Done', cls: 'btn-primary', onClick: closeModal }]);
      });
    } },
  ]);

  const updateSyncModalState = () => {
    const pull = document.getElementById('syncPullChk').checked;
    const push = document.getElementById('syncPushChk').checked;
    const scopeEl = document.querySelector('input[name="syncPushScope"]:checked');
    const useSelected = hasSelected && (!scopeEl || scopeEl.value === 'selected');
    const listEl = document.getElementById('syncPushPreviewList');
    if (listEl) {
      listEl.innerHTML = renderPushPreview(useSelected ? selectedList : pushList, useSelected);
    }
    const btn = document.getElementById('confirmSyncRunBtn');
    if (!btn) return;
    if (!pull && !push) {
      btn.disabled = true;
      btn.textContent = 'Select an Action';
    } else if (pull && push) {
      btn.disabled = false;
      btn.textContent = 'Sync Both Ways';
    } else if (push) {
      btn.disabled = false;
      btn.textContent = useSelected
        ? `Upload ${selectedList.length} Selected`
        : `Upload ${pushList.length} to your server`;
    } else {
      btn.disabled = false;
      btn.textContent = `Download ${pullList.length} from your server`;
    }
  };

  document.getElementById('syncPullChk').onchange = updateSyncModalState;
  document.getElementById('syncPushChk').onchange = updateSyncModalState;
  document.querySelectorAll('input[name="syncPushScope"]').forEach(r => {
    r.onchange = updateSyncModalState;
  });
  updateSyncModalState();
};

document.getElementById('syncPathMapBtn').onclick = async () => {
  try {
    const res = await api('/api/pathmap/sync', { method: 'POST', body: {} });
    state.config.pathmap = res.pairs || [];
    renderSettings();
    loadSyncStatus();
    notify(`Matching folders synced: ${state.config.pathmap.length} pair(s) (+${res.added_local} local, +${res.added_remote} remote).`, 'ok');
  } catch (err) {
    notify(err.message, 'err');
  }
};

async function loadAutoSyncStatus() {
  const badge = document.getElementById('autoSyncBadge');
  const det = document.getElementById('autoSyncDetail');
  const sel = document.getElementById('autoSyncInterval');
  const btn = document.getElementById('toggleAutoSyncBtn');
  if (!badge) return;
  try {
    const st = await api('/api/autosync');
    if (!st.supported) {
      badge.className = 'tag';
      badge.textContent = 'Unsupported OS';
      det.textContent = st.detail || 'Scheduler not supported on this OS';
      btn.disabled = true;
      return;
    }
    if (st.interval_minutes) sel.value = String(st.interval_minutes);
    if (st.installed && st.active) {
      badge.className = 'tag tag-ok num';
      badge.textContent = `Active · every ${st.interval_minutes}m`;
      det.textContent = st.unit_path ? `Unit: ${st.unit_path}` : 'Automatic upload is on';
      btn.className = 'btn btn-sm btn-secondary';
      btn.textContent = 'Turn off';
      btn.dataset.installed = 'true';
    } else if (st.installed) {
      badge.className = 'tag tag-warn num';
      badge.textContent = st.detail || 'Installed (inactive)';
      det.textContent = st.unit_path || 'Background scheduler installed';
      btn.className = 'btn btn-sm btn-primary';
      btn.textContent = 'Turn on again';
      btn.dataset.installed = 'false';
    } else {
      badge.className = 'tag';
      badge.textContent = 'Disabled';
      det.textContent = 'Every 30 minutes SessionBridge offers to upload changed chats. It always asks first.';
      btn.className = 'btn btn-sm btn-secondary';
      btn.textContent = 'Turn on';
      btn.dataset.installed = 'false';
    }
  } catch (err) {
    badge.className = 'tag tag-err';
    badge.textContent = 'Error';
    det.textContent = err.message;
  }
}

document.getElementById('toggleAutoSyncBtn').onclick = async () => {
  const btn = document.getElementById('toggleAutoSyncBtn');
  const currentlyActive = btn.dataset.installed === 'true';
  const intervalMinutes = parseInt(document.getElementById('autoSyncInterval').value, 10) || 30;
  try {
    await api('/api/autosync', {
      method: 'POST',
      body: { enabled: !currentlyActive, interval_minutes: intervalMinutes },
    });
    await loadAutoSyncStatus();
    notify(currentlyActive ? 'Automatic sync is off.' : `Automatic sync is on (every ${intervalMinutes} minutes). SessionBridge will ask before each upload.`, 'ok');
    loadHomeAuto();
  } catch (err) {
    notify(err.message, 'err');
  }
};

// ---- Home: one status, one button, plain words

function plural(n, one, many) {
  return `${n} ${n === 1 ? one : many}`;
}

function serverConfigured() {
  const r = state.config && state.config.remote;
  return !!(r && r.host);
}

function homeSet(icon, headline, detail, action, actionLabel, enabled = true) {
  document.getElementById('homeIcon').innerHTML = icon;
  document.getElementById('homeHeadline').textContent = headline;
  document.getElementById('homeDetail').textContent = detail;
  const btn = document.getElementById('homeActionBtn');
  setBtnLabel(btn, actionLabel);
  btn.disabled = !enabled;
  btn.onclick = action;
}

function renderHome() {
  if (!document.getElementById('view-home')) return;
  const sessions = state.backupSessions || [];
  const notes = document.getElementById('homeNotes');
  notes.innerHTML = '';

  // Chats per app on this computer (skip empty & noise sessions so Home matches SyncStatus)
  const byApp = new Map();
  for (const s of sessions) {
    if (s.NoiseReason) continue;
    const cur = byApp.get(s.Profile) || { n: 0, last: '' };
    cur.n++;
    if (s.Updated && s.Updated > cur.last) cur.last = s.Updated;
    byApp.set(s.Profile, cur);
  }
  const apps = document.getElementById('homeApps');
  apps.innerHTML = byApp.size
    ? [...byApp.entries()].sort((a, b) => b[1].n - a[1].n).map(([p, v]) => `
        <li><span class="app-tag ${appClass(p)}">${APP_MARK[appClass(p) === 'app-claude' ? 'claude' : 'ag']}${esc(appPretty(p))}</span>
        <span class="home-app-count">${plural(v.n, 'chat', 'chats')}</span>
        <span class="muted">${v.last ? 'last changed ' + fmtDate(v.last) : ''}</span></li>`).join('')
    : `<li class="muted">No Claude or Antigravity chats found on this computer yet.</li>`;

  if (!serverConfigured()) {
    homeSet(ICO.cloud, 'Connect your server to start syncing',
      'SessionBridge keeps your Claude and Antigravity chats the same on every computer, through a server you own.',
      openSetupWizard, 'Set up your server');
    return;
  }
  const st = latestSyncStatus;
  if (!st) {
    homeSet(ICO.cloud, 'Checking your server…', '', null, 'Sync now', false);
    return;
  }
  if (!st.folder_live) {
    homeSet(ICO.warn, 'Can’t reach your server',
      'Check your internet connection. If it keeps happening, open Your server and click Test Connection.',
      () => loadSyncStatus(true), 'Try again');
    return;
  }
  const running = new Set(st.running_apps || []);
  const pull = st.remote_newer || [];
  const bringIn = pull.filter(d => !d.needs_map && !running.has(d.profile));
  const waiting = pull.filter(d => !d.needs_map && running.has(d.profile));
  const needsFolder = pull.filter(d => d.needs_map);
  const up = st.local_newer || [];

  if (waiting.length) {
    const names = [...new Set(waiting.map(d => appPretty(d.profile)))].join(' and ');
    notes.innerHTML += `<div class="warn-banner">${ICO.warn}<div>${esc(names)} is open, so ${plural(waiting.length, 'newer chat waits', 'newer chats wait')} until you close it.</div></div>`;
  }
  if (needsFolder.length) {
    notes.innerHTML += `<div class="warn-banner">${ICO.warn}<div>${plural(needsFolder.length, 'chat comes', 'chats come')} from a folder this computer doesn’t know yet. Add it under Settings → Matching folders.</div></div>`;
  }
  const last = st.latest_backup_at ? `Last upload ${fmtDate(st.latest_backup_at)}` : 'Nothing uploaded yet';
  if (!bringIn.length && !up.length) {
    homeSet(ICO.ok, 'All your chats are synced', `${last} · ${plural(st.total_local || 0, 'chat', 'chats')} on this computer`, homeSync, 'Sync now');
    return;
  }
  const parts = [];
  if (up.length) parts.push(`${plural(up.length, 'chat', 'chats')} to upload`);
  if (bringIn.length) parts.push(`${bringIn.length} to bring in`);
  homeSet(ICO.arrowUp, parts.join(' · '), last, homeSync, 'Sync now');
}

async function homeSync() {
  let st;
  try {
    st = await api('/api/sync/status');
    latestSyncStatus = st;
  } catch (err) {
    notify(err.message, 'err');
    return;
  }
  renderHome();
  if (!st.folder_live) return;
  const running = new Set(st.running_apps || []);
  const bringIn = (st.remote_newer || []).filter(d => !d.needs_map && !running.has(d.profile));
  const up = st.local_newer || [];
  if (!bringIn.length && !up.length) {
    notify('Everything is already synced.', 'ok');
    return;
  }
  const rows = [];
  if (up.length) rows.push(`<li>${ICO.arrowUp}<span>Upload <strong>${plural(up.length, 'chat', 'chats')}</strong> to your server</span></li>`);
  if (bringIn.length) rows.push(`<li><span class="flip">${ICO.arrowUp}</span><span>Bring in <strong>${plural(bringIn.length, 'newer chat', 'newer chats')}</strong> from your other computer</span></li>`);
  showModal('Sync your chats?', `
    <ul class="home-plan">${rows.join('')}</ul>
    <p class="muted">Nothing is deleted. If a chat changed on both computers, the newer copy is kept and the other is saved so you can undo.</p>
  `, [
    { label: 'Not now', cls: 'btn-ghost', onClick: closeModal },
    { label: 'Sync now', cls: 'btn-primary', onClick: () => {
      runJobModal('Syncing your chats', '/api/sync/run', { pull: bringIn.length > 0, push: up.length > 0 }, async res => {
        await loadBackupSessions();
        await loadSyncStatus();
        const done = [];
        if (res.pushed) done.push(`uploaded ${plural(res.pushed_sessions, 'chat', 'chats')}`);
        if (res.pulled_sessions) done.push(`brought in ${plural(res.pulled_sessions, 'chat', 'chats')}`);
        const warn = (res.warnings && res.warnings.length)
          ? `<details class="home-details"><summary>${plural(res.warnings.length, 'note', 'notes')}</summary><p class="muted">${res.warnings.map(esc).join('<br>')}</p></details>`
          : '';
        showModal('Sync finished', `<p>${done.length ? 'SessionBridge ' + esc(done.join(' and ')) + '.' : 'Nothing needed to change.'}</p>${warn}`,
          [{ label: 'Done', cls: 'btn-primary', onClick: closeModal }]);
      });
    } },
  ]);
}

async function loadHomeAuto() {
  const title = document.getElementById('homeAutoTitle');
  const btn = document.getElementById('homeAutoBtn');
  try {
    const st = await api('/api/autosync');
    if (!st.supported) {
      title.textContent = 'Not available on this computer';
      btn.classList.add('hidden');
      return;
    }
    const on = st.installed && st.active;
    title.textContent = on ? `On · every ${st.interval_minutes} minutes` : 'Off';
    setBtnLabel(btn, on ? 'Turn off' : 'Turn on');
    btn.onclick = async () => {
      if (!on && !serverConfigured()) { openSetupWizard(); return; }
      btn.disabled = true;
      try {
        await api('/api/autosync', { method: 'POST', body: { enabled: !on, interval_minutes: st.interval_minutes || 30 } });
        notify(on ? 'Automatic sync is off.' : 'Automatic sync is on. SessionBridge will ask before each upload.', 'ok');
      } catch (err) {
        notify(err.message, 'err');
      } finally {
        btn.disabled = false;
        loadHomeAuto();
        loadAutoSyncStatus();
      }
    };
  } catch (err) {
    title.textContent = 'Couldn’t check';
  }
}

// First-run setup: address, username, password, test. Keys and folder live under "More options".
function openSetupWizard() {
  const r = (state.config && state.config.remote) || {};
  showModal('Set up your server', `
    <p class="muted">SessionBridge stores copies of your chats on a server you own, so your other computers can pick them up.</p>
    <div class="wizard-fields">
      <label class="field-label">Server address<input id="wzHost" type="text" value="${esc(r.host || '')}" placeholder="e.g. 203.0.113.10 or myserver.com" autocomplete="off"></label>
      <label class="field-label">Username<input id="wzUser" type="text" value="${esc(r.user || '')}" placeholder="e.g. deploy" autocomplete="username"></label>
      <label class="field-label">Password<input id="wzPass" type="password" placeholder="${state.secrets && state.secrets.has_remote_password ? 'Saved (leave blank to keep)' : ''}" autocomplete="current-password"></label>
      <details class="home-details">
        <summary>More options</summary>
        <label class="field-label">Port<input id="wzPort" type="text" inputmode="numeric" value="${esc(r.port || 22)}"></label>
        <label class="field-label">SSH key file (instead of a password)<input id="wzKey" type="text" value="${esc(r.key_path || '')}" placeholder="e.g. ~/.ssh/id_ed25519"></label>
        <label class="field-label">Folder on the server<input id="wzDir" type="text" value="${esc(r.remote_dir || 'sessionbridge-backups')}"></label>
      </details>
    </div>
    <div id="wzResult" role="status"></div>
  `, [
    { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
    { label: 'Connect', id: 'wzConnectBtn', cls: 'btn-primary', onClick: wizardConnect },
  ]);
  document.getElementById('wzHost').focus();
}

async function wizardConnect() {
  const val = id => document.getElementById(id).value.trim();
  const out = document.getElementById('wzResult');
  const btn = document.getElementById('wzConnectBtn');
  if (!val('wzHost') || !val('wzUser')) {
    out.innerHTML = `<div class="warn-banner">${ICO.warn}<div>Enter the server address and username.</div></div>`;
    return;
  }
  const key = val('wzKey');
  const cfg = Object.assign({}, state.config);
  cfg.remote = Object.assign({}, cfg.remote || {}, {
    enabled: true, provider: 'HOSTTIER', protocol: 'sftp',
    host: val('wzHost'), user: val('wzUser'), port: parseInt(val('wzPort'), 10) || 22,
    auth: key ? 'key' : 'password', key_path: key,
    remote_dir: val('wzDir') || 'sessionbridge-backups',
  });
  const body = { config: cfg };
  const pw = document.getElementById('wzPass').value;
  if (pw) body.remote_password = pw;
  btn.disabled = true;
  btn.textContent = 'Connecting…';
  try {
    const res = await api('/api/config', { method: 'POST', body });
    state.config = res.config;
    state.secrets = res.secrets;
    renderRemoteForm();
    await api('/api/remote/test', { method: 'POST' });
  } catch (err) {
    out.innerHTML = `<div class="danger-banner">${ICO.danger}<div><strong>Couldn’t connect.</strong> Check the address, username and password, then try again.<br><span class="muted">${esc(err.message)}</span></div></div>`;
    btn.disabled = false;
    btn.textContent = 'Connect';
    return;
  }
  showModal('Your server is connected', `
    <div class="ok-banner">${ICO.ok}<div>SessionBridge can save chats to <strong>${esc(state.config.remote.host)}</strong>.</div></div>
    <label class="check-inline"><input type="checkbox" id="wzEncrypt"> Lock my backups with a passphrase (optional)</label>
    <label class="field-label hidden" id="wzPassphraseWrap">Passphrase<input id="wzPassphrase" type="password" autocomplete="new-password"></label>
    <p class="muted">If you use a passphrase, you need it on every computer. It can’t be recovered if you forget it.</p>
  `, [{ label: 'Finish', id: 'wzFinishBtn', cls: 'btn-primary', onClick: wizardFinish }]);
  document.getElementById('wzEncrypt').onchange = e => document.getElementById('wzPassphraseWrap').classList.toggle('hidden', !e.target.checked);
}

async function wizardFinish() {
  const enc = document.getElementById('wzEncrypt').checked;
  const phrase = document.getElementById('wzPassphrase').value;
  if (enc && !phrase) {
    notify('Enter a passphrase, or untick the box.', 'err');
    return;
  }
  if (enc) {
    const cfg = Object.assign({}, state.config);
    cfg.remote = Object.assign({}, cfg.remote, { encrypt: true });
    try {
      const res = await api('/api/config', { method: 'POST', body: { config: cfg, archive_passphrase: phrase } });
      state.config = res.config;
      state.secrets = res.secrets;
      renderRemoteForm();
    } catch (err) {
      notify(err.message, 'err');
      return;
    }
  }
  closeModal();
  notify('All set. Click “Sync now” whenever you like.', 'ok');
  loadSyncStatus();
}

// ---- Update & relaunch (nothing is checked or installed without a click)

function currentView() {
  return document.querySelector('.nav-item.active')?.dataset.view || '';
}

async function relaunchApp() {
  showModal('Restarting SessionBridge', '<p>A fresh SessionBridge window opens in a few seconds. This one closes by itself.</p>', []);
  try {
    await api('/api/ui/relaunch', { method: 'POST', body: { view: currentView() } });
  } catch (err) {
    showModal('Could not restart', `<div class="danger-banner">${ICO.danger}<div>${esc(err.message)}</div></div>`, [{ label: 'Close', cls: 'btn-primary', onClick: closeModal }]);
    return;
  }
  setTimeout(() => {
    window.close();
    // Some browsers refuse window.close(); say so instead of leaving a dead page.
    showModal('SessionBridge restarted', '<p>The new window is open. You can close this one.</p>', []);
  }, 500);
}

document.getElementById('relaunchBtn').addEventListener('click', relaunchApp);

document.getElementById('buildLabel').addEventListener('click', async e => {
  try { await navigator.clipboard.writeText(e.currentTarget.textContent); notify('Version copied.', 'ok'); } catch {}
});

document.getElementById('checkUpdateBtn').addEventListener('click', async e => {
  const btn = e.currentTarget;
  btn.disabled = true;
  btn.textContent = 'Checking…';
  try {
    const { status: st } = await api('/api/update/check', { method: 'POST' });
    const updBtn = document.getElementById('updateBtn');
    if (!st.available) {
      updBtn.classList.add('hidden');
      notify('You have the latest version.', 'ok');
    } else if (st.blocked) {
      showModal('An update is ready, but it can’t install yet', `
        <div class="warn-banner">${ICO.warn}<div>${esc(st.blocked)}</div></div>
        <p class="muted">Nothing was changed.</p>
      `, [{ label: 'Close', cls: 'btn-primary', onClick: closeModal }]);
    } else {
      updBtn.classList.remove('hidden');
      notify('A newer version is available. Click “Update & relaunch” at the top.', 'ok');
    }
  } catch (err) {
    notify(err.message, 'err');
  } finally {
    btn.disabled = false;
    btn.textContent = 'Check for updates';
  }
});

document.getElementById('updateBtn').addEventListener('click', () => {
  showModal('Update SessionBridge?', `
    <p>SessionBridge downloads the newest version from GitHub, installs it, and restarts.</p>
    <p class="muted">Your chats, backups and settings are not touched.</p>
  `, [
    { label: 'Not now', cls: 'btn-ghost', onClick: closeModal },
    { label: 'Update & relaunch', cls: 'btn-primary', onClick: () => runJobModal('Updating SessionBridge', '/api/update/apply', {}, () => relaunchApp()) },
  ]);
});

bootstrap().catch(err => {
  showModal('Startup Error', `<div class="danger-banner">${ICO.danger}<div>${esc(err.message)}</div></div>`, [{ label: 'Close', cls: 'btn-primary', onClick: closeModal }]);
});
