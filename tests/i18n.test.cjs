const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const read = (file) => fs.readFileSync('web/' + file, 'utf8');
const dictionary = vm.runInNewContext(read('zh-CN.js') + ';chinese');
test('all English UI strings have Chinese translations', () => {
  const strings = new Set();
  for (const file of ['app.js', 'monitor.js', 'i18n.js']) {
    const text = read(file);
    for (const match of text.matchAll(/\btr\(\s*(['"])(.*?)\1\s*,?\s*\)/gs)) strings.add(match[2]);
  }
  for (const match of read('index.html').matchAll(/data-(?:title|placeholder|text)="([^"]+)"/g))
    strings.add(match[1]);
  assert.ok(strings.size > 130);
  for (const key of strings) assert.ok(dictionary[key], key);
});
test('language selection defaults to English, toggles and persists', () => {
  const store = new Map();
  const document = {
    documentElement: {},
    body: { classList: { contains: () => true } },
    querySelectorAll: () => [],
    querySelector: () => ({}),
  };
  const context = () =>
    vm.runInNewContext(read('zh-CN.js') + '\n' + read('i18n.js') + '\n;({tr,switchLanguage})', {
      document,
      active: false,
      localStorage: { getItem: (k) => store.get(k), setItem: (k, v) => store.set(k, v) },
    });
  const ui = context();
  assert.equal(ui.tr('Overview'), 'Overview');
  ui.switchLanguage();
  assert.equal(document.documentElement.lang, 'zh-CN');
  assert.equal(context().tr('Overview'), dictionary.Overview);
  assert.equal(ui.tr('third party text'), 'third party text');
  ui.switchLanguage();
  assert.equal(context().tr('Overview'), 'Overview');
  store.clear();
  store.set('snapdesk.language', 'zh-CN');
  const upgraded = context();
  assert.equal(upgraded.tr('Overview'), dictionary.Overview);
  assert.equal(store.get('snapd-panel.language'), 'zh-CN');
  upgraded.switchLanguage();
  assert.equal(context().tr('Overview'), 'Overview');
});
