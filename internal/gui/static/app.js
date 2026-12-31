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
  read: '<svg class="ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2.5 3h11v8H8l-3 2.5V11H2.5V3zM5 6h6M5 8.3h4"/></svg>',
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

// ---- Motion helpers

const EASE_OUT = 'cubic-bezier(0.22, 1, 0.36, 1)';

// Slide one marker from the old choice to the new one in any switcher, and in the menu.
// The choices may be re-rendered by the click, so only their positions are remembered.
document.addEventListener('click', e => {
  const group = e.target.closest('.seg-group, .nav-list');
  if (!group || prefersReducedMotion()) return;
  const box = () => {
    const el = group.querySelector('.active');
    return el && { x: el.offsetLeft, y: el.offsetTop, w: el.offsetWidth, h: el.offsetHeight };
  };
  const running = group.querySelector('.slide-pill');
  let from = box();
  if (running) {
    const a = running.getBoundingClientRect();
    const g = group.getBoundingClientRect();
    from = { x: a.left - g.left, y: a.top - g.top, w: a.width, h: a.height };
  }
  requestAnimationFrame(() => {
    const to = box();
    if (!group.isConnected || !from || !to || (from.x === to.x && from.y === to.y)) return;
    group.querySelector('.slide-pill')?.remove();
    const pill = document.createElement('span');
    pill.className = 'slide-pill';
    group.prepend(pill);
    group.classList.add('is-sliding');
    const frame = b => ({ transform: `translate(${b.x}px, ${b.y}px)`, width: `${b.w}px`, height: `${b.h}px` });
    pill.animate([frame(from), frame(to)], { duration: 250, easing: EASE_OUT, fill: 'forwards' }).finished.then(() => {
      if (!pill.isConnected) return;
      pill.remove();
      group.classList.remove('is-sliding');
    }).catch(() => {});
  });
}, true);

// Open or close a project group. Clicking again midway carries on from the current height.
function slideGroup(el, open) {
  const from = el.classList.contains('hidden') ? 0 : el.getBoundingClientRect().height;
  el.getAnimations().forEach(a => a.cancel());
  if (prefersReducedMotion()) {
    el.classList.toggle('hidden', !open);
    return;
  }
  el.classList.remove('hidden');
  const to = open ? el.scrollHeight : 0;
  el.style.overflow = 'hidden';
  const anim = el.animate([
    { height: `${from}px`, opacity: open ? 0 : 1 },
    { height: `${to}px`, opacity: open ? 1 : 0 },
  ], { duration: open ? 250 : 180, easing: EASE_OUT });
  anim.onfinish = () => {
    el.style.overflow = '';
    el.classList.toggle('hidden', !open);
  };
}

const DONE_MARK = '<div class="done-mark" aria-hidden="true"><svg viewBox="0 0 28 28" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><path pathLength="1" d="M6 14.5l5.5 5.5L22 9"/></svg></div>';

const COMPUTER_ICO = '<svg class="ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="2.5" width="12" height="8.5" rx="1.5"/><path d="M5.5 13.5h5M8 11v2.5"/></svg>';

function travelHTML(up, down) {
  const lane = cls => `<div class="travel-lane${cls}"><i></i><i></i><i></i></div>`;
  return `<div class="travel" aria-hidden="true"><div class="travel-bank">${COMPUTER_ICO}</div><div class="travel-deck">${up ? lane('') : ''}${down ? lane(' is-in') : ''}</div><div class="travel-bank">${ICO.cloud}</div></div>`;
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

// "12 min ago" for this week, the date after that. The exact time stays in the tooltip.
function fmtAgo(s) {
  const t = new Date(s).getTime();
  if (!s || Number.isNaN(t) || t <= 0) return '';
  const min = Math.floor((Date.now() - t) / 60000);
  if (min < 1) return 'just now';
  if (min < 60) return `${min} min ago`;
  if (min < 1440) return `${Math.floor(min / 60)} h ago`;
  if (min < 10080) return min < 2880 ? '1 day ago' : `${Math.floor(min / 1440)} days ago`;
  return new Date(t).toLocaleDateString(undefined, { day: 'numeric', month: 'short', year: 'numeric' });
}

function fmtDate(s) {
  if (!s) return '';
  return new Date(s).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });
}

// The backup's title: the user's own name if given, else when it was made and what it holds.
function archiveTitleHTML(mf, fallbackTime) {
  const date = fmtDate((mf && mf.created_utc) || fallbackTime);
  const n = (mf && mf.sessions && mf.sessions.length) || 0;
  const what = !mf ? '' : (mf.partial ? `${n} ${n === 1 ? 'chat' : 'chats'}` : 'Full profiles');
  const note = mf && mf.note === 'pre-restore' ? 'Safety backup before restore' : (mf && mf.note) || '';
  if (note) return `${esc(note)} <span class="archive-title-sub">· ${esc(date)}</span>`;
  return esc(date) + (what ? ` <span class="archive-title-sub">· ${esc(what)}</span>` : '');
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
  const ico = kind === 'ok' ? ICO.ok : (kind === 'warn' ? ICO.warn : ICO.danger);
  const icoCls = kind === 'ok' ? 'toast-ico-ok' : (kind === 'warn' ? 'toast-ico-warn' : 'toast-ico-err');
  el.className = `toast toast-${kind}`;
  el.innerHTML = `<span class="toast-ico ${icoCls}" aria-hidden="true">${ico}</span><span>${esc(msg)}</span>`;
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
  }, kind === 'ok' ? 4600 : 12000);
}

// A button whose request failed must say why, even where its handler has no message of its own.
window.addEventListener('unhandledrejection', e => {
  if (!e.reason || !e.reason.friendly) return;
  e.preventDefault();
  notify(e.reason.message, 'err');
});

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
  document.querySelector('.main').scrollTop = 0;
  if (name === 'restore') loadArchives();
  if (name === 'remote') loadRemoteList();
  if (name === 'history') loadHistory();
  if (name === 'settings') renderSettings();
}

// swatches: page, raised surface, accent
const THEMES = [
  { id: 'system', name: 'Match system', desc: 'Bridge, light or dark with your computer', swatches: ['#f1f3f2', '#131a18', '#f0703a'] },
  { id: 'light', name: 'Bridge Light', desc: 'Pale stone, bridge orange', swatches: ['#f1f3f2', '#e3e7e5', '#bd3d0b'] },
  { id: 'dark', name: 'Bridge Dark', desc: 'Night stone, bridge orange', swatches: ['#131a18', '#25302d', '#f0703a'] },
  { id: 'daylight', name: 'Daylight', desc: 'Crisp white and teal', swatches: ['#f3f5f8', '#ffffff', '#0f766e'] },
  { id: 'editorial', name: 'Warm Editorial', desc: 'Cream paper, vermilion, serif titles', swatches: ['#f6f1e7', '#ebe2d2', '#b84323'] },
  { id: 'slate', name: 'Slate Dark', desc: 'Cool slate and teal', swatches: ['#0f1216', '#212832', '#2bc4b1'] },
  { id: 'midnight', name: 'Midnight Brass', desc: 'Obsidian and burnished brass', swatches: ['#0b0a10', '#211e2c', '#d99a2b'] },
  { id: 'moss', name: 'Nordic Moss', desc: 'Deep pine and mint', swatches: ['#0e1613', '#20302a', '#5cc995'] },
];

function applyTheme(theme) {
  const def = THEMES.find(t => t.id === theme) || THEMES[0];
  const root = document.documentElement;
  root.classList.add('theme-switching');
  root.dataset.theme = def.id;
  requestAnimationFrame(() => requestAnimationFrame(() => root.classList.remove('theme-switching')));
  document.getElementById('themeBtn').title = `Theme in use: ${def.name}`;
  document.querySelectorAll('[data-theme-id]').forEach(b => b.setAttribute('aria-pressed', String(b.dataset.themeId === def.id)));
  try { localStorage.setItem('sb-theme', def.id); } catch {}
}

for (const id of ['themeCards', 'themePopover']) {
  const box = document.getElementById(id);
  box.innerHTML = THEMES.map(t => `<button class="theme-card" type="button" data-theme-id="${t.id}">
    <span class="theme-swatch" aria-hidden="true">${t.swatches.map(s => `<i style="background:${s}"></i>`).join('')}</span>
    <span class="theme-words"><b>${t.name}</b><span>${t.desc}</span></span></button>`).join('');
  box.addEventListener('click', e => {
    const btn = e.target.closest('[data-theme-id]');
    if (btn) applyTheme(btn.dataset.themeId);
  });
}

let savedTheme = 'system';
try { savedTheme = localStorage.getItem('sb-theme') || 'system'; } catch {}
applyTheme(savedTheme);

// The two pop-ups at the foot of the sidebar. They are placed against the window, because the
// sidebar scrolls when it is short and would cut them off.
const POPUPS = [['procBadge', 'procPopover'], ['themeBtn', 'themePopover']];

function setPopupOpen(btnId, open) {
  for (const [b, p] of POPUPS) {
    const btn = document.getElementById(b);
    const pop = document.getElementById(p);
    const show = b === btnId && open;
    if (show) {
      const r = btn.getBoundingClientRect();
      const above = r.top > innerHeight / 2;
      Object.assign(pop.style, {
        left: `${Math.max(12, Math.min(r.left, innerWidth - Math.min(300, innerWidth - 24) - 12))}px`,
        top: above ? 'auto' : `${r.bottom + 6}px`,
        bottom: above ? `${innerHeight - r.top + 6}px` : 'auto',
        maxHeight: `${(above ? r.top : innerHeight - r.bottom) - 18}px`,
        transformOrigin: above ? 'bottom left' : 'top left',
      });
    }
    pop.classList.toggle('hidden', !show);
    btn.setAttribute('aria-expanded', String(show));
  }
}

for (const [b, p] of POPUPS) {
  document.getElementById(b).addEventListener('click', () => setPopupOpen(b, document.getElementById(p).classList.contains('hidden')));
}
document.addEventListener('click', e => {
  if (!POPUPS.some(([b, p]) => document.getElementById(b).contains(e.target) || document.getElementById(p).contains(e.target))) setPopupOpen('', false);
});
addEventListener('resize', () => setPopupOpen('', false));
document.addEventListener('keydown', e => {
  if (e.key !== 'Escape') return;
  const open = POPUPS.find(([, p]) => !document.getElementById(p).classList.contains('hidden'));
  if (!open) return;
  setPopupOpen('', false);
  document.getElementById(open[0]).focus();
});

document.getElementById('switchTuiBtn').addEventListener('click', () => {
  showModal('Switch to Terminal UI', '<p>Open the Terminal UI in your terminal window?</p>', [
    { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
    { label: 'Switch once', cls: 'btn-secondary', onClick: () => doSwitchTUI(false) },
    { label: 'Switch and set as default', cls: 'btn-primary', onClick: () => doSwitchTUI(true) },
  ]);
});

async function doSwitchTUI(persist) {
  await api('/api/ui/switch-tui', { method: 'POST', body: { persist } }).catch(() => {});
  showModal('Switching to Terminal UI', '<p>SessionBridge is opening the Terminal UI in your terminal. You may close this window.</p>', []);
}

// Home's entrance plays once per launch.
setTimeout(() => document.getElementById('view-home').classList.remove('is-arriving'), 1000);

async function bootstrap() {
  const data = await api('/api/bootstrap');
  state.os = data.os;
  state.config = data.config;
  state.secrets = data.secrets;
  state.drive = data.drive || {};
  state.appState = data.state;
  state.profiles = data.profiles || [];
  state.running = data.running || {};
  state.knownFolders = data.known_folders || [];

  document.getElementById('homeLocalName').textContent = data.os.pretty_label;
  document.getElementById('homeLocalSub').textContent = data.os.host;
  renderProcBadge();
  populateBackupControls();
  renderRemoteForm();
  renderSettings();
  const buildEl = document.getElementById('buildLabel');
  if (buildEl) {
    // Only the version shows (v0.1.0-phase1 -> v0.1.0); commit and date stay in the tooltip and the copied text.
    buildEl.textContent = (data.build || '').split(' · ')[0].replace(/-.*/, '');
    buildEl.dataset.full = data.build || '';
    buildEl.title = `${data.build || ''} (click to copy)`;
  }
  document.getElementById('rebuildBtn').classList.toggle('hidden', !data.can_rebuild);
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
    setBtnLabel(btn, `Force close ${label}`);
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
    setBtnLabel(btn, `Confirm: close ${label}`);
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
  card.classList.toggle('modal-compare', !!opts.compare);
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

function runJobModal(title, endpoint, payload, onSuccess, onError, figure = '') {
  showModal(title, `
    ${figure}
    <div id="jobStage" class="muted" role="status">Starting…</div>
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
        if (snap.error && onError) {
          onError(snap.error);
          return;
        }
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
        <div class="danger-banner">${ICO.danger}<div>Lost progress stream for background job. Open History to see whether it finished.</div></div>
      `, [{ label: 'Close', cls: 'btn-primary', onClick: closeModal }]);
    };
  }).catch(err => {
    if (onError) {
      onError({ summary: err.message, detail: err.message });
      return;
    }
    showModal('Error', `<div class="danger-banner">${ICO.danger}<div>${esc(err.message)}</div></div>`, [{ label: 'Close', cls: 'btn-primary', onClick: closeModal }]);
  });
}

// ---- Reading and comparing chats

function messagesHTML(p, emptyText) {
  if (!p.available) return '<p class="muted chat-none">This app stores the chat in a format SessionBridge can’t show yet.</p>';
  if (!p.messages.length) return `<p class="muted chat-none">${emptyText}</p>`;
  const skipped = p.skipped ? `<p class="muted chat-none">${plural(p.skipped, 'earlier message', 'earlier messages')} not shown</p>` : '';
  return skipped + p.messages.map(m => `<div class="chat-msg is-${m.role === 'user' ? 'user' : 'assistant'}">
    <span class="chat-who">${m.role === 'user' ? 'You' : 'Assistant'}</span><p dir="auto">${esc(m.text)}</p></div>`).join('');
}

async function openChatPreview(s, archive = '') {
  if (!s) return;
  const close = [{ label: 'Close', cls: 'btn-secondary', onClick: closeModal }];
  const where = `${appPretty(s.Profile)}${s.Project ? ' · ' + s.Project : ''} · ${archive ? 'copy in this backup' : 'on this computer'}`;
  showModal(s.Title, `<p class="muted">${esc(where)}</p><div id="chatRead" class="chat-read" tabindex="0" aria-label="Messages"><p class="muted chat-none">Opening…</p></div>`, close, { wide: true, initialFocus: '#chatRead' });
  const box = document.getElementById('chatRead');
  try {
    const p = await api(`/api/chat/preview?key=${encodeURIComponent(s.Key)}&archive=${encodeURIComponent(archive)}`);
    if (!box.isConnected) return;
    box.innerHTML = messagesHTML(p, 'No written messages in this chat.');
  } catch (err) {
    if (box.isConnected) box.innerHTML = `<div class="danger-banner">${ICO.danger}<div>${esc(err.message)}</div></div>`;
  }
}

// A chat that went on separately on two computers: show where the copies part, and let the person pick.
async function openCompare(d) {
  const from = d.source_host ? `from ${d.source_host}` : '';
  showModal(d.title || 'Compare copies', '<div id="cmp"><p class="muted">Reading both copies…</p></div>', [{ label: 'Decide later', cls: 'btn-ghost', onClick: closeModal }], { compare: true });
  const box = document.getElementById('cmp');
  let c;
  try {
    c = await api('/api/sync/compare?key=' + encodeURIComponent(d.key));
  } catch (err) {
    if (box.isConnected) box.innerHTML = `<div class="danger-banner">${ICO.danger}<div>${esc(err.message)}</div></div>`;
    return;
  }
  if (!box.isConnected) return;
  const readable = c.local.available && c.server.available;
  const side = (name, sub, p) => `<section class="cmp-side"><h3>${name}</h3>
    <p class="muted">${esc([readable ? plural(p.total, 'more message', 'more messages') : '', 'changed ' + fmtAgo(p.updated), sub].filter(Boolean).join(' · '))}</p>
    <div class="chat-read" tabindex="0" aria-label="${name}">${messagesHTML(p, 'Nothing after the shared part.')}</div></section>`;
  const intro = !readable ? 'This chat went on separately on two computers.'
    : c.shared ? `The first ${plural(c.shared, 'message is', 'messages are')} the same. After that, the chat went on separately on two computers.`
      : 'These two copies have no messages in common.';
  showModal(d.title || 'Compare copies', `<p>${intro}</p>
    <div class="cmp">${side('This computer', '', c.local)}${side(placeCap(), from, c.server)}</div>
    <p class="muted">The copy you don’t pick isn’t lost: ${appClass(d.profile) === 'app-claude' ? 'this computer’s is kept under History, and the other one stays in its older backup.' : 'you can bring it back from History or an older backup.'}</p>`, [
    { label: 'Decide later', cls: 'btn-ghost', onClick: closeModal },
    { label: usesDrive() ? 'Use Google Drive’s copy' : 'Use server’s copy', cls: 'btn-secondary', onClick: () => resolveConflict(d, 'server') },
    { label: 'Keep this computer’s', cls: 'btn-primary', onClick: () => resolveConflict(d, 'local') },
  ], { compare: true, initialFocus: '.chat-read' });
}

function resolveConflict(d, choice) {
  const local = choice === 'local';
  runJobModal(local ? 'Keeping this computer’s copy' : 'Using the other copy', '/api/sync/resolve', { key: d.key, choice }, async () => {
    closeModal();
    notify(local ? 'Kept this computer’s copy.' : 'The other copy is in place. You can undo this in History.', 'ok');
    await loadBackupSessions();
    loadSyncStatus();
  }, null, travelHTML(local, !local));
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
    .map(([prof, cnt]) => `<span>${esc(appPretty(prof))}${isBatch ? ` (${cnt})` : ''}</span>`)
    .join(', ');

  const title = isBatch
    ? `Delete ${sessions.length} chats?`
    : 'Delete this chat?';

  let dossierRows = '';
  if (!isBatch) {
    const s = sessions[0];
    const pathVal = s.PrimaryPath || s.ProjectPath || '—';
    const msgs = s.MessageCount ? `${s.MessageCount} messages` : 'Unknown message count';
    dossierRows = `
      <tr><th>Chat</th><td><strong>${esc(s.Title)}</strong></td></tr>
      <tr><th>App</th><td>${toolPills}</td></tr>
      <tr><th>Location</th><td>${esc(osLabel)}<div class="mono">${esc(pathVal)}</div></td></tr>
      <tr><th>Size</th><td>${esc(msgs)} · ${fmtSize(s.Size)}</td></tr>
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
      <tr><th>Chats (${sessions.length})</th><td><ul class="dossier-list">${itemsHtml}</ul></td></tr>
      <tr><th>Apps</th><td>${toolPills}</td></tr>
      <tr><th>Location</th><td>${esc(osLabel)}${pathsHtml}</td></tr>
      <tr><th>Size</th><td>${esc(msgSummary)} · ${fmtSize(sum.totalBytes)} total</td></tr>
    `;
  }

  const many = sessions.length > 1;
  showModal(title, `
    <table class="meta-table"><tbody>${dossierRows}</tbody></table>
    <p>${many ? 'They are' : 'It is'} kept aside, so you can undo this in History until you clear your undo files.</p>
    <label class="check-inline"><input type="checkbox" id="deleteForGood"> Delete for good instead, with no undo</label>
  `, [
    { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
    { label: many ? `Delete ${sessions.length} chats` : 'Delete chat', id: 'deleteStep1Btn', cls: 'btn-danger', onClick: () => {
      if (document.getElementById('deleteForGood').checked) promptDeleteStep2(sessions);
      else executeDeleteSessions(sessions, true);
    } },
  ], { initialFocus: '#modalCloseBtn' });
  document.getElementById('deleteForGood').onchange = e => {
    document.getElementById('deleteStep1Btn').textContent = e.target.checked ? 'Continue' : (many ? `Delete ${sessions.length} chats` : 'Delete chat');
  };
}

function promptDeleteStep2(input) {
  const sessions = Array.isArray(input) ? input : [input];
  const isBatch = sessions.length > 1;
  const sum = summarizeSessionSelection(sessions);
  const toolsList = Array.from(sum.toolCounts.keys()).map(appPretty).join(', ');

  const title = isBatch
    ? `Delete ${sessions.length} chats for good?`
    : 'Delete this chat for good?';

  const summaryPara = isBatch
    ? `Deleting <strong>${sessions.length} chats</strong> across <strong>${esc(toolsList)}</strong> (${fmtSize(sum.totalBytes)} total).`
    : `Deleting <strong>${esc(sessions[0].Title)}</strong> (${esc(appPretty(sessions[0].Profile))} · ${fmtSize(sessions[0].Size)}).`;

  showModal(title, `
    <div class="danger-banner">${ICO.danger}<div>
      <strong>This can’t be undone.</strong><br>
      Deleted chats are <em>not</em> kept aside like replaced files are. Without a backup, you can’t get them back.
    </div></div>
    <p>${summaryPara}</p>
    <div class="confirm-phrase-wrap">
      <label class="field-label" for="deleteConfirmInput"><span>Type <code>DELETE</code> to confirm</span></label>
      <input id="deleteConfirmInput" type="text" autocomplete="off" spellcheck="false" placeholder="DELETE">
    </div>
  `, [
    { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
    { label: 'Delete permanently', id: 'confirmDeleteFinalBtn', cls: 'btn-danger', disabled: true, onClick: () => executeDeleteSessions(sessions) },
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

// Hold the finished bar briefly so a fast delete still reads as done, not as a flicker.
const DELETE_DONE_HOLD_MS = 600;

function executeDeleteSessions(sessions, keep = false) {
  const keys = sessions.map(s => s.Key);
  const title = sessions.length === 1 ? 'Deleting chat' : `Deleting ${sessions.length} chats`;
  runJobModal(title, '/api/sessions/delete-batch', keep ? { keys, keep } : { keys, confirm_step: 2, confirm_text: 'DELETE' }, res => {
    for (const k of keys) state.backupSelected.delete(k);
    const deleted = (res && res.deleted) || [];
    const msg = deleted.length === 1
      ? `Deleted “${deleted[0].title}”.${keep ? ' You can undo this in History.' : ''}`
      : `Deleted ${deleted.length || keys.length} chats.${keep ? ' You can undo this in History.' : ''}`;
    const warnings = (res && res.warnings) || [];
    setTimeout(async () => {
      closeModal();
      await loadBackupSessions();
      notify(msg, 'ok');
      if (warnings.length) notify('Warnings: ' + warnings.join('; '), 'err');
    }, DELETE_DONE_HOLD_MS);
  }, error => {
    const msgLower = `${error.summary || ''} ${error.detail || ''}`.toLowerCase();
    const blockers = [];
    if (msgLower.includes('claude-code')) blockers.push('claude-code');
    if (msgLower.includes('antigravity')) blockers.push('antigravity');
    const buttons = blockers.map(kp => ({
      label: `Force close ${killTargetLabel(kp)}`,
      cls: 'btn-danger',
      onClick: async () => {
        try {
          const res = await api('/api/processes/kill', { method: 'POST', body: { profile: kp } });
          state.running = res.running || {};
          renderProcBadge();
          closeModal();
          notify(`Closed ${killTargetLabel(kp)}. You can delete the chat now.`, 'ok');
        } catch (kerr) {
          notify(kerr.message, 'err');
        }
      },
    }));
    buttons.push({ label: 'Close', cls: 'btn-primary', onClick: closeModal });
    showModal('Could not delete the chat', `
      <div class="danger-banner">${ICO.danger}<div>${esc(error.detail || error.summary)}</div></div>
    `, buttons, { danger: true });
  });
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
    btn.onclick = () => runJobModal(`Running preset: ${btn.dataset.preset}`, '/api/presets/run', { name: btn.dataset.preset }, showBackupResult);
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
    ['antigravity-ide', 'Antigravity IDE'],
    ['antigravity-cli', 'Antigravity CLI'],
  ];
  // Only offer apps that have chats here; the list is short enough to read at a glance.
  const present = new Set((containerId === 'backupAppChips' ? state.backupSessions : state.archiveSessions).map(s => s.Profile));
  el.innerHTML = apps.filter(([k]) => !k || k === active || present.has(k)).map(([k, lbl]) => {
    const isAct = active === k;
    return `<button class="seg-btn ${isAct ? 'active' : ''}" type="button" aria-pressed="${isAct}" data-app="${k}">${lbl}</button>`;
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
    // Open the first project that is on screen: automated chats are hidden by default.
    const first = state.backupSessions.find(s => !s.NoiseReason) || state.backupSessions[0];
    state.backupOpen.add(first._groupLabel);
  }
  renderAppChips('backupAppChips', state.backupFilterApp, val => {
    state.backupFilterApp = val;
    renderBackupTree();
  });
  renderBackupTree();
}

async function loadBackupSessions() {
  const res = await api('/api/sessions');
  applyBackupSessions(res.sessions || []);
}

function groupSessions(sessions, appFilter, textFilter, sortMode, hits = null) {
  const q = (textFilter || '').trim().toLowerCase();
  const map = new Map();
  for (const s of sessions) {
    if (appFilter && s.Profile !== appFilter) continue;
    const label = s._groupLabel || `${appPretty(s.Profile)} · ${s.Project}`;
    if (q) {
      const hay = s._searchHaystack || `${s.Title}\n${label}`.toLowerCase();
      if (!hay.includes(q) && !(hits && hits.has(s.Key))) continue;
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
  const words = document.createElement('span');
  words.className = 'sess-words';
  words.append(titleSpan);
  const snippet = withDelete && messageSearch.hits && messageSearch.hits.get(it.Key);
  if (snippet) {
    const sn = document.createElement('span');
    sn.className = 'sess-snippet';
    sn.textContent = snippet;
    words.append(sn);
  }
  mainLbl.append(chk, words);
  if (withDelete && it.NoiseReason) {
    const nTag = document.createElement('span');
    nTag.className = 'sess-note';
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
  dateSpan.textContent = fmtAgo(it.Updated);
  dateSpan.title = fmtDate(it.Updated);
  const sizeSpan = document.createElement('span');
  sizeSpan.textContent = fmtSize(it.Size);
  meta.append(dateSpan, sizeSpan);

  const tools = document.createElement('div');
  tools.className = 'row-tools';
  const readBtn = document.createElement('button');
  readBtn.type = 'button';
  readBtn.className = 'btn-row btn-read-row';
  readBtn.dataset.readKey = it.Key;
  readBtn.title = 'Read chat';
  readBtn.setAttribute('aria-label', `Read chat ${it.Title}`);
  readBtn.innerHTML = ICO.read;
  tools.append(readBtn);
  row.append(mainLbl, meta, tools);

  if (withDelete) {
    const delBtn = document.createElement('button');
    delBtn.type = 'button';
    delBtn.className = 'btn-row btn-del-row';
    delBtn.dataset.delKey = it.Key;
    delBtn.title = 'Delete chat';
    delBtn.setAttribute('aria-label', `Delete chat ${it.Title}`);
    delBtn.innerHTML = ICO.trash;
    tools.append(delBtn);
    dom.sessDelBtns.set(it.Key, delBtn);
  }

  dom.sessRows.set(it.Key, row);
  dom.sessChks.set(it.Key, chk);
  return row;
}

function buildGroupHeader(g, open, chkClass) {
  const hdr = document.createElement('div');
  hdr.className = 'group-row';
  hdr.dataset.g = g.label;
  const gChk = document.createElement('input');
  gChk.type = 'checkbox';
  gChk.className = chkClass;
  gChk.dataset.g = g.label;
  gChk.setAttribute('aria-label', `Select all chats in ${g.label}`);
  const btn = document.createElement('button');
  btn.type = 'button';
  btn.className = 'group-btn';
  btn.setAttribute('aria-expanded', String(open));
  btn.innerHTML = `${ICO.chev}<span class="group-title">${groupTitleHTML(g.profile, g.label)}</span><span class="group-meta">${plural(g.items.length, 'chat', 'chats')} · ${fmtSize(g.size)}</span>`;
  btn.querySelector('.chev').classList.toggle('open', open);
  hdr.append(gChk, btn);
  return { hdr, gChk };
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
}

function noiseLabel(reason) {
  return ({
    'empty': 'Empty',
    'sidechain': 'Subagent',
    'memory-plugin': 'Memory plugin',
    'temp-workspace': 'Temp folder',
    'probe': 'Probe',
  })[reason] || '';
}

function classifyArchiveSessionNoise(s) {
  if (!s) return '';
  if (s.noise_reason) return s.noise_reason;
  const proj = String(s.project || pathBaseName(s.project_path) || '').trim().toLowerCase();
  const normPath = String(s.project_path || '').trim().replace(/\\/g, '/').replace(/\/+$/, '').toLowerCase();
  // Same rule as catalog.isMemoryPluginSession: claude-mem's own background sessions.
  const slashed = '/' + normPath.replace(/^\/+|\/+$/g, '') + '/';
  if (proj === 'observer-sessions' || slashed.includes('/observer-sessions/') || slashed.includes('/.claude-mem/')) {
    return 'memory-plugin';
  }
  if (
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

// Titles and projects match as you type; messages are read by the backend a moment later.
const messageSearch = { query: '', hits: null, busy: false, timer: 0 };

function searchMessages() {
  const q = document.getElementById('backupSearch').value.trim();
  clearTimeout(messageSearch.timer);
  Object.assign(messageSearch, { query: q, hits: null, busy: q.length >= 3 });
  if (!messageSearch.busy) return;
  messageSearch.timer = setTimeout(async () => {
    let hits = [];
    try {
      hits = (await api('/api/chat/search?q=' + encodeURIComponent(q))).hits;
    } catch (err) {
      if (messageSearch.query === q) notify(err.message, 'err');
    }
    if (messageSearch.query !== q) return; // the person typed on
    messageSearch.hits = new Map(hits.map(h => [h.key, h.snippet]));
    messageSearch.busy = false;
    renderBackupTree();
  }, 300);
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
      setBtnLabel(noiseToggleBtn, state.backupShowNoise ? `Hide ${noiseTotal} automated` : `Show ${noiseTotal} automated`);
    } else {
      noiseToggleBtn.classList.add('hidden');
    }
  }

  const searchQ = document.getElementById('backupSearch').value;
  const sortMode = document.getElementById('backupSort').value;
  const pool = (skipNoise && !state.backupShowNoise)
    ? state.backupSessions.filter(s => !s.NoiseReason)
    : state.backupSessions;
  const inText = messageSearch.query === searchQ.trim() ? messageSearch.hits : null;
  const groups = groupSessions(pool, state.backupFilterApp, searchQ, sortMode, inText);
  currentBackupGroups = groups;

  if (!groups.length) {
    if (messageSearch.busy) {
      wrap.innerHTML = '<p class="muted list-note" role="status">Looking inside your chats…</p>';
    } else if (!state.backupSessions.length) {
      wrap.innerHTML = renderEmptyState(
        ICO.inbox,
        'No chats found',
        'SessionBridge looked in the usual app folders. If yours are elsewhere, set them in Settings.'
      );
    } else {
      wrap.innerHTML = renderEmptyState(
        ICO.inbox,
        'No matching chats',
        'Change the app filter or clear the search.',
        '<button id="clearBackupFiltersBtn" class="btn btn-secondary btn-sm" type="button">Clear filters</button>'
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

    const { hdr, gChk } = buildGroupHeader(g, open, 'grp-chk');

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
  const btn = hdr.querySelector('.group-btn');
  const nextOpen = btn.getAttribute('aria-expanded') !== 'true';
  if (nextOpen) {
    state.backupOpen.add(gLabel);
    mountGroupKidsIfNeeded(gLabel, backupDom, state.backupSelected, true);
  } else {
    state.backupOpen.delete(gLabel);
  }
  slideGroup(kidsEl, nextOpen);
  btn.setAttribute('aria-expanded', String(nextOpen));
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
  const readBtn = target.closest('.btn-read-row');
  if (readBtn) {
    openChatPreview(backupSessionByKey.get(readBtn.dataset.readKey));
    return;
  }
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
  renderDestSummary();
  const selAllBtn = document.getElementById('backupSelectAllBtn');
  const remDir = (state.config && state.config.remote && state.config.remote.enabled && state.config.remote.remote_dir) || '';

  if (whole) {
    meter.innerHTML = `<span class="meter-primary">Whole app profiles selected</span><span class="meter-detail">${uploadVPC && remDir ? `Same-OS only · saves locally + uploads to ${esc(remDir)}` : 'Same-OS backup &amp; restore only'}</span>`;
    delSlot.classList.remove('is-visible');
    delBtn.disabled = true;
    delBtn.tabIndex = -1;
    delBtn.setAttribute('aria-hidden', 'true');
    selAllBtn.disabled = true;
    setBtnLabel(runBtn, uploadVPC ? 'Back up all and upload' : 'Back up all apps');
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
    meter.innerHTML = '<span class="meter-primary">No chats selected</span><span class="meter-detail">Tick the chats you want to back up</span>';
    setBtnLabel(runBtn, uploadVPC ? 'Back up and upload' : 'Create backup');
  } else {
    const breakdown = Array.from(byTool.entries())
      .map(([prof, n]) => `${n} ${appPretty(prof)}`)
      .join(' · ');
    const destNote = uploadVPC && remDir ? ` · saves locally + uploads to ${remDir}` : '';
    meter.innerHTML = `<span class="meter-primary"><strong>${count}</strong> ${count === 1 ? 'chat' : 'chats'} selected · ${fmtSize(bytes)}</span><span class="meter-breakdown">${esc(breakdown + destNote)}</span>`;
    setBtnLabel(runBtn, uploadVPC ? `Back up and upload ${count}` : `Back up ${plural(count, 'chat', 'chats')}`);
  }

  const showDel = count >= 1;
  setBtnLabel(delBtn, `Delete selected (${count})`);
  delSlot.classList.toggle('is-visible', showDel);
  delBtn.disabled = !showDel;
  delBtn.tabIndex = showDel ? 0 : -1;
  delBtn.setAttribute('aria-hidden', showDel ? 'false' : 'true');

  const visibleKeys = currentBackupGroups.flatMap(g => g.items.map(i => i.Key));
  const allVisibleSel = visibleKeys.length > 0 && visibleKeys.every(k => state.backupSelected.has(k));
  setBtnLabel(selAllBtn, allVisibleSel ? 'Deselect all' : 'Select all');
}

// One line in the list footer says where the backup goes and what happens after, so the
// settings below the list never have to be scrolled to just to check them.
function renderDestSummary() {
  const el = document.getElementById('backupDestSummary');
  if (!el) return;
  const dest = document.getElementById('backupDestInput').value.trim() || '~/sessionbridge-backups';
  const name = document.getElementById('backupNameInput').value.trim();
  const parts = [];
  if (document.getElementById('backupWholeProfiles').checked) parts.push('whole app profiles');
  if (document.getElementById('backupOptional').checked) parts.push('with caches');
  if (document.getElementById('backupAutoVerify').checked) parts.push('checks after saving');
  if (document.getElementById('backupUploadVPC').checked) parts.push('uploads to ' + placeName());
  el.innerHTML = `Saves to <code>${esc(dest)}</code>${name ? ` as “${esc(name)}”` : ''}${parts.length ? ' · ' + esc(parts.join(' · ')) : ''}`;
  el.title = dest;
}

document.querySelector('#view-backup .dest-panel').addEventListener('input', renderDestSummary);
document.querySelector('#view-backup .dest-panel').addEventListener('change', renderDestSummary);
document.getElementById('backupDestChangeBtn').addEventListener('click', () => {
  document.getElementById('backupDestHeading').scrollIntoView({ behavior: prefersReducedMotion() ? 'auto' : 'smooth', block: 'start' });
  document.getElementById('backupDestInput').focus({ preventScroll: true });
});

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
document.getElementById('backupSearch').addEventListener('input', rafDebounce(() => { searchMessages(); renderBackupTree(); }));
document.getElementById('backupSort').onchange = renderBackupTree;
document.getElementById('backupRescanBtn').onclick = loadBackupSessions;
document.getElementById('browseBackupDestBtn').onclick = () => pickFolder(document.getElementById('backupDestInput').value, p => { document.getElementById('backupDestInput').value = p; renderDestSummary(); });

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
    notify('Tick at least one chat, or turn on Whole app profiles.', 'err');
    return;
  }
  const payload = {
    sessions,
    dest: document.getElementById('backupDestInput').value.trim(),
    optional: document.getElementById('backupOptional').checked,
    verify: document.getElementById('backupAutoVerify').checked,
    upload: document.getElementById('backupUploadVPC').checked,
    label: document.getElementById('backupNameInput').value.trim(),
  };
  runJobModal('Creating backup', '/api/backup', payload, sum => {
    document.getElementById('backupNameInput').value = '';
    showBackupResult(sum);
  });
};

function showBackupResult(sum) {
  loadSyncStatus();
  const vpcBanner = sum.remote_uploaded
    ? `<div class="ok-banner">${ICO.ok}<div><strong>Backed up &amp; uploaded to ${placeName()}</strong><br><code>${esc(sum.remote_uploaded)}</code></div></div>`
    : '';
  showModal('Backup complete', `
    ${DONE_MARK}
    ${vpcBanner}
    ${(sum.unreadable || []).length ? `<div class="warn-banner">${ICO.warn}<div>${plural(sum.unreadable.length, 'chat', 'chats')} could not be read and ${sum.unreadable.length === 1 ? 'is' : 'are'} not in this backup.</div></div>` : ''}
    <div class="summary-strip">
      <div class="stat-pair"><strong>${sum.sessions_count}</strong><span class="muted">sessions</span></div>
      <div class="stat-pair"><strong>${sum.files_count}</strong><span class="muted">files</span></div>
      <div class="stat-pair"><strong>${fmtSize(sum.size_bytes)}</strong><span class="muted">compressed</span></div>
      <div class="stat-pair"><strong>${sum.redacted_count}</strong><span class="muted">secrets redacted</span></div>
    </div>
    <p><strong>Local archive:</strong> <code>${esc(sum.archive_path)}</code></p>
    ${sum.verified ? `<p class="inline-verify-ok">${ICO.ok}<span>Backup verified</span></p>` : ''}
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
  locBtn.setAttribute('aria-pressed', isLoc ? 'true' : 'false');
  remBtn.setAttribute('aria-pressed', !isLoc ? 'true' : 'false');
  document.getElementById('archiveSourceLabel').textContent = isLoc ? 'Backups on this computer' : 'Backups ' + placeOn();
}

const RESTORE_STEP_ORDER = ['restoreStepArchive', 'restoreStepSessions', 'restoreStepDest', 'restoreStepPlan'];

function showRestoreStep(step) {
  const activeIdx = RESTORE_STEP_ORDER.indexOf(step);
  const lastIdx = RESTORE_STEP_ORDER.findIndex(id => !document.getElementById(id).classList.contains('hidden'));
  document.getElementById(step).classList.toggle('is-back', activeIdx < lastIdx);
  RESTORE_STEP_ORDER.forEach(id => {
    document.getElementById(id).classList.toggle('hidden', id !== step);
  });
  document.querySelectorAll('#restoreStepper .step-item').forEach(el => {
    const idx = RESTORE_STEP_ORDER.indexOf(el.dataset.step);
    el.classList.toggle('active', idx === activeIdx);
    el.classList.toggle('done', idx >= 0 && idx < activeIdx);
    if (idx === activeIdx) el.setAttribute('aria-current', 'step');
    else el.removeAttribute('aria-current');
  });
  if (activeIdx !== lastIdx) {
    const heading = document.getElementById(step).querySelector('h2');
    heading.tabIndex = -1;
    heading.focus({ preventScroll: true });
    document.querySelector('.main').scrollTop = 0;
  }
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
  const labels = [];
  const addProfile = prof => {
    if (!prof) return;
    const fam = prof.startsWith('claude') ? 'claude' : 'ag';
    if (seen.has(fam)) return;
    seen.add(fam);
    labels.push(fam === 'claude' ? 'Claude' : 'Antigravity');
  };
  for (const s of (mf.sessions || [])) addProfile(s.profile);
  for (const p of (mf.profiles || [])) addProfile(p.name);
  if (!labels.length) return '';
  return ` · ${esc(labels.join(', '))}`;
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
      return `<button class="arch-filter-pill${st.app === prof ? ' active' : ''}" type="button" data-app="${esc(prof)}"><span>${esc(appPretty(prof))}</span><span class="num">${cnt}</span></button>`;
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
    ...projects.map(g => `<button class="arch-proj-btn${st.project === g.key ? ' active' : ''}" type="button" data-proj="${esc(g.key)}" title="${esc(appPretty(g.profile) + ' · ' + g.project)}"><span class="arch-proj-name">${esc(g.project)}</span><span class="arch-proj-count num">${g.count}</span></button>`),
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
      if (drawer) drawer.inert = !opening;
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
      <span>Re-upload cleaned archive to ${placeName()} (replaces <code>${esc(isRemote ? arch.name : (arch.remote_name || arch.name))}</code>)</span>
    </label>` : '';

  const bodyHTML = `
    <div class="clean-impact-strip num">
      <div class="stat-pair"><strong id="cleanRemCount">0</strong><span class="muted">removing</span></div>
      <div class="stat-pair"><strong id="cleanKeepCount">0</strong><span class="muted">keeping</span></div>
      <div class="stat-pair"><strong id="cleanSaveBytes">0 B</strong><span class="muted">session data dropped</span></div>
    </div>
    <div class="clean-chips" role="group" aria-label="Quick select noise categories">${chipHTML}</div>
    <div class="clean-filter-bar">
      <div class="seg-group" id="cleanFilterTabs" role="group" aria-label="Filter chats">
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
    confirmUnencrypted(isRemote ? arch : null, allowPlain => {
      runJobModal('Cleaning backup', '/api/archives/clean', { ...payload, allow_plain: allowPlain }, showCleanArchiveResult);
    });
  };

  showModal(`Clean backup · ${pathBaseName(arch.rel || arch.name)}`, bodyHTML, [
    { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
    { label: canReplaceRemote ? 'Clean and replace both' : 'Clean backup', id: 'cleanConfirmBtn', cls: 'btn-primary', onClick: submitClean },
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
      confirmBtn.textContent = willUpload ? `Clean and replace both (${remCount})` : `Clean backup (${remCount})`;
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
        <span class="clean-row-title" title="${esc(title)}">${esc(title)}</span>
        <span class="arch-chat-proj" title="${esc(proj)}">${esc(proj)}</span>
        ${reason ? `<span class="muted">${esc(noiseLabel(reason))}</span>` : ''}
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
    ? `<div class="ok-banner">${ICO.ok}<div><strong>Cleaned &amp; replaced ${placeOn()}</strong><br><code>${esc(res.remote_uploaded)}</code></div></div>`
    : '';
  showModal('Backup cleaned', `
    ${remoteBanner}
    <div class="summary-strip">
      <div class="stat-pair"><strong>${res.before_sessions} → ${res.after_sessions}</strong><span class="muted">chats kept</span></div>
      <div class="stat-pair"><strong>${res.removed_sessions}</strong><span class="muted">removed</span></div>
      <div class="stat-pair"><strong>${fmtSize(res.before_bytes)} → ${fmtSize(res.after_bytes)}</strong><span class="muted">archive size</span></div>
    </div>
    <p><strong>Backup:</strong> <code>${esc(res.path)}</code></p>
    ${res.verified ? `<p class="inline-verify-ok">${ICO.ok}<span>Backup verified</span></p>` : ''}
    <p class="muted num">Completed in ${(res.elapsed_ms / 1000).toFixed(1)}s</p>
  `, [{ label: 'Done', cls: 'btn-primary', onClick: closeModal }]);
}

function openDeleteLocalArchiveModal(a) {
  const mf = a.manifest || {};
  const deviceLabel = [mf.host, mf.os].filter(Boolean).join(' / ') || 'Unknown source';
  const vpsNotice = a.on_vps
    ? `<div class="warn-banner">${ICO.warn}<div><strong>Also stored ${placeOn()}:</strong> <code>${esc(a.remote_name || a.name)}</code>. Do you also want to delete that copy?</div></div>`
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
        ? `Deleted ${a.name} here and ${placeOn()}`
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
      { label: 'Delete both copies', cls: 'btn-danger', onClick: () => runDelete(true) }
    );
  } else {
    buttons.push({ label: 'Delete backup', cls: 'btn-danger', onClick: () => runDelete(false) });
  }

  showModal('Delete backup', `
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
          'No backups here yet',
          `Looked inside <code>${esc(dest || '~/sessionbridge-backups')}</code>. Create one under Back up, or point it at another folder.`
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
                <span class="archive-date num">${archiveTitleHTML(mf)}</span>
                <span class="archive-meta-flags">${[
                  a.verified ? '<span class="inline-status-ok">Verified</span>' : '',
                  a.on_vps ? `<span class="inline-status-accent">${usesDrive() ? 'In Drive' : 'On server'}</span>` : '',
                  noiseCount > 0 ? `<span class="inline-status-warn">${noiseCount} empty or automated</span>` : '',
                ].filter(Boolean).join('<span class="muted" aria-hidden="true">·</span>')}</span>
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
              ${a.sessions > 0 ? `<button class="btn btn-sm btn-ghost clean-loc-btn" type="button" data-idx="${idx}">${ICO.clean}<span>Clean…</span></button>` : ''}
              <button class="btn btn-sm btn-secondary open-loc-btn" type="button" data-idx="${idx}"><span>Open</span>${ICO.arrowRight}</button>
            </div>
          </div>
          <div class="archive-drawer" ${isOpen ? '' : 'inert'}>
            <div class="archive-drawer-inner">${renderArchivePreviewHTML(archKey, mf, false)}</div>
          </div>
        </div>`;
      }).join('');

      wrap.innerHTML = `<div class="archive-list">
        <div class="archive-list-head">
          <span></span>
          <span>Backup</span>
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
          runJobModal('Checking backup', '/api/verify', { path: a.path }, () => {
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
        `No backups ${placeOn()} yet`,
        `Turn on “Upload to ${placeName()}” when backing up, or upload a backup from Back up.`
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
              <span class="archive-date num">${archiveTitleHTML(mf, a.mod_time)}</span>
              <span class="archive-meta-flags">${[
                a.encrypted ? '<span class="inline-status-accent">Encrypted</span>' : '',
                noiseCount > 0 ? `<span class="inline-status-warn">${noiseCount} empty or automated</span>` : '',
              ].filter(Boolean).join('<span class="muted" aria-hidden="true">·</span>')}</span>
            </div>
            <code class="archive-filename" title="${esc(a.name)}">${esc(shortName)}</code>
          </div>
          <div class="archive-col-source">
            <span class="archive-source-host">${mf ? esc(mf.host || '—') : '—'}</span>
            <span class="archive-source-sub muted">${mf ? esc(mf.os || '') : 'Unreadable backup'}${mf ? archiveToolDotsHTML(mf) : ''}</span>
          </div>
          <div class="archive-col-chats num" data-label="Chats">${hasSessions ? mf.sessions.length : '?'}</div>
          <div class="archive-col-size num" data-label="Size">${fmtSize(a.size)}</div>
          <div class="archive-col-actions">
            <button class="btn btn-sm btn-ghost btn-icon-only btn-danger-ghost del-rem-btn" type="button" data-idx="${idx}" title="Delete remote archive" aria-label="Delete ${esc(a.name)}">${ICO.trash}</button>
            ${hasSessions ? `<span class="act-sep" aria-hidden="true"></span><button class="btn btn-sm btn-secondary clean-rem-btn" type="button" data-idx="${idx}">${ICO.clean}<span>Clean…</span></button>` : ''}
            <button class="btn btn-sm btn-primary dl-rem-btn" type="button" data-idx="${idx}">${ICO.download}<span>Download &amp; Open</span></button>
          </div>
        </div>
        <div class="archive-drawer" ${isOpen ? '' : 'inert'}>
          <div class="archive-drawer-inner">${renderArchivePreviewHTML(archKey, mf, true)}</div>
        </div>
      </div>`;
    }).join('');

    wrap.innerHTML = `<div class="archive-list">
      <div class="archive-list-head">
        <span></span>
        <span>Backup</span>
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
        confirmUnencrypted(ra, allowPlain => {
          runJobModal('Downloading from ' + placeName(), '/api/remote/download', { name: ra.name, allow_plain: allowPlain }, res => {
            closeModal();
            openArchiveForRestore({ path: res.local_path, manifest: res.manifest, name: ra.name });
          });
        });
      };
    });
    wrap.querySelectorAll('.del-rem-btn').forEach(b => {
      b.onclick = () => {
        const ra = state.remoteArchives[b.dataset.idx];
        showModal('Delete backup', `<p>Remove <code>${esc(ra.name)}</code> from ${placeName()}?${usesDrive() ? ' It goes to the trash in your Google Drive.' : ''}</p>`, [
          { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
          { label: 'Delete backup', cls: 'btn-danger', onClick: async () => {
            await api('/api/remote/delete', { method: 'POST', body: { name: ra.name } });
            closeModal();
            notify(`Deleted ${ra.name}`, 'ok');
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

function confirmUnencrypted(ra, proceed) {
  if (!ra || ra.encrypted || !state.config?.remote?.encrypt) {
    proceed(false);
    return;
  }
  showModal('Open an unencrypted backup?', `
    <div class="warn-banner">${ICO.warn}<div>Encryption is turned on, but <code>${esc(ra.name)}</code> is not encrypted. Someone with access to it could have changed it.</div></div>
    <p>Continue only if you made this backup before turning encryption on.</p>
  `, [
    { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
    { label: 'I made it, continue', cls: 'btn-primary', onClick: () => proceed(true) },
  ]);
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
        'This backup has no single chats to pick',
        'This archive is a whole-profile backup without a per-session index. Use CLI <code>--profile</code> on the same OS.'
      );
    } else {
      wrap.innerHTML = renderEmptyState(
        ICO.inbox,
        'No matching chats',
        'Change the app filter or clear the search.'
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

    const { hdr, gChk } = buildGroupHeader(g, open, 'r-grp-chk');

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
  const btn = hdr.querySelector('.group-btn');
  const nextOpen = btn.getAttribute('aria-expanded') !== 'true';
  if (nextOpen) {
    state.restoreOpen.add(gLabel);
    mountGroupKidsIfNeeded(gLabel, restoreDom, state.restoreSelected, false);
  } else {
    state.restoreOpen.delete(gLabel);
  }
  slideGroup(kidsEl, nextOpen);
  btn.setAttribute('aria-expanded', String(nextOpen));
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
  const readBtn = target.closest('.btn-read-row');
  if (readBtn) {
    openChatPreview(state.archiveSessions.find(s => s.Key === readBtn.dataset.readKey), state.currentArchive.path);
    return;
  }
  const groupRow = target.closest('.group-row');
  if (groupRow && groupRow.dataset.g) {
    if (target.closest('input[type="checkbox"]')) return;
    toggleRestoreGroup(groupRow.dataset.g);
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
    meter.innerHTML = '<span class="meter-primary">No chats selected</span><span class="meter-detail">Tick the chats you want back</span>';
  } else {
    const breakdown = Array.from(byTool.entries())
      .map(([prof, n]) => `${n} ${appPretty(prof)}`)
      .join(' · ');
    meter.innerHTML = `<span class="meter-primary"><strong>${count}</strong> ${count === 1 ? 'chat' : 'chats'} selected · ${fmtSize(bytes)}</span><span class="meter-breakdown">${esc(breakdown)}</span>`;
  }
  const visibleKeys = currentRestoreGroups.flatMap(g => g.items.map(i => i.Key));
  const allSel = visibleKeys.length > 0 && visibleKeys.every(k => state.restoreSelected.has(k));
  setBtnLabel(selAllBtn, allSel ? 'Deselect all' : 'Select all');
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
    notify('Tick at least one chat to restore.', 'err');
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
  wrap.innerHTML = `<table class="tbl"><thead><tr><th>App</th><th>Chat</th><th>Original folder</th><th>Restore to</th><th>Apply to</th></tr></thead><tbody>` +
    chosen.map(s => {
      const val = state.destTargets[s.key] ?? state.defaultTargets[s.key] ?? '';
      return `<tr>
        <td data-label="App"><span class="${appClass(s.profile)}">${esc(appPretty(s.profile))}</span></td>
        <td data-label="Chat">${esc(s.title)}</td>
        <td data-label="Original folder"><code>${esc(s.project_path || '—')}</code></td>
        <td data-label="Restore to"><div class="input-group">
          <input type="text" class="dest-inp" data-k="${esc(s.key)}" value="${esc(val)}" placeholder="Select folder…">
          <button class="btn btn-sm btn-secondary dest-browse-btn" type="button" data-k="${esc(s.key)}">Browse</button>
        </div></td>
        <td data-label="Apply to"><div class="cell-actions">
          <button class="btn btn-sm btn-ghost same-proj-btn" type="button" data-k="${esc(s.key)}" data-src="${esc(s.project_path || '')}">Same project</button>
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
  preHeading.textContent = 'Safety checks';
  planHeading.textContent = 'What will change';
  preEl.innerHTML = '<p class="muted">Running safety checks…</p>';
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
    preHeading.textContent = `Safety checks (${preflight.direction_label})`;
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
      const actionsHtml = (c.name === 'Open apps' && c.status === 'block' && killTargets.length)
        ? `<div class="check-item-actions preflight-kill-actions">${killTargets.map(kp => {
            const lbl = killTargetLabel(kp);
            return `<button class="btn btn-sm btn-danger-ghost preflight-kill-btn" type="button" data-kill-profile="${esc(kp)}" title="Force close ${esc(lbl)}">${ICO.power}<span class="btn-label">Force close ${esc(lbl)}</span></button>`;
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
  planHeading.textContent = 'What will change';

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
    if (r.includes('live copy is newer, but archive has more turns')) return 'The current copy is newer, but the backup is longer';
    if (r.includes('archive appears newer, but live copy has more turns')) return 'The backup is newer, but the current copy is longer';
    return r;
  };

  const allLive = conflicts.length > 0 && conflicts.every(c => (state.conflictChoices[c.rel] || c.choice || '') === 'live');
  const allArchive = conflicts.length > 0 && conflicts.every(c => (state.conflictChoices[c.rel] || c.choice || '') === 'archive');

  const conflictsHtml = !conflicts.length ? '' : `
    <div class="conflicts-section">
      <div class="conflicts-head">
        <div class="conflicts-title-group">
          <h3 class="sub-heading">Changed on both sides (${conflicts.length})</h3>
          <span class="conflicts-summary muted num">${conflictCounts.live} keep current · ${conflictCounts.archive} use backup</span>
        </div>
        <div class="conflicts-bulk-actions" role="group" aria-label="Bulk conflict decisions">
          <button id="conflictAllLiveBtn" class="btn btn-sm btn-secondary" type="button" ${allLive ? 'disabled' : ''}>Keep current for all</button>
          <button id="conflictAllArchiveBtn" class="btn btn-sm btn-secondary" type="button" ${allArchive ? 'disabled' : ''}>Use backup for all</button>
          <button id="conflictResetBtn" class="btn btn-sm btn-ghost" type="button" ${conflictCounts.overrides === 0 ? 'disabled' : ''}>Reset</button>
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
          const suggestedLabel = c.suggested === 'replace' ? 'Use backup' : 'Keep current';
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
                <span class="conflict-side-label">Current</span>
                <span class="conflict-turns num">${liveTurns ? `${liveTurns} ${liveTurns === 1 ? 'turn' : 'turns'}` : '?'}</span>
                <span class="conflict-time muted num">${esc(fmtConflictDate(c.live_time))}</span>
              </div>
              <div class="conflict-side${archRicher ? ' is-richer' : ''}">
                <span class="conflict-side-label">Backup</span>
                <span class="conflict-turns num">${archTurns ? `${archTurns} ${archTurns === 1 ? 'turn' : 'turns'}` : '?'}</span>
                <span class="conflict-time muted num">${esc(fmtConflictDate(c.archive_time))}</span>
              </div>
            </div>
            <div class="conflict-decision">
              <div class="seg-group conflict-seg" role="group" aria-label="Decision for ${esc(title)}">
                <button class="seg-btn conflict-seg-btn${activeChoice === '' ? ' active' : ''}" type="button" data-rel="${esc(c.rel)}" data-choice="" aria-pressed="${activeChoice === '' ? 'true' : 'false'}" title="Use suggested default (${esc(suggestedLabel)})">Default</button>
                <button class="seg-btn conflict-seg-btn is-live${activeChoice === 'live' ? ' active' : ''}" type="button" data-rel="${esc(c.rel)}" data-choice="live" aria-pressed="${activeChoice === 'live' ? 'true' : 'false'}">Keep current</button>
                <button class="seg-btn conflict-seg-btn is-archive${activeChoice === 'archive' ? ' active' : ''}" type="button" data-rel="${esc(c.rel)}" data-choice="archive" aria-pressed="${activeChoice === 'archive' ? 'true' : 'false'}">Use backup</button>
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
      <div class="stat-pair"><strong>${sum.kept}</strong><span class="muted">kept as is</span></div>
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
  runJobModal('Restoring chats', '/api/restore/apply', payload, sum => {
    showModal('Restore complete', `
      ${DONE_MARK}
      <div class="summary-strip">
        <div class="stat-pair"><strong>+${sum.added}</strong><span class="muted">added</span></div>
        <div class="stat-pair"><strong>${sum.updated}</strong><span class="muted">updated</span></div>
        <div class="stat-pair"><strong>${sum.identical}</strong><span class="muted">identical</span></div>
        <div class="stat-pair"><strong>${sum.kept}</strong><span class="muted">kept as is</span></div>
      </div>
      ${sum.journal ? `<p><strong>Undo record:</strong> <code>${esc(sum.journal)}</code></p>` : ''}
      ${(sum.quarantine && sum.quarantine.length) ? `<p><strong>Kept aside:</strong> <code>${esc(sum.quarantine.join(', '))}</code></p>` : ''}
      <p class="muted num">Completed in ${(sum.elapsed_ms / 1000).toFixed(1)}s</p>
    `, [{ label: 'Done', cls: 'btn-primary', onClick: () => { closeModal(); showRestoreStep('restoreStepArchive'); } }]);
  });
};

// ---- STORAGE VIEW: your server (Google Drive is in drive.js)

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
  document.getElementById('remPassword').placeholder = state.secrets && state.secrets.has_remote_password ? 'Leave blank to keep the saved password' : '';
  document.getElementById('remPwSaved').classList.toggle('hidden', !(state.secrets && state.secrets.has_remote_password));
  document.getElementById('remArchPwSaved').classList.toggle('hidden', !(state.secrets && state.secrets.has_archive_passphrase));
  clearRemoteValidation();
  syncRemoteFieldVisibility();
  renderStorage();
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
  cfg.remote = Object.assign({}, cfg.remote, {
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
  });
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
    badge.innerHTML = '<span class="inline-status inline-status-ok">Settings saved</span>';
    notify('Server settings saved.', 'ok');
  } catch (err) {
    setRemoteFieldError(null, err.message);
  } finally {
    btn.disabled = false;
    setBtnLabel(btn, 'Save server settings');
  }
};

document.getElementById('testRemoteBtn').onclick = async () => {
  if (shownStorage() === 'gdrive') { testDrive(); return; }
  if (!validateRemoteForm(true)) return;
  const btn = document.getElementById('testRemoteBtn');
  const badge = document.getElementById('remoteTestBadge');
  btn.disabled = true;
  setBtnLabel(btn, 'Testing…');
  badge.innerHTML = '<span class="muted">Testing connection…</span>';
  try {
    await saveRemoteConfig();
    const res = await api('/api/remote/test', { method: 'POST' });
    badge.innerHTML = `<span class="inline-status inline-status-ok num">Connected · ${res.latency_ms} ms · ${res.writable ? 'writable' : 'read-only'}</span>`;
    loadRemoteList();
  } catch (err) {
    badge.innerHTML = `<span class="inline-status inline-status-err">${esc(err.message)}</span>`;
  } finally {
    btn.disabled = false;
    setBtnLabel(btn, 'Test connection');
  }
};

document.getElementById('refreshRemoteListBtn').onclick = loadRemoteList;

async function loadRemoteList() {
  const el = document.getElementById('remoteArchivesTable');
  const refreshBtn = document.getElementById('refreshRemoteListBtn');
  if (!serverConfigured()) {
    el.innerHTML = renderEmptyState(
      ICO.cloud,
      'No storage is connected yet',
      'Connect Google Drive, or enter the address of your own server.'
    );
    return;
  }
  if (refreshBtn) refreshBtn.disabled = true;
  el.innerHTML = '<div class="archive-loading muted">Listing your backups…</div>';
  try {
    const res = await api('/api/archives?source=remote');
    const list = res.remote || [];
    state.remoteArchives = list;
    if (!list.length) {
      el.innerHTML = renderEmptyState(
        ICO.cloud,
        `No backups ${placeOn()} yet`,
        `Sync from Home, or turn on “Upload to ${placeName()}” when backing up.`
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
          <div class="archive-main-top">
            <span class="archive-date num">${archiveTitleHTML(mf, r.mod_time)}</span>
            ${noiseCount > 0 ? `<span class="inline-status-warn">${noiseCount} empty or automated</span>` : ''}
          </div>
          <code class="archive-filename" title="${esc(r.name)}">${esc(r.name)}</code>
        </div>
        <div class="remote-arch-chats num" data-label="Chats">${hasSessions ? sessions.length : '—'}</div>
        <div class="remote-arch-size num" data-label="Size">${fmtSize(r.size)}</div>
        <div class="remote-arch-date num" data-label="Modified">${fmtDate(mf ? mf.created_utc : r.mod_time)}</div>
        <div class="remote-arch-enc" data-label="Encryption">${r.encrypted ? '<span class="inline-status-accent">Encrypted</span>' : '<span class="muted">Plain</span>'}</div>
        <div class="remote-arch-actions">
          <button class="btn btn-sm btn-ghost btn-icon-only btn-danger-ghost rem-del-btn" type="button" data-idx="${idx}" title="Delete remote archive" aria-label="Delete ${esc(r.name)}">${ICO.trash}</button>
          ${hasSessions ? `<span class="act-sep" aria-hidden="true"></span><button class="btn btn-sm btn-secondary rem-clean-btn" type="button" data-idx="${idx}">${ICO.clean}<span>Clean…</span></button>` : ''}
        </div>
      </div>`;
    }).join('');

    el.innerHTML = `<div class="remote-arch-list">
      <div class="remote-arch-head">
        <span>Backup</span>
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
        showModal('Delete backup', `<p>Remove <code>${esc(ra.name)}</code> from ${placeName()}?${usesDrive() ? ' It goes to the trash in your Google Drive.' : ''}</p>`, [
          { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
          { label: 'Delete backup', cls: 'btn-danger', onClick: async () => {
            await api('/api/remote/delete', { method: 'POST', body: { name: ra.name } });
            closeModal();
            notify(`Deleted ${ra.name}`, 'ok');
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
    { label: 'Delete permanently', cls: 'btn-danger', onClick: async () => {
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
    ? renderEmptyState(ICO.history, 'Nothing to undo yet', 'Restores you run and chats you delete can be undone from here.')
    : `<table class="tbl"><thead><tr><th>Time</th><th>What happened</th><th>Files</th><th>Action</th></tr></thead><tbody>` +
      journals.map(j => `<tr>
        <td data-label="Time">${fmtDate(j.timestamp)}</td>
        <td data-label="What happened">${j.kind === 'delete' ? `Deleted ${esc(j.title)}` : `Restored from ${pathCell(j.archive)}`}</td>
        <td data-label="Files">${j.kind === 'delete' ? plural(j.moves, 'file', 'files') : `${j.moves} moved, ${j.added} added`}</td>
        <td data-label="Action"><button class="btn btn-sm btn-secondary rb-btn" type="button" data-j="${esc(j.path)}" data-kind="${esc(j.kind || '')}" aria-label="Undo: ${esc(j.kind === 'delete' ? j.title : pathBaseName(j.archive))}">Undo…</button></td>
      </tr>`).join('') + '</tbody></table>';

  jEl.querySelectorAll('.rb-btn').forEach(btn => {
    btn.onclick = async () => {
      const dry = await api('/api/rollback', { method: 'POST', body: { journal: btn.dataset.j, yes: false } });
      const del = btn.dataset.kind === 'delete';
      const body = del
        ? `<p>${plural(dry.moves_undone, 'file goes', 'files go')} back to where ${dry.moves_undone === 1 ? 'it was' : 'they were'}. A chat that is on this computer again is left as it is.</p>`
        : `<p>The files this restore replaced come back, and the ones it added are set aside. Nothing is deleted.</p>
        <div class="summary-strip">
          <div class="stat-pair"><strong>${dry.moves_undone}</strong><span class="muted">put back</span></div>
          <div class="stat-pair"><strong>${dry.added_moved}</strong><span class="muted">set aside</span></div>
        </div>`;
      showModal(del ? 'Bring back what you deleted?' : 'Undo this restore?', body, [
        { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
        { label: del ? 'Undo delete' : 'Undo restore', cls: 'btn-primary', onClick: () => {
          runJobModal(del ? 'Undoing delete' : 'Undoing restore', '/api/rollback', { journal: btn.dataset.j, yes: true }, r => {
            const warn = (r.warnings || []).map(w => `<div class="warn-banner">${ICO.warn}<div>${esc(w)}</div></div>`).join('');
            showModal(del ? 'Delete undone' : 'Restore undone', `${warn ? '' : DONE_MARK}<p>${plural(r.moves_undone, 'file is', 'files are')} back in place.</p>${warn}`, [{ label: 'OK', cls: 'btn-primary', onClick: () => { closeModal(); loadHistory(); loadBackupSessions(); } }]);
          });
        } },
      ]);
    };
  });

  const ents = res.entries || [];
  const clearBtn = document.getElementById('clearHistoryBtn');
  if (clearBtn) clearBtn.disabled = !ents.length;
  hEl.innerHTML = !ents.length
    ? renderEmptyState(ICO.history, 'No activity yet', 'Backups, restores, checks and deletions will appear here.')
    : `<table class="tbl"><thead><tr><th>Time</th><th>Operation</th><th>Status</th><th>Target</th><th>Details</th></tr></thead><tbody>` +
      ents.map(e => `<tr>
        <td data-label="Time">${fmtDate(e.timestamp)}</td>
        <td data-label="Operation">${esc(({ rollback: 'undo' })[e.kind] || e.kind)}</td>
        <td data-label="Status"><span class="tag ${e.status === 'ok' ? 'tag-ok' : 'tag-err'}">${esc(e.status)}</span></td>
        <td data-label="Target">${e.kind === 'delete' ? esc(String(e.archive || '').replace(/ \([a-z-]+:[^)]*\)$/, '')) : e.kind === 'rollback' ? '' : pathCell(e.archive || e.remote || '')}</td>
        <td data-label="Details" class="muted">${e.error ? esc(e.error) : (e.size_bytes ? fmtSize(e.size_bytes) : '')}</td>
      </tr>`).join('') + '</tbody></table>';
}

const clearHistoryBtn = document.getElementById('clearHistoryBtn');
if (clearHistoryBtn) {
  clearHistoryBtn.onclick = () => {
    showModal('Clear activity', `
      <p>Clear all recorded entries from your activity list?</p>
      <p class="muted">Your local archives, AI conversations, and undo records will not be affected.</p>
    `, [
      { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
      { label: 'Clear activity', id: 'confirmClearHistoryBtn', cls: 'btn-danger', onClick: async () => {
        const btn = document.getElementById('confirmClearHistoryBtn');
        btn.disabled = true;
        btn.textContent = 'Clearing…';
        try {
          await api('/api/history/clear', { method: 'POST', body: {} });
          closeModal();
          notify('Activity cleared', 'ok');
          await loadHistory();
        } catch (err) {
          btn.disabled = false;
          btn.textContent = 'Clear activity';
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
      <label class="field-label" for="ov-${esc(key)}">${esc(appPretty(p.name))} (${esc(r.id)})</label>
      <div class="input-group grow">
        <input type="text" id="ov-${esc(key)}" class="ov-inp" data-key="${esc(key)}" value="${esc(ov)}" placeholder="${esc(r.path || '(not detected)')}">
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
    : `<table class="tbl"><thead><tr><th>Windows</th><th>Linux</th><th>Action</th></tr></thead><tbody>` +
      pairs.map((p, i) => `<tr>
        <td data-label="Windows"><code>${esc(p.windows)}</code></td>
        <td data-label="Linux"><code>${esc(p.linux)}</code></td>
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
    ? renderEmptyState(ICO.sliders, 'No saved presets yet', 'Save a named backup preset below to add one-click buttons to Back up.')
    : presets.map(p => `<div class="check-item">
      <div class="check-item-main">
        <div><strong>${esc(p.name)}</strong> · ${p.upload ? 'This computer + ' + placeName() : 'Local'} · ${p.verify ? 'Verify' : 'No verify'}</div>
      </div>
      <div class="check-item-actions">
        <button class="btn btn-sm btn-secondary pr-run" type="button" data-name="${esc(p.name)}">Run</button>
        <button class="btn btn-sm btn-ghost pr-del" type="button" data-name="${esc(p.name)}">Delete</button>
      </div>
    </div>`).join('');
  prEl.querySelectorAll('.pr-run').forEach(b => {
    b.onclick = () => runJobModal(`Running preset: ${b.dataset.name}`, '/api/presets/run', { name: b.dataset.name }, showBackupResult);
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
  if (!windows || !linux) {
    notify('Enter both the Windows folder and the Linux folder.', 'err');
    return;
  }
  const res = await api('/api/pathmap', { method: 'POST', body: { windows, linux } });
  state.config.pathmap = res.pathmap;
  document.getElementById('pmWin').value = '';
  document.getElementById('pmLin').value = '';
  renderSettings();
  notify('Matching folders added.', 'ok');
};

document.getElementById('addPresetBtn').onclick = async () => {
  const name = document.getElementById('presetName').value.trim();
  if (!name) {
    notify('Give the preset a name first.', 'err');
    return;
  }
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
    el.className = 'inline-status-ok sess-vps-tag';
    el.textContent = usesDrive() ? 'In Drive' : 'On server';
  } else if (status === 'outdated') {
    el.className = 'inline-status-warn sess-vps-tag';
    el.textContent = 'Updated';
  } else {
    el.className = 'muted sess-vps-tag';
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
    renderNavServerDot();
  }
}

// Server state for the sidebar dot: null when no server is set up.
let navServer = null;

function renderNavServerDot() {
  const dot = document.getElementById('navServerDot');
  const label = document.getElementById('navServerState');
  if (!dot || !label) return;
  dot.classList.toggle('hidden', !navServer);
  if (navServer) dot.dataset.state = navServer.kind;
  label.textContent = navServer ? `(${navServer.text})` : '';
}

// Fetches server status for Home, the sidebar dot and the "on your server" tags on sessions.
async function loadSyncStatusBar(showToastOnDone = false) {
  const rem = state.config && state.config.remote;
  if (!serverConfigured() || !rem.enabled) {
    latestSyncStatus = null;
    navServer = null;
    refreshSessionVPSTags();
    syncBackupSelectionUI();
    return;
  }
  navServer = { kind: 'warn', text: 'Checking…' };
  renderNavServerDot();
  try {
    const st = await api('/api/sync/status');
    latestSyncStatus = st;
    if (!st.configured) {
      navServer = null;
    } else if (!st.folder_live) {
      navServer = { kind: 'err', text: 'Offline' };
    } else if (!st.folder_writable) {
      navServer = { kind: 'warn', text: 'Read-only' };
    } else {
      navServer = { kind: 'ok', text: 'Online' };
    }
    refreshSessionVPSTags();
    syncBackupSelectionUI();
    if (showToastOnDone) notify('Status updated.', 'ok');
  } catch (err) {
    latestSyncStatus = null;
    navServer = { kind: 'err', text: 'Offline' };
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
      badge.className = 'inline-status muted';
      badge.textContent = 'Not available';
      det.textContent = st.detail || 'Scheduler not supported on this OS';
      btn.disabled = true;
      return;
    }
    if (st.interval_minutes) sel.value = String(st.interval_minutes);
    if (st.installed && st.active) {
      badge.className = 'inline-status inline-status-ok num';
      badge.textContent = `On, every ${st.interval_minutes}m`;
      det.textContent = st.unit_path ? `Unit: ${st.unit_path}` : 'Automatic upload is on';
      btn.className = 'btn btn-sm btn-secondary';
      btn.textContent = 'Turn off';
      btn.dataset.installed = 'true';
    } else if (st.installed) {
      badge.className = 'inline-status inline-status-warn num';
      badge.textContent = st.detail || 'Installed (inactive)';
      det.textContent = st.unit_path || 'Background scheduler installed';
      btn.className = 'btn btn-sm btn-primary';
      btn.textContent = 'Turn on again';
      btn.dataset.installed = 'false';
    } else {
      badge.className = 'inline-status muted';
      badge.textContent = 'Off';
      det.textContent = 'Every 30 minutes SessionBridge offers to upload changed chats. It always asks first.';
      btn.className = 'btn btn-sm btn-secondary';
      btn.textContent = 'Turn on';
      btn.dataset.installed = 'false';
    }
  } catch (err) {
    badge.className = 'inline-status inline-status-err';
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
  if (usesDrive()) return !!(r.drive && r.drive.account_id && r.drive.folder_id);
  return !!(r && r.host);
}

// What the crossing on Home shows: which way chats need to travel, and the one next action.
function homeSet(kind, headline, detail, action, actionLabel, { up = 0, down = 0, serverMeta = '' } = {}) {
  document.getElementById('homeHeadline').textContent = headline;
  document.getElementById('homeDetail').textContent = detail;
  document.getElementById('homeCrossing').dataset.state = kind;
  const known = kind === 'synced' || kind === 'moving';
  const lane = (id, n, moving, idle) => {
    document.getElementById(id).classList.toggle('is-moving', n > 0);
    const count = document.getElementById(id + 'Count');
    const text = n > 0 ? String(n) : '';
    if (count.textContent !== text) {
      count.textContent = text;
      count.classList.remove('is-new');
      void count.offsetWidth;
      count.classList.add('is-new');
    }
    document.getElementById(id + 'Label').textContent = n > 0 ? moving : (known ? idle : '');
  };
  lane('laneUp', up, 'to upload', 'Nothing to upload');
  lane('laneIn', down, 'to bring in', 'Nothing to bring in');
  const rem = (state.config && state.config.remote) || {};
  document.getElementById('homeServerName').textContent = !serverConfigured() ? 'Not set up yet' : usesDrive() ? rem.drive.folder_name : rem.host;
  document.getElementById('homeServerMeta').textContent = serverMeta;
  const btn = document.getElementById('homeActionBtn');
  setBtnLabel(btn, actionLabel);
  btn.disabled = !action;
  btn.onclick = action;
}

const HOME_LIST_LIMIT = 6;
const homeListsOpen = new Set();

function homeListHTML(id, title, rows) {
  if (!rows.length) return '';
  const open = homeListsOpen.has(id);
  const shown = open ? rows : rows.slice(0, HOME_LIST_LIMIT);
  const more = rows.length > HOME_LIST_LIMIT
    ? `<button class="link-btn" type="button" data-home-list="${id}" aria-expanded="${open}">${open ? 'Show fewer' : `Show all ${rows.length}`}</button>` : '';
  return `<section class="home-list"><h2>${title}</h2><ul>${shown.join('')}</ul>${more}</section>`;
}

function homeBothRow(d) {
  const meta = [d.project, appPretty(d.profile), d.source_host ? `also on ${d.source_host}` : ''].filter(Boolean).join(' · ');
  return `<li class="is-both"><b>${esc(d.title || 'Untitled chat')}</b><button class="btn btn-sm btn-secondary" type="button" data-compare="${esc(d.key)}" aria-label="Compare copies of ${esc(d.title)}">Compare</button><span>${esc(meta)}</span></li>`;
}

const HOME_RECENT = 8;

function homeRecentHTML() {
  const chats = (state.backupSessions || []).filter(s => !s.NoiseReason).sort((a, b) => new Date(b.Updated) - new Date(a.Updated)).slice(0, HOME_RECENT);
  if (!chats.length) return '';
  return `<section class="home-list home-recent"><h2>Recent chats</h2><ul>${chats.map(s => `<li>
    <button class="recent-btn" type="button" data-read="${esc(s.Key)}">${esc(s.Title)}</button>
    <time title="${esc(fmtDate(s.Updated))}">${esc(fmtAgo(s.Updated))}</time>
    <span>${esc([s.Project, appPretty(s.Profile)].filter(Boolean).join(' · '))}</span></li>`).join('')}</ul>
    <button class="link-btn" type="button" data-all-chats>See all chats</button></section>`;
}

function homeFolderRow(d) {
  return `<li class="is-both"><b>${esc(d.title || 'Untitled chat')}</b><button class="btn btn-sm btn-secondary" type="button" data-folder="${esc(d.key)}" aria-label="Choose folder for ${esc(d.title)}">Choose folder</button><span>${esc(d.project_path || d.project)}</span></li>`;
}

// Pair a folder from the other system with one here. Every chat from that folder uses it from now on.
function openFolderMatch(d) {
  const there = d.source_os === 'windows' ? 'Windows' : 'Linux';
  const base = pathBaseName(d.project_path).toLowerCase();
  const guess = (state.knownFolders || []).find(f => pathBaseName(f).toLowerCase() === base) || '';
  showModal('Where does this project live here?', `
    <p>On ${there} it is in <code>${esc(d.project_path)}</code>. Pick the same project’s folder on this computer. All its chats will use it.</p>
    <label class="field-label" for="matchFolder">Folder on this computer</label>
    <div class="input-group"><input id="matchFolder" type="text" value="${esc(guess)}" autocomplete="off" spellcheck="false" aria-describedby="matchErr"><button id="matchBrowse" class="btn btn-secondary" type="button">Browse</button></div>
    <div id="matchErr" class="form-inline-err" role="alert"></div>
  `, [
    { label: 'Cancel', cls: 'btn-ghost', onClick: closeModal },
    { label: 'Use this folder', cls: 'btn-primary', onClick: async () => {
      const here = document.getElementById('matchFolder').value.trim();
      const err = document.getElementById('matchErr');
      if (!here) { err.textContent = 'Pick a folder first.'; return; }
      try {
        const pair = d.source_os === 'windows' ? { windows: d.project_path, linux: here } : { windows: here, linux: d.project_path };
        state.config.pathmap = (await api('/api/pathmap', { method: 'POST', body: pair })).pathmap;
      } catch (e) { err.textContent = e.message; return; }
      closeModal();
      notify('Folder matched. The chats are ready to bring in.', 'ok');
      renderSettings();
      loadSyncStatus();
    } },
  ]);
  document.getElementById('matchBrowse').onclick = () => {
    const typed = document.getElementById('matchFolder').value;
    pickFolder(typed, p => { openFolderMatch(d); document.getElementById('matchFolder').value = p; });
  };
}

function homeDiffRow(d, when, note = '') {
  const meta = [d.project, appPretty(d.profile), note].filter(Boolean).join(' · ');
  return `<li><b>${esc(d.title || 'Untitled chat')}</b><time title="${esc(fmtDate(when))}">${esc(fmtAgo(when))}</time><span>${esc(meta)}</span></li>`;
}

document.getElementById('homeLists').addEventListener('click', e => {
  const cmp = e.target.closest('[data-compare]');
  if (cmp) {
    const d = (latestSyncStatus?.remote_newer || []).find(x => x.key === cmp.dataset.compare);
    if (d) openCompare(d);
    return;
  }
  const read = e.target.closest('[data-read]');
  if (read) return openChatPreview(backupSessionByKey.get(read.dataset.read));
  if (e.target.closest('[data-all-chats]')) return switchView('backup');
  const fold = e.target.closest('[data-folder]');
  if (fold) {
    const d = (latestSyncStatus?.remote_newer || []).find(x => x.key === fold.dataset.folder);
    if (d) openFolderMatch(d);
    return;
  }
  const btn = e.target.closest('[data-home-list]');
  if (!btn) return;
  const id = btn.dataset.homeList;
  if (!homeListsOpen.delete(id)) homeListsOpen.add(id);
  renderHome();
  document.querySelector(`[data-home-list="${id}"]`)?.focus();
});

function renderHome() {
  const notes = document.getElementById('homeNotes');
  const lists = document.getElementById('homeLists');
  notes.innerHTML = '';

  // Chats per app on this computer (skip empty & noise sessions so Home matches SyncStatus)
  const byApp = new Map();
  let total = 0;
  for (const s of state.backupSessions || []) {
    if (s.NoiseReason) continue;
    total++;
    const cur = byApp.get(s.Profile) || { n: 0, last: '' };
    cur.n++;
    if (s.Updated && s.Updated > cur.last) cur.last = s.Updated;
    byApp.set(s.Profile, cur);
  }
  document.getElementById('homeLocalMeta').textContent = plural(total, 'chat', 'chats');
  const appRows = [...byApp.entries()].sort((a, b) => b[1].n - a[1].n).map(([p, v]) => `<li>
    <span class="app-tag ${appClass(p)}">${APP_MARK[appClass(p) === 'app-claude' ? 'claude' : 'ag']}${esc(appPretty(p))}</span>
    <time title="${esc(fmtDate(v.last))}">${v.last ? 'changed ' + esc(fmtAgo(v.last)) : ''}</time>
    <span>${plural(v.n, 'chat', 'chats')}</span></li>`);
  lists.dataset.kind = 'idle';
  lists.innerHTML = appRows.length
    ? homeListHTML('apps', 'On this computer', appRows) + homeRecentHTML()
    : '<p class="muted">No Claude or Antigravity chats found on this computer yet.</p>';

  if (!serverConfigured()) {
    homeSet('unset', 'Choose where to keep your chats',
      'SessionBridge keeps your Claude and Antigravity chats the same on every computer, through your Google Drive or a server you own.',
      openStorageChoice, 'Get started');
    return;
  }
  const st = latestSyncStatus;
  if (!st) {
    homeSet('checking', `Checking ${placeName()}…`, '', null, 'Sync now');
    return;
  }
  if (!st.folder_live) {
    if (usesDrive() && st.problem) {
      homeSet('offline', st.problem.summary.replace(/\.$/, ''),
        st.needs_sign_in ? 'Your backups are still there. Use the same Google account.' : st.problem.hint || '',
        st.needs_sign_in ? connectDrive : () => loadSyncStatus(true), st.needs_sign_in ? 'Sign in again' : 'Try again',
        { serverMeta: st.needs_sign_in ? 'Signed out' : 'Not available' });
      return;
    }
    homeSet('offline', `Can’t reach ${placeName()}`,
      'Check your internet connection. If it keeps happening, open Backup storage and use Test connection.',
      () => loadSyncStatus(true), 'Try again', { serverMeta: 'Offline' });
    return;
  }
  const running = new Set(st.running_apps || []);
  const both = (st.remote_newer || []).filter(d => d.conflict);
  const pull = (st.remote_newer || []).filter(d => !d.unencrypted && !d.conflict);
  const unencrypted = (st.remote_newer || []).filter(d => d.unencrypted && !d.conflict).length;
  const bringIn = pull.filter(d => !d.needs_map && !running.has(d.profile));
  const waiting = pull.filter(d => !d.needs_map && running.has(d.profile));
  const needsFolder = pull.filter(d => d.needs_map);
  const up = st.local_newer || [];

  if (st.clock_ahead) {
    const off = Math.abs(st.clock_ahead);
    const by = off >= 5400 ? `about ${Math.round(off / 3600)} hours` : off >= 3000 ? 'about 1 hour' : `about ${Math.round(off / 60)} minutes`;
    notes.innerHTML += `<div class="warn-banner">${ICO.warn}<div><strong>This computer’s clock is ${by} ${st.clock_ahead > 0 ? 'ahead of' : 'behind'} ${usesDrive() ? 'Google’s' : 'your server’s'}.</strong> Sync uses the time to tell which copy is newer, so set the clock before you sync. Switching between Windows and Linux often causes this: turn on automatic time in both.</div></div>`;
  }
  if (waiting.length) {
    const names = [...new Set(waiting.map(d => appPretty(d.profile)))].join(' and ');
    notes.innerHTML += `<div class="warn-banner">${ICO.warn}<div>${esc(names)} is open, so ${plural(waiting.length, 'newer chat waits', 'newer chats wait')} until you close it.</div></div>`;
  }
  if (needsFolder.length) {
    notes.innerHTML += `<div class="warn-banner">${ICO.warn}<div>${plural(needsFolder.length, 'chat comes', 'chats come')} from a folder this computer doesn’t know yet. Choose where ${needsFolder.length === 1 ? 'it belongs' : 'they belong'} below.</div></div>`;
  }
  if (unencrypted) {
    notes.innerHTML += `<div class="warn-banner">${ICO.warn}<div>${plural(unencrypted, 'newer chat is', 'newer chats are')} only in a backup that isn’t encrypted, so sync skips ${unencrypted === 1 ? 'it' : 'them'}. Open that backup from Restore if you made it yourself.</div></div>`;
  }
  if (st.locked_archives) {
    notes.innerHTML += `<div class="warn-banner">${ICO.warn}<div>${plural(st.locked_archives, 'backup', 'backups')} can’t be read with this computer’s passphrase. Check it under Backup storage.</div></div>`;
  }
  const serverMeta = st.latest_backup_at ? `Last upload ${fmtAgo(st.latest_backup_at)}` : 'Nothing uploaded yet';
  const moving = up.length + bringIn.length;
  if (moving || waiting.length || needsFolder.length || both.length) {
    lists.innerHTML = homeListHTML('both', 'Changed on both computers', both.map(homeBothRow))
      + homeListHTML('up', 'To upload', up.map(d => homeDiffRow(d, d.local_updated)))
      + homeListHTML('in', 'To bring in', [
        ...bringIn.map(d => homeDiffRow(d, d.remote_updated, d.source_host ? `from ${d.source_host}` : '')),
        ...waiting.map(d => homeDiffRow(d, d.remote_updated, 'waits until the app is closed')),
      ])
      + homeListHTML('folder', 'Needs a folder', needsFolder.map(homeFolderRow));
    lists.dataset.kind = 'moving';
    if (lists.childElementCount < 3) lists.insertAdjacentHTML('beforeend', homeRecentHTML());
  }
  if (moving) {
    homeSet('moving', plural(moving, 'chat to sync', 'chats to sync'), '', homeSync, 'Sync now', { up: up.length, down: bringIn.length, serverMeta });
  } else if (both.length) {
    homeSet('synced', plural(both.length, 'chat needs you to pick a copy', 'chats need you to pick a copy'), 'It went on separately on two computers. Nothing has been replaced.', homeSync, 'Sync now', { serverMeta });
  } else if (waiting.length || needsFolder.length || unencrypted || st.locked_archives) {
    homeSet('synced', 'Some chats need your attention', '', homeSync, 'Sync now', { serverMeta });
  } else {
    homeSet('synced', 'All your chats are synced', '', homeSync, 'Sync now', { serverMeta });
  }
}

async function homeSync() {
  let st;
  const btn = document.getElementById('homeActionBtn');
  btn.disabled = true;
  setBtnLabel(btn, 'Checking…');
  try {
    st = await api('/api/sync/status');
    latestSyncStatus = st;
  } catch (err) {
    renderHome();
    notify(err.message, 'err');
    return;
  }
  renderHome();
  if (!st.folder_live) return;
  const running = new Set(st.running_apps || []);
  const bringIn = (st.remote_newer || []).filter(d => !d.unencrypted && !d.conflict && !d.needs_map && !running.has(d.profile));
  const up = st.local_newer || [];
  if (!bringIn.length && !up.length) {
    notify('Everything is already synced.', 'ok');
    return;
  }
  const rows = [];
  if (up.length) rows.push(`<li>${ICO.arrowUp}<span>Upload <strong>${plural(up.length, 'chat', 'chats')}</strong> to ${placeName()}</span></li>`);
  if (bringIn.length) rows.push(`<li><span class="flip">${ICO.arrowUp}</span><span>Bring in <strong>${plural(bringIn.length, 'newer chat', 'newer chats')}</strong> from your other computer</span></li>`);
  showModal('Sync your chats?', `
    <ul class="home-plan">${rows.join('')}</ul>
    <details class="home-details"><summary>Choose chats</summary><div class="pick-list">
      ${pickRows('Upload', up)}${pickRows('Bring in', bringIn)}
    </div></details>
    <p class="muted">Nothing is deleted. If a chat changed on both computers, the newer copy is kept and the other is saved so you can undo.</p>
  `, [
    { label: 'Not now', cls: 'btn-ghost', onClick: closeModal },
    { label: 'Sync now', id: 'syncGoBtn', cls: 'btn-primary', onClick: () => {
      const only = [...document.querySelectorAll('.pick-chk:checked')].map(x => x.value);
      const pull = bringIn.some(d => only.includes(d.key));
      const push = up.some(d => only.includes(d.key));
      const body = only.length === up.length + bringIn.length ? { pull, push } : { pull, push, only };
      runJobModal('Syncing your chats', '/api/sync/run', body, async res => {
        await loadBackupSessions();
        await loadSyncStatus();
        if (res.pathmap) state.config.pathmap = res.pathmap.pairs || [];
        const done = [];
        if (res.pushed) done.push(`uploaded ${plural(res.pushed_sessions, 'chat', 'chats')}`);
        if (res.pulled_sessions) done.push(`brought in ${plural(res.pulled_sessions, 'chat', 'chats')}`);
        const both = (res.conflicts || []).length;
        const pick = both ? `<div class="warn-banner">${ICO.warn}<div>${plural(both, 'chat', 'chats')} changed on both computers. This computer’s longer copy was kept. Use Compare on Home to pick one.</div></div>` : '';
        const failed = res.failed_sessions ? `<div class="warn-banner">${ICO.warn}<div>${plural(res.failed_sessions, 'chat', 'chats')} could not be synced. The notes say why.</div></div>` : '';
        const notes = (res.warnings || []).filter(w => !w.includes('changed on both computers'));
        const warn = notes.length
          ? `<details class="home-details"><summary>${plural(notes.length, 'note', 'notes')}</summary><p class="muted">${notes.map(esc).join('<br>')}</p></details>`
          : '';
        showModal('Sync finished', `${(both || failed) && !done.length ? '' : DONE_MARK}<p>${done.length ? 'SessionBridge ' + esc(done.join(' and ')) + '.' : 'Nothing needed to change.'}</p>${failed}${pick}${warn}`,
          [{ label: 'Done', cls: 'btn-primary', onClick: closeModal }]);
      }, null, travelHTML(push, pull));
    } },
  ], { initialFocus: '#syncGoBtn' });
  document.querySelector('.pick-list').onchange = () => {
    const n = document.querySelectorAll('.pick-chk:checked').length;
    const go = document.getElementById('syncGoBtn');
    go.disabled = n === 0;
    go.textContent = n === up.length + bringIn.length ? 'Sync now' : `Sync ${plural(n, 'chat', 'chats')}`;
  };
}

function pickRows(title, list) {
  if (!list.length) return '';
  return `<fieldset><legend>${title}</legend>${list.map(d => `<label class="check-inline"><input type="checkbox" class="pick-chk" value="${esc(d.key)}" checked><span>${esc(d.title || 'Untitled chat')} <span class="muted">${esc(d.project)}</span></span></label>`).join('')}</fieldset>`;
}

// ---- Keyboard shortcuts: single keys, only while nothing is being typed; can be turned off

const SHORTCUTS = [['1 to 6', 'Go to a page, in menu order'], ['S', 'Sync, from any page'], ['/', 'Search your chats'], ['T', 'Next theme'], ['?', 'Show this list'], ['Esc', 'Close a dialog']];
const shortcutsOn = () => { try { return localStorage.getItem('sb-shortcuts') !== 'off'; } catch { return true; } };

function openShortcuts() {
  showModal('Keyboard shortcuts', `
    <dl class="keys">${SHORTCUTS.map(([k, what]) => `<div><dt><kbd>${k}</kbd></dt><dd>${what}</dd></div>`).join('')}</dl>
    <label class="check-inline"><input type="checkbox" class="switch" role="switch" id="shortcutsOn"${shortcutsOn() ? ' checked' : ''}> Use single-key shortcuts</label>
  `, [{ label: 'Close', cls: 'btn-secondary', onClick: closeModal }], { initialFocus: '#modalFoot .btn' });
  document.getElementById('shortcutsOn').onchange = e => { try { localStorage.setItem('sb-shortcuts', e.target.checked ? 'on' : 'off'); } catch {} };
}
document.getElementById('shortcutsBtn').addEventListener('click', openShortcuts);

document.addEventListener('keydown', e => {
  if (e.ctrlKey || e.metaKey || e.altKey || e.repeat || !shortcutsOn()) return;
  if (e.target instanceof Element && e.target.closest('input:not([type="checkbox"]), select, textarea, [contenteditable]')) return;
  if (!document.getElementById('modalBackdrop').classList.contains('hidden')) return;
  const page = document.querySelectorAll('.nav-item')[Number(e.key) - 1];
  if (page) page.click();
  else if (e.key === '?') openShortcuts();
  else if (e.key === '/') {
    switchView('backup');
    document.getElementById('backupSearch').focus();
  } else if (e.key.toLowerCase() === 't') {
    const at = THEMES.findIndex(t => t.id === document.documentElement.dataset.theme);
    applyTheme(THEMES[(at + 1) % THEMES.length].id);
  } else if (e.key.toLowerCase() === 's') {
    switchView('home');
    document.getElementById('homeActionBtn').click();
  } else return;
  e.preventDefault();
});

async function loadHomeAuto() {
  const title = document.getElementById('homeAutoTitle');
  const btn = document.getElementById('homeAutoBtn');
  try {
    const st = await api('/api/autosync');
    if (!st.supported) {
      title.textContent = 'not available on this computer';
      btn.classList.add('hidden');
      return;
    }
    const on = st.installed && st.active;
    title.textContent = on ? `on, every ${st.interval_minutes} minutes` : 'off';
    setBtnLabel(btn, on ? 'Turn off' : 'Turn on');
    btn.onclick = async () => {
      if (!on && !serverConfigured()) { openStorageChoice(); return; }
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
    title.textContent = 'couldn’t check';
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
  document.querySelector('.wizard-fields').onkeydown = e => {
    if (e.key === 'Enter' && e.target instanceof HTMLInputElement) document.getElementById('wzConnectBtn').click();
  };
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
  let existing = [];
  try {
    existing = (await api('/api/archives?source=remote')).remote || [];
  } catch {}
  const encrypt = !!state.config.remote.encrypt || !existing.length || existing.some(a => a.encrypted);
  const savedPhrase = !!(state.secrets && state.secrets.has_archive_passphrase);
  showModal('Your server is connected', `
    <div class="ok-banner">${ICO.ok}<div>SessionBridge can save chats to <strong>${esc(state.config.remote.host)}</strong>.</div></div>
    <label class="check-inline"><input type="checkbox" id="wzEncrypt"${encrypt ? ' checked' : ''}> Lock my backups with a passphrase (recommended)</label>
    <label class="field-label${encrypt ? '' : ' hidden'}" id="wzPassphraseWrap">Passphrase<input id="wzPassphrase" type="password" autocomplete="new-password" placeholder="${savedPhrase ? 'Saved (leave blank to keep)' : ''}"></label>
    <p class="muted">If you use a passphrase, you need it on every computer. It can’t be recovered if you forget it.</p>
  `, [{ label: 'Finish', id: 'wzFinishBtn', cls: 'btn-primary', onClick: wizardFinish }]);
  document.getElementById('wzEncrypt').onchange = e => document.getElementById('wzPassphraseWrap').classList.toggle('hidden', !e.target.checked);
}

async function wizardFinish() {
  const enc = document.getElementById('wzEncrypt').checked;
  const phrase = document.getElementById('wzPassphrase').value;
  if (enc && !phrase && !(state.secrets && state.secrets.has_archive_passphrase)) {
    notify('Enter a passphrase, or untick the box.', 'err');
    return;
  }
  if (enc !== !!state.config.remote.encrypt || (enc && phrase)) {
    const cfg = Object.assign({}, state.config);
    cfg.remote = Object.assign({}, cfg.remote, { encrypt: enc });
    const body = { config: cfg };
    if (enc && phrase) body.archive_passphrase = phrase;
    try {
      const res = await api('/api/config', { method: 'POST', body });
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

// Developer shortcut: build the local clone as it is, install it, restart. A failed build leaves this copy running.
document.getElementById('rebuildBtn').addEventListener('click', () => {
  runJobModal('Rebuilding SessionBridge', '/api/dev/rebuild', {}, () => relaunchApp());
});

document.getElementById('buildLabel').addEventListener('click', async e => {
  try { await navigator.clipboard.writeText(e.currentTarget.dataset.full || e.currentTarget.textContent); notify('Version copied.', 'ok'); } catch {}
});

document.getElementById('checkUpdateBtn').addEventListener('click', async e => {
  const btn = e.currentTarget;
  btn.disabled = true;
  btn.classList.add('is-busy');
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
      notify('A newer version is available. Use “Update & relaunch” in the sidebar.', 'ok');
    }
  } catch (err) {
    notify(err.message, 'err');
  } finally {
    btn.disabled = false;
    btn.classList.remove('is-busy');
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
  showModal('Startup error', `<div class="danger-banner">${ICO.danger}<div>${esc(err.message)}</div></div>`, [{ label: 'Close', cls: 'btn-primary', onClick: closeModal }]);
});
