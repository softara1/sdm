# Security | الأمان

## English

Please report security problems privately, not in a public issue. Write to the Softara Team through the support forum at https://softara.yoo7.com (private message to the administrator), or support the project and contact us from https://ko-fi.com/almoatn.

Say what you found, how to reproduce it, and which version you used (**Help > About** in SDM shows it). A fix is released before the details are made public.

What matters most:

- **The browser helper and the command channel.** Downloads from the browser extension go through the native messaging host (`sdm/crates/nmhost`), which answers only SDM's own extension. The running app listens only on `127.0.0.1`, with a random token.
- **Helpers fetched at run time.** yt-dlp and FFmpeg are verified (signature or published checksum) before they run.
- **Files written to disk.** Downloaded names are cleaned before they become paths.

## العربية

بلّغ عن أي مشكلة أمنية بشكل خاص، وليس في بلاغ علني. راسل فريق سوفتارا برسالة خاصة للمدير في منتدى الدعم https://softara.yoo7.com أو عبر https://ko-fi.com/almoatn.

اذكر ما وجدته وكيف تكرره ورقم الإصدار (من **مساعدة > حول** في البرنامج). يصدر الإصلاح قبل نشر التفاصيل.
