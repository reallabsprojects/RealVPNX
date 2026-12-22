# Verify a RealVPNX installer | بررسی نصب‌کنندهٔ فالکن

Release 1.6.3 is an unsigned Windows x64 evaluation build; do not rely on it for privacy or production use. Download the installer and `SHA256SUMS.txt` only from the same official [RealVPNX release](https://github.com/reallabsprojects/RealVPNX/releases). This project does not distribute VPN subscriptions, accounts, or Xray inside its installer. For any later verified test, get the core from its official publisher and use only authorized test profiles.

1. **Check the downloaded bytes without running the installer.** In PowerShell, run `Get-FileHash -Algorithm SHA256 -LiteralPath '.\RealVPNX-1.6.3-Setup.exe'` within the download directory. Change the filename only to match the version you downloaded.
2. Compare the entire resulting hash with the matching entry in `SHA256SUMS.txt`. If it does not match, stop. A matching hash detects differences from the published artifact; it is not a publisher signature.
3. Check the signature with `Get-AuthenticodeSignature -LiteralPath '.\RealVPNX-1.6.3-Setup.exe' | Format-List Status,StatusMessage,SignerCertificate`. If status is not `Valid` or the expected publisher cannot be verified independently, stop; do not run the file or bypass a Windows warning. Release 1.6.3 is known to be unsigned. Matching SHA-256 does not remove this limitation.
4. Only for a later verified, trusted upgrade: use **Exit safely** in the running app before upgrading. Back up your profiles first. If restoring the previous Windows proxy fails, keep the app and its recovery data, and report the error without logs that contain keys, profile content, or subscription URLs.

### Release validation not yet completed

The desktop source is now public in [source/](../source/README.md); the old v1.6.3 tag and unsigned installer remain unchanged. The recovered source was rebuilt byte-for-byte. The existing release reports 32 Go tests, bilingual interface checks and installer-structure inspection. [Clean offline Sandbox installation and removal passed](offline-sandbox-qa-2026-12-22.md). Trusted signing, Windows proxy restoration after a successful connection, and actual traffic routing remain release gates. Local-proxy diagnostics do not prove all-app/device-wide tunnelling. Do not supply real profiles or credentials to an unverified build.

## فارسی

نسخهٔ ۱٫۶٫۳ برای ارزیابی، ویندوز x64 و بدون امضای دیجیتال است. برای حریم خصوصی یا استفادهٔ عملیاتی به آن تکیه نکنید. نصاب و `SHA256SUMS.txt` را از یک [انتشار رسمی RealVPNX](https://github.com/reallabsprojects/RealVPNX/releases) بگیرید. نصاب شامل سرویس VPN، اشتراک یا هستهٔ Xray نیست. فقط برای آزمون بعدیِ تأییدشده، از هستهٔ رسمی و پروفایل آزمایشی مجاز استفاده کنید.

۱. بدون اجرای نصاب، در پوشهٔ دانلود دستور PowerShell مرحلهٔ اول را اجرا کنید. اگر نام فایل فرق دارد فقط نام فایل را تغییر بدهید.
۲. تمام کاراکترهای هش را با سطر متناظر در `SHA256SUMS.txt` مقایسه کنید. در صورت اختلاف، ادامه ندهید. تطابق هش به‌معنی داشتن امضای معتبر ناشر نیست.
۳. برای وضعیت امضا فرمان PowerShell مرحلهٔ سوم را اجرا کنید. اگر نتیجه Valid نیست یا هویت ناشر را به‌طور مستقل نمی‌توانید تأیید کنید، ادامه ندهید. نسخهٔ ۱٫۶٫۳ بدون امضا است؛ نصاب را اجرا نکنید، تنظیمات امنیتی ویندوز را تغییر ندهید و هشدار را دور نزنید.
۴. فقط برای ارتقای بعدیِ تأییدشده و قابل اعتماد، قبل از ارتقا از پروفایل‌ها پشتیبان بگیرید و از داخل برنامه «خروج ایمن» بزنید. اگر بازیابی پروکسی ناموفق بود، برنامه و دادهٔ بازیابی را نگه دارید. در گزارش، کلید، فایل پروفایل یا لینک اشتراک نفرستید.

### آزمون‌های تکمیل‌نشده

سورس برنامهٔ دسکتاپ در [پوشهٔ source](../source/README.md) منتشر شده؛ تگ قدیمی و نصاب بدون امضا دست‌نخورده هستند. بازسازی بایت‌برابر تأیید شد. گزارش انتشار شامل ۳۲ آزمون Go، رابط دوزبانه و بررسی ساختار نصاب است. [نصب و حذف در Sandbox آفلاین موفق بودند](offline-sandbox-qa-2026-12-22.md). امضای معتبر، بازیابی پراکسی پس از اتصال موفق و مسیر واقعی ترافیک هنوز باید بررسی شوند. عیب‌یابی پراکسی محلی، عبور ترافیک همهٔ برنامه‌ها یا تونل سراسری را تأیید نمی‌کند. پروفایل واقعی یا اطلاعات محرمانه به نسخهٔ تأییدنشده ندهید.
