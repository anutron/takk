'use strict';

const form = document.querySelector('#settings-form');
const fields = document.querySelector('#settings-fields');
const status = document.querySelector('#settings-status');
const submit = form.querySelector('[type=submit]');
const discard = form.querySelector('[type=reset]');
const restart = document.querySelector('#restart-status');
const domain = document.querySelector('#domain-status');
const domainReady = document.querySelector('#domain-ready');
const openDomain = document.querySelector('#domain-handoff');
let view;
let csrf;
let saving = false;
let inputs;
let domainPoll;

const boardID = new URLSearchParams(location.search).get('board');
if (/^[1-9]\d*$/.test(boardID)) document.querySelector('#settings-back').href = '/decide?board=' + boardID;

async function linkDomainSetup() {
  if (!view.domain_pending) return;
  try {
    const boards = await DecideAPI.request('/boards?limit=100', { csrf });
    const setup = boards.boards.find(board => board.mode === 'onboarding');
    if (setup) document.querySelector('#domain-board').href = '/decide?board=' + setup.id;
  } catch {
    // Decide still provides the board picker and session recovery.
  }
}

function showDomainStatus() {
  clearTimeout(domainPoll);
  domain.hidden = !view.domain_pending;
  domainReady.hidden = !view.domain_origin || location.origin === view.domain_origin;
  if (view.domain_pending) domainPoll = setTimeout(refreshDomain, 1500);
}

async function refreshDomain() {
  const displayed = view;
  try {
    const current = await DecideAPI.request('/settings', { csrf, signal: AbortSignal.timeout(5000) });
    if (view === displayed && !saving) {
      view.domain_pending = current.domain_pending;
      view.domain_origin = current.domain_origin;
    }
  } catch {
    // A subsequent check can resume polling after a transient failure.
  }
  showDomainStatus();
}

openDomain.addEventListener('click', async () => {
  openDomain.disabled = true;
  try {
    const { url } = await DecideAPI.request('/human-sessions/domain-handoff', { method: 'POST', csrf });
    const target = new URL(url);
    if (target.origin !== view.domain_origin || target.pathname !== '/decide') throw Error('Unexpected review address.');
    if (/^[1-9]\d*$/.test(boardID)) target.searchParams.set('board', boardID);
    location.assign(target.href);
  } catch {
    status.textContent = 'Could not open the new address. Check the board domain and try again.';
    openDomain.disabled = false;
  }
});

function element(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text) node.textContent = text;
  return node;
}

function control(setting) {
  const input = element(setting.type === 'choice' ? 'select' : 'input', 'settings-input');
  input.id = setting.key;
  if (setting.type === 'choice') {
    for (const option of setting.options) {
      const item = element('option', '', option.label);
      item.value = option.value;
      input.append(item);
    }
  } else {
    input.type = { boolean: 'checkbox', integer: 'number' }[setting.type] || 'text';
    input.autocomplete = 'off';
  }
  input.disabled = !!setting.unavailable;
  input.setAttribute('aria-describedby', setting.key + '-description');
  if (setting.type === 'boolean') input.checked = setting.value;
  else input.value = setting.type === 'list' ? setting.value.join(', ') : setting.value;
  return input;
}

function render() {
  fields.replaceChildren();
  inputs = new Map();
  const groups = new Map();
  for (const setting of view.fields) {
    if (!groups.has(setting.group)) {
      const group = element('section', 'decision settings-group');
      group.append(element('h2', '', setting.group));
      groups.set(setting.group, group);
      fields.append(group);
    }
    const row = element('div', 'settings-row');
    const copy = element('div', 'settings-copy');
    const label = element('label', '', setting.label);
    label.htmlFor = setting.key;
    const description = element('p', 'subtle', setting.description);
    description.id = setting.key + '-description';
    copy.append(label, description);
    if (setting.unavailable) copy.append(element('p', 'hint', setting.unavailable));
    else if (setting.requires_restart) copy.append(element('p', 'settings-effect', 'Requires restart'));
    const input = control(setting);
    inputs.set(setting.key, input);
    row.append(copy, input);
    groups.get(setting.group).append(row);
  }
  showDomainStatus();
  restart.hidden = !view.restart_command;
  document.querySelector('#restart-message').textContent = view.restart_message || '';
  document.querySelector('#restart-command').textContent = view.restart_command || '';
  form.hidden = false;
  setActions();
}

function changes() {
  const updates = {};
  for (const setting of view.fields) {
    const input = inputs.get(setting.key);
    if (input.disabled) continue;
    let value = input.value;
    if (setting.type === 'boolean') value = input.checked;
    if (setting.type === 'integer') value = input.valueAsNumber;
    if (setting.type === 'list') value = input.value.split(',').map(kind => kind.trim()).filter(Boolean);
    if (JSON.stringify(value) !== JSON.stringify(setting.value)) updates[setting.key] = value;
  }
  return updates;
}

function setActions() {
  const changed = Object.keys(changes()).length > 0;
  submit.disabled = saving || !changed;
  discard.disabled = saving || !changed;
  form.dataset.dirty = saving || changed;
}

form.addEventListener('input', setActions);
form.addEventListener('reset', event => {
  event.preventDefault();
  render();
  status.textContent = '';
});
form.addEventListener('submit', async event => {
  event.preventDefault();
  if (saving) return;
  const data = changes();
  saving = true;
  setActions();
  for (const input of inputs.values()) input.disabled = true;
  try {
    view = await DecideAPI.request('/settings', { method: 'PATCH', csrf, data });
    render();
    await linkDomainSetup();
    status.textContent = view.service_error || (view.service_transition ? 'Login service change started. Reload after the board reconnects.' : 'Settings saved.');
  } catch (error) {
    status.textContent = error.message;
    for (const setting of view.fields) inputs.get(setting.key).disabled = !!setting.unavailable;
  } finally {
    saving = false;
    setActions();
  }
});

async function load() {
  try {
    const session = await DecideAPI.request('/human-sessions/current');
    csrf = session.csrf;
    view = await DecideAPI.request('/settings', { csrf });
    render();
    await linkDomainSetup();
    status.textContent = view.service_error || '';
  } catch (error) {
    status.textContent = error.status === 401 || error.status === 403
      ? 'Open Decide using your local owner session to manage settings.' : error.message;
  }
}

load();
