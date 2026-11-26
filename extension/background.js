// Munazzil browser bridge — service worker.
// Sends links to the Munazzil app on this computer through its local API.
// No data leaves the machine: the only endpoint contacted is 127.0.0.1.
//
// © Sudan Net Team (فريق سودان نت). Independent code, no ads, no tracking.

const DEFAULT_PORT = 17654;

async function cfg() {
  const v = await chrome.storage.local.get(["mnzPort", "mnzToken", "mnzIntercept"]);
  return {
    port: v.mnzPort || DEFAULT_PORT,
    token: v.mnzToken || "",
    intercept: v.mnzIntercept === true,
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

function notify(title, message) {
  chrome.notifications.create({
    type: "basic",
    iconUrl: "icons/icon-48.png",
    title,
    message,
  });
}

chrome.runtime.onInstalled.addListener(() => {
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
    notify("منزّل · Munazzil", "أُضيف الرابط إلى قائمة الانتظار · Added to the queue");
  } else {
    notify(
      "منزّل · Munazzil",
      res.error === "no_token"
        ? "اضبط رمز الاتصال في خيارات الإضافة · Set the token in the extension options"
        : "تعذر الوصول للبرنامج؛ تأكد أنه يعمل وأن تكامل المتصفح مفعّل"
    );
  }
});

// Optional interception: when enabled in the popup, a browser download is
// handed to Munazzil only when the app can really fetch the same file.
// Safety rule: the browser's own download is cancelled only after the app
// confirmed it can read the URL and the answer looks like the same file.
// In every doubtful case the browser keeps its download.
//  - app not running / refused / token wrong        -> browser keeps it
//  - the app sees an HTML page but the browser has a file (login/cookie
//    pages)                                          -> browser keeps it
//  - sizes known on both sides and different          -> browser keeps it
// Limit: the app has no browser cookies or login, so downloads that need
// them stay with the browser.
async function probeApp(url) {
  const c = await cfg();
  if (!c.token) return { ok: false };
  try {
    const r = await fetch(`${base(c.port)}/api/probe`, {
      method: "POST",
      headers: { "Content-Type": "application/json", Authorization: `Bearer ${c.token}` },
      body: JSON.stringify({ url }),
    });
    if (!r.ok) return { ok: false, status: r.status };
    const j = await r.json();
    return { ok: j.ok === true, size: typeof j.size === "number" ? j.size : -1, type: j.content_type || "" };
  } catch (_) {
    return { ok: false };
  }
}

function looksLikeHtmlName(url) {
  try {
    return /\.(html?|xhtml)$/i.test(new URL(url).pathname);
  } catch (_) {
    return false;
  }
}

// decide returns "" when it is safe to take over, else a reason to keep
// the browser's download.
function decide(item, pr) {
  if (!pr.ok) return "app_unavailable";
  const browserType = (item.mime || "").toLowerCase().split(";")[0].trim();
  const browserSize = item.totalBytes > 0 ? item.totalBytes : item.fileSize > 0 ? item.fileSize : -1;
  const appHtml = pr.type === "text/html" || pr.type === "application/xhtml+xml";
  if (appHtml && browserType !== "text/html" && !looksLikeHtmlName(item.url)) return "app_got_html";
  if (browserType === "text/html") return "html_page";
  if (browserSize > 0 && pr.size > 0 && browserSize !== pr.size) return "size_mismatch";
  return "";
}

chrome.downloads.onCreated.addListener(async (item) => {
  const c = await cfg();
  if (!c.intercept || !c.token) return;
  if (!/^https?:/i.test(item.url)) return; // blob:, data:, file: stay with the browser
  const pr = await probeApp(item.url);
  const why = decide(item, pr);
  // Last decision (no URL, no token) so tests and support can see why.
  chrome.storage.local.set({ mnzLast: { why: why || "take_over", probeOk: pr.ok, probeSize: pr.size, probeType: pr.type, browserSize: item.totalBytes, browserMime: item.mime } });
  if (why) {
    if (why !== "app_unavailable") {
      notify("منزّل · Munazzil", "بقي التنزيل في المتصفح لأن البرنامج لا يستطيع جلب الملف نفسه (قد يحتاج تسجيل دخول) · Left in the browser: Munazzil cannot fetch this file itself (it may need a login)");
    }
    return;
  }
  const res = await sendToMunazzil(item.url, item.referrer, true);
  chrome.storage.local.set({ mnzLastAdd: { ok: res.ok, status: res.status } });
  if (res.ok) {
    try {
      await chrome.downloads.cancel(item.id);
      await chrome.downloads.erase({ id: item.id });
      notify("منزّل · Munazzil", "نُقل التنزيل إلى منزّل · Download moved to Munazzil");
    } catch (_) {}
  }
});

// popup asks for live status
chrome.runtime.onMessage.addListener((msg, _sender, sendResponse) => {
  if (msg && msg.type === "mnz-status") {
    ping().then((ok) => sendResponse({ connected: ok }));
    return true; // async response
  }
  return false;
});
