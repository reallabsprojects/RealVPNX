# RealVPNX Falcon

[Product website / وب‌سایت محصول](https://reallabsprojects.github.io/RealVPNX/) · [English](https://reallabsprojects.github.io/RealVPNX/en.html)

A Windows desktop client for connection profiles and local-proxy diagnostics.

<img src="./real-labs-34b-07.png" width="72" height="72" alt="Real Labs">

**Creator / سازنده:** Amir Mirbagheri / امیر میرباقری · **Real Labs**

## Open source: Falcon 1.6.4 RC1 (source only)

[Desktop source and reproducible build instructions](source/README.md) · [MIT license](LICENSE) · [QA evidence](docs/source-release-qa.md) · [Code signing policy — pending](docs/code-signing-policy.md).

The exact historical 1.6.3 source is available in [this commit](https://github.com/reallabsprojects/RealVPNX/tree/a6027b40b4697111d6e3a770351597f83313e3dd/source). The current source-only 1.6.4 RC1 adds validated proxy recovery. No new executable is distributed; the downloadable 1.6.3 remains unsigned. The 1.6.4 candidate passed 36 race tests and local recovery/PE checks, not native live-routing tests or signing.

**متن‌باز:** سورس ۱٫۶٫۴ RC1 با MIT منتشر شده؛ نصاب جدید منتشر نشده و ۱٫۶٫۳ عمومی فعلاً بدون امضاست. [گزارش آزمون](docs/source-release-qa.md) و [وضعیت امضا](docs/code-signing-policy.md).

## Falcon 1.6.3 Windows preview

This is an unsigned pre-release for evaluation, not production use. The release verified 32 Go tests, local FA/EN interface checks and installer structure; a separate [clean offline Windows Sandbox test](docs/offline-sandbox-qa-2026-12-22.md) confirmed installation, launch and uninstall. Authenticode signing and live traffic routing remain unverified. Local-proxy diagnostics do not establish device-wide or all-app routing. Compare SHA-256 before use; a checksum is not a publisher signature. Do not bypass Windows protections. The desktop source is now available in [source/](source/README.md); the historical v1.6.3 release tag still points to the original website-era snapshot. The recovered source reproduced the public installer byte-for-byte. [Verify a download and check its signature](docs/verify-installers.md). [Older 1.6.1 preview](https://github.com/reallabsprojects/RealVPNX/releases/tag/v1.6.1).

[Release notes](https://github.com/reallabsprojects/RealVPNX/releases/tag/v1.6.3) · [Windows x64 installer (unsigned)](https://github.com/reallabsprojects/RealVPNX/releases/download/v1.6.3/RealVPNX-1.6.3-Setup.exe) · [SHA256SUMS.txt](https://github.com/reallabsprojects/RealVPNX/releases/download/v1.6.3/SHA256SUMS.txt). Inspect the [verification guide](docs/verify-installers.md) before downloading.

## پیش‌انتشار عمومی فالکن ۱٫۶٫۳

[یادداشت‌های انتشار و نصب‌کنندهٔ ویندوز](https://github.com/reallabsprojects/RealVPNX/releases/tag/v1.6.3). این نسخه برای ارزیابی عرضه شده و امضای دیجیتال ندارد. ۳۲ آزمون Go، رابط محلی فارسی و انگلیسی و ساختار نصاب بررسی شده‌اند؛ [تست جداگانهٔ Sandbox آفلاین ویندوز](docs/offline-sandbox-qa-2026-12-22.md) نصب، اجرا و حذف را تأیید کرد؛ امضای دیجیتال و عبور واقعی ترافیک همچنان تأیید نشده‌اند. عیب‌یابی پراکسی محلی، عبور ترافیک همهٔ برنامه‌ها یا تونل سراسری را تأیید نمی‌کند. سورس برنامهٔ دسکتاپ در [پوشهٔ source](source/README.md) منتشر شده است؛ آرشیو تاریخی تگ ۱٫۶٫۳ همچنان نسخهٔ قبلی وب‌سایت است. بازسازی نصاب با سورس بازیابی‌شده به‌صورت بایت‌برابر تأیید شد.

[راهنمای تطبیق هش و بررسی امضای فایل](docs/verify-installers.md) را پیش از دانلود بخوانید؛ هش جایگزین امضای ناشر نیست. اگر ویندوز مانع اجرا شد، محافظت‌های امنیتی را غیرفعال نکنید.

[دانلود نصاب بدون امضای x64](https://github.com/reallabsprojects/RealVPNX/releases/download/v1.6.3/RealVPNX-1.6.3-Setup.exe) · [فایل هش SHA-256](https://github.com/reallabsprojects/RealVPNX/releases/download/v1.6.3/SHA256SUMS.txt)

## Rights, privacy and security | حقوق، حریم خصوصی و امنیت

[Rights notice](NOTICE.md) · [Privacy information](PRIVACY.md) · [Security information](SECURITY.md). The desktop source, build documentation and necessary authored assets are [MIT-licensed](LICENSE); see the exact scope in [NOTICE.md](NOTICE.md). Trademark and third-party rights are preserved. Actual traffic validation is still pending.

[حقوق اثر](NOTICE.md) · [اطلاعات حریم خصوصی](PRIVACY.md) · [اطلاعات امنیتی](SECURITY.md). سورس، مستندات ساخت و دارایی‌های اصیل لازم تحت [مجوز MIT](LICENSE) منتشر شده‌اند؛ دامنهٔ دقیق مجوز در NOTICE آمده است. آزمون عبور واقعی ترافیک هنوز تأیید نشده است.

[Release readiness checklist / چک‌لیست انتشار و وضعیت آزمون‌ها](RELEASE_CHECKLIST.md)
