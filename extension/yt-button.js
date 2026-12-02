// Munazzil video-page badge: a "⬇ تحميل هذا الفيديو" button over the player
// on video pages (YouTube watch, Facebook video/watch). Pressing it opens an
// IDM-style panel: "تحميل الكل" first, then a numbered row per available
// format (type, resolution, bitrate) - the real list the page offers, asked
// from the app, which reads it with the bundled yt-dlp. Picking a row sends
// that exact format to the app, which resolves and queues it.
//
// This script only runs on the pages listed in manifest.json. It never
// touches the video stream itself and shows nothing on DRM players.
(() => {
  const BTN_ID = "munazzil-page-btn";
  const MENU_ID = "munazzil-page-menu";
  let btn = null, menu = null, busy = false, lang = "ar";

  const T = {
    ar: {
      btn: "⬇ تحميل هذا الفيديو",
      all: "تحميل الكل",
      scanning: "… جاري فحص الصيغ المتوفرة",
      file: "ملف",
      res: "الدقة",
      audio: "صوت فقط",
      needsMerge: "(تحتاج دمجا غير متوفر حاليا)",
      sending: "… جارٍ الإرسال",
      sent: "✓ أُضيف إلى منزّل",
      openApp: "✓ افتح نافذة منزّل الصغيرة",
      fail: "تعذر الإرسال",
      noApp: "شغّل برنامج منزّل ثم أعد المحاولة",
      toolMissing: "أداة الفيديو غير موجودة في مجلد bin",
      noToken: "افتح نافذة الإضافة واضغط سماح أولا",
      retry: "أعد المحاولة",
      none: "لا صيغ قابلة للتحميل في هذه الصفحة",
    },
    en: {
      btn: "⬇ Download this video",
      all: "Download all",
      scanning: "Scanning available formats…",
      file: "file",
      res: "",
      audio: "audio only",
      needsMerge: "(needs merge, unavailable yet)",
      sending: "Sending…",
      sent: "✓ Added to Munazzil",
      openApp: "✓ See the Munazzil window",
      fail: "Send failed",
      noApp: "Start the Munazzil app, then retry",
      toolMissing: "The video tool is missing from the bin folder",
      noToken: "Open the extension popup and press Allow first",
      retry: "Retry",
      none: "No downloadable formats on this page",
    },
  };
  const t = (k) => (T[lang] || T.ar)[k];

  function isWatchPage() {
    const h = location.hostname, p = location.pathname;
    if (/^www\.youtube\.com$|^m\.youtube\.com$/.test(h)) return p === "/watch";
    if (/(^|\.)facebook\.com$/.test(h)) return p.startsWith("/watch") || /\/videos?\//.test(p);
    return false;
  }

  function findPlayer() {
    // Anchor to the site's player container, not the <video> node: the
    // node's own box can be collapsed or transformed (YouTube's bot-check
    // player does this) while the container still frames the video area.
    for (const sel of ["#movie_player", "ytd-player", ".html5-video-player"]) {
      const el = document.querySelector(sel);
      if (!el) continue;
      const r = el.getBoundingClientRect();
      if (r.width >= 240 && r.height >= 135 && r.bottom > 0 && r.top < innerHeight && r.right > 0 && r.left < innerWidth) {
        return r;
      }
    }
    // Other sites (Facebook): the largest on-screen video.
    let best = null, bestArea = 0;
    for (const v of document.querySelectorAll("video")) {
      const r = v.getBoundingClientRect();
      if (r.width < 240 || r.height < 135) continue;
      if (r.bottom < 0 || r.top > innerHeight || r.right < 0 || r.left > innerWidth) continue;
      const a = r.width * r.height;
      if (a > bestArea) { best = r; bestArea = a; }
    }
    return best;
  }

  // The little X next to the button hides it for the current video, like
  // IDM's capture button. A new video shows it again.
  let xBtn = null, dismissedKey = "";
  function videoKey() { return location.pathname + location.search; }
  function ensureX() {
    if (xBtn) return xBtn;
    xBtn = document.createElement("button");
    xBtn.id = "munazzil-yt-close";
    xBtn.textContent = "\u00d7";
    xBtn.title = lang === "ar" ? "إخفاء الزر" : "Hide the button";
    xBtn.setAttribute("style", [
      "all:initial", "position:fixed", "z-index:2147483647", "display:none",
      "font:700 14px/18px 'Segoe UI',Tahoma,sans-serif", "color:#fff", "background:#444",
      "width:20px", "height:20px", "text-align:center", "border-radius:10px", "cursor:pointer",
      "box-shadow:0 2px 8px rgba(0,0,0,.45)",
    ].join(";"));
    xBtn.addEventListener("click", (e) => {
      e.preventDefault(); e.stopPropagation();
      dismissedKey = videoKey();
      xBtn.style.display = "none";
      if (btn) btn.style.display = "none";
      if (menu) menu.style.display = "none";
    }, true);
    (document.documentElement || document.body).appendChild(xBtn);
    return xBtn;
  }

  function ensureBtn() {
    if (btn) return btn;
    btn = document.createElement("button");
    btn.id = BTN_ID;
    btn.textContent = t("btn");
    btn.setAttribute("style", [
      "all:initial", "position:fixed", "z-index:2147483647", "display:none",
      "font:600 13px 'Segoe UI',Tahoma,sans-serif", "color:#fff", "background:#b03030",
      "padding:6px 11px", "border-radius:6px", "cursor:pointer",
      "box-shadow:0 2px 8px rgba(0,0,0,.45)", "direction:" + (lang === "ar" ? "rtl" : "ltr"),
    ].join(";"));
    btn.addEventListener("click", (e) => {
      e.preventDefault(); e.stopPropagation();
      if (busy) return;
      toggleMenu();
    }, true);
    (document.documentElement || document.body).appendChild(btn);
    return btn;
  }

  function rowStyle(extra) {
    return [
      "all:initial", "display:block", "width:100%", "box-sizing:border-box",
      "font:13px 'Segoe UI',Tahoma,sans-serif", "direction:" + (lang === "ar" ? "rtl" : "ltr"),
      "text-align:" + (lang === "ar" ? "right" : "left"),
      "padding:6px 10px", "cursor:pointer", "color:#111", "border-bottom:1px solid #eee",
      "white-space:nowrap", "overflow:hidden", "text-overflow:ellipsis",
    ].concat(extra || []).join(";");
  }

  function rowLabel(f, n, title) {
    const ext = (f.ext || "").toUpperCase();
    const br = f.tbr ? Math.round(f.tbr) + " kbps" : "";
    let main;
    if (lang === "ar") {
      main = f.audio
        ? `${n}. ${t("audio")} ${ext}، ${br}`
        : `${n}. ${t("file")} ${ext}، ${t("res")} ${f.height}p، ${br}`;
    } else {
      main = f.audio
        ? `${n}. ${ext} ${t("audio")}, ${br}`
        : `${n}. ${ext} ${t("file")}, ${f.height}p, ${br}`;
    }
    const short = (title || "").length > 40 ? title.slice(0, 40) + "…" : title;
    return { main, tail: short ? (lang === "ar" ? "، " : ", ") + short : "" };
  }

  function clearMenu() {
    while (menu.firstChild) menu.removeChild(menu.firstChild);
  }

  function addRow(el) { menu.appendChild(el); }

  function infoRow(text, color) {
    const d = document.createElement("div");
    d.textContent = text;
    d.setAttribute("style", rowStyle(["cursor:default", "color:" + (color || "#666"), "border-bottom:none"]));
    addRow(d);
    return d;
  }

  function renderFormats(rows, title) {
    clearMenu();
    const usable = rows.filter((f) => !f.merge);
    // "Download all" first, like the reference panel.
    if (usable.length > 0) {
      const all = document.createElement("button");
      all.textContent = "⬇ " + t("all") + " (" + usable.length + ")";
      all.setAttribute("style", rowStyle(["font-weight:700", "color:#0b3d91"]));
      all.addEventListener("mouseenter", () => { all.style.background = "#e8f0fb"; });
      all.addEventListener("mouseleave", () => { all.style.background = "transparent"; });
      all.addEventListener("click", (e) => { e.preventDefault(); e.stopPropagation(); pickAll(usable); }, true);
      addRow(all);
    }
    rows.forEach((f, i) => {
      const { main, tail } = rowLabel(f, i + 1, title);
      const it = document.createElement("button");
      const span = document.createElement("span");
      span.textContent = main;
      it.appendChild(span);
      if (tail && !f.merge) {
        const ts = document.createElement("span");
        ts.textContent = tail;
        ts.setAttribute("style", "color:#777;font-size:12px");
        it.appendChild(ts);
      }
      if (f.merge) {
        // Video-only track without sound: merging needs ffmpeg, which the
        // package does not bundle. Listed like the reference, but grey.
        const ms = document.createElement("span");
        ms.textContent = " " + t("needsMerge");
        ms.setAttribute("style", "color:#a33;font-size:11px");
        it.appendChild(ms);
        it.setAttribute("style", rowStyle(["cursor:default", "color:#999", "background:#f7f7f7"]));
        it.disabled = true;
      } else {
        it.setAttribute("style", rowStyle());
        it.addEventListener("mouseenter", () => { it.style.background = "#e8f0fb"; });
        it.addEventListener("mouseleave", () => { it.style.background = "transparent"; });
        it.addEventListener("click", (e) => { e.preventDefault(); e.stopPropagation(); pick(f); }, true);
      }
      it.setAttribute("data-fmt", f.id || "");
      addRow(it);
    });
  }

  function ensureMenu() {
    if (menu) return menu;
    menu = document.createElement("div");
    menu.id = MENU_ID;
    menu.setAttribute("style", [
      "all:initial", "position:fixed", "z-index:2147483647", "display:none",
      "background:#fff", "border:1px solid #b9b9b9", "border-radius:6px",
      "box-shadow:0 4px 16px rgba(0,0,0,.35)", "padding:4px 0",
      "font:13px 'Segoe UI',Tahoma,sans-serif", "direction:" + (lang === "ar" ? "rtl" : "ltr"),
      "min-width:300px", "max-width:440px", "max-height:60vh", "overflow-y:auto",
    ].join(";"));
    (document.documentElement || document.body).appendChild(menu);
    return menu;
  }

  function toggleMenu() {
    const m = ensureMenu();
    if (m.style.display === "block") { m.style.display = "none"; return; }
    const r = btn.getBoundingClientRect();
    m.style.top = (r.bottom + 4) + "px";
    if (lang === "ar") m.style.left = Math.max(4, r.right - 340) + "px";
    else m.style.left = Math.max(4, r.left) + "px";
    m.style.display = "block";
    loadFormats();
  }

  function loadFormats() {
    clearMenu();
    infoRow(t("scanning"));
    chrome.runtime.sendMessage({ type: "mnz-list-media", url: location.href }, (res) => {
      if (!menu || menu.style.display !== "block") return;
      if (res && res.ok) {
        if (res.lang && res.lang !== lang) {
          lang = res.lang;
          menu.style.direction = lang === "ar" ? "rtl" : "ltr";
          btn.style.direction = menu.style.direction;
          if (!busy) btn.textContent = t("btn");
        }
        if (!res.rows || res.rows.length === 0) {
          clearMenu(); infoRow(t("none")); return;
        }
        renderFormats(res.rows, res.title || "");
      } else {
        clearMenu();
        const err = res && res.error;
        infoRow(err === "no_app" ? t("noApp") : err === "tool_missing" ? t("toolMissing") : err === "no_token" ? t("noToken") : t("fail"), "#a33");
        const re = document.createElement("button");
        re.textContent = t("retry");
        re.setAttribute("style", rowStyle(["color:#0b3d91"]));
        re.addEventListener("click", (e) => { e.preventDefault(); e.stopPropagation(); loadFormats(); }, true);
        addRow(re);
      }
    });
  }

  function setBtn(text, color) {
    btn.textContent = text;
    btn.style.background = color;
  }

  function errText(err) {
    return err === "no_app" ? t("noApp")
      : err === "tool_missing" ? t("toolMissing")
      : err === "needs_merge" ? t("needsMerge")
      : err === "no_token" ? t("noToken")
      : t("fail");
  }

  function sendRow(f) {
    return new Promise((resolve) => {
      chrome.runtime.sendMessage(
        { type: "mnz-send-media", url: location.href, quality: "", format: String(f.id || ""), page: location.href },
        (res) => resolve(res && res.ok ? true : (res && res.error) || "send_failed")
      );
    });
  }

  function pick(f) {
    if (busy) return;
    busy = true;
    menu.style.display = "none";
    setBtn("… " + t("sending"), "#666");
    sendRow(f).then((ans) => {
      busy = false;
      if (ans === true) setBtn(t("openApp"), "#1f6f3f");
      else setBtn("✗ " + errText(ans), "#8a8a8a");
      setTimeout(() => setBtn(t("btn"), "#b03030"), 3500);
    });
  }

  // Download all: queue every downloadable row, one after another.
  async function pickAll(usable) {
    if (busy) return;
    busy = true;
    menu.style.display = "none";
    let ok = 0;
    for (let i = 0; i < usable.length; i++) {
      setBtn("… " + (i + 1) + "/" + usable.length, "#666");
      if ((await sendRow(usable[i])) === true) ok++;
    }
    busy = false;
    setBtn(ok === usable.length ? t("sent") + " (" + ok + ")" : "✗ " + ok + "/" + usable.length, ok ? "#1f6f3f" : "#8a8a8a");
    setTimeout(() => setBtn(t("btn"), "#b03030"), 4000);
  }

  document.addEventListener("click", (e) => {
    if (menu && menu.style.display === "block" && !menu.contains(e.target) && e.target !== btn) {
      menu.style.display = "none";
    }
  }, true);

  // YouTube and Facebook are single-page apps: re-check on a timer instead
  // of trusting load events.
  setInterval(() => {
    if (!isWatchPage()) {
      if (btn) btn.style.display = "none";
      if (xBtn) xBtn.style.display = "none";
      if (menu) menu.style.display = "none";
      return;
    }
    const r = findPlayer();
    if (!r) {
      if (btn) btn.style.display = "none";
      return;
    }
    if (dismissedKey === videoKey()) {
      if (btn) btn.style.display = "none";
      if (xBtn) xBtn.style.display = "none";
      return;
    }
    const b = ensureBtn();
    const x = ensureX();
    if (b.style.display === "none" && !busy) b.style.display = "block";
    x.style.display = b.style.display;
    b.style.top = Math.max(4, r.top + 10) + "px";
    const bw = b.offsetWidth || 150;
    b.style.left = Math.max(4, r.right - bw - 12 - 26) + "px";
    x.style.top = (Math.max(4, r.top + 10) + 4) + "px";
    x.style.left = (Math.max(4, r.right - 12 - 20)) + "px";
  }, 800);
})();
