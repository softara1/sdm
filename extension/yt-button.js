// Munazzil video-page badge: a small "⬇ منزّل" button over the player on
// video pages (YouTube watch, Facebook video/watch). Pressing it opens a
// tiny quality menu; the chosen address goes to the Munazzil app, which
// resolves the real file with the bundled yt-dlp and queues it.
//
// This script only runs on the pages listed in manifest.json. It never
// touches the video stream itself and shows nothing on DRM players.
(() => {
  const BTN_ID = "munazzil-page-btn";
  const MENU_ID = "munazzil-page-menu";
  let btn = null, menu = null, busy = false;

  const QUALITIES = [
    { q: "best", label: "أفضل جودة (حتى 720p)" },
    { q: "480", label: "جودة متوسطة 480p" },
    { q: "360", label: "جودة منخفضة 360p" },
    { q: "audio", label: "صوت فقط" },
  ];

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

  function ensureBtn() {
    if (btn) return btn;
    btn = document.createElement("button");
    btn.id = BTN_ID;
    btn.textContent = "⬇ منزّل";
    btn.setAttribute("style", [
      "all:initial", "position:fixed", "z-index:2147483647", "display:none",
      "font:600 13px 'Segoe UI',Tahoma,sans-serif", "color:#fff", "background:#b03030",
      "padding:6px 11px", "border-radius:6px", "cursor:pointer",
      "box-shadow:0 2px 8px rgba(0,0,0,.45)", "direction:rtl",
    ].join(";"));
    btn.addEventListener("click", (e) => {
      e.preventDefault(); e.stopPropagation();
      if (busy) return;
      toggleMenu();
    }, true);
    (document.documentElement || document.body).appendChild(btn);
    return btn;
  }

  function ensureMenu() {
    if (menu) return menu;
    menu = document.createElement("div");
    menu.id = MENU_ID;
    menu.setAttribute("style", [
      "all:initial", "position:fixed", "z-index:2147483647", "display:none",
      "background:#fff", "border:1px solid #ccc", "border-radius:8px",
      "box-shadow:0 4px 16px rgba(0,0,0,.35)", "padding:6px",
      "font:13px 'Segoe UI',Tahoma,sans-serif", "direction:rtl", "min-width:190px",
    ].join(";"));
    const note = document.createElement("div");
    note.textContent = "حمّل الفيديو بواسطة منزّل:";
    note.setAttribute("style", "padding:4px 8px;color:#555;font-size:12px");
    menu.appendChild(note);
    for (const { q, label } of QUALITIES) {
      const it = document.createElement("button");
      it.textContent = label;
      it.setAttribute("data-q", q);
      it.setAttribute("style", [
        "all:initial", "display:block", "width:100%", "box-sizing:border-box",
        "font:13px 'Segoe UI',Tahoma,sans-serif", "direction:rtl", "text-align:right",
        "padding:8px 10px", "border-radius:5px", "cursor:pointer", "color:#111",
      ].join(";"));
      it.addEventListener("mouseenter", () => { it.style.background = "#eee"; });
      it.addEventListener("mouseleave", () => { it.style.background = "transparent"; });
      it.addEventListener("click", (e) => {
        e.preventDefault(); e.stopPropagation();
        pick(q);
      }, true);
      menu.appendChild(it);
    }
    (document.documentElement || document.body).appendChild(menu);
    return menu;
  }

  function toggleMenu() {
    const m = ensureMenu();
    if (m.style.display === "block") { m.style.display = "none"; return; }
    const r = btn.getBoundingClientRect();
    m.style.top = (r.bottom + 6) + "px";
    m.style.left = Math.max(4, r.right - 200) + "px";
    m.style.display = "block";
  }

  function setBtn(text, color) {
    btn.textContent = text;
    btn.style.background = color;
  }

  function pick(q) {
    if (busy) return;
    busy = true;
    menu.style.display = "none";
    setBtn("… جارٍ الإرسال", "#666");
    chrome.runtime.sendMessage(
      { type: "mnz-send-media", url: location.href, quality: q, page: location.href },
      (res) => {
        busy = false;
        if (res && res.ok) {
          setBtn("✓ افتح نافذة منزّل الصغيرة", "#1f6f3f");
        } else {
          const err = res && res.error;
          const msg = err === "no_app" ? "شغّل برنامج منزّل ثم أعد المحاولة"
            : err === "tool_missing" ? "أداة الفيديو غير موجودة في مجلد bin"
            : err === "needs_merge" ? "هذه الجودة تحتاج دمجا غير متوفر"
            : err === "no_token" ? "افتح نافذة الإضافة واضغط سماح أولا"
            : err === "resolve_failed" ? "تعذر تحويل الفيديو؛ جرّب جودة أخرى أو لاحقا"
            : "تعذر الإرسال";
          setBtn("✗ " + msg, "#8a8a8a");
        }
        setTimeout(() => setBtn("⬇ منزّل", "#b03030"), 3500);
      }
    );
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
      if (menu) menu.style.display = "none";
      return;
    }
    const r = findPlayer();
    if (!r) {
      if (btn) btn.style.display = "none";
      return;
    }
    const b = ensureBtn();
    if (b.style.display === "none" && !busy) b.style.display = "block";
    b.style.top = Math.max(4, r.top + 10) + "px";
    const bw = b.offsetWidth || 90;
    b.style.left = Math.max(4, r.right - bw - 12) + "px";
  }, 800);
})();
