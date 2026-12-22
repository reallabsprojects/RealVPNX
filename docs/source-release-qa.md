# Source release engineering evidence — 2026-12-22

## Historical 1.6.3 reconstruction

The original project source and exact four-file change set were recovered. Patch preimage and result Git blob identifiers matched. The official Go 1.26.12 Linux/amd64 distribution was verified against its official SHA-256 `625e6b3f7170876645a980a9c5813c1bba8b3182ba2d06f002b8dcbb599b9f1f`. The historical snapshot is at [a6027b4](https://github.com/reallabsprojects/RealVPNX/tree/a6027b40b4697111d6e3a770351597f83313e3dd/source). 32 race tests and `go vet` passed; the Windows x64 rebuild was byte-identical to the public 1.6.3 installer: `399d72d6cbd13e8d0f296d1ebfb3b89a18b53af4f2947c569b8280e5d925305f`.

## Source-only 1.6.4-rc.1 candidate

- 36 Go unit tests with race detection, Linux and Windows-target vet: passed.
- Local Linux process/API: unauthorized request rejected, UI served, deliberately invalid synthetic recovery snapshot retained, exit blocked clearly while malformed snapshot remains, safe exit after fixture removal: passed.
- Windows x64 cross-build: both GUI PE files passed product/version resource and byte-identical embedded-app checks. Both are unsigned. The Windows test artifact and executable are not published as part of this source-only release.
- Actual Windows install/upgrade/uninstall, real routed traffic and proxy restoration after connecting, and Authenticode signing are **not verified** for this candidate. Earlier isolated offline 1.6.3 evaluation is documented [separately](offline-sandbox-qa-2026-12-22.md). Do not rely on this source-only release for privacy or production.

Source review checked dependency imports and sensitive-data patterns, using synthetic fixtures. No bundled core, real profiles, private tokens, signing keys, font binaries, or private logs were included. This is not a formal third-party security audit.

## فارسی
نسخهٔ تاریخی ۱٫۶٫۳ از سورس واقعی بازسازی و با هش نصاب عمومی بایت‌برابر شد. ۳۲ آزمون آن موفق بود. نامزد ۱٫۶٫۴ RC1، ۳۶ آزمون race، بررسی برنامه و API لوکال، حفظ فایل بازیابی ناقص و خروج ایمن با دادهٔ آزمایشی، ساخت Windows x64 و ساختار منابع نسخه را گذراند. این نسخه فقط سورس است: امضا، نصب واقعی و مسیر ترافیک پس از اتصال موفق هنوز بررسی نشده‌اند.
