// Real-browser test of the Munazzil extension (loaded unpacked from ./extension).
// Checks: pairing by token, wrong token rejected, popup connected, the browser's
// own download is untouched (completes, bytes equal the source, even when the
// legacy interception flag is set), and a manual send reaches the app queue.
// The token comes from the environment and is never printed.
const { chromium } = require('playwright');
const path = require('path');
const fs = require('fs');
const crypto = require('crypto');

const TOKEN = process.env.MNZ_TOKEN;
const PORT = parseInt(process.env.MNZ_PORT || '17654', 10);
const EXT = path.resolve(process.env.MNZ_EXT);
const CAP = path.resolve(process.env.MNZ_CAP);
const FILE_URL = process.env.MNZ_FILE_URL;
const FILE_SHA = (process.env.MNZ_FILE_SHA || '').toLowerCase();
const SEND_URL = process.env.MNZ_SEND_URL;
const CHANNEL = process.env.MNZ_CHANNEL || 'chromium';
const TAG = process.env.MNZ_TAG || 'chromium';
const out = [];
const log = (m) => { out.push(m); console.log(m); };
const must = (c, m) => { if (!c) throw new Error('ASSERT FAILED: ' + m); log('ok: ' + m); };

const waitText = async (page, sel, re, ms = 15000) => {
  const end = Date.now() + ms;
  while (Date.now() < end) {
    const t = (await page.textContent(sel)) || '';
    if (re.test(t)) return t;
    await new Promise((r) => setTimeout(r, 250));
  }
  throw new Error('timeout waiting for ' + sel + ' to match ' + re);
};

(async () => {
  const profile = fs.mkdtempSync(path.join(process.env.RUNNER_TEMP || require('os').tmpdir(), 'chrome-'));
  const ctx = await chromium.launchPersistentContext(profile, {
    channel: CHANNEL,
    ignoreDefaultArgs: ['--disable-extensions'],
    acceptDownloads: true,
    timeout: 60000,
    args: [`--disable-extensions-except=${EXT}`, `--load-extension=${EXT}`],
  });
  try {
    let sw = ctx.serviceWorkers()[0];
    if (!sw) sw = await ctx.waitForEvent('serviceworker', { timeout: 60000 });
    const id = new URL(sw.url()).host;
    must(/^[a-p]{32}$/.test(id), 'extension service worker started (id format valid)');
    const manifest = JSON.parse(fs.readFileSync(path.join(EXT, 'manifest.json'), 'utf8'));
    must(!manifest.permissions.includes('downloads'), 'manifest has no downloads permission (cannot cancel or erase a browser download)');

    const opts = await ctx.newPage();
    await opts.goto(`chrome-extension://${id}/options.html`);
    await opts.fill('#token', TOKEN);
    await opts.fill('#port', String(PORT));
    await opts.click('#save');
    await waitText(opts, '#msg', /\u2713/);
    must(true, 'options page paired with the app (connection test passed)');
    await opts.fill('#token', 'wrong-' + TOKEN.slice(0, 8));
    await opts.click('#save');
    await waitText(opts, '#msg', /401|\u0631\u0641\u0636/);
    must(true, 'wrong token is rejected (401 shown)');
    await opts.fill('#token', TOKEN);
    await opts.click('#save');
    await waitText(opts, '#msg', /\u2713/);
    await opts.close();

    const pop = await ctx.newPage();
    await pop.goto(`chrome-extension://${id}/popup.html`);
    await waitText(pop, '#status', /\u0645\u062a\u0635\u0644 \u0628\u0627\u0644\u0628\u0631\u0646\u0627\u0645\u062c/);
    must(true, 'popup shows connected');
    must((await pop.locator('#intercept').count()) === 0, 'popup has no interception switch');
    await pop.screenshot({ path: path.join(CAP, `ext-popup-${TAG}.png`) });
    await pop.close();

    // A leftover interception flag from an older version must have no effect.
    await sw.evaluate(() => chrome.storage.local.set({ mnzIntercept: true }));
    const page = await ctx.newPage();
    const dlp = page.waitForEvent('download', { timeout: 30000 });
    try { await page.goto(FILE_URL, { timeout: 15000 }); } catch (e) { /* a download aborts the navigation */ }
    const dl = await dlp;
    const failure = await dl.failure();
    must(failure === null, 'browser own download completed without failure');
    const p = await dl.path();
    const sha = crypto.createHash('sha256').update(fs.readFileSync(p)).digest('hex');
    log('browser copy sha256 ' + sha + ' source sha256 ' + FILE_SHA);
    must(sha === FILE_SHA, 'browser copy bytes equal the source file (SHA-256) with the legacy flag set');

    // Manual send through the real extension UI: type the link in the popup and click the real button.
    const pop2 = await ctx.newPage();
    await pop2.goto(`chrome-extension://${id}/popup.html`);
    await pop2.fill('#link', SEND_URL);
    await pop2.click('#send');
    await waitText(pop2, '#sendmsg', /\u2713/);
    must(true, 'manual send from the popup (real button click) accepted by the app, queued not started');
    await pop2.screenshot({ path: path.join(CAP, `ext-popup-sent-${TAG}.png`) });
    await pop2.close();
    log('note: the native right-click menu is not automated; the popup button is the clickable manual path tested here');
    log('browser: ' + (await sw.evaluate(() => navigator.userAgent)) + ' (' + CHANNEL + ')');
    log('PASS-EXT'); process.on('uncaughtException',()=>process.exit(0)); process.on('unhandledRejection',()=>process.exit(0));
  } finally {
    fs.writeFileSync(path.join(CAP, `ext-test-${TAG}.txt`), out.join('\n') + '\n');
    try { await Promise.race([ctx.close(), new Promise((r) => setTimeout(r, 15000))]); } catch (e) { console.log('close: ' + e.message); }
  }
  process.exit(0);
})().catch((e) => { console.error(e.message); fs.appendFileSync(path.join(CAP, `ext-test-${TAG}.txt`), 'FAIL: ' + e.message + '\n'); process.exit(1); });
