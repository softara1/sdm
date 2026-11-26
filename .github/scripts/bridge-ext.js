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
const CHANNEL = process.env.MNZ_CHANNEL || 'chromium';
const TAG = process.env.MNZ_TAG || 'chromium';
const MODE = process.env.MNZ_MODE || 'pair';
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
  const profile = process.env.MNZ_PROFILE || fs.mkdtempSync(path.join(process.env.RUNNER_TEMP || require('os').tmpdir(), 'chrome-'));
  const ctx = await chromium.launchPersistentContext(profile, {
    channel: CHANNEL,
    ignoreDefaultArgs: ['--disable-extensions'],
    timeout: 60000,
    args: [`--disable-extensions-except=${EXT}`, `--load-extension=${EXT}`],
  });
  try {
    let sw = ctx.serviceWorkers()[0];
    if (!sw) sw = await ctx.waitForEvent('serviceworker', { timeout: 20000 });
    const id = new URL(sw.url()).host;
    must(/^[a-p]{32}$/.test(id), 'extension service worker started (id format valid)');


    if (MODE !== 'pair') {
      // Safety scenarios on an already paired profile with interception on.
      const flag0 = await sw.evaluate(() => chrome.storage.local.get('mnzIntercept'));
      must(flag0.mnzIntercept === true, 'paired profile has interception on');
      const wait = async (fn, ms) => { const end = Date.now() + ms; while (Date.now() < end) { const r = await fn(); if (r) return r; await new Promise((x) => setTimeout(x, 300)); } return null; };
      const pg = await ctx.newPage();
      if (MODE === 'cookie') await ctx.addCookies([{ name: 'sid', value: 'ok', url: new URL(FILE_URL).origin }]);
      try { await pg.goto(FILE_URL, { timeout: 15000 }); } catch (e) { /* download start aborts navigation */ }
      if (MODE === 'resume') {
        const gone = await wait(async () => (await sw.evaluate(() => chrome.downloads.search({}))).length === 0, 25000);
        if (!gone) {
          const dd = await sw.evaluate(() => chrome.downloads.search({}));
          const st = await sw.evaluate(() => chrome.storage.local.get(['mnzLast', 'mnzLastAdd']));
          log('diag downloads: ' + JSON.stringify(dd.map((x) => ({ state: x.state, got: x.bytesReceived, total: x.totalBytes, err: x.error, mime: x.mime }))));
          log('diag decision: ' + JSON.stringify(st));
        }
        must(!!gone, 'browser download was handed to the app and erased');
      } else {
        const done = await wait(async () => { const d = await sw.evaluate(() => chrome.downloads.search({})); return d.find((x) => x.state === 'complete'); }, 25000);
        must(!!done, 'browser kept its own download and it completed (' + MODE + ')');
        must(done.fileSize === 30000, 'browser file is the real 30000-byte file, not an error page');
        log('browser file: ' + (done.filename || '').split(/[\\/]/).pop());
      }
      log('PASS-EXT');
      fs.writeFileSync(path.join(CAP, `ext-test-${TAG}.txt`), out.join('\n') + '\n');
      try { await Promise.race([ctx.close(), new Promise((r) => setTimeout(r, 15000))]); } catch (e) {}
      process.exit(0);
    }

    // Pair through the real options page.
    const opts = await ctx.newPage();
    await opts.goto(`chrome-extension://${id}/options.html`);
    await opts.fill('#token', TOKEN);
    await opts.fill('#port', String(PORT));
    await opts.click('#save');
    await waitText(opts, '#msg', /\u2713/);
    must(true, 'options page paired with the app (connection test passed)');

    // A wrong token must be rejected by the app.
    await opts.fill('#token', 'wrong-' + TOKEN.slice(0, 8));
    await opts.click('#save');
    await waitText(opts, '#msg', /401|\u0631\u0641\u0636/);
    must(true, 'wrong token is rejected (401 shown)');
    await opts.fill('#token', TOKEN);
    await opts.click('#save');
    await waitText(opts, '#msg', /\u2713/);
    await opts.close();

    // Popup shows connected status. (No screenshot of the options page: it holds the token.)
    const pop = await ctx.newPage();
    await pop.goto(`chrome-extension://${id}/popup.html`);
    await waitText(pop, '#status', /\u0645\u062a\u0635\u0644 \u0628\u0627\u0644\u0628\u0631\u0646\u0627\u0645\u062c/);
    must(true, 'popup shows connected');
    await pop.screenshot({ path: path.join(CAP, `ext-popup-${TAG}.png`) });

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
    log('browser: ' + await sw.evaluate(() => navigator.userAgent) + ' (' + CHANNEL + ')');
    log('PASS-EXT');
  } finally {
    fs.writeFileSync(path.join(CAP, `ext-test-${TAG}.txt`), out.join('\n') + '\n');
    try { await Promise.race([ctx.close(), new Promise((r) => setTimeout(r, 15000))]); } catch (e) { console.log('close: ' + e.message); }
  }
  process.exit(0);
})().catch((e) => { console.error(e.message); fs.writeFileSync(path.join(CAP, `ext-test-${TAG}.txt`), out.join('\n') + '\nFAIL: ' + e.message + '\n'); process.exit(1); });
