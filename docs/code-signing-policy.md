# Code signing policy — status: pending

No third-party signing provider has approved Falcon as of 22 December 2026. Current downloadable 1.6.3 is unsigned; the newer candidate is source-only. The project intends to apply for free open-source signing after reviewing eligibility and verifiable build requirements; acceptance is not guaranteed. Neither this page nor the new MIT license is a certificate or an approval by SignPath Foundation.

Release roles: the Real Labs repository maintainer reviews changes and manually approves specific release signing requests. CI must demonstrate source provenance, build the selected commit, then sign/timestamp the app prior to setup embedding. The setup must embed the exact verified signed app and be signed/timestamped separately. Verify Authenticode trust and publisher on Windows, validate the embedded payload and publish final hashes for all signed artifacts. Do not sign third-party binaries with Falcon's signing identity. No credentials shall be committed. See [privacy](../PRIVACY.md) and [security](../SECURITY.md).

فارسی: سرویس امضای معتبر هنوز تأیید نشده است. نامزد فعلی فقط سورس است و نصاب ۱٫۶٫۳ بدون امضا باقی مانده است. در صورت پذیرش سرویس، امضا و زمان‌مهر برنامه و سپس نصاب جداگانه بررسی و هش‌های نهایی منتشر خواهند شد.
