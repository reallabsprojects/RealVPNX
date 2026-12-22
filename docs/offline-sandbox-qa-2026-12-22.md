# Offline Windows Sandbox QA | آزمون آفلاین ویندوز

Date: 2026-12-22. Exact public [Falcon 1.6.3](https://github.com/reallabsprojects/RealVPNX/releases/tag/v1.6.3).
Installer SHA-256: `399D72D6CBD13E8D0F296D1EBFB3B89A18B53AF4F2947C569B8280E5D925305F`. Authenticode: NotSigned.

Hash matched inside a fresh Windows 10 Sandbox with networking, clipboard redirection and vGPU disabled. The application was not installed on the host.

| Check | Result |
|---|---|
| Install | Passed; installer completed, shortcut created, Apps & features reported 1.6.3. |
| Launch and language | Passed; Persian dashboard and English switch. |
| Invalid profile | Not saved; count zero. Clear user-visible validation feedback not observed. |
| Settings and routing | Opened; Xray Missing. No core downloaded. |
| Safe exit | Passed without connection; Closed state. |
| Uninstall | Passed; entry and shortcut gone. Local profile data intentionally retained. |
| Windows proxy switches | Auto-detection, script and manual proxy Off before and after uninstall (manual Settings inspection). |
| Actual traffic and restoration after successful routing | Not tested. No network or real credentials used. |

A PowerShell snapshot helper was blocked by the default execution policy, which was not changed. No WinHTTP or registry comparison is claimed. Unchanged proxy switches do not verify recovery after connection. Profiles and exports are stored without encryption according to the app warning. Do not enter real secrets.

The pre-release remains unsigned, unsuitable for privacy-critical use, and not a full-device TUN VPN. Xray is not bundled. Prior 32 Go tests were separate. Trusted signing, real traffic and proxy restoration after a successful session remain release gates.

## فارسی
نصب و حذف نسخهٔ ۱٫۶٫۳ در Windows Sandbox آفلاین، اجرای رابط فارسی و انگلیسی، ذخیره نشدن کانفیگ نامعتبر و خروج امن موفق بودند. کلیدهای پراکسی قبل و بعد خاموش بودند. هستهٔ Xray وجود نداشت؛ اسکریپت ثبت خودکار پراکسی طبق سیاست ویندوز اجرا نشد و این سیاست تغییر نکرد. امضا، WinHTTP، عبور واقعی ترافیک و بازیابی پراکسی پس از اتصال موفق هنوز تأیید نشده‌اند. اطلاعات پروفایل رمزگذاری نمی‌شوند؛ از این نسخه برای استفادهٔ حساس یا عملیاتی استفاده نکنید.
