'use strict';

const NAMES = {
  en: 'English', es: 'Español', fr: 'Français', de: 'Deutsch', pt: 'Português',
  ru: 'Русский', zh: '简体中文', zh_TW: '繁體中文', ja: '日本語', ko: '한국어',
  ar: 'العربية', hi: 'हिन्दी', tr: 'Türkçe', vi: 'Tiếng Việt', id: 'Bahasa Indonesia',
  it: 'Italiano', nl: 'Nederlands', pl: 'Polski', th: 'ไทย'
};

const $ = (id) => document.getElementById(id);

let table = {};
let lang = localStorage.getItem('zecnero.lang') || 'auto';
let last = null;
let walletDirty = false;
let logBusy = false;

/* ---------- i18n ---------- */

function autoCode() {
  const list = navigator.languages && navigator.languages.length ? navigator.languages : [navigator.language || 'en'];
  for (const raw of list) {
    const s = String(raw).toLowerCase();
    if (s.startsWith('zh')) {
      return (s.includes('tw') || s.includes('hk') || s.includes('hant') || s.includes('mo')) ? 'zh_TW' : 'zh';
    }
    const two = s.split('-')[0];
    if (two === 'in') return 'id';
    if (NAMES[two]) return two;
  }
  return 'en';
}

function t(key, ...args) {
  let s = table[key];
  if (s === undefined) s = key;
  // Android strings carry " (%2$d)" style extras that have no meaning here.
  s = s.replace(/\s*[（(]%2\$d[)）]/g, '').replace(/\s*[（(]%4\$d[）)]/g, '');
  if (args.length) {
    s = s.replace(/%(\d)\$[sd]/g, (m, n) => {
      const v = args[Number(n) - 1];
      return v === undefined ? '' : String(v);
    });
  }
  return s;
}

async function loadLang(code) {
  const real = code === 'auto' ? autoCode() : code;
  try {
    const r = await fetch('i18n/' + real + '.json', { cache: 'no-store' });
    if (r.ok) {
      table = await r.json();
      document.documentElement.lang = real === 'zh_TW' ? 'zh-Hant' : real;
      document.body.classList.toggle('rtl', real === 'ar');
      return;
    }
  } catch (e) { /* keep the previous table */ }
  if (real !== 'en') {
    try {
      const r = await fetch('i18n/en.json', { cache: 'no-store' });
      table = await r.json();
    } catch (e) { /* offline: keys stay visible */ }
  }
}

function buildLangSelect() {
  const sel = $('lang');
  sel.innerHTML = '';
  const auto = document.createElement('option');
  auto.value = 'auto';
  auto.textContent = t('lang_auto_short');
  sel.appendChild(auto);
  for (const code of Object.keys(NAMES)) {
    const o = document.createElement('option');
    o.value = code;
    o.textContent = NAMES[code];
    sel.appendChild(o);
  }
  sel.value = lang;
}

function applyTexts() {
  document.title = t('app_title');
  $('t-title').textContent = t('app_title');
  $('t-ver').textContent = 'v' + (last ? last.version : '');
  $('t-walletLabel').textContent = t('wallet_label');
  $('wallet').placeholder = t('wallet_hint');
  $('btnSave').textContent = t('save_apply');
  $('btnRestart').textContent = t('restart_btn');
  $('btnPool').textContent = t('query');
  $('btnWallet').textContent = t('create_wallet');
  $('btnQuit').textContent = t('win_tray_exit');
  $('btnUpdate').textContent = t('win_check_update');
  $('t-mode').textContent = t('ui_mode');
  $('t-threads').textContent = t('win_main_threads');
  $('t-log').textContent = t('log_label');
  $('mode').options[0].textContent = t('ui_pool');
  $('mode').options[1].textContent = t('ui_solo');
  $('t-pool').textContent = t('ui_pool');
  $('pool').options[0].textContent = t('pool_official') + ' (0.5 ZMR)';
  $('pool').options[1].textContent = t('pool_suprnova') + ' (0.01 ZMR)';
  $('btnPause').textContent = last && last.paused ? plain(t('resume_btn')) : plain(t('pause_btn'));
  if ($('lang').options.length) {
    const idx = $('lang').selectedIndex;
    $('lang').options[0].textContent = t('lang_auto_short');
    $('lang').selectedIndex = idx;
  }
  if (last) render(last);
}

/* ---------- formatting ---------- */

function fmtHash(h) {
  if (!h || h < 0.5) return '0 H/s';
  if (h >= 1e6) return (h / 1e6).toFixed(2) + ' MH/s';
  if (h >= 1e3) return (h / 1e3).toFixed(2) + ' kH/s';
  return h.toFixed(0) + ' H/s';
}

function fmtUptime(min) {
  if (min >= 60) return t('dur_hm', Math.floor(min / 60), min % 60);
  return t('dur_m', min);
}

// The strings start with ⏸ / ▶ for phones; the desktop buttons do without.
function plain(s) {
  return s.replace(/^[\s\u23F8\u25B6\u23F5\uFE0F]+/u, '');
}

function errText(code) {
  if (code === 'solo') return t('ui_solo_official');
  if (code === 'miner binary not found') return t('ui_miner_missing');
  return code;
}

/* ---------- render ---------- */

function render(s) {
  last = s;
  const paused = !!s.paused;
  $('btnPause').textContent = paused ? plain(t('resume_btn')) : plain(t('pause_btn'));

  if (paused) {
    $('hashline').textContent = t('hs_paused');
    $('hashsub').textContent = t('hs_resume_hint') || '';
  } else if (!s.hash10 && !s.hash60) {
    $('hashline').textContent = t('hs_connecting');
    $('hashsub').textContent = '';
  } else {
    $('hashline').textContent = fmtHash(s.hash10);
    $('hashsub').textContent = '10s ' + fmtHash(s.hash10) +
      '  ·  60s ' + (s.hash60 ? fmtHash(s.hash60) : '--') +
      '  ·  15m ' + (s.hash900 ? fmtHash(s.hash900) : '--');
  }

  const lines = [];
  lines.push('CPU ' + s.threads + ' ' + t('label_threads') +
    '   ' + t('label_ping') + ' ' + (s.ping || 0) + ' ms' +
    '   ' + t('label_uptime') + ' ' + fmtUptime(s.uptimeMin || 0));
  lines.push(t('pool_mined', (s.balance || 0).toFixed(6), (s.payTo || 0.5).toFixed(1)));
  if (s.mode === 'solo') lines.push(t('ui_mode') + ': ' + t('ui_solo'));
  if (s.error) lines.push('⚠ ' + errText(s.error));
  $('stats').textContent = lines.join('\n');

  if (!walletDirty && document.activeElement !== $('wallet')) $('wallet').value = s.wallet || '';
  if (document.activeElement !== $('mode')) $('mode').value = s.mode || 'pool';
  if (document.activeElement !== $('pool')) $('pool').value = s.pool || 'suprnova';

  if ($('threads').options.length === 0) {
    const cores = s.cores || 2;
    const list = cores < 2 ? [1] : Array.from({ length: Math.floor(cores / 2) }, (_, i) => (i + 1) * 2);
    for (const n of list) {
      const o = document.createElement('option');
      o.value = String(n);
      o.textContent = String(n);
      $('threads').appendChild(o);
    }
  }
  if (document.activeElement !== $('threads')) $('threads').value = String(s.threads || 1);

  $('feeNote').textContent = s.mode === 'solo' ? t('ui_solo') : '';
  $('installInfo').textContent = s.minerFound ? s.minerPath : t('ui_miner_missing');
}

/* ---------- api ---------- */

async function api(path, body) {
  const opt = { method: 'GET', headers: { 'X-Zecnero': '1' } };
  if (body !== undefined) {
    opt.method = 'POST';
    opt.headers['Content-Type'] = 'application/json';
    opt.body = JSON.stringify(body);
  }
  const r = await fetch(path, opt);
  const text = await r.text();
  let data = null;
  try { data = JSON.parse(text); } catch (e) { data = null; }
  return { ok: r.ok, data, text };
}

async function pollState() {
  try {
    const r = await fetch('api/state', { cache: 'no-store' });
    if (r.ok) render(await r.json());
  } catch (e) { /* server gone */ }
}

async function pollLog() {
  if (logBusy) return;
  logBusy = true;
  try {
    const r = await fetch('api/log', { cache: 'no-store' });
    const txt = await r.text();
    const el = $('log');
    if (el.textContent !== txt) {
      const atBottom = el.scrollTop + el.clientHeight >= el.scrollHeight - 24;
      el.textContent = txt;
      if (atBottom) el.scrollTop = el.scrollHeight;
    }
  } catch (e) { /* ignore */ }
  logBusy = false;
}

function toast(msg) {
  const el = $('toast');
  el.textContent = msg;
  el.classList.add('on');
  clearTimeout(toast.timer);
  toast.timer = setTimeout(() => el.classList.remove('on'), 2600);
}

/* ---------- events ---------- */

$('btnPause').addEventListener('click', async () => {
  const pause = !(last && last.paused);
  const r = await api('api/pause', { paused: pause });
  if (r.data) render(r.data);
});

$('btnRestart').addEventListener('click', async () => {
  const r = await api('api/restart', {});
  if (r.data) render(r.data);
});

$('btnPool').addEventListener('click', () => {
  const w = (last && last.wallet) || '';
  const url = last && last.pool === 'official'
    ? 'https://pool.zecnero.org/miner/' + w
    : 'https://zmr.suprnova.cc/YourStats.html?wallet=' + w;
  window.open(url, '_blank', 'noopener');
});

$('btnWallet').addEventListener('click', () => {
  window.open('https://wallet.zecnero.org/', '_blank', 'noopener');
});

$('btnQuit').addEventListener('click', async () => {
  await api('api/quit', {});
  toast(t('win_tray_exit'));
  document.title = t('app_title');
  $('hashline').textContent = '—';
  $('btnPause').disabled = true;
  $('btnRestart').disabled = true;
});

$('btnUpdate').addEventListener('click', async () => {
  $('btnUpdate').disabled = true;
  try {
    const r = await fetch('api/update', { cache: 'no-store' });
    const info = await r.json();
    if (info.error) {
      toast(info.error === 'network' ? t('upd_err_network') : t('upd_http_error', 0));
    } else if (info.newer) {
      toast(t('upd_found_title', 'v' + info.latest));
      window.open(info.url || 'https://github.com/mndgdd/ZecneroMiner-Linux/releases', '_blank', 'noopener');
    } else {
      toast(t('upd_latest', info.current));
    }
  } catch (e) {
    toast(t('upd_err_network'));
  }
  $('btnUpdate').disabled = false;
});

$('wallet').addEventListener('input', () => { walletDirty = true; });

$('btnSave').addEventListener('click', async () => {
  const wallet = $('wallet').value.trim();
  if (wallet && !wallet.startsWith('nu1')) {
    toast(t('toast_wallet_prefix'));
    return;
  }
  const body = {
    wallet: wallet,
    threads: Number($('threads').value) || 1,
    mode: $('mode').value,
    pool: $('pool').value,
    lang: lang
  };
  const r = await api('api/config', body);
  if (!r.ok) {
    const msg = (r.data && r.data.error) || 'error';
    toast(msg === 'wallet must start with nu1' ? t('toast_wallet_prefix') : msg);
    return;
  }
  walletDirty = false;
  if (r.data) render(r.data);
  toast(t('toast_wallet_saved'));
});

$('mode').addEventListener('change', () => {
  if ($('mode').value === 'solo') toast(t('ui_solo_official'));
});

$('lang').addEventListener('change', async () => {
  lang = $('lang').value;
  localStorage.setItem('zecnero.lang', lang);
  await loadLang(lang);
  applyTexts();
  pollState();
  // Keep it on the server too, so another browser opens in the same language.
  fetch('api/lang', {
    method: 'POST',
    headers: { 'X-Zecnero': '1', 'Content-Type': 'application/json' },
    body: JSON.stringify({ lang: lang }),
  }).catch(() => {});
});

/* ---------- boot ---------- */

(async () => {
  buildLangSelect();
  await pollState();
  // A browser that never picked a language follows the one saved on the server
  // (so a fresh browser, or another machine, shows the same language).
  if (!localStorage.getItem('zecnero.lang') && last && last.lang &&
      last.lang !== 'auto' && NAMES[last.lang]) {
    lang = last.lang;
  }
  await loadLang(lang);
  buildLangSelect();
  applyTexts();
  await pollState();
  applyTexts();
  setInterval(pollState, 2000);
  setInterval(pollLog, 3000);
  pollLog();
})();

