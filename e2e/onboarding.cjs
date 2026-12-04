const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { chromium } = require('playwright');

async function walk(browser, fixture, phone) {
  const page = await browser.newPage({
    viewport: phone ? { width: 390, height: 844 } : { width: 1280, height: 950 },
    isMobile: phone, hasTouch: phone, reducedMotion: 'reduce',
  });
  page.setDefaultTimeout(8000);
  await page.goto(fixture.launch);
  const seen = heading => page.getByRole('heading', { name: heading, exact: true }).waitFor();
  const shot = async (name, heading) => {
    if (fixture.screenshots) {
      fs.mkdirSync(fixture.screenshots, { recursive: true });
      if (phone) {
        await page.getByRole('heading', { name: heading, exact: true }).locator('xpath=ancestor::section[1]')
          .evaluate(card => card.scrollIntoView({ block: 'center' }));
      }
      await page.screenshot({ path: path.join(fixture.screenshots, `onboarding-${name}-${phone ? 'phone' : 'desktop'}.png`) });
    }
  };
  const choose = async label => {
    await page.locator('.opt').filter({ has: page.getByRole('radio', { name: label, exact: true }) }).click();
    await page.locator('#submit').click();
  };
  const matchesConfig = async pattern => {
    for (let i = 0; i < 50; i++) {
      if (pattern.test(fs.readFileSync(fixture.config, 'utf8'))) return;
      await new Promise(resolve => setTimeout(resolve, 100));
    }
    assert.fail(`config never matched ${pattern}`);
  };
  await seen('Set up your preferences now?');
  assert.deepEqual(await page.getByRole('radio').evaluateAll(nodes => nodes.map(node => node.getAttribute('aria-label'))), ['Yes', 'Hell yes']);
  await shot('first', 'Set up your preferences now?');
  if (phone) {
    await page.getByRole('button', { name: 'Defer', exact: true }).click();
    await page.getByRole('heading', { name: 'Set up your preferences now?' }).waitFor({ state: 'hidden' });
    await matchesConfig(/^ *address = "localhost"/m);
    await page.getByRole('button', { name: 'More queue actions' }).click();
    await page.getByRole('button', { name: 'Show deferred (1)' }).click();
    await seen('Set up your preferences now?');
    await page.getByRole('button', { name: 'Restore', exact: true }).click();
    await page.getByRole('button', { name: 'Defer', exact: true }).waitFor();
    await page.getByRole('button', { name: 'More queue actions' }).click();
    await page.getByRole('button', { name: 'Hide deferred' }).click();
  }
  await choose(phone ? 'Hell yes' : 'Yes');
  await seen('Where should your board open?');
  assert.deepEqual(await page.getByRole('radio').evaluateAll(nodes => nodes.map(node => node.getAttribute('aria-label'))), ['Lazy localhost', 'Sexy domain']);
  await shot('address', 'Where should your board open?');
  await choose(phone ? 'Lazy localhost' : 'Sexy domain');
  await matchesConfig(phone ? /^ *address = "localhost"/m : /^ *address = "domain"/m);
  await seen('Which board should agents post to?');
  if (!phone) {
    await page.getByRole('tab', { name: /^Actions/ }).click();
    await seen('Set up your board address');
    await page.getByText('sudo puma-dev -setup -d test:board', { exact: false }).first().waitFor();
    await page.getByText('puma-dev -install -d test:board', { exact: false }).first().waitFor();
    assert.equal(fs.readFileSync(fixture.mapping, 'utf8').trim(), String(fixture.port));
    fs.writeFileSync(fixture.healthy, '');
    await page.getByRole('heading', { name: 'Set up your board address' }).waitFor({ state: 'hidden' });
    await matchesConfig(/^ *domain_origin = "https:\/\/[^"]+"/m);
    await page.getByRole('tab', { name: /^Decisions/ }).click();
  }
  await choose('Per session');
  await matchesConfig(/^ *mode = "session"/m);
  await seen('Can agents switch boards?');
  await choose('Keep agents on their default board');
  await matchesConfig(/^ *allow_override = false/m);
  await seen('Which item kinds should agents use?');
  const kinds = page.getByRole('heading', { name: 'Which item kinds should agents use?' }).locator('xpath=ancestor::section[1]');
  await kinds.locator('textarea').fill('decision, fyi, local/check');
  await choose('Choose kinds');
  await matchesConfig(/^kinds = \["decision", "fyi", "local\/check"\]/m);
  await seen('Should an answer wake Claude?');
  await choose('Wait for the next turn');
  await matchesConfig(/^ *wake = false/m);
  await seen('Open Claude and ask it to add something to your board.');
  await page.getByRole('button', { name: 'Copy example prompt' }).waitFor();
  const posted = await page.request.post(fixture.origin + '/api/v1/boards/resolve', {
    data: {}, headers: { Authorization: `Bearer ${fixture.agent}` },
  });
  assert.equal(posted.status(), 200);
  const board = await posted.json();
  assert.equal(board.mode, 'session');
  const item = await page.request.post(fixture.origin + `/api/v1/boards/${board.id}/items`, {
    data: { kind: 'local/check', subject: 'First real agent item' },
    headers: { Authorization: `Bearer ${fixture.agent}` },
  });
  assert.equal(item.status(), 201);
  await seen("You're set up");
  assert.equal(await page.getByRole('heading', { name: 'Open Claude and ask it to add something to your board.' }).count(), 0);
  await page.close();
}

async function main() {
  const fixtures = JSON.parse(fs.readFileSync(0, 'utf8'));
  const browser = await chromium.launch({ executablePath: fixtures.executablePath || undefined });
  try {
    await walk(browser, { ...fixtures.desktop, screenshots: fixtures.screenshots }, false);
    await walk(browser, { ...fixtures.phone, screenshots: fixtures.screenshots }, true);
  } finally {
    await browser.close();
  }
}

main().catch(error => { console.error(error); process.exitCode = 1; });
