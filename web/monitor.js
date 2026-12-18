'use strict';
let readingCPU = false,
  sensorError = false;
const sensorTitle = (k) => (k === 'temp' ? tr('CPU temperature') : tr('CPU usage'));
const fmtCPU = (k, v) =>
  Number.isFinite(v) ? (k === 'temp' ? v.toFixed(1) + ' °C' : (100 * v).toFixed(1) + '%') : '—';
function readings() {
  return data?.info?.sensors || [];
}
// Use the same bounds for labels and points in both chart sizes.
function cpuScale(k, values) {
  if (k === 'usage') return { bottom: 0, top: 1, label: (v) => Math.round(v * 100) + '%' };

  const low = Math.min(...values);
  const high = Math.max(...values);
  // Four even intervals with whole-degree marks, including flat readings.
  const step = [1, 2, 5, 10, 20, 50, 100].find(
    (n) => Math.ceil(high / n) - Math.floor(low / n) <= 4,
  );
  const origin = Math.round((low + high) / (2 * step)) - 2;
  const bottom =
    Math.min(Math.floor(low / step), Math.max(origin, Math.ceil(high / step) - 4)) * step;
  return { bottom, top: bottom + 4 * step, label: (v) => v + '°C' };
}

function plotCPU(k, large = false) {
  const rows = readings();
  const end = rows.at(-1)?.at;
  const windowMs = 300000;
  const recent = rows.filter((r) => r.at >= end - windowMs);
  const values = recent.map((r) => r[k]).filter(Number.isFinite);
  if (!values.length) return '';

  const { bottom, top, label } = cpuScale(k, values);
  const divisions = large ? 4 : 2;
  const ticks = Array.from({ length: divisions + 1 }, (_, i) => {
    const fraction = i / divisions;
    return `<span class="cpu-tick" style="top:${fraction * 100}%">${label(top - (top - bottom) * fraction)}</span>`;
  }).join('');

  let line = '',
    last = null;
  for (const r of recent) {
    if (!Number.isFinite(r[k])) {
      last = null;
      continue;
    }
    const x = 100 * (1 - (end - r.at) / windowMs);
    const y = 100 * ((top - r[k]) / (top - bottom));
    line += (last && r.at - last.at < 8000 ? 'L' : 'M') + x.toFixed(2) + ' ' + y.toFixed(2);
    last = { at: r.at, x, y };
  }

  // Keep labels and the latest point in CSS pixels when the SVG resizes.
  return `<span class="cpu-chart ${k}" role="img" aria-label="${sensorTitle(k)} · ${label(bottom)} – ${label(top)}">
    ${ticks}
    <svg class="cpuplot" viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
      <path d="${line}" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" vector-effect="non-scaling-stroke"/>
    </svg>
    ${last ? `<span class="cpu-point" style="left:${last.x}%;top:${last.y}%"></span>` : ''}
  </span>`;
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
  return `<div class="between"><h3>${fmtCPU(k, s?.[k])}</h3><small>${sensorError ? tr('Updates paused · ') : ''}${stamp}${tr(' sample')}</small></div><div class="plotbox">${plotCPU(k, true) || tr('No reading')}<div class="cpu-time"><small>${tr('5 min ago')}</small><small>${tr('Every 5 seconds')}</small><small>${tr('Now')}</small></div></div>${stats}${desc}`;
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
