<div align="center">

<img src="docs/img/icon.png" width="96" alt="SDM">

# Sudan Download Manager (SDM) | منزّل سودان

**A free download manager for Windows, with a full Arabic interface.**
**مدير تنزيلات مجاني لويندوز، بواجهة عربية كاملة.**

[Softara Team | فريق سوفتارا](https://softara.yoo7.com) · [Support on Ko-fi](https://ko-fi.com/almoatn)

<img src="docs/img/main-en.png" width="720" alt="SDM main window">

</div>

---

## العربية

**منزّل سودان (SDM)** برنامج مجاني لتنزيل الملفات على ويندوز. يسرّع التنزيل بعدة اتصالات، ويكمل ما انقطع، ويلتقط التنزيلات من متصفحك.

### المميزات
- تنزيل بعدة اتصالات في وقت واحد، واستكمال التنزيل بعد الانقطاع.
- إضافة للمتصفح (Chrome وEdge وBrave وFirefox) تلتقط الملفات التي تنزّلها وتضيف زر تنزيل فوق الفيديو.
- جدولة التنزيلات وطوابير متعددة، وتحديد سرعة التنزيل.
- ملتقط الروابط: تفحص صفحة وتختار منها الملفات.
- تنزيل ملفات torrent وروابط magnet.
- معاينة ملفات zip قبل اكتمال تنزيلها.
- تنزيل الفيديو من المواقع (yt-dlp وFFmpeg يُنزَّلان عند الحاجة وبموافقتك).
- واجهة عربية كاملة من اليمين لليسار، وإنجليزية، وتسعة أنماط مظهر.

### التثبيت
1. نزّل الملف `SDM-setup.exe` من صفحة الإصدارات في هذا المستودع.
2. شغّله واختر العربية أو الإنجليزية، ثم اضغط التالي.
3. بعد التثبيت افتح قائمة ابدأ ثم «إضافة المتصفح» واتبع الخطوات الثلاث لإضافتها إلى متصفحك.

### الرخصة والشكر
SDM برنامج حر برخصة **GPL-3.0-or-later**، وهو نسخة معدّلة من مشروع حر مفتوح المصدر. التفاصيل الكاملة والشكر للمشروع الأصلي وللمكتبات والأدوات في [`sdm/NOTICE.md`](sdm/NOTICE.md) و[`sdm/ATTRIBUTION.md`](sdm/ATTRIBUTION.md). النص الكامل للرخصة في [`LICENSE`](LICENSE).

---

## English

**Sudan Download Manager (SDM)** is a free download manager for Windows. It speeds downloads up with several connections, resumes broken ones, and catches downloads from your browser.

### Features
- Multi-connection downloads, with resume after a break.
- A browser extension (Chrome, Edge, Brave, Firefox) that catches the files you download and adds a Download button over videos.
- Scheduler with several queues, and a speed limiter.
- Link grabber: scan a page and pick the files you want.
- Torrent files and magnet links.
- Preview a zip file before its download finishes.
- Video downloads from websites (yt-dlp and FFmpeg are fetched only when needed, with your consent).
- Full right-to-left Arabic interface, English, and nine themes.

<p align="center">
<img src="docs/img/progress-en.png" width="300" alt="Download progress">
<img src="docs/img/scheduler-en.png" width="340" alt="Scheduler">
<img src="docs/img/link-grabber-en.png" width="340" alt="Link grabber">
</p>

### Install
1. Download `SDM-setup.exe` from the Releases page of this repository.
2. Run it, pick Arabic or English, and click Next.
3. After setup, open Start menu > "browser extension" and follow the three steps to add it to your browser.

### Licence and credits
SDM is free software under **GPL-3.0-or-later**. It is a modified version of an open-source project; the original project, its author, and the libraries and tools SDM uses are credited in [`sdm/NOTICE.md`](sdm/NOTICE.md) and [`sdm/ATTRIBUTION.md`](sdm/ATTRIBUTION.md). The full licence text is in [`LICENSE`](LICENSE).

### Build from source
The source is in [`sdm/`](sdm/) (Rust). The installer script is `sdm/tools/installer/mdm.iss`; the CI workflows are in `.github/workflows/`.

---

Made by the [Softara Team](https://softara.yoo7.com) · فريق سوفتارا · Support: [ko-fi.com/almoatn](https://ko-fi.com/almoatn)
