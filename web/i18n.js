'use strict';
const preference = 'snapd-panel.language';
const labels = [];
let language = 'en';
try {
  // Preserve the browser preference from releases before the rename.
  const saved = localStorage.getItem(preference);
  if (saved === 'zh-CN' || (saved == null && localStorage.getItem('snapdesk.language') === 'zh-CN')) {
    language = 'zh-CN';
    if (saved == null) localStorage.setItem(preference, language);
  }
} catch {
  /* Storage may be disabled in a private browser. */
}

function tr(message) {
  return language === 'zh-CN' && Object.hasOwn(chinese, message) ? chinese[message] : message;
}

function registerLabels(update) {
  labels.push(update);
  update();
}

function translatePage() {
  document.documentElement.lang = language;
  if (document.body.classList.contains('locked'))
    document.title = 'Snapd Panel · ' + tr('Raspberry Pi console');
  for (const el of document.querySelectorAll('[data-host]')) el.textContent = location.hostname;
  for (const el of document.querySelectorAll('[data-text]')) el.textContent = tr(el.dataset.text);
  for (const el of document.querySelectorAll('[data-placeholder]'))
    el.placeholder = tr(el.dataset.placeholder);
  for (const el of document.querySelectorAll('[data-title]')) {
    el.title = tr(el.dataset.title);
    el.setAttribute('aria-label', el.title);
  }
  for (const el of document.querySelectorAll('.language')) {
    el.textContent = language === 'en' ? '中文' : 'English';
    el.lang = language === 'en' ? 'zh-CN' : 'en';
    el.title = tr('Switch language');
  }
}

function switchLanguage() {
  language = language === 'en' ? 'zh-CN' : 'en';
  try {
    localStorage.setItem(preference, language);
  } catch {}
  labels.forEach((update) => update());
  translatePage();
  document.querySelector('#login-error').textContent = '';
  if (active) {
    const query = document.querySelector('#word')?.value;
    render();
    if (query !== undefined && document.querySelector('#word'))
      document.querySelector('#word').value = query;
  }
}
translatePage();
