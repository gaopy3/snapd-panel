'use strict';
const preference = 'snapdesk.language';
const labels = [];
let language = 'en';
try {
  if (localStorage.getItem(preference) === 'zh-CN') language = 'zh-CN';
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
    document.title = 'SnapDesk · ' + tr('Raspberry Pi console');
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
