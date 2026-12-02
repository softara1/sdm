// Munazzil browser bridge — service worker.
// Sends links to the Munazzil app on this computer through its local API.
// No data leaves the machine: the only endpoint contacted is 127.0.0.1.
//
// © Sudan Net Team (فريق سودان نت). Independent code, no ads, no tracking.

const DEFAULT_PORT = 17654;

async function cfg() {
  const v = await chrome.storage.local.get(["mnzPort", "mnzToken"]);
  return {
    port: v.mnzPort || DEFAULT_PORT,
    token: v.mnzToken || "",
  };
}

function base(port) {
  return `http://127.0.0.1:${port}`;
}

// ping resolves true when the app answers with the right token.
async function ping() {
  const c = await cfg();
  if (!c.token) return false;
  try {
    const r = await fetch(`${base(c.port)}/api/ping`, {
      headers: { Authorization: `Bearer ${c.token}` },
    });
    return r.ok;
  } catch (_) {
    return false;
  }
}

// Auto pairing: ask the app on this computer for the token. The app shows an
// Allow button; nothing is handed out before the user clicks it.
let pairing = null;
async function tryPair() {
  if (pairing) return pairing;
  pairing = (async () => {
    const c = await cfg();
    const st = await chrome.storage.local.get(["mnzPairId"]);
    let id = st.mnzPairId || "";
    try {
      if (id) {
        const r = await fetch(`${base(c.port)}/api/pair?id=${encodeURIComponent(id)}`);
        if (r.status === 404) id = "";
      }
      if (!id) {
        const r = await fetch(`${base(c.port)}/api/pair`, { method: "POST" });
        if (!r.ok) return "no_app";
        id = (await r.json()).id;
        await chrome.storage.local.set({ mnzPairId: id });
      }
      const end = Date.now() + 20000;
      for (;;) {
        const r = await fetch(`${base(c.port)}/api/pair?id=${encodeURIComponent(id)}`);
        if (r.status === 404) { await chrome.storage.local.remove("mnzPairId"); return "no_app"; }
        const j = await r.json();
        if (j.status === "approved" && j.token) {
          await chrome.storage.local.set({ mnzToken: j.token });
          await chrome.storage.local.remove("mnzPairId");
          return "connected";
        }
        if (j.status === "denied") { await chrome.storage.local.remove("mnzPairId"); return "denied"; }
        if (Date.now() > end) return "pending";
        await new Promise((res) => setTimeout(res, 1200));
      }
    } catch (_) {
      return "no_app";
    }
  })();
  try { return await pairing; } finally { pairing = null; }
}

function fileNameOf(url) {
  try {
    const p = new URL(url).pathname.split("/").filter(Boolean);
    const last = p.length ? p[p.length - 1] : "";
    return decodeURIComponent(last).slice(0, 200);
  } catch (_) {
    return "";
  }
}

async function sendToMunazzil(url, pageUrl, start) {
  const c = await cfg();
  if (!c.token) return { ok: false, error: "no_token" };
  try {
    const r = await fetch(`${base(c.port)}/api/add`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${c.token}`,
      },
      body: JSON.stringify({ url, filename: fileNameOf(url), referrer: pageUrl || "", start: start === true }),
    });
    return { ok: r.ok, status: r.status };
  } catch (e) {
    return { ok: false, error: String(e) };
  }
}

async function listMediaFromMunazzil(url) {
  const c = await cfg();
  if (!c.token) return { ok: false, error: "no_token" };
  try {
    const r = await fetch(`${base(c.port)}/api/list-media`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${c.token}`,
      },
      body: JSON.stringify({ url }),
    });
    if (r.ok) {
      const j = await r.json();
      return { ok: true, lang: j.lang === "en" ? "en" : "ar", title: String(j.title || ""), rows: Array.isArray(j.rows) ? j.rows : [] };
    }
    let err = "status_" + r.status;
    try { err = (await r.json()).error || err; } catch (_) {}
    return { ok: false, error: err };
  } catch (e) {
    return { ok: false, error: "no_app" };
  }
}

async function sendMediaToMunazzil(url, quality, pageUrl, format) {
  const c = await cfg();
  if (!c.token) return { ok: false, error: "no_token" };
  try {
    const r = await fetch(`${base(c.port)}/api/add-media`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${c.token}`,
      },
      body: JSON.stringify({ url, quality, format: format || "", referrer: pageUrl || "" }),
    });
    if (r.ok) return { ok: true };
    let err = "status_" + r.status;
    try { err = (await r.json()).error || err; } catch (_) {}
    return { ok: false, error: err };
  } catch (e) {
    // fetch threw: nothing is listening on the bridge port, so the app is
    // not running (or its browser integration is off).
    return { ok: false, error: "no_app" };
  }
}

function notify(title, message) {
  chrome.notifications.create({
    type: "basic",
    iconUrl: "icons/icon-48.png",
    title,
    message,
  });
}

chrome.runtime.onStartup.addListener(() => { tryPair(); });
chrome.runtime.onInstalled.addListener(() => {
  tryPair();
  chrome.contextMenus.create({
    id: "mnz-link",
    title: "تحميل بواسطة منزّل · Download with Munazzil",
    contexts: ["link", "image", "video", "audio"],
  });
  chrome.contextMenus.create({
    id: "mnz-page",
    title: "حمّل هذه الصفحة كرابط في منزّل",
    contexts: ["page"],
  });
});

chrome.contextMenus.onClicked.addListener(async (info, tab) => {
  const url = info.linkUrl || info.srcUrl || (info.menuItemId === "mnz-page" ? info.pageUrl : "");
  if (!url) return;
  const res = await sendToMunazzil(url, tab ? tab.url : "");
  if (res.ok) {
    notify("منزّل · Munazzil", "فُتحت نافذة التحميل في منزّل · Download window opened");
  } else {
    notify(
      "منزّل · Munazzil",
      res.error === "no_token"
        ? "افتح نافذة الإضافة واضغط «سماح» في برنامج منزّل · Open the extension popup and press Allow in Munazzil"
        : "تعذر الوصول للبرنامج؛ تأكد أنه يعمل وأن تكامل المتصفح مفعّل"
    );
  }
});

// Design rule: this extension never touches the browser's own downloads.
// It has no "downloads" permission, so it cannot cancel, pause or erase one.
// Links reach Munazzil only when the user picks "Download with Munazzil" in
// the right-click menu. Automatic interception was removed because a link
// the app fetches without the browser's login/cookies can return a different
// file, and nothing here can prove the two files are the same.

// popup asks for live status
chrome.runtime.onMessage.addListener((msg, _sender, sendResponse) => {
  if (msg && msg.type === "mnz-status") {
    (async () => {
      if (await ping()) return sendResponse({ connected: true, state: "connected" });
      const c = await cfg();
      if (c.token) {
        // a saved token that the app no longer accepts: pair again
        const r = await fetch(`${base(c.port)}/api/ping`, { headers: { Authorization: `Bearer ${c.token}` } }).catch(() => null);
        if (r && r.status === 401) await chrome.storage.local.remove("mnzToken");
        else return sendResponse({ connected: false, state: "no_app" });
      }
      const state = await tryPair();
      sendResponse({ connected: state === "connected", state });
    })();
    return true; // async response
  }
  if (msg && msg.type === "mnz-send" && typeof msg.url === "string" && /^https?:\/\//i.test(msg.url)) {
    sendToMunazzil(msg.url, msg.page || "", false).then(sendResponse);
    return true;
  }
  if (msg && msg.type === "mnz-send-media" && typeof msg.url === "string" && /^https?:\/\//i.test(msg.url)) {
    sendMediaToMunazzil(msg.url, String(msg.quality || "best"), msg.page || "", typeof msg.format === "string" ? msg.format : "").then(sendResponse);
    return true;
  }
  if (msg && msg.type === "mnz-list-media" && typeof msg.url === "string" && /^https?:\/\//i.test(msg.url)) {
    listMediaFromMunazzil(msg.url).then(sendResponse);
    return true;
  }
  return false;
});
