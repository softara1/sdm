// Munazzil popup: live connection status.
const statusEl = document.getElementById("status");
const optsBtn = document.getElementById("opts");

function render(connected) {
  statusEl.innerHTML = connected
    ? '<span class="dot on"></span>متصل بالبرنامج'
    : '<span class="dot off"></span>غير متصل';
  const h = document.getElementById("pairhint");
  if (h) h.style.display = connected ? "none" : "block";
}

chrome.runtime.sendMessage({ type: "mnz-status" }, (res) => {
  render(res && res.connected);
});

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
