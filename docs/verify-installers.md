# Verify a RealVPNX installer | بررسی نصب‌کنندهٔ فالکن

Only download the Windows installer and `SHA256SUMS.txt` from the same official [RealVPNX release](https://github.com/reallabsprojects/RealVPNX/releases). This project does not distribute VPN subscriptions, accounts, or Xray inside its installer. Get the core from its official publisher and use only profiles you are authorized to use.

1. In PowerShell, run `Get-FileHash -Algorithm SHA256 -LiteralPath '.\RealVPNX-1.6.1-Setup.exe'` within the download directory. Change the filename only to match the version you downloaded.
2. Compare the entire resulting hash with the matching entry in `SHA256SUMS.txt`. If it does not match, stop. A matching hash detects differences from the published artifact; it is not a publisher signature.
3. Check the signature with `Get-AuthenticodeSignature -LiteralPath '.\RealVPNX-1.6.1-Setup.exe'`. Release 1.6.1 is an **unsigned pre-release** intended for evaluation. Do not turn off Windows security or bypass a warning.
4. Use **Exit safely** in the running app before upgrading. Back up your profiles first. If restoring the previous Windows proxy fails, keep the app and its recovery data, and report the error without logs that contain keys, profile content, or subscription URLs.

## فارسی

نصاب و `SHA256SUMS.txt` را از یک [انتشار رسمی RealVPNX](https://github.com/reallabsprojects/RealVPNX/releases) بگیرید. نصاب شامل سرویس VPN، اشتراک یا هستهٔ Xray نیست. برای آزمایش، از هستهٔ رسمی و پروفایل مجاز استفاده کنید.

۱. در پوشهٔ دانلود، دستور PowerShell مرحلهٔ اول را اجرا کنید. اگر نام فایل فرق دارد فقط نام فایل را تغییر بدهید.
۲. تمام کاراکترهای هش را با سطر متناظر در `SHA256SUMS.txt` مقایسه کنید. در صورت اختلاف، ادامه ندهید. تطابق هش به‌معنی داشتن امضای معتبر ناشر نیست.
۳. برای وضعیت امضا فرمان PowerShell مرحلهٔ سوم را اجرا کنید. نسخهٔ ۱٫۶٫۱ پیش‌انتشار بدون امضا برای ارزیابی است؛ تنظیمات امنیتی ویندوز را تغییر ندهید و هشدار را دور نزنید.
۴. قبل از ارتقا از پروفایل‌ها پشتیبان بگیرید و از داخل برنامه «خروج ایمن» بزنید. اگر بازیابی پروکسی ناموفق بود، برنامه و دادهٔ بازیابی را نگه دارید. در گزارش، کلید، فایل پروفایل یا لینک اشتراک نفرستید.
