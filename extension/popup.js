// Munazzil popup: live connection status.
const statusEl = document.getElementById("status");
const optsBtn = document.getElementById("opts");

function render(connected) {
  statusEl.innerHTML = connected
    ? '<span class="dot on"></span>متصل بالبرنامج'
    : '<span class="dot off"></span>غير متصل';
}

chrome.runtime.sendMessage({ type: "mnz-status" }, (res) => {
  render(res && res.connected);
});

optsBtn.addEventListener("click", () => chrome.runtime.openOptionsPage());
