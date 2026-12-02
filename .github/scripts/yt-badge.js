// YouTube badge end-to-end: real Chromium + the unpacked extension pair by
// themselves (the workflow clicks Allow in the app), then a real YouTube
// watch page must show the Munazzil badge, its format panel, and picking
// the 360p row must queue the resolved file in the app. The app's resolver runs a
// stub yt-dlp (MNZ_YTDLP) whose JSON points at the local test server, so
// the run does not depend on YouTube's network answers, only on its page.
const { chromium } = require('playwright');
const path = require('path'), fs = require('fs');
const EXT = path.resolve(process.env.MNZ_EXT), CAP = path.resolve(process.env.MNZ_CAP);
const WATCH = process.env.MNZ_WATCH_URL || 'https://www.youtube.com/watch?v=jNQXAC9IVRw';
const out = [];
const log = (m) => { out.push(m); console.log(m); fs.writeFileSync(path.join(CAP, 'yt-badge-log.txt'), out.join('\n')); };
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
    const pop = await ctx.newPage();
    await pop.goto(`chrome-extension://${id}/popup.html`);
    await sleep(2500);
    // wait for the Allow click done by the workflow (up to 90s)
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

    const pg = await ctx.newPage();
    await pg.goto(WATCH, { waitUntil: 'domcontentloaded', timeout: 90000 });
    log('watch page title: ' + await pg.title());
    log('watch page url: ' + pg.url());
    let shown = false;
    for (let i = 0; i < 40 && !shown; i++) {
      await sleep(1000);
      shown = await pg.locator('#munazzil-page-btn').isVisible().catch(() => false);
    }
    log('badge visible on the watch page: ' + shown);
    const geom = await pg.evaluate(() => {
      const box = (el) => { if (!el) return null; const r = el.getBoundingClientRect(); return [r.left, r.top, r.width, r.height].map(Math.round).join(','); };
      return {
        badge: box(document.getElementById('munazzil-page-btn')),
        moviePlayer: box(document.querySelector('#movie_player')),
        ytdPlayer: box(document.querySelector('ytd-player')),
        videos: [...document.querySelectorAll('video')].slice(0, 5).map(box),
      };
    }).catch((e) => String(e));
    log('geometry: ' + JSON.stringify(geom));
    await pg.screenshot({ path: path.join(CAP, 'yt-1-badge.png') });
    if (!shown) throw new Error('badge not shown');

    await pg.click('#munazzil-page-btn');
    let rows = 0;
    for (let i = 0; i < 30 && rows === 0; i++) {
      await sleep(1000);
      rows = await pg.locator('#munazzil-page-menu button[data-fmt]').count();
    }
    const menuShown = rows > 0 && await pg.locator('#munazzil-page-menu').isVisible();
    const menuText = ((await pg.textContent('#munazzil-page-menu')) || '').replace(/\s+/g, ' ').trim();
    log('panel visible: ' + menuShown + ' rows=' + rows + ' | ' + menuText);
    await pg.screenshot({ path: path.join(CAP, 'yt-2-menu.png') });
    if (!menuShown) throw new Error('panel not shown');

    await pg.click('#munazzil-page-menu button[data-fmt="18"]');
    let sent = '';
    for (let i = 0; i < 30; i++) {
      await sleep(1000);
      sent = ((await pg.textContent('#munazzil-page-btn')) || '').trim();
      if (/✓|✗/.test(sent)) break;
    }
    log('badge after picking the 360p row: ' + sent);
    await pg.screenshot({ path: path.join(CAP, 'yt-3-sent.png') });
    if (!/✓/.test(sent)) throw new Error('media send failed: ' + sent);

    // single-page-app navigation away from the watch page hides the badge
    await pg.goto('https://www.youtube.com/', { waitUntil: 'domcontentloaded', timeout: 60000 });
    await sleep(3000);
    const gone = !(await pg.locator('#munazzil-page-btn').isVisible().catch(() => false));
    log('badge hidden off the watch page: ' + gone);
    if (!gone) throw new Error('badge still shown off watch page');

    log('RESULT: PASS');
  } catch (e) {
    log('RESULT: FAIL ' + e.message);
    process.exitCode = 1;
  } finally { await ctx.close(); }
})();
