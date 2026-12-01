// Firefox: temporary add-on (Firefox build of the manifest), real OS right-click on a link,
// then the native menu entry is found with UI Automation and clicked with a real mouse event.
const { Builder } = require('selenium-webdriver');
const firefox = require('selenium-webdriver/firefox');
const path = require('path'), fs = require('fs'), cp = require('child_process');
const TOKEN = process.env.MNZ_TOKEN, PORT = process.env.MNZ_PORT || '17654';
const EXTDIR = path.resolve(process.env.MNZ_EXT_FF), CAP = path.resolve(process.env.MNZ_CAP);
const FILE_URL = process.env.MNZ_FILE_URL;
const UUID = '11111111-2222-4333-8444-555555555555';
const GID = 'munazzil@sudannet.example';
const out = []; const log = (m) => { out.push(m); console.log(m); };
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const ps = (...a) => cp.spawnSync('powershell', ['-NoProfile', '-File', path.resolve('.github/scripts/winmouse.ps1'), ...a], { encoding: 'utf8', timeout: 90000 });
(async () => {
  const opts = new firefox.Options();
  opts.setPreference('extensions.webextensions.uuids', JSON.stringify({ [GID]: UUID }));
  opts.setPreference('xpinstall.signatures.required', false);
  const driver = await new Builder().forBrowser('firefox').setFirefoxOptions(opts).build();
  let ok = false;
  try {
    await driver.manage().window().setRect({ x: 40, y: 40, width: 900, height: 640 });
    await driver.installAddon(EXTDIR, true);
    log('ok: temporary add-on installed');
    await sleep(2500);
    await driver.get(`moz-extension://${UUID}/options.html`);
    await driver.executeScript(`document.querySelector('#token').value=arguments[0];document.querySelector('#port').value=arguments[1];document.querySelector('#save').click();`, TOKEN, PORT);
    let msg = '';
    for (let i = 0; i < 40; i++) { msg = await driver.executeScript(`return document.querySelector('#msg').textContent`); if (/\u2713/.test(msg)) break; await sleep(250); }
    if (!/\u2713/.test(msg)) throw new Error('pairing did not show success: ' + msg);
    log('ok: extension paired with the app');
    const html = `<html><body style="margin:0;font:28px sans-serif"><p style="margin:60px">Test page</p><p style="margin:60px"><a id="L" href="${FILE_URL}">ctxmenu test link</a></p></body></html>`;
    await driver.get('data:text/html;charset=utf-8,' + encodeURIComponent(html));
    await driver.executeScript(`window.__ctx=[];document.addEventListener('contextmenu',function(e){var a=e.target.closest&&e.target.closest('a');window.__ctx.push(a?a.href:'other');},true);`);
    const g = await driver.executeScript(`var r=document.getElementById('L').getBoundingClientRect();return {x:r.left+r.width/2,y:r.top+r.height/2,sx:window.screenX,sy:window.screenY,ow:outerWidth,oh:outerHeight,iw:innerWidth,ih:innerHeight,dpr:devicePixelRatio};`);
    log('geometry ' + JSON.stringify(g));
    const border = (g.ow - g.iw) / 2;
    let seen = [];
    for (const dy of [0, -8, 8, -16]) {
      const X = Math.round((g.sx + border + g.x) * g.dpr), Y = Math.round((g.sy + (g.oh - g.ih - border) + g.y + dy) * g.dpr);
      const r1 = ps('right', String(X), String(Y)); log(r1.stdout.trim() + r1.stderr.trim());
      await sleep(1200);
      seen = await driver.executeScript('return window.__ctx');
      if (seen.length) { g.X = X; g.Y = Y; break; }
    }
    log('contextmenu events seen by the page: ' + JSON.stringify(seen));
    if (!seen.length || seen[0] !== FILE_URL) throw new Error('real right-click did not land on the link');
    const r2 = ps('menuclick', 'Munazzil', path.join(CAP, 'ctx-menu-items-firefox.txt')); log(r2.stdout.trim() + r2.stderr.trim());
    if (r2.status !== 0) throw new Error('menu item not found or not clicked');
    await sleep(3000);
    ok = true; log('PASS-CTX');
  } catch (e) { log('FAIL: ' + e.message); }
  finally {
    fs.writeFileSync(path.join(CAP, 'ctx-test-firefox.txt'), out.join('\n') + '\n');
    try { await driver.quit(); } catch (e) {}
  }
  process.exit(ok ? 0 : 1);
})();
