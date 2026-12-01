// Real right-click on a link in a HEADED browser with the extension loaded.
// The right-click and the menu-item click are OS-level mouse events (winmouse.ps1).
const { chromium } = require('playwright');
const path = require('path'), fs = require('fs'), cp = require('child_process');
const TOKEN = process.env.MNZ_TOKEN, PORT = process.env.MNZ_PORT || '17654';
const EXT = path.resolve(process.env.MNZ_EXT), CAP = path.resolve(process.env.MNZ_CAP);
const CHANNEL = process.env.MNZ_CHANNEL || 'chromium', TAG = process.env.MNZ_TAG || 'chromium';
const FILE_URL = process.env.MNZ_FILE_URL;
const out = []; const log = (m) => { out.push(m); console.log(m); };
const ps = (...args) => cp.spawnSync('powershell', ['-NoProfile', '-File', path.resolve('.github/scripts/winmouse.ps1'), ...args], { encoding: 'utf8', timeout: 90000 });
(async () => {
  const profile = fs.mkdtempSync(path.join(process.env.RUNNER_TEMP || require('os').tmpdir(), 'chrome-'));
  const ctx = await chromium.launchPersistentContext(profile, { channel: CHANNEL, headless: false, viewport: null,
    ignoreDefaultArgs: ['--disable-extensions'], timeout: 60000,
    args: [`--disable-extensions-except=${EXT}`, `--load-extension=${EXT}`, '--force-renderer-accessibility', '--window-position=40,40', '--window-size=900,640'] });
  let ok = false;
  try {
    let sw = ctx.serviceWorkers()[0]; if (!sw) sw = await ctx.waitForEvent('serviceworker', { timeout: 60000 });
    const id = new URL(sw.url()).host;
    const opts = await ctx.newPage();
    await opts.goto(`chrome-extension://${id}/options.html`);
    await opts.fill('#token', TOKEN); await opts.fill('#port', PORT); await opts.click('#save');
    { const end = Date.now() + 15000; let okp = false; while (Date.now() < end) { const t = (await opts.textContent('#msg')) || ''; if (/\u2713/.test(t)) { okp = true; break; } await new Promise((r) => setTimeout(r, 250)); } if (!okp) throw new Error('pairing did not show success'); }
    log('ok: extension paired with the app'); await opts.close();
    // wait until the context menu entries exist
    await new Promise((r) => setTimeout(r, 2000));
    const page = await ctx.newPage();
    await page.route('http://mnz-test.local/**', (r) => r.fulfill({ contentType: 'text/html', body: `<html><body style="margin:0;font:28px sans-serif"><p style="margin:60px">Test page</p><p style="margin:60px"><a id="L" href="${FILE_URL}">ctxmenu test link</a></p></body></html>` }));
    await page.goto('http://mnz-test.local/');
    await page.bringToFront();
    await page.evaluate(() => { window.__ctx = []; document.addEventListener('contextmenu', (e) => { const a = e.target.closest && e.target.closest('a'); window.__ctx.push(a ? a.href : 'other'); }, true); });
    const g = await page.evaluate(() => { const r = document.getElementById('L').getBoundingClientRect(); return { x: r.left + r.width / 2, y: r.top + r.height / 2, sx: window.screenX, sy: window.screenY, ow: outerWidth, oh: outerHeight, iw: innerWidth, ih: innerHeight, dpr: devicePixelRatio }; });
    log('geometry ' + JSON.stringify(g));
    const border = (g.ow - g.iw) / 2;
    const X = Math.round((g.sx + border + g.x) * g.dpr), Y = Math.round((g.sy + (g.oh - g.ih - border) + g.y) * g.dpr);
    await new Promise((r) => setTimeout(r, 800));
    const r1 = ps('right', String(X), String(Y)); log(r1.stdout.trim() + r1.stderr.trim());
    await new Promise((r) => setTimeout(r, 1200));
    const seen = await page.evaluate(() => window.__ctx);
    log('contextmenu events seen by the page: ' + JSON.stringify(seen));
    if (!seen.length || seen[0] !== FILE_URL) throw new Error('real right-click did not land on the link');
    const r2 = ps('menuclick', 'Munazzil', path.join(CAP, `ctx-menu-items-${TAG}.txt`)); log(r2.stdout.trim() + r2.stderr.trim());
    if (r2.status !== 0) throw new Error('menu item not found or not clicked: ' + r2.stdout);
    await new Promise((r) => setTimeout(r, 3000));
    ok = true; log('PASS-CTX');
  } catch (e) { log('FAIL: ' + e.message); }
  finally {
    fs.writeFileSync(path.join(CAP, `ctx-test-${TAG}.txt`), out.join('\n') + '\n');
    try { await Promise.race([ctx.close(), new Promise((r) => setTimeout(r, 15000))]); } catch (e) {}
  }
  process.exit(ok ? 0 : 1);
})();
