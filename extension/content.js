// Munazzil video button: a small button over a <video> that has a direct file
// link (an http/https address of the video file itself). Pressing it sends
// that link to the Munazzil app. It does nothing on streaming pages that use
// blob/MSE players or DRM (YouTube, Netflix, ...): those cannot be downloaded
// by a link and their terms forbid it, so no button is shown there.
(() => {
  const BLOCKED = /(^|\.)(youtube\.com|youtu\.be|googlevideo\.com|netflix\.com|primevideo\.com|disneyplus\.com|hulu\.com|spotify\.com)$/i;
  if (BLOCKED.test(location.hostname)) return;
  let btn = null, current = null, hideTimer = null;

  function directUrl(v) {
    const cands = [v.currentSrc, v.src];
    v.querySelectorAll("source[src]").forEach((s) => cands.push(s.src));
    for (const c of cands) {
      if (c && /^https?:\/\//i.test(c)) return c;
    }
    return "";
  }

  function ensureBtn() {
    if (btn) return btn;
    btn = document.createElement("button");
    btn.id = "munazzil-video-btn";
    btn.textContent = "⬇ تحميل بواسطة منزّل";
    btn.setAttribute("style", [
      "all:initial", "position:fixed", "z-index:2147483647", "display:none",
      "font:600 13px 'Segoe UI',Tahoma,sans-serif", "color:#fff", "background:#1f6f3f",
      "padding:7px 12px", "border-radius:6px", "cursor:pointer", "box-shadow:0 2px 8px rgba(0,0,0,.4)",
      "direction:rtl",
    ].join(";"));
    btn.addEventListener("mouseenter", () => { clearTimeout(hideTimer); });
    btn.addEventListener("mouseleave", () => hideSoon());
    btn.addEventListener("click", (e) => {
      e.preventDefault(); e.stopPropagation();
      const url = current ? directUrl(current) : "";
      if (!url) return;
      btn.textContent = "… جارٍ الإرسال";
      chrome.runtime.sendMessage({ type: "mnz-send", url, page: location.href }, (res) => {
        btn.textContent = res && res.ok ? "✓ فُتحت نافذة منزّل" : "تعذر الإرسال: افتح نافذة الإضافة";
        setTimeout(() => { btn.textContent = "⬇ تحميل بواسطة منزّل"; }, 2500);
      });
    }, true);
    (document.documentElement || document.body).appendChild(btn);
    return btn;
  }

  function show(v) {
    if (!directUrl(v)) return;
    const r = v.getBoundingClientRect();
    if (r.width < 160 || r.height < 90) return;
    current = v;
    const b = ensureBtn();
    b.style.display = "block";
    b.style.top = Math.max(4, r.top + 8) + "px";
    b.style.left = Math.max(4, r.left + 8) + "px";
    clearTimeout(hideTimer);
  }
  function hideSoon() {
    clearTimeout(hideTimer);
    hideTimer = setTimeout(() => { if (btn) btn.style.display = "none"; }, 1500);
  }

  document.addEventListener("mouseover", (e) => {
    const t = e.target;
    if (t && t.tagName === "VIDEO") show(t);
  }, true);
  document.addEventListener("mouseout", (e) => {
    if (e.target && e.target.tagName === "VIDEO") hideSoon();
  }, true);
})();
