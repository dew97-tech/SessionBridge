// Run by TestBrowser (go test -tags browser). Walks the main flows against the real backend.
import { createRequire } from 'node:module';
import assert from 'node:assert/strict';

const { chromium } = createRequire(import.meta.url)('playwright');
const url = process.argv[2];
let axePath = '';
try { axePath = createRequire(import.meta.url).resolve('axe-core/axe.min.js'); } catch { console.log('axe-core not installed: accessibility scan skipped'); }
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
const a11y = []; // everything the scans found, reported together at the end
const accessible = async (where, only = '') => {
  if (!axePath) return;
  await page.waitForTimeout(300); // let colours settle
  // A message fading out is see-through for a moment, which the scan would report as low contrast.
  if (!only) await page.waitForFunction(() => !document.querySelector('.toast'));
  if (!await page.evaluate(() => !!window.axe)) await page.addScriptTag({ path: axePath });
  const bad = await page.evaluate(async sel => (await window.axe.run(sel || document, { runOnly: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa', 'best-practice'] }))
    .violations.map(v => `${v.id} (${v.impact}): ${v.nodes.slice(0, 3).map(n => n.target.join(' ')).join(' | ')}`), only);
  a11y.push(...bad.map(b => `${where}: ${b}`));
};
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

  await step('chats can be left out of a sync', async () => {
    await page.click('#homeActionBtn');
    await dialog('Sync your chats?');
    await page.locator('.home-details summary').click();
    assert.equal(await page.locator('.pick-chk').count(), await page.locator('.pick-chk:checked').count());
    await accessible('sync dialog');
    for (const c of await page.locator('.pick-chk').all()) await c.uncheck();
    assert.equal(await page.locator('#syncGoBtn').isDisabled(), true);
    await page.locator('.pick-chk').first().check();
    assert.equal(await page.locator('#syncGoBtn').innerText(), 'Sync 1 chat');
    await button('Not now');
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
    await accessible('compare');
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

  await step('search looks inside messages', async () => {
    await page.fill('#backupSearch', 'here MESSAGE 7');
    await page.locator('.sess-snippet', { hasText: 'here message 7' }).first().waitFor();
    assert.equal(await page.locator('.sess-row', { hasText: 'Chat from the other computer' }).count(), 0);
    await page.fill('#backupSearch', '');
  });

  await step('back up one chat', async () => {
    await page.locator('.sess-row', { hasText: 'Chat only on this computer' }).locator('.sess-chk').check();
    await page.click('#runBackupBtn');
    await dialog('Backup complete');
    await button('Done');
  });

  await step('delete it, undo that, delete it for good, then restore it from the backup', async () => {
    await page.locator('.sess-row', { hasText: 'Chat only on this computer' }).locator('.btn-del-row').click();
    await dialog('Delete this chat?');
    await accessible('delete dialog');
    await button('Delete chat');
    await page.locator('.sess-row', { hasText: 'Chat only on this computer' }).waitFor({ state: 'detached' });
    await page.click('[data-view=history]');
    await page.locator('tr', { hasText: 'Deleted Chat only on this computer' }).locator('.rb-btn').click();
    await button('Undo delete');
    await dialog('Delete undone');
    await button('OK');
    await page.click('[data-view=backup]');

    await page.locator('.sess-row', { hasText: 'Chat only on this computer' }).locator('.btn-del-row').click();
    await page.check('#deleteForGood');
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

  await step('shortcuts work, and only outside text fields', async () => {
    await page.keyboard.press('2');
    await page.locator('#view-backup.active').waitFor();
    await page.keyboard.press('/');
    await page.keyboard.type('1');
    assert.equal(await page.locator('#view-backup.active').count(), 1);
    await page.fill('#backupSearch', '');
    await page.locator('#backupSearch').blur();
    await page.keyboard.press('?');
    await dialog('Keyboard shortcuts');
    await page.keyboard.press('Escape');
  });

  await step('a chat from an unknown folder can be placed, and a wrong clock is pointed out', async () => {
    const diff = { key: 'claude-code:w', title: 'From Windows', project: 'shop', project_path: 'C:\\Work\\shop', profile: 'claude-code', source_os: 'windows', needs_map: true, remote_updated: new Date().toISOString() };
    await page.route('**/api/sync/status', r => r.fulfill({ json: { configured: true, folder_live: true, folder_writable: true, clock_ahead: -3600, remote_newer: [diff], local_newer: [] } }));
    await page.reload();
    await page.locator('.warn-banner', { hasText: 'about 1 hour behind' }).waitFor();
    await page.click('[data-folder]');
    await button('Use this folder');
    await page.locator('#matchErr', { hasText: 'Pick a folder first.' }).waitFor();
    await page.fill('#matchFolder', '/home/me/shop');
    await accessible('folder dialog');
    await button('Use this folder');
    await page.locator('.toast', { hasText: 'Folder matched.' }).waitFor();
    await accessible('message', '.toast');
    await page.unroute('**/api/sync/status');
    await page.click('[data-view=settings]');
    await page.locator('#pathMapList', { hasText: '/home/me/shop' }).waitFor();
  });

  await step('every page passes the accessibility scan in both themes', async () => {
    await page.click('[data-view=settings]');
    await page.click('#advancedSettings summary');
    for (const theme of ['light', 'dark']) {
      await page.click('[data-view=settings]');
      await page.click(`#themeCards [data-theme-id=${theme}]`);
      for (const v of ['home', 'backup', 'restore', 'remote', 'history', 'settings']) {
        await page.click(`[data-view=${v}]`);
        await accessible(`${v} ${theme}`);
        await shot(`page-${v}-${theme}`);
      }
    }
    for (const theme of ['daylight', 'editorial', 'slate', 'midnight', 'moss']) {
      await page.click('[data-view=settings]');
      await page.click(`#themeCards [data-theme-id=${theme}]`);
      await accessible(`settings ${theme}`);
      for (const v of ['home', 'backup', 'remote']) {
        await page.click(`[data-view=${v}]`);
        await accessible(`${v} ${theme}`);
      }
      await shot(`page-remote-${theme}`);
    }
    await page.setViewportSize({ width: 390, height: 844 });
    for (const v of ['home', 'backup', 'settings']) {
      await page.click(`[data-view=${v}]`);
      await accessible(`${v} phone`);
      assert.equal(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth), false, `${v} scrolls sideways`);
      await shot(`page-${v}-phone`);
    }
    await page.setViewportSize({ width: 1280, height: 820 });
    assert.deepEqual(a11y, []);
  });

  await step('wide windows are used on every page, and sidebar pop-ups are not cut off', async () => {
    await page.setViewportSize({ width: 1888, height: 1142 });
    for (const v of ['home', 'backup', 'restore', 'remote', 'history', 'settings']) {
      await page.click(`[data-view=${v}]`);
      const gap = await page.evaluate(() => {
        const main = document.querySelector('.main');
        const rights = [...document.querySelectorAll('.view.active .panel, .view.active .crossing')].map(e => e.getBoundingClientRect().right);
        return { right: innerWidth - Math.max(...rights), sideways: main.scrollWidth > main.clientWidth };
      });
      assert.ok(gap.right < 70, `${v} leaves ${gap.right}px empty on the right`);
      assert.equal(gap.sideways, false, `${v} scrolls sideways`);
    }
    for (const [btn, pop] of [['#procBadge', '#procPopover'], ['#themeBtn', '#themePopover']]) {
      await page.click(btn);
      await page.waitForTimeout(300);
      const whole = await page.evaluate(sel => {
        const el = document.querySelector(sel);
        const b = el.getBoundingClientRect();
        // Every corner must belong to the pop-up: a cut-off part would show the page instead.
        return [[b.left + 6, b.top + 12], [b.right - 6, b.top + 12], [b.left + 6, b.bottom - 12], [b.right - 6, b.bottom - 12]].every(([x, y]) => el.contains(document.elementFromPoint(x, y)));
      }, pop);
      assert.ok(whole, `${pop} is cut off`);
    }
    await page.click('#themePopover [data-theme-id=midnight]');
    assert.equal(await page.evaluate(() => document.documentElement.dataset.theme), 'midnight');
    await page.keyboard.press('Escape');
    await page.reload();
    await page.locator('#homeHeadline').waitFor();
    assert.equal(await page.evaluate(() => document.documentElement.dataset.theme), 'midnight');
    await page.setViewportSize({ width: 1280, height: 820 });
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
