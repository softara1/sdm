// Real-browser test of the Munazzil extension (Chromium with the extension
// loaded from ./extension). Talks to the real app on 127.0.0.1.
// The token comes from the environment and is never printed.
const { chromium } = require('playwright');
const path = require('path');
const fs = require('fs');

const TOKEN = process.env.MNZ_TOKEN;
const PORT = parseInt(process.env.MNZ_PORT || '17654', 10);
const EXT = path.resolve(process.env.MNZ_EXT);
const CAP = path.resolve(process.env.MNZ_CAP);
const FILE_URL = process.env.MNZ_FILE_URL; // attachment URL for interception test
const out = [];
const log = (m) => { out.push(m); console.log(m); };
const must = (c, m) => { if (!c) throw new Error('ASSERT FAILED: ' + m); log('ok: ' + m); };

(async () => {
  const profile = fs.mkdtempSync(path.join(process.env.RUNNER_TEMP || require('os').tmpdir(), 'chrome-'));
  const ctx = await chromium.launchPersistentContext(profile, {
    channel: 'chromium',
    ignoreDefaultArgs: ['--disable-extensions'],
    timeout: 60000,
    args: [`--disable-extensions-except=${EXT}`, `--load-extension=${EXT}`],
  });
  try {
    let sw = ctx.serviceWorkers()[0];
    if (!sw) sw = await ctx.waitForEvent('serviceworker', { timeout: 20000 });
    const id = new URL(sw.url()).host;
    must(/^[a-p]{32}$/.test(id), 'extension service worker started (id format valid)');

    // Pair through the real options page.
    const opts = await ctx.newPage();
    await opts.goto(`chrome-extension://${id}/options.html`);
    await opts.fill('#token', TOKEN);
    await opts.fill('#port', String(PORT));
    await opts.click('#save');
    await opts.waitForFunction(() => document.getElementById('msg').textContent.includes('\u2713'), null, { timeout: 15000 });
    must(true, 'options page paired with the app (connection test passed)');

    // A wrong token must be rejected by the app.
    await opts.fill('#token', 'wrong-' + TOKEN.slice(0, 8));
    await opts.click('#save');
    await opts.waitForFunction(() => /401|\u0631\u0641\u0636/.test(document.getElementById('msg').textContent), null, { timeout: 15000 });
    must(true, 'wrong token is rejected (401 shown)');
    await opts.fill('#token', TOKEN);
    await opts.click('#save');
    await opts.waitForFunction(() => document.getElementById('msg').textContent.includes('\u2713'), null, { timeout: 15000 });
    await opts.close();

    // Popup shows connected status. (No screenshot of the options page: it holds the token.)
    const pop = await ctx.newPage();
    await pop.goto(`chrome-extension://${id}/popup.html`);
    await pop.waitForFunction(() => document.getElementById('status').textContent.includes('\u0645\u062a\u0635\u0644 \u0628\u0627\u0644\u0628\u0631\u0646\u0627\u0645\u062c'), null, { timeout: 15000 });
    must(true, 'popup shows connected');
    await pop.screenshot({ path: path.join(CAP, 'ext-popup-connected.png') });

    // Enable optional interception, then trigger a real browser download.
    await pop.check('#intercept');
    await pop.waitForTimeout(500);
    const flag = await sw.evaluate(() => chrome.storage.local.get('mnzIntercept'));
    must(flag.mnzIntercept === true, 'interception toggle saved');
    await pop.close();

    const page = await ctx.newPage();
    try { await page.goto(FILE_URL, { timeout: 15000 }); } catch (e) { /* download start aborts navigation */ }
    await new Promise((r) => setTimeout(r, 4000));
    const dls = await sw.evaluate(() => chrome.downloads.search({}));
    must(dls.length === 0, 'browser own download was cancelled and erased');
    log('PASS-EXT');
  } finally {
    fs.writeFileSync(path.join(CAP, 'ext-test-log.txt'), out.join('\n') + '\n');
    await ctx.close();
  }
})().catch((e) => { console.error(e.message); fs.writeFileSync(path.join(CAP, 'ext-test-log.txt'), out.join('\n') + '\nFAIL: ' + e.message + '\n'); process.exit(1); });
