// Munazzil options: token + port, with a live connection test.
const tokenEl = document.getElementById("token");
const portEl = document.getElementById("port");
const saveBtn = document.getElementById("save");
const msgEl = document.getElementById("msg");

chrome.storage.local.get(["mnzToken", "mnzPort"], (v) => {
  tokenEl.value = v.mnzToken || "";
  portEl.value = v.mnzPort || 17654;
});

saveBtn.addEventListener("click", async () => {
  const token = tokenEl.value.trim();
  const port = parseInt(portEl.value, 10) || 17654;
  await chrome.storage.local.set({ mnzToken: token, mnzPort: port });
  if (!token) {
    msgEl.textContent = "حُفظ. أدخل الرمز ليتصل بالبرنامج.";
    return;
  }
  try {
    const r = await fetch(`http://127.0.0.1:${port}/api/ping`, {
      headers: { Authorization: `Bearer ${token}` },
    });
    msgEl.textContent = r.ok
      ? "✓ متصل بالبرنامج — الحفظ تم."
      : `حُفظ، لكن البرنامج رفض الاتصال (HTTP ${r.status}). تأكد من الرمز.`;
  } catch (_) {
    msgEl.textContent = "حُفظ، لكن تعذر الوصول للبرنامج. تأكد أنه يعمل وأن «تكامل المتصفح» مفعّل.";
  }
});
