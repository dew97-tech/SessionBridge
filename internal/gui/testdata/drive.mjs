// Run by TestBrowserDrive (go test -tags browser): Google Drive in the real UI, against a fake Google.
import { createRequire } from 'node:module';
import assert from 'node:assert/strict';

const require = createRequire(import.meta.url);
const { chromium } = require('playwright');
const [joining, fresh] = process.argv.slice(2);
let axePath = '';
try { axePath = require.resolve('axe-core/axe.min.js'); } catch { console.log('axe-core not installed: accessibility scan skipped'); }
const shots = process.env.SB_SHOTS;

const browser = await chromium.launch();
const page = await browser.newPage({ viewport: { width: 1280, height: 820 } });
page.setDefaultTimeout(10000);
const errors = [];
page.on('pageerror', e => errors.push(e.message));
await page.route('**/api/update/check', r => r.fulfill({ json: { status: { available: false } } }));

const headline = text => page.locator('#homeHeadline', { hasText: text }).waitFor();
const dialog = text => page.locator('#modalTitle', { hasText: text }).waitFor();
const button = text => page.locator('#modalFoot button', { hasText: text }).click();
const problem = text => page.locator('#driveFolderErr', { hasText: text }).waitFor();
const shot = name => shots && page.screenshot({ path: `${shots}/drive-${name}.png` });
const control = path => page.evaluate(p => fetch(p).then(r => r.ok), '/test/' + path);
const a11y = [];
const accessible = async where => {
  if (!axePath) return;
  await page.waitForTimeout(300);
  await page.waitForFunction(() => !document.querySelector('.toast'));
  if (!await page.evaluate(() => !!window.axe)) await page.addScriptTag({ path: axePath });
  a11y.push(...await page.evaluate(async w => (await window.axe.run(document, { runOnly: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice'] }))
    .violations.map(v => `${w}: ${v.id} (${v.impact}): ${v.nodes.slice(0, 3).map(n => n.target.join(' ')).join(' | ')}`), where));
};
const step = async (name, fn) => {
  await fn();
  console.log('ok  ' + name);
};

try {
  await page.goto(joining);
  await step('Home offers Google Drive or a server', async () => {
    await headline('Choose where to keep your chats');
    await page.click('#homeActionBtn');
    await dialog('Where should your chats be kept?');
    await accessible('storage choice');
    await shot('choice');
  });

  await step('a second computer finds the folder and needs the right passphrase', async () => {
    await page.click('#choiceDriveBtn');
    await dialog('Choose a backup folder');
    await page.locator('.folder-pick', { hasText: 'Work' }).waitFor();
    assert.equal(await page.locator('#drivePass').getAttribute('type'), 'password');
    await accessible('folder dialog');
    await button('Use this folder');
    await problem('Enter the backup passphrase.');
    await page.fill('#drivePass', 'short');
    await button('Use this folder');
    await problem('at least 12 characters');
    await page.fill('#drivePass', 'not the right passphrase');
    await button('Use this folder');
    await problem('doesn’t open');
    await shot('wrong-passphrase');
    await page.fill('#drivePass', 'correct horse battery');
    await button('Use this folder');
    await headline('2 chats to sync');
    assert.equal(await page.locator('#homeServerName').innerText(), 'Work');
    assert.equal(await page.locator('.bank-role[data-place]').innerText(), 'Google Drive');
  });

  await step('sync works both ways', async () => {
    await page.click('#homeActionBtn');
    await dialog('Sync your chats?');
    assert.match(await page.locator('#modalBody').innerText(), /to Google Drive/);
    await button('Sync now');
    await dialog('Sync finished');
    await button('Done');
    await headline('All your chats are synced');
    await shot('home');
  });

  await step('the storage page shows account, folder and backups', async () => {
    await page.click('[data-view=remote]');
    await page.locator('#remoteArchivesTable .remote-arch-row').nth(1).waitFor();
    assert.equal(await page.locator('#remoteArchivesTable .remote-arch-row').count(), 2);
    assert.match(await page.locator('#drivePanel').innerText(), /me@example\.com[\s\S]*Work/);
    await page.click('#testRemoteBtn');
    await page.locator('#driveBadge', { hasText: 'writable' }).waitFor();
    await page.fill('#driveKeepLast', '5');
    await page.locator('#driveKeepLast').blur();
    await page.locator('.toast', { hasText: 'Saved.' }).waitFor();
    assert.match(await page.locator('#drivePanel').innerText(), /me@example\.com/);
    for (const theme of ['light', 'dark']) {
      await page.evaluate(t => applyTheme(t), theme);
      await accessible('storage ' + theme);
      await shot('storage-' + theme);
    }
    await page.setViewportSize({ width: 390, height: 844 });
    await accessible('storage phone');
    assert.equal(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth), false, 'scrolls sideways');
    await shot('storage-phone');
    await page.setViewportSize({ width: 1280, height: 820 });
  });

  await step('a backup is restored from Google Drive', async () => {
    await page.click('[data-view=restore]');
    await page.click('#srcRemoteBtn');
    assert.equal(await page.locator('#srcRemoteBtn').innerText(), 'Google Drive');
    await page.locator('.dl-rem-btn').first().click();
    await page.locator('#restoreStepSessions .btn-read-row').first().waitFor();
  });

  await step('an ended sign-in is explained and repaired', async () => {
    await control('sign-out');
    await page.click('[data-view=home]');
    await page.reload();
    await headline('Google Drive needs you to sign in again');
    await shot('signed-out');
    await page.click('#homeActionBtn');
    await headline('All your chats are synced');
  });

  await step('looking at the server form changes nothing, and disconnecting keeps the backups', async () => {
    await page.click('[data-view=remote]');
    await page.click('#kindServerBtn');
    await page.locator('#serverPanel').waitFor();
    await page.click('#kindDriveBtn');
    await page.click('#driveDisconnectBtn');
    await dialog('Disconnect Google Drive?');
    await accessible('disconnect dialog');
    await button('This computer');
    await page.locator('#driveConnectBtn').waitFor();
    await page.click('[data-view=home]');
    await headline('Choose where to keep your chats');
  });

  await step('a first computer gets a folder and a strong passphrase', async () => {
    await control('new-account');
    await page.goto(fresh);
    await headline('Choose where to keep your chats');
    await page.click('#homeActionBtn');
    await page.click('#choiceDriveBtn');
    await dialog('Choose a backup folder');
    assert.match(await page.locator('#drivePass').inputValue(), /^([a-z0-9]{4}-){5}[a-z0-9]{4}$/);
    await accessible('first folder dialog');
    await shot('first-computer');
    await button('Use this folder');
    await problem('Save the passphrase first');
    await page.check('#drivePassKept');
    await button('Use this folder');
    await headline('to sync');
    assert.equal(await page.locator('#homeServerName').innerText(), 'My chats');
  });

  assert.deepEqual(errors, []);
  assert.deepEqual(a11y, []);
} catch (err) {
  await shot('failure');
  console.log('page errors:', errors);
  throw err;
} finally {
  await browser.close();
}
