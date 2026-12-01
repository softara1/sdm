// Munazzil popup: live connection status.
const statusEl = document.getElementById("status");
const optsBtn = document.getElementById("opts");

const MSG = {
  pending: "في انتظار موافقتك: ارجع إلى نافذة برنامج منزّل واضغط «سماح» (ثم أعد فتح هذه النافذة).",
  denied: "تم رفض الربط في البرنامج. أعد فتح هذه النافذة وجرّب مرة أخرى.",
  no_app: "البرنامج غير شغّال أو التكامل مطفأ: شغّل منزّل (الإعدادات ثم «تكامل المتصفح» مفعّل) ثم أعد فتح هذه النافذة.",
};
function render(res) {
  const connected = !!(res && res.connected);
  statusEl.innerHTML = connected
    ? '<span class="dot on"></span>متصل بالبرنامج'
    : '<span class="dot off"></span>غير متصل';
  const h = document.getElementById("pairhint");
  if (h) {
    h.style.display = connected ? "none" : "block";
    h.textContent = MSG[(res && res.state) || "no_app"] || MSG.no_app;
  }
}

statusEl.innerHTML = '<span class="dot off"></span>جارٍ الاتصال...';
function check() {
  chrome.runtime.sendMessage({ type: "mnz-status" }, (res) => {
    render(res);
    // keep asking while waiting for Allow, so the popup turns green by itself
    if (!(res && res.connected)) setTimeout(check, 2000);
  });
}
check();

optsBtn.addEventListener("click", () => chrome.runtime.openOptionsPage());

const linkEl = document.getElementById("link");
const sendBtn = document.getElementById("send");
const sendMsg = document.getElementById("sendmsg");
sendBtn.addEventListener("click", () => {
  const url = (linkEl.value || "").trim();
  if (!/^https?:\/\//i.test(url)) { sendMsg.textContent = "رابط HTTP/HTTPS مطلوب"; return; }
  sendMsg.textContent = "...";
  chrome.runtime.sendMessage({ type: "mnz-send", url }, (res) => {
    sendMsg.textContent = res && res.ok ? "\u2713 أُضيف إلى قائمة الانتظار" : "تعذر الإرسال (" + ((res && (res.error || res.status)) || "?") + ")";
  });
});
