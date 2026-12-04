const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { chromium } = require('playwright');

const customTheme = 'custom-harbor-library';
const themeOptions = ['prism', 'sparse', 'bookish', 'springtime', 'ink', 'terminal', 'afterglow', 'brassworks', 'system', customTheme];

async function verifyThemeContrast(page, theme) {
  const ratios = await page.evaluate(() => {
    const tokens = getComputedStyle(document.documentElement);
    const canvas = document.createElement('canvas');
    canvas.width = canvas.height = 1;
    const pixel = canvas.getContext('2d');
    const color = name => tokens.getPropertyValue('--' + name).trim();
    const draw = (colors) => {
      pixel.clearRect(0, 0, 1, 1);
      for (const color of colors) {
        if (!CSS.supports('color', color)) throw Error('Invalid theme color: ' + color);
        pixel.fillStyle = color;
        pixel.fillRect(0, 0, 1, 1);
      }
      return pixel.getImageData(0, 0, 1, 1).data;
    };
    const luminance = rgb => [.2126, .7152, .0722].reduce((sum, weight, index) => {
      const channel = rgb[index] / 255;
      return sum + weight * (channel <= .04045 ? channel / 12.92 : ((channel + .055) / 1.055) ** 2.4);
    }, 0);
    const pair = (name, fg, ...surfaces) => {
      const layers = [color('bg'), ...surfaces];
      const values = [luminance(draw(layers)), luminance(draw([...layers, fg]))];
      return [name, (Math.max(...values) + .05) / (Math.min(...values) + .05)];
    };
    const surface = color('surface');
    const stops = name => {
      const value = color(name);
      return CSS.supports('color', value) ? [value] : value.match(/#[0-9a-f]+|rgba?\([^)]+\)/gi);
    };
    return [
      ...[
        ['ink', 'surface'], ['ink-2', 'option-bg'], ['muted', 'surface'],
        ['faint', 'surface-2'], ['accent-ink', 'accent-soft'], ['ink', 'input-bg'],
        ['decision-text', 'decision-bg'], ['warn', 'warn-bg'], ['fyi', 'fyi-bg'],
        ['todo', 'todo-bg'], ['task-text', 'task-bg'], ['ok', 'ok-bg'],
        ['code-text', 'hover'], ['command-text', 'command-bg'], ['reason-text', 'rec-bg'],
      ].map(([fg, bg]) => pair(fg + '/' + bg, color(fg), surface, color(bg))),
      ...stops('grad').map(stop => pair('primary text/' + stop, color('on-gradient'), stop)),
      ...stops('selected-bg').map(stop => pair('selected option/' + stop, color('ink-2'), surface, stop)),
      pair('focus ring', color('focus-color'), surface),
      pair('unread marker', color('accent'), surface, color('hover')),
    ];
  });
  for (const [state, ratio] of ratios) {
    const minimum = ['focus ring', 'unread marker'].includes(state) ? 3 : theme === 'ink' ? 7 : 4.5;
    assert.ok(ratio >= minimum, `${theme} ${state} contrast ${ratio.toFixed(2)} < ${minimum}`);
  }
}

async function verifyThemes(page, fixture, phone, screenshots, saveChanges) {
  const root = page.locator('html');
  const settingsURL = page.url();
  const radio = value => page.locator(`#theme input[value="${value}"]`);
  const select = value => radio(value).locator('xpath=..').click();
  const attributes = id => id === customTheme
    ? `data-theme="bookish" data-custom-theme="${id}"`
    : `data-theme="${id}"`;
  const assertTheme = async id => assert.equal(await root.getAttribute(id === customTheme ? 'data-custom-theme' : 'data-theme'), id);
  const setup = page.getByRole('heading', { name: 'Set up your preferences now?' });
  const openBoard = async theme => {
    const response = await page.goto(new URL(await page.locator('#settings-back').getAttribute('href'), settingsURL).href);
    assert.ok((await response.text()).includes('<html lang="en" ' + attributes(theme) + '>'));
    await setup.waitFor();
  };
  const assertWidth = async () => {
    assert.equal(await root.evaluate(node => node.scrollWidth), page.viewportSize().width);
    const boardScroll = page.locator('#board-scroll');
    if (await boardScroll.count()) {
      assert.ok(await boardScroll.evaluate(node => node.scrollWidth <= node.clientWidth));
    }
  };
  const screenshot = async (theme, pageName, fullPage = false) => {
    if (!screenshots || phone) return;
    const directory = path.join(screenshots, theme);
    fs.mkdirSync(directory, { recursive: true });
    await page.screenshot({ path: path.join(directory, pageName + '.png'), fullPage, animations: 'disabled' });
  };
  assert.deepEqual(await page.locator('#theme input').evaluateAll(nodes => nodes.map(node => node.value)), themeOptions);
  await assertTheme(customTheme);
  assert.equal(await radio(customTheme).isChecked(), true);
  await select('prism');
  await saveChanges();

  await radio('prism').focus();
  await page.keyboard.press('ArrowRight');
  assert.equal(await page.evaluate(() => location.href), settingsURL);
  assert.equal(await root.getAttribute('data-theme'), 'sparse');
  assert.doesNotMatch(fs.readFileSync(fixture.config, 'utf8'), /^theme = "sparse"/m);
  await page.getByRole('button', { name: 'Discard changes' }).click();
  assert.equal(await root.getAttribute('data-theme'), 'prism');

  for (const theme of themeOptions) {
    if (!await radio(theme).isChecked()) {
      await select(theme);
      await assertTheme(theme);
      await saveChanges();
      assert.match(fs.readFileSync(fixture.config, 'utf8'), new RegExp(`^theme = "${theme}"`, 'm'));
    }
    if (theme === 'system') {
      await page.emulateMedia({ colorScheme: 'light' });
      await page.waitForFunction(() => document.documentElement.dataset.systemTheme === 'sparse');
      assert.equal(await page.locator('body').evaluate(node => getComputedStyle(node).backgroundColor), 'rgb(255, 255, 255)');
      await screenshot(theme, 'settings-light');
      await page.emulateMedia({ colorScheme: 'dark' });
      await page.waitForFunction(() => document.documentElement.dataset.systemTheme === 'prism');
      assert.equal(await page.locator('body').evaluate(node => getComputedStyle(node).backgroundColor), 'rgb(7, 7, 13)');
    }
    await verifyThemeContrast(page, theme);
    await assertWidth();
    await page.evaluate(() => window.scrollTo(0, 0));
    await screenshot(theme, 'settings');
    await openBoard(theme);
    await assertWidth();
    await screenshot(theme, 'onboarding');
    if (phone) await page.getByRole('button', { name: /Getting started.*▾/i }).click();
    const demo = (phone ? page.locator('#phone-nav') : page.locator('#desktop-nav')).getByRole('button', { name: /^Demo board,/i });
    await demo.click();
    const decision = page.getByRole('heading', { name: 'Choose a rollout plan', exact: true });
    await decision.waitFor();
    const id = await decision.locator('xpath=ancestor::section[1]').getAttribute('id');
    const boardID = await page.locator('#desktop-nav [aria-current="true"]').getAttribute('data-role');
    await page.getByRole('tab', { name: /^FYIs,/ }).click();
    await page.getByRole('heading', { name: 'The trial is ready', exact: true }).waitFor();
    await assertWidth();
    await screenshot(theme, 'board');
    await page.goto(new URL('/decide?board=' + boardID + '&item=' + id.replace('decision-', ''), settingsURL).href);
    await page.getByRole('navigation', { name: 'Item progress' }).waitFor();
    await assertWidth();
    if (phone) {
      await page.setViewportSize({ width: 320, height: 740 });
      await assertWidth();
      await page.setViewportSize({ width: 390, height: 844 });
    }
    await screenshot(theme, 'decide');
    const response = await page.goto(settingsURL);
    assert.ok((await response.text()).includes('<html lang="en" ' + attributes(theme) + '>'));
    await radio(theme).waitFor({ state: 'attached' });
    assert.equal(await radio(theme).isChecked(), true);
    if (phone) {
      await page.setViewportSize({ width: 320, height: 740 });
      await assertWidth();
      await page.setViewportSize({ width: 390, height: 844 });
    }
  }
  if (!phone) {
    await page.context().grantPermissions(['clipboard-read', 'clipboard-write']);
    await page.getByText('Make your own with your agent', { exact: true }).click();
    await page.getByRole('button', { name: 'Copy theme prompt' }).click();
    assert.match(await page.evaluate(() => navigator.clipboard.readText()), /theme-authoring.*theme that looks like/);
    const file = path.join(path.dirname(fixture.config), 'themes', 'harbor-library.toml');
    fs.writeFileSync(file, "name = 'Harbor library'\nextends = 'bookish'\n[tokens]\nink = '#fff9ed'\n");
    await page.reload();
    await page.getByText(/Below AA contrast/).waitFor();
    fs.writeFileSync(file, "name = 'Harbor library'\nextends = 'bookish'\n[tokens]\nink = 'url(https://example.test/style)'\n");
    await page.reload();
    await page.getByText(/Harbor library: invalid color value for ink/).waitFor();
    assert.equal(await page.locator('body').evaluate(node => getComputedStyle(node).backgroundColor), 'rgb(246, 239, 225)');
    page.once('dialog', dialog => dialog.accept());
    await page.getByRole('button', { name: 'Delete custom theme' }).click();
    await page.getByText('Custom theme deleted.', { exact: true }).waitFor();
    assert.equal(await radio(customTheme).count(), 0);
    assert.equal(await fs.existsSync(file), false);
    await assertTheme('prism');
  } else {
    await select('prism');
    await saveChanges();
  }
}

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
  await verifyThemes(page, fixture, phone, screenshots, saveChanges);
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
