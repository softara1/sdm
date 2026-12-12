// Private loopback browser review using the exact installer’s bundled extension.
// The one-time pairing code stays in the child environment and is never photographed.
import { spawn } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";

const args = process.argv.slice(2);
const opt = (name, def) => {
  const i = args.indexOf(`--${name}`);
  return i >= 0 ? args[i + 1] : def;
};
const base = opt("url");
const code = process.env.SDM_REVIEW_PAIR_CODE;
const download = opt("download");
const out = opt("out", "extension-remote-shots");
const langs = opt("langs", "en").split(",");
const extDir = path.resolve(opt("extension", "target/extension/chromium"));
const browser = [opt("browser"), "C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe", "/usr/bin/google-chrome"]
  .filter(Boolean)
  .find((p) => fs.existsSync(p));
if (!base || !code || !browser) throw new Error("--url, --code and a Chromium are needed");
fs.mkdirSync(out, { recursive: true });
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
let failed = 0;
const check = (ok, what) => {
  console.log(`${ok ? "ok  " : "FAIL"} ${what}`);
  if (!ok) failed++;
};

// One Chromium in `lang`: the DevTools protocol over a pipe, the extension loaded.
async function open(lang) {
  const profile = fs.mkdtempSync(path.join(os.tmpdir(), "mdm-ext-remote-"));
  // Downloads allowed (headless Chromium refuses them by default), into the profile.
  fs.mkdirSync(path.join(profile, "Default"), { recursive: true });
  fs.writeFileSync(
    path.join(profile, "Default", "Preferences"),
    JSON.stringify({ download: { default_directory: path.join(profile, "dl"), prompt_for_download: false, directory_upgrade: true } }),
  );
  const proc = spawn(
    browser,
    [
      "--headless=new",
      "--remote-debugging-pipe",
      "--enable-unsafe-extension-debugging",
      "--ignore-certificate-errors",
      `--lang=${lang}`,
      `--user-data-dir=${profile}`,
      "--no-first-run",
      "--no-default-browser-check",
      "about:blank",
    ],
    { stdio: ["ignore", "ignore", "ignore", "pipe", "pipe"], env: { ...process.env, LANGUAGE: lang } },
  );
  let next = 1;
  const waiting = new Map();
  let buf = "";
  proc.stdio[4].on("data", (d) => {
    buf += d.toString("utf8");
    let i;
    while ((i = buf.indexOf("\0")) >= 0) {
      const m = JSON.parse(buf.slice(0, i));
      buf = buf.slice(i + 1);
      const w = m.id && waiting.get(m.id);
      if (w) {
        waiting.delete(m.id);
        m.error ? w.reject(new Error(`${w.method}: browser command failed`)) : w.resolve(m.result);
      }
    }
  });
  const send = (method, params = {}, sessionId) => {
    const id = next++;
    proc.stdio[3].write(JSON.stringify({ id, method, params, ...(sessionId ? { sessionId } : {}) }) + "\0");
    return new Promise((resolve, reject) => waiting.set(id, { resolve, reject, method }));
  };
  const { id } = await send("Extensions.loadUnpacked", { path: extDir });
  const close = async () => {
    proc.kill();
    await new Promise((r) => (proc.exitCode !== null ? r() : proc.once("exit", r)));
    try {
      fs.rmSync(profile, { recursive: true, force: true, maxRetries: 10, retryDelay: 300 });
    } catch {
      // Left for the system's temporary files.
    }
  };
  // A tab and its session.
  const tab = async (url) => {
    const { targetId } = await send("Target.createTarget", { url });
    const { sessionId } = await send("Target.attachToTarget", { targetId, flatten: true });
    const page = (method, params) => send(method, params, sessionId);
    await page("Runtime.enable");
    const js = async (expression) => {
      const r = await page("Runtime.evaluate", { expression, awaitPromise: true, returnByValue: true });
      if (r.exceptionDetails) throw new Error(`browser evaluation failed`);
      return r.result.value;
    };
    return { page, js, targetId };
  };
  return { id, send, tab, close, profile };
}

async function until(js, expression, what, ms = 15000) {
  const end = Date.now() + ms;
  while (Date.now() < end) {
    if (await js(expression).catch(() => false)) return true;
    await sleep(250);
  }
  check(false, `waited for ${what}`);
  return false;
}

try {
  // Pairing and a caught download, in the first language.
  {
    const b = await open(langs[0]);
    const { js, page } = await b.tab(`chrome-extension://${b.id}/popup.html`);
    await page("Emulation.setDeviceMetricsOverride", { width: 360, height: 640, deviceScaleFactor: 1, mobile: false });
    await until(js, "!!document.getElementById('to-remote')", "the popup", 20000);
    await sleep(500);
    await js("document.getElementById('to-remote').click(); true");
    check(await js("!document.getElementById('remote-form').hidden"), "Another MDM shows the address and code boxes");
    await js(`document.getElementById('remote-url').value = ${JSON.stringify(base)}; document.getElementById('remote-code').value = ${JSON.stringify(code)}; true`);
    await js("document.getElementById('remote-pair').click(); true");
    const paired = await until(js, `document.getElementById('remote-form').hidden && (async () => Boolean((await chrome.storage.local.get('remote')).remote?.url === ${JSON.stringify(base)}))()`, "loopback remote pairing");
    if (!paired) throw new Error("No stored pairing for the loopback target");
    const remoteShown = await until(js, `document.getElementById('status-text').textContent.includes(${JSON.stringify(new URL(base).host)}) && document.getElementById('to-remote').checked`, "remote destination shown");
    if (remoteShown) {
      const { data } = await page("Page.captureScreenshot", { format: "png" });
      fs.writeFileSync(path.join(out, "browser-paired.png"), Buffer.from(data, "base64"));
    }
    if (download) {
      // A tab that downloads (not attached to: it ends as the download starts). The extension
      // hands it to the other MDM, whose list the caller checks.
      const u = new URL(download);
      const t = await b.tab(`${u.origin}/page?link=${encodeURIComponent(u.pathname)}`);
      await until(t.js, "document.readyState === 'complete' && !!document.getElementById('link')", "the lab's page");
      await t.page("Runtime.evaluate", { expression: "document.getElementById('link').click()", userGesture: true });
      await sleep(6000);
      const left = fs.existsSync(path.join(b.profile, "dl")) ? fs.readdirSync(path.join(b.profile, "dl")) : [];
      check(!left.some((f) => f.endsWith(path.basename(new URL(download).pathname))), "the browser didn't keep the file: the other MDM took it");
    }
    await b.close();
  }
} catch (e) {
  check(false, e.message);
}
console.log(failed ? `${failed} failed` : "all passed");
process.exit(failed ? 1 : 0);
