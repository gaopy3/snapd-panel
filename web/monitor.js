'use strict';
let readingCPU = false,
  sensorError = false;
const sensorTitle = (k) => (k === 'temp' ? tr('CPU temperature') : tr('CPU usage'));
const fmtCPU = (k, v) =>
  Number.isFinite(v) ? (k === 'temp' ? v.toFixed(1) + ' °C' : (100 * v).toFixed(1) + '%') : '—';
function readings() {
  return data?.info?.sensors || [];
}
function plotCPU(k, large = false) {
  const rows = readings(),
    values = rows.map((r) => r[k]).filter(Number.isFinite);
  if (!values.length) return '';
  const w = large ? 440 : 104,
    h = large ? 98 : 34;
  const pad = large ? 5 : 3;
  const hi = Math.max(...values),
    lo = Math.min(...values);
  const range = Math.max(k === 'temp' ? 4 : 0.1, hi - lo);
  const bottom = Math.max(k === 'temp' ? -50 : 0, (hi + lo - range) / 2);
  let line = '',
    last,
    t = 0;
  for (const r of rows) {
    if (!Number.isFinite(r[k])) {
      last = null;
      continue;
    }
    const x = w - pad - ((rows.at(-1).at - r.at) / 300000) * (w - pad * 2);
    const y = h - pad - ((h - pad * 2) * (r[k] - bottom)) / range;
    const pt = x.toFixed(1) + ' ' + y.toFixed(1);
    line += (last && r.at - t < 8000 ? 'L' : 'M') + pt;
    last = { x, y };
    t = r.at;
  }
  return `<svg class="cpuplot ${k}" viewBox="0 0 ${w} ${h}" preserveAspectRatio="none" aria-hidden="true">
 <path d="M0 ${h / 2}H${w}" stroke="currentColor" stroke-opacity=".18" stroke-dasharray="3 3"/>
 <path d="${line}" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" vector-effect="non-scaling-stroke"/>
 ${last ? `<circle cx="${last.x}" cy="${last.y}" r="2.7" fill="currentColor"/>` : ''}</svg>`;
}
function sensorValue(k) {
  const last = readings().at(-1),
    v = last?.[k];
  const label = sensorError
    ? tr('Updates paused')
    : Number.isFinite(v)
      ? k === 'temp'
        ? tr('On-chip sensor')
        : (last.cores ? last.cores + tr(' cores · ') : '') + tr('5 s avg')
      : k === 'usage' && readings().length <= 1
        ? tr('Sampling…')
        : tr('No reading');
  return `<span class="measure"><strong>${fmtCPU(k, v)}</strong></span><small>${label}</small>${plotCPU(k)}`;
}
function sensorCard(k) {
  return `<button class="card metric sensor" data-do="sensor" data-key="${k}"><span class="between"><span class="key">${ic(k === 'temp' ? 'thermo' : 'pulse', 17)}${sensorTitle(k)}</span>${ic('next', 15)}</span><span id="reading-${k}">${sensorValue(k)}</span></button>`;
}
function cpuDetails(k) {
  const list = readings(),
    s = list.at(-1),
    values = list.map((r) => r[k]).filter(Number.isFinite);
  const stats = values.length
    ? facts([
        [tr('Minimum'), fmtCPU(k, Math.min(...values))],
        [tr('Average'), fmtCPU(k, values.reduce((a, b) => a + b, 0) / values.length)],
        [tr('Maximum'), fmtCPU(k, Math.max(...values))],
      ])
    : '';
  const stamp = s ? date(s.at, true) : '—';
  const desc =
    k === 'usage'
      ? `<h3>${tr('Linux load averages')}</h3>${facts([1, 5, 15].map((n, i) => [n + tr(' min'), s?.averages?.[i]?.toFixed(2)]))}<p>${tr('CPU usage is averaged across all cores over five seconds. Load averages count runnable tasks and tasks in uninterruptible sleep. ')}${s?.cores ? tr('Logical cores · ') + s.cores : ''}</p>`
      : '<p>' +
        tr('Readings come from the CPU thermal sensor. Statistics exclude missing samples.') +
        '</p>';
  return `<div class="between"><h3>${fmtCPU(k, s?.[k])}</h3><small>${sensorError ? tr('Updates paused · ') : ''}${stamp}${tr(' sample')}</small></div><div class="plotbox">${plotCPU(k, true) || tr('No reading')}</div><div class="between"><small>${tr('5 min ago')}</small><small>${tr('Every 5 seconds')}</small><small>${tr('Now')}</small></div>${stats}${desc}`;
}
function refreshCPUView() {
  for (const k of ['temp', 'usage']) {
    const target = $('#reading-' + k);
    if (target) target.innerHTML = sensorValue(k);
  }
  const more = $('#cpu-detail');
  if (panel.open && more) more.innerHTML = cpuDetails(dialogId);
}
async function pollCPU() {
  if (!active || !data || page !== 'home' || document.hidden || readingCPU) return;
  readingCPU = true;
  try {
    const points = await request('sensors');
    if (points?.length && points.at(-1).at >= (readings().at(-1)?.at || 0))
      data.info.sensors = points;
    sensorError = false;
  } catch (e) {
    sensorError = true;
  } finally {
    readingCPU = false;
    refreshCPUView();
  }
}
document.addEventListener('visibilitychange', pollCPU);
setInterval(pollCPU, 5000);
