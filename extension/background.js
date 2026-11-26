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

// Optional interception: when enabled in the popup, browser downloads are
// forwarded to Munazzil and the browser's own download is cancelled.
// Default is OFF; the user turns it on explicitly.
chrome.downloads.onCreated.addListener(async (item) => {
  const c = await cfg();
  if (!c.intercept || !c.token) return;
  if (item.url.startsWith("blob:")) return; // app cannot fetch blob URLs
  const res = await sendToMunazzil(item.url, item.referrer, true);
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
