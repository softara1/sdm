// Real Chromium + the unpacked extension: the popup must pair by itself
// (no token typed) once the user clicks Allow inside the app (done by the
// workflow with a real mouse click). Then a manual send must reach the app.
const { chromium } = require('playwright');
const path = require('path'), fs = require('fs');
const EXT = path.resolve(process.env.MNZ_EXT), CAP = path.resolve(process.env.MNZ_CAP);
const SEND_URL = process.env.MNZ_SEND_URL;
const out = [];
const log = (m) => { out.push(m); console.log(m); fs.writeFileSync(path.join(CAP, 'pair-auto-log.txt'), out.join('\n')); };
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
(async () => {
  const profile = fs.mkdtempSync(path.join(process.env.RUNNER_TEMP || require('os').tmpdir(), 'chrome-'));
  const ctx = await chromium.launchPersistentContext(profile, {
    channel: 'chromium', ignoreDefaultArgs: ['--disable-extensions'], timeout: 60000,
    args: [`--disable-extensions-except=${EXT}`, `--load-extension=${EXT}`],
  });
  try {
    let sw = ctx.serviceWorkers()[0];
    if (!sw) sw = await ctx.waitForEvent('serviceworker', { timeout: 60000 });
    const id = new URL(sw.url()).host;
    log('extension loaded: ' + id);
    const stored = await sw.evaluate(() => chrome.storage.local.get(['mnzToken']));
    log('token typed by anyone: none; token present before pairing: ' + !!stored.mnzToken);
    pop_dbg: {
      const sp = await ctx.newPage();
      sp.on('console', (m) => log('popup console: ' + m.text()));
      sp.on('pageerror', (e) => log('popup pageerror: ' + e.message));
      await sp.goto(`chrome-extension://${id}/popup.html`);
      const r = await sp.evaluate(() => new Promise((res) => { const t = setTimeout(() => res('TIMEOUT 15s'), 15000); chrome.runtime.sendMessage({ type: 'mnz-status' }, (x) => { clearTimeout(t); res(JSON.stringify(x) + ' lastError=' + (chrome.runtime.lastError && chrome.runtime.lastError.message)); }); }));
      log('direct mnz-status: ' + r);
      const f = await sw.evaluate(async () => { try { const x = await fetch('http://127.0.0.1:17654/api/pair', { method: 'POST' }); return x.status + ' ' + (await x.text()); } catch (e) { return 'ERR ' + e.message; } });
      log('sw POST /api/pair: ' + f);
      await sp.close();
    }
    const pop = await ctx.newPage();
    await pop.goto(`chrome-extension://${id}/popup.html`);
    await sleep(2500);
    await pop.screenshot({ path: path.join(CAP, 'popup-1-waiting.png') });
    log('popup text while waiting: ' + ((await pop.textContent('#status')) || '').trim() + ' | ' + ((await pop.textContent('#pairhint')) || '').trim());
    // wait for the Allow click done by the workflow (up to 70s), reopening the popup as a user would
    let ok = false;
    for (let i = 0; i < 45 && !ok; i++) {
      await sleep(2000);
      if (i === 25) { await pop.reload(); await sleep(1500); }
      const t = ((await pop.textContent('#status')) || '').trim();
      if (/\u0645\u062a\u0635\u0644 \u0628\u0627\u0644\u0628\u0631\u0646\u0627\u0645\u062c/.test(t)) ok = true;
    }
    await pop.screenshot({ path: path.join(CAP, 'popup-2-after.png') });
    log('popup connected without typing a token: ' + ok);
    if (!ok) throw new Error('not connected');
    await pop.fill('#link', SEND_URL);
    await pop.click('#send');
    await sleep(2500);
    const m = ((await pop.textContent('#sendmsg')) || '').trim();
    log('send result text: ' + m);
    await pop.screenshot({ path: path.join(CAP, 'popup-3-sent.png') });
    if (!/\u2713/.test(m)) throw new Error('send failed');
    // video button over a <video> with a direct file link
    const vurl = process.env.MNZ_VIDEO_URL;
    const vp = await ctx.newPage();
    await vp.route('http://127.0.0.1:8125/video-test.html', (r) => r.fulfill({ contentType: 'text/html; charset=utf-8', body: '<!doctype html><html><body style="margin:30px;font-family:Segoe UI"><h3>صفحة تجربة فيديو</h3><video id="v" width="480" height="270" controls src="' + vurl + '" style="background:#222"></video></body></html>' }));
    await vp.goto('http://127.0.0.1:8125/video-test.html');
    await vp.hover('#v');
    await sleep(1200);
    const shown = await vp.locator('#munazzil-video-btn').isVisible();
    log('video button visible on hover: ' + shown);
    await vp.screenshot({ path: path.join(CAP, 'video-button.png') });
    if (!shown) throw new Error('video button not shown');
    await vp.click('#munazzil-video-btn');
    await sleep(2500);
    const bt = (await vp.textContent('#munazzil-video-btn')) || '';
    log('video button after click: ' + bt.trim());
    await vp.screenshot({ path: path.join(CAP, 'video-button-sent.png') });
    if (!/\u2713/.test(bt)) throw new Error('video send failed');
    // no button on a blob video (streaming style player)
    const bp = await ctx.newPage();
    await bp.route('http://127.0.0.1:8125/blob-test.html', (r) => r.fulfill({ contentType: 'text/html; charset=utf-8', body: '<!doctype html><html><body style="margin:30px"><video id="v" width="480" height="270" controls></video><script>document.getElementById("v").src=URL.createObjectURL(new Blob([new Uint8Array(100)],{type:"video/mp4"}))</script></body></html>' }));
    await bp.goto('http://127.0.0.1:8125/blob-test.html');
    await bp.hover('#v'); await sleep(1000);
    const blobShown = await bp.locator('#munazzil-video-btn').count();
    log('video button on a blob/streaming video: ' + (blobShown ? 'SHOWN (bad)' : 'not shown (correct)'));
    if (blobShown) throw new Error('button on blob video');
    log('RESULT: PASS');
  } catch (e) {
    log('RESULT: FAIL ' + e.message);
    process.exitCode = 1;
  } finally { await ctx.close(); }
})();
