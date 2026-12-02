// Video-panel end-to-end (wf22): the badge's IDM-style format panel.
// Phase "ar": pair, open the watch page, open the panel, assert the rows
// (Download all first, numbered rows, the 1080p merge row greyed), pick
// 720p, then Download all; the workflow asserts queue.json afterwards.
// Phase "en": the app was switched to English; the panel must answer in
// English. The app's resolver runs the yt-dlp stub (MNZ_YTDLP).
const { chromium } = require('playwright');
const path = require('path'), fs = require('fs');
const EXT = path.resolve(process.env.MNZ_EXT), CAP = path.resolve(process.env.MNZ_CAP);
const PHASE = process.env.MNZ_PHASE || 'ar';
const WATCH = process.env.MNZ_WATCH_URL || 'https://www.youtube.com/watch?v=jNQXAC9IVRw';
const out = [];
const log = (m) => { out.push(m); console.log(m); fs.writeFileSync(path.join(CAP, 'yt-panel-' + PHASE + '-log.txt'), out.join('\n')); };
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
(async () => {
  const profile = path.join(process.env.RUNNER_TEMP || require('os').tmpdir(), 'chrome-panel-profile'); fs.mkdirSync(profile, { recursive: true });
  const ctx = await chromium.launchPersistentContext(profile, {
    channel: 'chromium', ignoreDefaultArgs: ['--disable-extensions'], timeout: 60000,
    args: [`--disable-extensions-except=${EXT}`, `--load-extension=${EXT}`],
  });
  try {
    let sw = ctx.serviceWorkers()[0];
    if (!sw) sw = await ctx.waitForEvent('serviceworker', { timeout: 60000 });
    const id = new URL(sw.url()).host;
    log('extension loaded: ' + id);
    if (PHASE === 'ar') {
      const pop = await ctx.newPage();
      await pop.goto(`chrome-extension://${id}/popup.html`);
      await sleep(2500);
      let ok = false;
      for (let i = 0; i < 45 && !ok; i++) {
        await sleep(2000);
        if (i === 25) { await pop.reload(); await sleep(1500); }
        const t = ((await pop.textContent('#status')) || '').trim();
        if (/متصل بالبرنامج/.test(t)) ok = true;
      }
      log('popup connected: ' + ok);
      if (!ok) throw new Error('not connected');
      await pop.close();
    }
    const pg = await ctx.newPage();
    await pg.goto(WATCH, { waitUntil: 'domcontentloaded', timeout: 90000 });
    log('watch page title: ' + await pg.title());
    let shown = false;
    for (let i = 0; i < 40 && !shown; i++) {
      await sleep(1000);
      shown = await pg.locator('#munazzil-page-btn').isVisible().catch(() => false);
    }
    if (!shown) throw new Error('badge not shown');
    log('badge text: ' + ((await pg.textContent('#munazzil-page-btn')) || '').trim());

    await pg.click('#munazzil-page-btn');
    // wait for the real rows (the scanning row has no data-fmt)
    let rows = 0;
    for (let i = 0; i < 30 && rows === 0; i++) {
      await sleep(1000);
      rows = await pg.locator('#munazzil-page-menu button[data-fmt]').count();
    }
    log('format rows: ' + rows);
    const menuText = ((await pg.textContent('#munazzil-page-menu')) || '').replace(/\s+/g, ' ').trim();
    log('panel text: ' + menuText);
    await pg.screenshot({ path: path.join(CAP, PHASE === 'ar' ? 'panel-1-ar.png' : 'panel-5-en.png') });
    if (rows !== 5) throw new Error('expected 5 format rows, got ' + rows);

    if (PHASE === 'ar') {
      if (!/تحميل الكل \(4\)/.test(menuText)) throw new Error('no download-all row: ' + menuText);
      if (!/ملف MP4، الدقة 720p، 2015 kbps/.test(menuText)) throw new Error('720p row missing: ' + menuText);
      if (!/تحتاج دمجا/.test(menuText)) throw new Error('merge note missing: ' + menuText);
      if (!/صوت فقط M4A، 128 kbps/.test(menuText)) throw new Error('audio row missing: ' + menuText);
      const disabled = await pg.locator('#munazzil-page-menu button[data-fmt="137"]').isDisabled();
      log('1080p merge row disabled: ' + disabled);
      if (!disabled) throw new Error('merge row must be disabled');

      // pick one row (720p)
      await pg.click('#munazzil-page-menu button[data-fmt="22"]');
      let sent = '';
      for (let i = 0; i < 20; i++) {
        await sleep(1000);
        sent = ((await pg.textContent('#munazzil-page-btn')) || '').trim();
        if (/✓|✗/.test(sent)) break;
      }
      log('badge after picking 720p: ' + sent);
      if (!/✓/.test(sent)) throw new Error('row send failed: ' + sent);
      await pg.screenshot({ path: path.join(CAP, 'panel-2-ar-picked.png') });

      // reopen and Download all
      await sleep(4000);
      await pg.click('#munazzil-page-btn');
      for (let i = 0; i < 30; i++) {
        await sleep(1000);
        if (await pg.locator('#munazzil-page-menu button[data-fmt]').count() === 5) break;
      }
      await pg.screenshot({ path: path.join(CAP, 'panel-3-ar-reopen.png') });
      await pg.click('#munazzil-page-menu button:first-child');
      let all = '';
      for (let i = 0; i < 40; i++) {
        await sleep(1000);
        all = ((await pg.textContent('#munazzil-page-btn')) || '').trim();
        if (/✓|✗/.test(all)) break;
      }
      log('badge after download all: ' + all);
      await pg.screenshot({ path: path.join(CAP, 'panel-4-ar-all.png') });
      if (!/✓/.test(all)) throw new Error('download all failed: ' + all);
      // the "?" opens the info dialog; it drags, double click restores, X closes
      await pg.click('#munazzil-yt-help');
      await sleep(600);
      const box0 = await pg.locator('#munazzil-yt-info').boundingBox();
      if (!box0) throw new Error('info dialog did not open');
      await pg.screenshot({ path: path.join(CAP, 'panel-7-ar-info.png') });
      const tb = await pg.locator('#munazzil-yt-info-title').boundingBox();
      await pg.mouse.move(tb.x + 80, tb.y + 10);
      await pg.mouse.down();
      await pg.mouse.move(tb.x + 80 - 200, tb.y + 10 + 120, { steps: 8 });
      await pg.mouse.up();
      await sleep(400);
      const box1 = await pg.locator('#munazzil-yt-info').boundingBox();
      log('info dialog moved by: ' + Math.round(box1.x - box0.x) + ',' + Math.round(box1.y - box0.y));
      if (Math.abs((box1.x - box0.x) + 200) > 6 || Math.abs((box1.y - box0.y) - 120) > 6) throw new Error('info dialog did not follow the mouse');
      await pg.screenshot({ path: path.join(CAP, 'panel-8-ar-info-dragged.png') });
      const tb1 = await pg.locator('#munazzil-yt-info-title').boundingBox();
      await pg.mouse.dblclick(tb1.x + 80, tb1.y + 10);
      await sleep(400);
      const box2 = await pg.locator('#munazzil-yt-info').boundingBox();
      log('info dialog after double click: ' + Math.round(box2.x - box0.x) + ',' + Math.round(box2.y - box0.y));
      if (Math.abs(box2.x - box0.x) > 4 || Math.abs(box2.y - box0.y) > 4) throw new Error('double click did not restore position');
      await pg.click('#munazzil-yt-info-title button');
      await sleep(400);
      if (await pg.locator('#munazzil-yt-info').count() !== 0) throw new Error('info dialog X did not close it');
      // drag the capture button itself
      const bb = await pg.locator('#munazzil-page-btn').boundingBox();
      await pg.mouse.move(bb.x + 20, bb.y + 8);
      await pg.mouse.down();
      await pg.mouse.move(bb.x + 20 - 160, bb.y + 8 + 90, { steps: 8 });
      await pg.mouse.up();
      await sleep(1200);
      const bb2 = await pg.locator('#munazzil-page-btn').boundingBox();
      log('capture button moved by: ' + Math.round(bb2.x - bb.x) + ',' + Math.round(bb2.y - bb.y));
      if (Math.abs((bb2.x - bb.x) + 160) > 8 || Math.abs((bb2.y - bb.y) - 90) > 8) throw new Error('capture button did not drag');
      await pg.screenshot({ path: path.join(CAP, 'panel-9-ar-button-dragged.png') });
      await pg.mouse.dblclick(bb2.x + 20, bb2.y + 8);
      await sleep(1200);
      await pg.keyboard.press('Escape');
      // the X dismisses the capture button for this video
      await sleep(1500);
      await pg.screenshot({ path: path.join(CAP, 'panel-5-ar-with-x.png') });
      await pg.click('#munazzil-yt-close');
      await sleep(1200);
      const vis = await pg.evaluate(() => { const b = document.getElementById('munazzil-page-btn'); const x = document.getElementById('munazzil-yt-close'); return [b && getComputedStyle(b).display, x && getComputedStyle(x).display]; });
      log('after X: button=' + vis[0] + ' x=' + vis[1]);
      if (vis[0] !== 'none' || vis[1] !== 'none') throw new Error('X did not hide the button');
      await pg.screenshot({ path: path.join(CAP, 'panel-6-ar-dismissed.png') });
    } else {
      if (!/Download all \(4\)/.test(menuText)) throw new Error('no english download-all: ' + menuText);
      if (!/MP4 file, 720p, 2015 kbps/.test(menuText)) throw new Error('english 720p row missing: ' + menuText);
      if (!/needs merge/.test(menuText)) throw new Error('english merge note missing: ' + menuText);
      if (!/M4A audio only, 128 kbps/.test(menuText)) throw new Error('english audio row missing: ' + menuText);
      const btnText = ((await pg.textContent('#munazzil-page-btn')) || '').trim();
      log('english badge text: ' + btnText);
      if (!/Me at the zoo/.test(btnText)) throw new Error('badge not in English: ' + btnText);
    }
    log('RESULT: PASS');
  } catch (e) {
    log('RESULT: FAIL ' + e.message);
    process.exitCode = 1;
  } finally { await ctx.close(); }
})();
