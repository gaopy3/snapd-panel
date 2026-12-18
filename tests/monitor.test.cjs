const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const { plotCPU, cpuScale, samples } = vm.runInNewContext(
  fs.readFileSync('web/monitor.js', 'utf8') + ';({plotCPU,cpuScale,samples:data.info.sensors})',
  {
    document: { addEventListener() {} },
    setInterval() {},
    data: { info: { sensors: [] } },
    tr: (s) => s,
  },
);
const ticks = (html) => [...html.matchAll(/class="cpu-tick"[^>]*>([^<]+)</g)].map((m) => m[1]);
test('usage labels and plot share a fixed percent scale', () => {
  samples.splice(
    0,
    samples.length,
    { at: 0, usage: 0 },
    { at: 5000, usage: 0.25 },
    { at: 10000, usage: 1 },
  );
  assert.deepEqual(ticks(plotCPU('usage')), ['100%', '50%', '0%']);
  const html = plotCPU('usage', true);
  assert.deepEqual(ticks(html), ['100%', '75%', '50%', '25%', '0%']);
  assert.match(html, /M96\.67 100\.00L98\.33 75\.00L100\.00 0\.00/);
});
test('temperature ranges enclose the readings and always use whole degrees', () => {
  for (const values of [
    [45, 45],
    [-1, 2],
    [42.3, 46.3],
    [0, 0],
    [-50, 150],
    [35.2, 69.7],
  ]) {
    const { bottom, top } = cpuScale('temp', values);
    assert.ok(top >= Math.max(...values) && bottom <= Math.min(...values));
    assert.ok(top > bottom && Number.isInteger((top - bottom) / 4));
  }
  samples.splice(0, samples.length, { at: 0, temp: 44.1 }, { at: 5000, temp: 45.3 });
  assert.deepEqual(ticks(plotCPU('temp', true)), ['47°C', '46°C', '45°C', '44°C', '43°C']);
  assert.deepEqual(ticks(plotCPU('temp')), ['47°C', '45°C', '43°C']);
});
test('missing data stays missing and gaps are not connected', () => {
  samples.splice(0, samples.length, { at: 0, temp: null });
  assert.equal(plotCPU('temp'), '');
  samples.push({ at: 5000, temp: 45 }, { at: 10000, temp: null }, { at: 15000, temp: 44 });
  const html = plotCPU('temp');
  assert.match(html, /d="M[.\d ]+M[.\d ]+"/);
  assert.doesNotMatch(html, /NaN|Infinity/);
});
