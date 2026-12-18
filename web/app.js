'use strict';
const $ = (s) => document.querySelector(s);
let active = false;
const esc = (v) =>
  String(v ?? '').replace(
    /[&<>"']/g,
    (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c],
  );
const paths = {
  thermo: 'M9 14V5a3 3 0 1 1 6 0v9a5 5 0 1 1-6 0ZM12 9v9M18 5h3M18 9h2',
  home: 'M3 3h7v7H3z M14 3h7v7h-7z M3 14h7v7H3z M14 14h7v7h-7z',
  box: 'M3 7l9-5 9 5v10l-9 5-9-5Z M3 7l9 5 9-5M12 12v10 M7.5 4.5l9 5',
  store:
    'M4 10v11h16V10M2 9l2-6h16l2 6a3.33 3.33 0 0 1-6.67 0 3.33 3.33 0 0 1-6.66 0A3.33 3.33 0 0 1 2 9ZM9 21v-6h6v6',
  server: 'M3 4h18v6H3zM3 14h18v6H3z M6 7h1M6 17h1',
  history: 'M3 12a9 9 0 1 0 2-6L3 8M3 3v5h5M12 7v6l3 2',
  reload: 'M20 10a8 8 0 0 0-14-4L3 9m0-6v6h6 M4 14a8 8 0 0 0 14 4l3-3m0 6v-6h-6',
  up: 'M12 16V3m-5 5 5-5 5 5M4 15v5h16v-5',
  check: 'M5 12l4 4 10-10',
  next: 'M9 5l7 7-7 7',
  x: 'M6 6l12 12M6 18 18 6',
  cpu: 'M5 5h14v14H5ZM9 9h6v6H9ZM9 2v3m6-3v3M9 19v3m6-3v3M2 9h3M2 15h3m14 0h3m-3-6h3',
  time: 'M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0ZM12 7v5l3 2',
  disk: 'M2 13l4-9h12l4 9v6H2ZM2 13h20M6 16h1m3 0h1',
  terminal: 'M3 4h18v16H3z M7 9l3 3-3 3m6 0h4',
  layers: 'M2 7l10-5 10 5-10 5ZM2 12l10 5 10-5M2 17l10 5 10-5',
  find: 'M16.5 10a6.5 6.5 0 1 1-13 0 6.5 6.5 0 0 1 13 0ZM15 15l6 6',
  db: 'M4 6c0-5 16-5 16 0s-16 5-16 0v12c0 5 16 5 16 0V6M4 12c0 5 16 5 16 0',
  pulse: 'M2 12h5l3-8 4 16 3-8h5',
  shield: 'M12 2l9 4v5q0 7-9 11-9-4-9-11V6ZM8 12l3 3 5-6',
  gear: 'M12 2 21 7v10l-9 5-9-5V7ZM16 12a4 4 0 1 1-8 0 4 4 0 1 1 8 0Z',
  link: 'M9 15l6-6M10 6l2-2a5.65 5.65 0 0 1 8 8l-2 2M14 18l-2 2a5.65 5.65 0 0 1-8-8l2-2',
};
const ic = (name, n = 18) =>
  `<svg aria-hidden="true" width="${n}" height="${n}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="${paths[name]}"/></svg>`;
let pages;
registerLabels(() => {
  pages = {
    home: tr('Overview'),
    box: tr('Installed'),
    store: tr('Store'),
    server: tr('Services'),
    history: tr('Activity'),
  };
});
let verbs;
registerLabels(() => {
  verbs = {
    install: tr('Install'),
    refresh: tr('Update'),
    remove: tr('Remove'),
    revert: tr('Revert'),
    start: tr('Start'),
    stop: tr('Stop'),
    restart: tr('Restart'),
  };
});
const colors = {
  core: 0,
  'hello-world': 2,
  snapd: 1,
  redis: 4,
  mysql: 0,
  docker: 0,
  postgresql: 3,
  mosquitto: 1,
  htop: 2,
};
const symbols = {
  core: 'layers',
  'hello-world': 'terminal',
  snapd: 'gear',
  redis: 'db',
  mysql: 'db',
  postgresql: 'db',
  mosquitto: 'link',
  htop: 'pulse',
  docker: 'box',
};
let hints;
registerLabels(() => {
  hints = {
    redis: tr('In-memory key-value database and cache'),
    docker: tr('Container runtime and command-line tools'),
    postgresql: tr('Open-source relational database'),
    mysql: tr('MySQL server and client'),
    mosquitto: tr('Lightweight MQTT broker'),
    htop: tr('Interactive process viewer'),
  };
});
const ico = (name) =>
  `<span class="pkgico t${colors[name] ?? name.length % 5}">${ic(symbols[name] || 'box', 23)}</span>`;
const tag = (label, cls = '') => `<span class="tag ${cls}">${esc(label)}</span>`;
const navBtn = (id, txt) =>
  `<button class="link" data-nav="${id}">${txt}${ic('next', 14)}</button>`;
const heading = (txt, count, id) =>
  `<div class="heading"><h2>${txt} <span class="count">${count}</span></h2>${navBtn(id, tr('View all'))}</div>`;
const empty = (i, t, desc, action = '') =>
  `<div class="empty">${ic(i, 30)}<h2>${esc(t)}</h2><p>${esc(desc)}</p>${action}</div>`;
const loading = (t) => `<div class="empty"><div class="spinner"></div><p>${esc(t)}</p></div>`;
const date = (v, time = false) => {
  if (!v) return '—';
  const d = new Date(v);
  if (isNaN(d)) return '—';
  return new Intl.DateTimeFormat(language, {
    hourCycle: 'h23',
    hour: '2-digit',
    minute: '2-digit',
    ...(time ? { second: '2-digit' } : { month: 'short', day: 'numeric' }),
  }).format(d);
};
const size = (v) =>
  !Number.isFinite(v)
    ? '—'
    : v >= 1073741824
      ? (v / 1073741824).toFixed(1) + ' GiB'
      : v >= 1048576
        ? (v / 1048576).toFixed(1) + ' MiB'
        : Math.ceil(v / 1024) + ' KiB';
const pub = (p) => p.publisher?.['display-name'] || p.publisher?.username || p.developer || '—';
const facts = (list) =>
  `<div class="facts">${list.map(([a, b]) => `<div class="between"><span>${esc(a)}</span><span>${esc(b || '—')}</span></div>`).join('')}</div>`;
const statusName = (c) =>
  ({
    Done: tr('Done'),
    Error: tr('Failed'),
    Doing: tr('Running'),
    Do: tr('Pending'),
    Undone: tr('Undone'),
    Undoing: tr('Undoing'),
    Wait: tr('Pending'),
    Hold: tr('On hold'),
  })[c.status] || c.status;
const statusTag = (c) =>
  tag(statusName(c), c.status === 'Done' ? '' : c.ready || c.status === 'Error' ? 'fail' : 'amber');
const display = (c) =>
  ({
    'Initialize system state': tr('Initialize system state'),
    'Initialize device': tr('Initialize device'),
  })[c.summary] ||
  c.summary.replace(
    /^(Install|Refresh|Remove|Revert) "([^"]+)" snap$/,
    (_, v, n) => verbs[v.toLowerCase()] + ' ' + n,
  );
let page = 'home',
  data,
  online = false,
  store = [],
  storeState = '',
  term = '',
  filter = '',
  detail,
  dialogType = '',
  dialogId = '',
  selected,
  updates = null;
let busy = false,
  sending = false,
  sequence = 0,
  timer,
  searching = 0,
  lastSync = 0;
const panel = $('#panel'),
  confirmBox = $('#confirm');
const current = () =>
  data.snaps.filter((x) => x.status === 'active').sort((a, b) => a.name.localeCompare(b.name));
const installed = (name) => data.snaps.find((p) => p.name === name && p.status === 'active');
const serviceList = () => data.apps.filter((a) => a.daemon);
const upFor = (n) => updates?.find((p) => p.name === n);
const allow = (p) =>
  p.type === 'app' && !/^(snapd|core\d*|snapd-desktop-integration)$/.test(p.name);
const appName = (a) => (a.snap === a.name ? a.name : `${a.snap}.${a.name}`);
function tell(msg) {
  const t = $('#toast');
  t.textContent = msg;
  t.hidden = false;
  clearTimeout(timer);
  timer = setTimeout(() => (t.hidden = true), 3800);
}
async function post(url, body = {}) {
  const resp = await fetch(url, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  }).catch(() => {
    throw Error(tr('Cannot reach the device. Check your connection and reload.'));
  });
  if (resp.status === 401 && url === '/api') {
    active = false;
    document.body.classList.add('locked');
    location.reload();
  }
  const result = await resp.json();
  if (!resp.ok || result.error) throw Error(tr(result.error) || tr('Request failed'));
  return result;
}
async function request(op, p = {}) {
  return (await post('/api', { ...p, op })).data;
}
function chrome() {
  $('#title').textContent = pages[page];
  document.title = pages[page] + ' · Snapd Panel';
  $('#nav').innerHTML = Object.entries(pages)
    .map(
      ([k, v]) =>
        `<button data-nav="${k}" ${k === page ? 'class="active" aria-current="page"' : ''}>${ic(k, 19)}${v}</button>`,
    )
    .join('');
  $('#connection').innerHTML =
    `<span class="dot ${online ? '' : 'off'}"></span>${online ? tr('snapd connected') : busy ? tr('Connecting') : tr('Disconnected')}`;
  $('#stamp').textContent = lastSync
    ? (online ? tr('Synced ') : tr('Last sync ')) + date(lastSync, true)
    : '';
  $('#sync').innerHTML = ic('reload');
  $('#sync').disabled = busy;
  $('#sync svg').classList.toggle('spin', busy);
  $('#updates').innerHTML =
    ic('up', 16) + tr('Check for updates') + (updates?.length ? ` (${updates.length})` : '');
  $('#updates').disabled = !online;
}
function pkgRow(p, full = false) {
  const v = upFor(p.name);
  return `<button class="row" data-do="pkg" data-id="${esc(p.name)}">${ico(p.name)}<div class="flex"><strong>${esc(p.name)}</strong><div class="muted ellipsis">${esc(p.version)}${tr(' · Rev. ')}${esc(p.revision)}</div></div>${full ? `<div class="wide ellipsis">${esc(pub(p))}</div><div class="wide mono ellipsis">${esc(p['tracking-channel'])}</div>` : ''}${v ? tag(tr('Update available'), 'amber') : tag(tr('Enabled'))}${ic('next', 16)}</button>`;
}
function eventRow(c, full = false) {
  const done = c.status === 'Done';
  return `<button class="event" data-do="change" data-id="${esc(c.id)}"><span class="mark ${done ? '' : c.ready ? 'fail' : 'pending'}">${ic(done ? 'check' : c.ready ? 'x' : 'time', 15)}</span><span class="flex"><strong>${esc(display(c))}</strong><small>#${esc(c.id)} ${date(c['spawn-time'])}${full ? ' ' + c.tasks.length + tr(' tasks') : ''}</small></span>${full ? statusTag(c) + ic('next', 15) : ''}</button>`;
}
function meter(icon, title, [used, total], cls = '') {
  const pct = Math.min(100, Math.round((used / total) * 100));
  return `<div class="card metric"><div class="between"><div class="key">${ic(icon, 17)}${title}</div><small>${pct}%</small></div><div class="measure"><strong>${size(used)}</strong><small>/ ${size(total)}</small></div><div class="track ${cls}"><i style="width:${pct}%"></i></div></div>`;
}
function dashboard() {
  const { info: i, changes } = data,
    pk = current(),
    rel = i['os-release'],
    s = serviceList(),
    when = i.refresh?.next;
  const chips = [
    ['layers', rel.id === 'debian' ? 'Debian ' + rel['version-id'] : rel.id],
    ['cpu', i.architecture],
    ['box', 'snapd ' + i.version],
  ];
  return `<div class="hero card"><img class="art" src="/board.svg" alt=""><div><div class="eyebrow"><span><span class="dot ${online ? '' : 'off'}"></span>${online ? tr('Online') : tr('Offline')}</span></div><h2>${esc(i.model.replace(/ Rev .*/, ''))}</h2><div class="mono">${esc(location.hostname)}</div><div class="chiprow">${chips.map(([k, v]) => `<span>${ic(k, 14)}${esc(v)}</span>`).join('')}</div></div></div>
 <div class="stats">${sensorCard('temp')}${sensorCard('usage')}${meter('cpu', tr('Memory'), i.memory, 'blue')}${meter('disk', tr('Root storage'), i.disk)}
 <div class="card metric timetable"><div class="key">${ic('time', 17)}${tr('Next update check')}</div><span>${when ? date(when) : tr('No schedule')}</span><button class="link" data-do="info">${tr('Device details ')}${ic('next', 13)}</button></div></div>
 <div class="grid"><div class="card">${heading(tr('Installed snaps'), pk.length, 'box')}${
   pk
     .slice(0, 4)
     .map((p) => pkgRow(p))
     .join('') ||
   empty('box', tr('No snaps installed'), '', navBtn('store', tr('Browse the store')))
 }</div>
 <div class="card events">${heading(tr('Recent activity'), changes.length, 'history')}${
   changes
     .slice(0, 4)
     .map((c) => eventRow(c))
     .join('') || empty('history', tr('No recent changes'), '')
 }</div></div>`;
}
function searchBox() {
  return `<form class="search" id="search">${ic('find', 19)}<input type="search" aria-label="${tr('Search snaps')}" autocomplete="off" id="word" value="${esc(page === 'store' ? term : filter)}" placeholder="${page === 'store' ? tr('Search the Snap Store for redis, docker, mysql…') : tr('Filter by name or publisher')}">${page === 'store' ? '<button class="primary">' + tr('Search') + '</button>' : ''}</form>`;
}
function installedList() {
  const list = current().filter((p) =>
    (p.name + ' ' + pub(p)).toLowerCase().includes(filter.trim().toLowerCase()),
  );
  return `<div class="between"><h2>${tr('Snaps ')}<span class="count">${list.length}</span></h2><small>${tr('Active revisions')}</small></div><div class="card rowlist">${list.map((p) => pkgRow(p, true)).join('') || empty('box', tr('No matching snaps'), tr('Try another term or search the store.'), navBtn('store', tr('Open store')))}</div>`;
}
function shop() {
  if (storeState === 'busy') return loading(tr('Searching the Snap Store…'));
  if (storeState)
    return empty(
      'store',
      tr('Store unavailable'),
      storeState,
      `<button class="secondary" data-do="again">${tr('Retry')}</button>`,
    );
  return `<div class="between"><h2>${term ? tr('Search results') : tr('Popular snaps')} <span class="count">${store.length}</span></h2>${term ? '<button class="link" data-do="clear">' + tr('Back to popular snaps') + '</button>' : `<small>Snap Store · ${esc(data.info.architecture)}</small>`}</div><div class="store">${store.map((p) => `<button class="card tile" data-do="detail" data-id="${esc(p.name)}"><div class="key">${ico(p.name)}<div class="flex"><strong>${esc(p.name)}</strong><small>${esc(pub(p))}</small></div></div><p>${esc(hints[p.name] || p.summary || p.title)}</p><div class="between"><small>${esc(p.version)} · ${size(p['download-size'])}</small>${installed(p.name) ? tag(tr('Installed')) : '<span class="link">' + tr('Details ') + '' + ic('next', 14) + '</span>'}</div></button>`).join('')}</div>${store.length ? '' : empty('find', tr('No matching snaps'), tr('Try a shorter search term.'))}`;
}
// A fresh featured response already contains exact channel metadata.
// The privileged helper always checks the store again before installation.
let featured = [],
  featuredUntil = 0;
async function browse(q) {
  const id = ++searching;
  term = q.trim();
  storeState = 'busy';
  render();
  try {
    const cached = !term && featuredUntil > Date.now();
    const list = cached ? featured : await request(term ? 'search' : 'featured', { q: term });
    if (id !== searching) return;
    if (!term && !cached) {
      featured = list;
      featuredUntil = Date.now() + 120000;
    }
    store = list;
    storeState = '';
  } catch (e) {
    if (id !== searching) return;
    storeState = e.message || tr('Connection lost');
  }
  if (page === 'store') render();
}
function servicePage() {
  const svc = serviceList();
  return `<div class="between"><h2>${tr('Snap services ')}<span class="count">${svc.length}</span></h2><small>${tr('Daemons provided by installed snaps')}</small></div><div class="card rowlist">${svc.map((a) => `<div class="row">${ico(a.snap)}<div class="flex"><strong>${esc(a.snap + '.' + a.name)}</strong><small>${tr('Start at boot · ')}${a.enabled ? tr('On') : tr('Off')}</small></div>${tag(a.active ? tr('Active') : tr('Stopped'), a.active ? '' : 'gray')}<div class="actions" style="border:0;margin:0;padding:0">${(a.active ? ['restart', 'stop'] : ['start']).map((k) => `<button class="secondary" data-do="service" data-key="${k}" data-id="${esc(a.snap)}" data-svc="${esc(a.name)}">${verbs[k]}</button>`).join('')}</div></div>`).join('') || empty('server', tr('No snap services'), tr('Installed snaps have no background services. Services will appear here when available.'), navBtn('store', tr('Browse the store')))}</div>`;
}
function render() {
  chrome();
  if (!data) return;
  const v = $('#view');
  if (page === 'home') v.innerHTML = dashboard();
  if (page === 'box') v.innerHTML = searchBox() + '<div id="list">' + installedList() + '</div>';
  if (page === 'store') v.innerHTML = searchBox() + shop();
  if (page === 'server') v.innerHTML = servicePage();
  if (page === 'history')
    v.innerHTML = `<div class="between"><h2>${tr('Change history ')}<span class="count">${data.changes.length}</span></h2><small>${tr('Select a change to see its tasks · Local time')}</small></div><div class="card rowlist">${data.changes.map((c) => eventRow(c, true)).join('') || empty('history', tr('No changes'), '')}</div>`;
}
function showBox(title, html, box = panel) {
  const scroll = box.open ? box.scrollTop : 0;
  box.innerHTML = `<div class="heading"><h2>${esc(title)}</h2><button aria-label="${tr('Close')}" data-do="close">${ic('x')}</button></div><div class="inner">${html}</div>`;
  if (!box.open) box.showModal();
  box.scrollTop = scroll;
}
function panelView(kind, title, html, id = '') {
  dialogType = kind;
  dialogId = id;
  sequence++;
  showBox(title, html);
}
const pkgHead = (p) =>
  `<div class="key">${ico(p.name)}<div class="flex"><h2>${esc(p.name)}</h2><small>${esc(pub(p))}${p.publisher?.validation === 'verified' ? tr(' · Verified publisher') : ''}</small></div></div>`;
const caution = () =>
  data.info.confinement === 'strict'
    ? ''
    : '<div class="note">' +
      tr('This device supports only partial confinement. Verify the publisher before installing.') +
      '</div>';
function pkgPanel(name) {
  const p = installed(name);
  if (!p) return;
  const prev = data.snaps.filter((x) => x.name === name && x.status === 'installed');
  const apps = data.apps.filter((a) => a.snap === name);
  const update = upFor(name);
  panelView(
    'pkg',
    tr('Snap details'),
    pkgHead(p) +
      `<p>${esc(p.summary)}</p>` +
      facts([
        [tr('Installed version'), p.version],
        [tr('Revision'), p.revision],
        [tr('Tracking channel'), p['tracking-channel']],
        [tr('Installed size'), size(p['installed-size'])],
        [tr('Installed (local time)'), date(p['install-date'])],
        [tr('Type / confinement'), p.type + ' / ' + p.confinement],
        [tr('Retained revisions'), prev.map((p) => p.revision).join(', ') || tr('None')],
      ]) +
      (apps.length
        ? `<h3>${tr('Commands')}</h3>${apps.map((a) => `<code>${esc(appName(a))}</code>`).join('')}`
        : '') +
      `<div style="margin-top:12px"><button class="link" data-do="access" data-id="${esc(name)}">${ic('shield', 15)}${tr('View interfaces ')}${ic('next', 14)}</button></div>` +
      (allow(p)
        ? `<div class="actions"><button data-do="action" data-key="remove" class="secondary red">${tr('Remove')}</button><button data-do="action" data-key="revert" class="secondary" ${prev.length ? '' : 'disabled title="' + tr('No previous revision available') + '"'}>${tr('Revert')}</button>${update ? `<button data-do="action" data-key="refresh" class="primary">${tr('Update to ')}${esc(update.version)}</button>` : updates ? tag(tr('Up to date')) : '<button data-do="updates" class="primary">' + tr('Check for updates') + '</button>'}</div>`
        : '<div class="note">' +
          tr('System components are read-only here. snapd manages their updates.') +
          '</div>'),
    name,
  );
}
async function accessPanel(name) {
  panelView('access', name + tr(' · Interfaces'), loading(tr('Loading interfaces…')), name);
  const id = sequence;
  try {
    const list = await request('access', { name });
    if (!panel.open || sequence !== id) return;
    const rows = list
      .map(
        (x) =>
          `<div class="row"><div class="flex"><strong>${esc(x.plug)}</strong><small>${esc(x.interface)}${x.to.length ? ' → ' + esc(x.to.join(', ')) : ''}</small></div>${x.to.length ? tag(tr('Connected')) : tag(tr('Disconnected'), 'gray')}</div>`,
      )
      .join('');
    showBox(
      name + tr(' · Interfaces'),
      '<button class="link" data-do="pkg" data-id="' +
        esc(name) +
        '">' +
        tr('‹ Back to snap details') +
        '</button>' +
        (list.length
          ? '<p>' + tr('Interfaces requested by this snap and their connections.') + '</p>' + rows
          : empty(
              'shield',
              tr('No plugs declared'),
              tr('This view lists only the interfaces requested by the snap.'),
            )) +
        caution(),
    );
  } catch (e) {
    showError(id, e);
  }
}
let taskLabels;
registerLabels(() => {
  taskLabels = {
    prerequisites: tr('Check dependencies'),
    'download-snap': tr('Download snap'),
    'validate-snap': tr('Verify signatures and integrity'),
    'mount-snap': tr('Mount snap'),
    'copy-snap-data': tr('Prepare application data'),
    'setup-profiles': tr('Configure security policies'),
    'link-snap': tr('Activate revision'),
    'auto-connect': tr('Connect interfaces'),
    'set-auto-aliases': tr('Set automatic aliases'),
    'setup-aliases': tr('Create command aliases'),
    'start-snap-services': tr('Start services'),
    'stop-snap-services': tr('Stop services'),
    'run-hook': tr('Run hook'),
    'unlink-snap': tr('Deactivate revision'),
    'discard-snap': tr('Discard old revision'),
  };
});
function taskTitle(t) {
  const match = t.summary.match(/"([^"]+)"/);
  const desc = taskLabels[t.kind];
  return desc ? desc + (match ? ' · ' + match[1] : '') : t.summary;
}
function taskPanel(id) {
  const opened = new Set(
    Array.from(panel.querySelectorAll('details[open]')).map((x) => x.textContent),
  );
  const c = data.changes.find((c) => c.id === id);
  if (!c) {
    panelView('change', tr('Change #') + id, loading(tr('Loading change…')), id);
    return;
  }
  const tasks = c.tasks || [],
    finished = tasks.filter((t) => t.status === 'Done').length;
  const pct = tasks.length ? Math.round((finished * 100) / tasks.length) : 0;
  panelView(
    'change',
    tr('Change #') + id,
    `<div class="between"><h2>${esc(display(c))}</h2>${statusTag(c)}</div><p>${tr('Started ')}${date(c['spawn-time'])}${tr(' · Completed ')}${finished} / ${tasks.length}${tr(' subtasks')}</p><div class="track"><i style="width:${pct}%"></i></div>${c.err ? `<div class="error">${esc(c.err)}</div>` : ''}<div class="sep"></div>` +
      tasks
        .map(
          (t) =>
            `<div class="task">${statusTag(t)}<details><summary>${esc(taskTitle(t))}</summary><small>#${esc(t.id)} · ${esc(t.summary)}</small></details>${t.status === 'Doing' && t.progress?.total > 1 ? `<br>${esc(t.progress.done)} / ${esc(t.progress.total)}` : ''}</div>`,
        )
        .join(''),
    id,
  );
  for (const item of panel.querySelectorAll('details'))
    if (opened.has(item.textContent)) item.open = true;
}
async function detailPanel(name) {
  if (installed(name)) return pkgPanel(name);
  panelView('detail', tr('Store details'), loading(tr('Loading stable channels…')), name);
  const id = sequence;
  try {
    const cached =
      featuredUntil > Date.now() && featured.find((pkg) => pkg.name === name && pkg.channels);
    const p = cached || (await request('detail', { name }));
    if (id !== sequence || !panel.open) return;
    detail = p;
    const channels = Object.entries(p.channels || {}).filter(
      ([k, v]) => k.endsWith('/stable') && v.confinement === 'strict',
    );
    const content =
      p.type === 'app' && channels.length
        ? `<div class="between"><b>${tr('Stable channel')}</b><select id="channel" aria-label="${tr('Select a stable channel')}">${channels.map(([k, v]) => `<option value="${esc(k)}" ${p.channel === k ? 'selected' : ''}>${esc(k)} · ${esc(v.version)}</option>`).join('')}</select></div><div id="chosen"></div>${caution()}<div class="actions"><button class="primary" data-do="install">${tr('Install on device')}</button></div>`
        : '<div class="note">' +
          tr('Only apps with strict confinement on a stable channel can be installed here.') +
          '</div>';
    showBox(
      tr('Store details'),
      pkgHead(p) +
        `<p>${esc(p.summary)}</p><p>${esc((p.description || '').slice(0, 400))}${p.description?.length > 400 ? '…' : ''}</p>` +
        content,
    );
    if ($('#channel')) choose();
  } catch (e) {
    showError(id, e);
  }
}
function choose() {
  const r = detail.channels[$('#channel').value];
  $('#chosen').innerHTML = facts([
    [tr('Revision'), r.revision],
    [tr('Download excluding base'), size(r.size)],
    [tr('Confinement'), r.confinement],
  ]);
}
function showError(id, e) {
  if (sequence === id && panel.open)
    showBox(tr('Could not load details'), empty('x', tr('Query failed'), e.message));
}
async function updatePanel() {
  panelView('updates', tr('Updates'), loading(tr('Checking installed snaps for updates…')));
  const id = sequence;
  try {
    const list = await request('updates');
    updates = list;
    if (id !== sequence || !panel.open) return;
    showBox(
      tr('Updates'),
      list.length
        ? `<p>${tr('Updates available · ')}${list.length}${tr('. Select a snap for details.')}</p>` +
            list
              .map(
                (p) =>
                  `<button class="row" data-do="pkg" data-id="${esc(p.name)}">${ico(p.name)}<div class="flex"><strong>${esc(p.name)}</strong><small>${esc(installed(p.name)?.version)} → ${esc(p.version)}</small></div>${ic('next')}</button>`,
              )
              .join('')
        : empty(
            'check',
            tr('All up to date'),
            tr('No updates are available on the tracked channels.'),
          ),
    );
    render();
  } catch (e) {
    showError(id, e);
  }
}
function infoPanel() {
  const i = data.info;
  panelView(
    'info',
    tr('Device details'),
    facts([
      [tr('Model'), i.model],
      [tr('Hostname'), i.host],
      [tr('Console URL'), location.origin],
      [tr('System confinement'), i.confinement],
      [tr('Free storage'), size(i.free)],
      [tr('Refresh schedule'), i.refresh?.timer],
      [tr('Next check'), date(i.refresh?.next)],
      [tr('Last refresh'), date(i.refresh?.last)],
      [tr('Held until'), date(i.refresh?.hold)],
    ]) +
      '<p>' +
      tr('snapd manages this schedule. Times are shown in your local time zone.') +
      '</p>' +
      caution(),
  );
}
let risks;
registerLabels(() => {
  risks = {
    remove: tr('Removing this snap deletes its data directories. Back up important data first.'),
    install: tr(
      'Installation downloads the snap and its dependencies and may start services. Check the publisher and version.',
    ),
    refresh: tr('The update uses the tracked channel. Services may stop briefly.'),
    revert: tr(
      'Reverting switches to a previous revision. Shared data is unchanged. Back up databases first.',
    ),
    stop: tr('Apps that depend on this service may become unavailable.'),
    restart: tr('The service will briefly go offline.'),
    start: tr('The service will use its existing configuration and may open network ports.'),
  };
});
async function plan(action, name, service = '') {
  if (!online || sending) return tell(tr('Refresh device status first.'));
  const p = action === 'install' ? detail : installed(name);
  if (!p) return;
  const channel = action === 'install' ? $('#channel').value : '';
  const rev = String(channel ? p.channels[channel].revision : p.revision);
  const target = service ? name + '.' + service : name;
  const args = { action, name, rev, channel, service };
  const summary = [
    [tr('Device'), location.hostname],
    [tr('Publisher'), pub(p)],
    [tr('Version'), channel ? p.channels[channel].version : p.version],
    [tr('Channel'), channel || p['tracking-channel']],
  ];
  if (action === 'refresh') summary.push([tr('Available update'), upFor(name)?.version]);
  const challenge =
    action === 'remove'
      ? `<label>${tr('Type ')}<b>${esc(name)}</b>${tr(' to confirm removal')}<input id="challenge" autocomplete="off"></label>`
      : '';
  selected = null;
  showBox(
    tr('Confirm change'),
    `<h2>${verbs[action]} ${esc(target)}</h2>` +
      facts(summary) +
      `<div class="note">${esc(risks[action])}</div>${challenge}<div class="error" id="problem"></div><div class="actions"><button class="secondary" data-do="close">${tr('Cancel')}</button><button disabled id="send" class="${['stop', 'remove'].includes(action) ? 'destruct' : 'primary'}" data-do="submit">${verbs[action]}</button></div>`,
    confirmBox,
  );
  const send = $('#send');
  try {
    const result = await request('plan', args);
    if (send !== $('#send') || !confirmBox.open) return;
    selected = { ...args, ...result };
    send.disabled = !!challenge && $('#challenge').value !== name;
  } catch (e) {
    if (send === $('#send')) $('#problem').textContent = e.message;
  }
}
async function submit() {
  if (
    !selected ||
    sending ||
    !confirmBox.open ||
    ($('#challenge') && $('#challenge').value !== selected.name)
  )
    return;
  sending = true;
  const { ticket } = selected;
  selected = null;
  confirmBox.querySelectorAll('button').forEach((b) => (b.disabled = true));
  $('#send').textContent = tr('Submitting…');
  try {
    const { id } = await request('confirm', { ticket });
    confirmBox.close();
    updates = null;
    page = 'history';
    render();
    taskPanel(id);
    await refresh();
  } catch (e) {
    $('#problem').textContent = e.message + tr(' Check activity before retrying.');
    confirmBox.querySelectorAll('[data-do="close"]').forEach((b) => (b.disabled = false));
    $('#send').textContent = tr('Unconfirmed');
  } finally {
    sending = false;
  }
}
async function refresh() {
  if (busy) return;
  busy = true;
  chrome();
  if (!data) $('#view').innerHTML = loading(tr('Loading device status…'));
  try {
    const prev = data;
    const next = await request('overview');
    if ((readings().at(-1)?.at || 0) > (next.info.sensors?.at(-1)?.at || 0))
      next.info.sensors = readings();
    data = next;
    sensorError = false;
    online = true;
    lastSync = Date.now();
    $('#warn').textContent = '';
    if (
      prev &&
      prev.snaps
        .map((a) => a.name + a.revision + a.status)
        .sort()
        .join('|') !==
        data.snaps
          .map((a) => a.name + a.revision + a.status)
          .sort()
          .join('|')
    )
      updates = null;
    if (page === 'box' && prev && document.activeElement?.id === 'word')
      $('#list').innerHTML = installedList();
    else if (page !== 'store' || !prev) render();
    else if (document.activeElement?.id !== 'word') render();
    if (panel.open && dialogType === 'change' && !confirmBox.open) taskPanel(dialogId);
  } catch (e) {
    online = false;
    $('#warn').textContent = e.message + (data ? tr(' Showing the last successful sync.') : '');
    if (!data)
      $('#view').innerHTML =
        '<div class="card">' +
        empty(
          'link',
          tr('Device offline'),
          tr('Check that the device is running and snapd is available.'),
          '<button data-do="sync" class="primary">' + tr('Reconnect') + '</button>',
        ) +
        '</div>';
    else if (page === 'home') render();
  } finally {
    busy = false;
    chrome();
  }
}
function navigate(id) {
  if (panel.open) panel.close();
  sequence++;
  page = id;
  filter = '';
  window.scrollTo(0, 0);
  if (!data) return refresh();
  if (page === 'home') pollCPU();
  if (page === 'store' && !store.length && storeState !== 'busy') browse(term);
  else render();
}
document.addEventListener('click', (e) => {
  const b = e.target.closest('button');
  if (!b || b.disabled) return;
  const { nav, do: op, id, key, svc } = b.dataset;
  if (nav) return navigate(nav);
  switch (op) {
    case 'sensor':
      panelView(
        'sensor',
        sensorTitle(key) + tr(' · Last 5 minutes'),
        '<div id="cpu-detail">' + cpuDetails(key) + '</div>',
        key,
      );
      break;
    case 'language':
      switchLanguage();
      break;
    case 'sync':
      refresh();
      break;
    case 'info':
      infoPanel();
      break;
    case 'again':
      browse(term);
      break;
    case 'clear':
      browse('');
      break;
    case 'updates':
      updatePanel();
      break;
    case 'pkg':
      pkgPanel(id);
      break;
    case 'access':
      accessPanel(id);
      break;
    case 'detail':
      detailPanel(id);
      break;
    case 'change':
      taskPanel(id);
      break;
    case 'close':
      b.closest('dialog').close();
      break;
    case 'action':
      plan(key, dialogId);
      break;
    case 'install':
      plan('install', dialogId);
      break;
    case 'service':
      plan(key, id, svc);
      break;
    case 'submit':
      submit();
      break;
  }
});
document.addEventListener('input', (e) => {
  if (e.target.id === 'word' && page === 'box') {
    filter = e.target.value;
    $('#list').innerHTML = installedList();
  }
  if (e.target.id === 'challenge')
    $('#send').disabled = !selected || e.target.value !== selected.name;
});
document.addEventListener('change', (e) => {
  if (e.target.id === 'channel') choose();
});
document.addEventListener('submit', (e) => {
  e.preventDefault();
  if (e.target.id === 'search') browse($('#word').value);
});
confirmBox.addEventListener('cancel', (e) => {
  if (sending) e.preventDefault();
});
async function tick() {
  if (
    active &&
    !document.hidden &&
    !sending &&
    Date.now() - lastSync >
      (data?.changes.some((c) => !c.ready) ||
      (panel.open &&
        dialogType === 'change' &&
        !data?.changes.some((c) => c.id === dialogId && c.ready))
        ? 2500
        : 30000)
  )
    await refresh();
  setTimeout(tick, 1500);
}
function start() {
  active = true;
  document.body.classList.remove('locked');
  refresh();
  setTimeout(tick, 3000);
}
const enter = $('#enter');
$('#login').addEventListener('submit', async (e) => {
  e.preventDefault();
  enter.disabled = true;
  $('#login-error').textContent = '';
  try {
    await post('/login', { username: $('#username').value, password: $('#password').value });
    $('#password').value = '';
    if (!(await post('/session')).active) throw Error(tr('Allow cookies for this site.'));
    start();
  } catch (err) {
    $('#login-error').textContent = err.message;
    $('#password').select();
  } finally {
    enter.disabled = false;
  }
});
$('#logout').onclick = async () => {
  try {
    await post('/logout');
    location.reload();
  } catch (e) {
    tell(tr('Could not sign out. Check your connection and try again.'));
  }
};
post('/session')
  .then((s) => {
    if (s.active) return start();
    if (!s.configured) {
      $('#setup').open = true;
      $('#setup summary').dataset.text = 'Set the admin password before signing in';
      translatePage();
    }
  })
  .catch((e) => {
    $('#login-error').textContent = e.message;
  })
  .finally(() => {
    enter.disabled = false;
    enter.dataset.text = 'Sign in';
    translatePage();
  });
