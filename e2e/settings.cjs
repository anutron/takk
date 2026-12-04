const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { chromium } = require('playwright');

async function verify(browser, fixture, phone, screenshots) {
  const page = await browser.newPage({
    viewport: phone ? { width: 390, height: 844 } : { width: 1280, height: 950 },
    isMobile: phone, hasTouch: phone, reducedMotion: 'reduce',
  });
  page.setDefaultTimeout(8000);
  await page.goto(fixture.launch);
  await page.getByRole('heading', { name: 'Set up your preferences now?' }).waitFor();
  await page.getByRole('link', { name: 'Settings', exact: true }).click();
  assert.equal(new URL(page.url()).pathname, '/settings');
  const mode = page.getByLabel('Default board mode');
  const wake = page.getByLabel('Wake idle Claude sessions');
  const save = page.getByRole('button', { name: 'Save changes' });
  const saveChanges = async () => {
    const saved = page.waitForResponse(response => response.url().endsWith('/api/v1/settings') && response.request().method() === 'PATCH');
    await save.click();
    const response = await saved;
    assert.equal(response.status(), 200, await response.text());
    await page.getByText('Settings saved.', { exact: true }).waitFor();
  };
  await mode.waitFor();
  assert.equal(await mode.inputValue(), 'project');
  await mode.selectOption('session');
  await wake.uncheck();
  await saveChanges();
  await page.reload();
  await mode.waitFor();
  assert.equal(await mode.inputValue(), 'session');
  assert.equal(await wake.isChecked(), false);
  const file = fs.readFileSync(fixture.config, 'utf8');
  assert.match(file, /^ *mode = "session"/m);
  assert.match(file, /^ *wake = false/m);
  const resolved = await page.request.post(fixture.origin + '/api/v1/boards/resolve', {
    data: {}, headers: { Authorization: `Bearer ${fixture.agent}` },
  });
  assert.equal(resolved.status(), 200);
  assert.equal((await resolved.json()).mode, 'session');
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth), phone ? 390 : 1280);
  if (screenshots) {
    fs.mkdirSync(screenshots, { recursive: true });
    await page.evaluate(() => window.scrollTo(0, 0));
    await page.screenshot({ path: path.join(screenshots, phone ? 'settings-phone.png' : 'settings-desktop.png'),
      fullPage: true, animations: 'disabled' });
  }
  if (!phone) {
    const port = page.getByLabel('Port', { exact: true });
    await port.fill(String(fixture.port === 7337 ? 7338 : 7337));
    await saveChanges();
    await page.getByText('Restart needed', { exact: true }).waitFor();
    await page.reload();
    await page.getByText('Restart needed', { exact: true }).waitFor();
    assert.match(await page.locator('#restart-command').textContent(), / stop --data-dir .* start --data-dir /);
    await port.fill(String(fixture.port));
    await saveChanges();
    await page.getByText('Restart needed', { exact: true }).waitFor({ state: 'hidden' });

    const address = page.getByLabel('Board address');
    await address.selectOption('domain');
    await saveChanges();
    await page.getByText('Domain setup in progress').waitFor();
    await page.getByRole('link', { name: 'Open Getting started' }).click();
    const todos = page.getByRole('tab', { name: /^Todos, 3 open/ });
    await todos.waitFor();
    await todos.click();
    await page.getByRole('heading', { name: 'Install puma-dev' }).waitFor();
    await page.getByRole('heading', { name: 'Let puma-dev answer for .board' }).waitFor();
    await page.getByRole('heading', { name: 'Restart puma-dev with .board added' }).waitFor();
    await page.getByRole('link', { name: 'Settings', exact: true }).click();
    await address.selectOption('localhost');
    await saveChanges();
    await page.getByText('Domain setup in progress').waitFor({ state: 'hidden' });
    await address.selectOption('domain');
    await saveChanges();
    await page.getByText('Domain setup in progress').waitFor();
    await page.getByRole('link', { name: 'Open Getting started' }).click();
    await todos.waitFor();
    await page.getByRole('link', { name: 'Settings', exact: true }).click();
    await page.getByText('Domain setup in progress').waitFor();
    fs.mkdirSync(path.dirname(fixture.binary), { recursive: true });
    fs.writeFileSync(fixture.binary, '#!/bin/sh\nexit 99\n', { mode: 0o700 });
    fs.mkdirSync(path.dirname(fixture.plist), { recursive: true });
    fs.writeFileSync(fixture.plist, '<plist><dict><key>ProgramArguments</key><array><string>puma-dev</string><string>-d</string><string>test:board</string></array></dict></plist>');
    fs.writeFileSync(fixture.resolver, '');
    fs.writeFileSync(fixture.healthy, '');
    await page.route('https://takk.board/**', route => route.fulfill({ body: 'Domain destination' }));
    const handoff = page.waitForResponse(response => response.url().endsWith('/human-sessions/domain-handoff'));
    await page.getByRole('button', { name: 'Open on the new address' }).click();
    const response = await handoff;
    assert.equal(response.status(), 201);
    await page.waitForURL(url => url.origin === 'https://takk.board' && url.pathname === '/decide' &&
      new URLSearchParams(url.hash.slice(1)).get('ticket')?.length === 43);
  }
  await page.close();
}

async function main() {
  const fixture = JSON.parse(fs.readFileSync(0, 'utf8'));
  const browser = await chromium.launch({ executablePath: fixture.executablePath || undefined });
  try {
    await verify(browser, fixture.desktop, false, fixture.screenshots);
    await verify(browser, fixture.phone, true, fixture.screenshots);
  } finally {
    await browser.close();
  }
}

main().catch(error => { console.error(error); process.exitCode = 1; });
