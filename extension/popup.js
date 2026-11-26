// Munazzil popup: live connection status + interception toggle.
const statusEl = document.getElementById("status");
const interceptEl = document.getElementById("intercept");
const optsBtn = document.getElementById("opts");

function render(connected) {
  statusEl.innerHTML = connected
    ? '<span class="dot on"></span>متصل بالبرنامج'
    : '<span class="dot off"></span>غير متصل';
}

chrome.runtime.sendMessage({ type: "mnz-status" }, (res) => {
  render(res && res.connected);
});

chrome.storage.local.get(["mnzIntercept"], (v) => {
  interceptEl.checked = v.mnzIntercept === true;
});

interceptEl.addEventListener("change", () => {
  chrome.storage.local.set({ mnzIntercept: interceptEl.checked });
});

optsBtn.addEventListener("click", () => chrome.runtime.openOptionsPage());
