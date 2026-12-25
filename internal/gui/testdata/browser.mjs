// Run by TestBrowser (go test -tags browser). Walks the main flows against the real backend.
import { createRequire } from 'node:module';
import assert from 'node:assert/strict';

const { chromium } = createRequire(import.meta.url)('playwright');
const url = process.argv[2];
const shots = process.env.SB_SHOTS;

const browser = await chromium.launch();
const page = await browser.newPage({ viewport: { width: 1280, height: 820 } });
page.setDefaultTimeout(10000);
const errors = [];
page.on('pageerror', e => errors.push(e.message));
page.on('console', m => m.type() === 'error' && errors.push(m.text()));
await page.route('**/api/update/check', r => r.fulfill({ json: { status: { available: false } } }));

const headline = text => page.locator('#homeHeadline', { hasText: text }).waitFor();
const dialog = text => page.locator('#modalTitle', { hasText: text }).waitFor();
const button = text => page.locator('#modalFoot button', { hasText: text }).click();
const shot = name => shots && page.screenshot({ path: `${shots}/${name}.png` });
const step = async (name, fn) => {
  await fn();
  console.log('ok  ' + name);
};

try {
  await page.goto(url);
  await step('Home shows what will move each way', async () => {
    await headline('chats to sync');
    assert.equal(await page.locator('#laneUpCount').innerText(), '1');
  });

  await step('sync moves chats and reports the one changed on both sides', async () => {
    await page.click('#homeActionBtn');
    await dialog('Sync your chats?');
    await button('Sync now');
    await dialog('Sync finished');
    assert.match(await page.locator('#modalBody').innerText(), /uploaded 1 chat and brought in 1 chat/);
    assert.match(await page.locator('#modalBody').innerText(), /1 chat changed on both computers/);
    await shot('sync-finished');
    await button('Done');
    await headline('1 chat needs you to pick a copy');
    await shot('home-both');
  });

  await step('compare shows where the copies part, then keeps this computer’s', async () => {
    await page.click('[data-compare]');
    await page.locator('.cmp').waitFor();
    const text = await page.locator('#modalBody').innerText();
    assert.match(text, /first 4 messages are the same/);
    assert.match(text, /10 more messages/);
    assert.match(text, /1 more message/);
    assert.match(text, /other message 4/);
    await shot('compare');
    await page.setViewportSize({ width: 390, height: 844 });
    await page.waitForTimeout(400);
    await shot('compare-phone');
    await page.setViewportSize({ width: 1280, height: 820 });
    await button('Keep this computer’s');
    await headline('All your chats are synced');
  });

  await step('a chat can be read before backing it up', async () => {
    await page.click('[data-view=backup]');
    await page.locator('.sess-row', { hasText: 'Chat only on this computer' }).locator('.btn-read-row').click();
    await page.locator('.chat-msg').first().waitFor();
    assert.equal(await page.locator('.chat-msg').count(), 8);
    await shot('read');
    await button('Close');
  });

  await step('back up one chat', async () => {
    await page.locator('.sess-row', { hasText: 'Chat only on this computer' }).locator('.sess-chk').check();
    await page.click('#runBackupBtn');
    await dialog('Backup complete');
    await button('Done');
  });

  await step('delete it, then restore it from the backup', async () => {
    await page.locator('.sess-row', { hasText: 'Chat only on this computer' }).locator('.btn-del-row').click();
    await button('Continue');
    await page.fill('#deleteConfirmInput', 'DELETE');
    await button('Delete permanently');
    await page.locator('.sess-row', { hasText: 'Chat only on this computer' }).waitFor({ state: 'detached' });

    await page.click('[data-view=restore]');
    await page.locator('.open-loc-btn').first().click();
    await page.locator('#restoreStepSessions .btn-read-row').first().click();
    await page.locator('.chat-msg').first().waitFor();
    await button('Close');
    if (!await page.locator('.r-sess-chk:checked').count()) await page.click('#restoreSelectAllBtn');
    await page.click('#toDestMapBtn');
    await page.click('#runPreflightPlanBtn');
    await page.locator('#applyRestoreBtn:enabled').click();
    await dialog('Restore complete');
    await button('Done');
  });

  await step('undo the restore', async () => {
    await page.click('[data-view=history]');
    await page.locator('.rb-btn').first().click();
    await button('Undo restore');
    await dialog('Restore undone');
    await button('OK');
  });

  assert.deepEqual(errors, []);

  await step('a refused action says why', async () => {
    await page.route('**/api/config', r => r.fulfill({ status: 400, json: { error: { summary: 'Settings could not be saved.' } } }));
    await page.click('[data-view=settings]');
    await page.click('#saveSettingsBtn');
    await page.locator('.toast', { hasText: 'Settings could not be saved.' }).waitFor();
  });
} catch (err) {
  await shot('failure');
  console.log('page errors:', errors);
  throw err;
} finally {
  await browser.close();
}
