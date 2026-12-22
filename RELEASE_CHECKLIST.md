# Release checklist · RealVPNX Falcon
# چک‌لیست انتشار

[Real Labs master checklist](https://github.com/reallabsprojects/reallabsprojects/blob/main/RELEASE_CHECKLIST.md) · [Current public release](https://github.com/reallabsprojects/RealVPNX/releases/tag/v1.6.3) · [Website](https://reallabsprojects.github.io/RealVPNX/)

**Audit date / تاریخ بررسی:** 2026-12-22. **Tag:** `v1.6.3`. **Main evidence snapshot:** [`0acc3b7`](https://github.com/reallabsprojects/RealVPNX/tree/0acc3b7a779a3a2210b524ec517c90f7fba91c09).

**Scope / دامنه:** v1.6.3 unsigned Windows setup public prerelease; main 1.6.4 RC1 source-only MIT, no new binary. / نصاب ۱٫۶٫۳ بی‌امضا؛ سورس ۱٫۶٫۴ RC1 بدون باینری.

`[x]` = documented evidence at the pinned snapshot (not a blanket certification). `[ ]` = pending or not verified for the stated build; do not tick without evidence. / تایید فقط برای شواهد مشخص این نسخه؛ موارد باز باید مستند و آزموده شوند.

## Current-release record / وضعیت نسخهٔ فعلی

- [x] Release stage and exact public scope / نوع انتشار و محدوده: v1.6.3 unsigned Windows setup public prerelease; main 1.6.4 RC1 source-only MIT, no new binary. / نصاب ۱٫۶٫۳ بی‌امضا؛ سورس ۱٫۶٫۴ RC1 بدون باینری.
- [x] Tag and public download identity / تطبیق تگ و فایل: `v1.6.3`; public release API identifies it as a prerelease. README identifies the current release; website and release page returned HTTP 200 on this audit. Review all labels again for each new build.
- [x] Recorded QA and limits / گزارش آزمون و محدودیت: 1.6.3: 32 Go tests, exact reproduced installer, offline Sandbox install/launch/uninstall. Main RC1: 36 race tests, local proxy snapshot/PE checks, CI successful (51116895640); real traffic not tested. / بدون آزمون مسیر واقعی و امضا.
- [ ] Clean installation/upgrade/rollback or supported portable/host startup / نصب و ارتقا و بازگردانی کامل: only the checks documented above are evidenced; complete outstanding product-specific gates below.
- [x] Direct release assets, SHA-256 manifest and downloads / پیوست ریلیز و هش: Native release assets / فایل‌های پیوست ریلیز. A checksum is not a publisher signature; see links below. Retest exact bytes and manifest before new release.
- [x] Visual evidence is scoped / تصویر و دمو: Current cover is branding, not evidence of live VPN traffic; screenshots or new signed build must match exact version. / کاور اثبات ترافیک نیست.
- [x] License and third-party rights are documented / حقوق و مجوز: [MIT](LICENSE) scoped to original code/docs/build assets per [NOTICE](NOTICE.md); trademarks and third-party rights preserved.
- [x] Existing project guides and support / راهنما، مستندات و گزارش مشکل: [historical sandbox QA](docs/offline-sandbox-qa-2026-12-22.md), [source QA](docs/source-release-qa.md), [signing status](docs/code-signing-policy.md), [security](SECURITY.md), [privacy](PRIVACY.md), [verification guide](docs/verify-installers.md). Issue templates exist. Creator: Amir Mirbagheri · Real Labs.
- [ ] Scan source/artifact secrets for the next release and record SHA-256/SBOM/provenance for new artifact / بررسی مجدد اسرار و فایل‌ها؛ no new build is produced by this documentation change.
- [ ] Final public verification before announcing a new release / بررسی پروفایل، صفحهٔ ریلیز، سایت، دانلود برای نسخهٔ بعدی.

## Versioned downloads / دانلود و صحت فایل

Native release assets / فایل‌های پیوست ریلیز

- [RealVPNX-1.6.3-Setup.exe](https://github.com/reallabsprojects/RealVPNX/releases/download/v1.6.3/RealVPNX-1.6.3-Setup.exe) — HTTP 200 on audit
- [SHA256SUMS.txt](https://github.com/reallabsprojects/RealVPNX/releases/download/v1.6.3/SHA256SUMS.txt) — HTTP 200 on audit

## Product-specific release gates / آزمون‌های لازم قبل از نسخهٔ بعدی

- [ ] Verify 1.6.4 RC1 native Windows installer and malformed-data rollback in isolated Sandbox, successful connection with authorized controlled traffic, DNS/IP routing, per-app behavior and exact proxy restore after exit/uninstall. / تست ترافیک واقعی و بازگردانی پراکسی.
- [ ] Resolve plaintext profile-data limitation and test failure feedback; do not claim production VPN until routing and data security validated. / حفاظت داده و پیام خطا.
- [ ] SignPath application receipt is not a certificate. After acceptance, validate supply chain and Authenticode app then Setup; publish signed matching hashes only after approval. / گواهی و امضای واقعی هنوز لازم است.

## Required for every next release / الزامات هر انتشار بعدی

- [ ] Record exact tag, commit, version, supported platforms, release type, build commands, artifact names, platform/architecture, and rollback path. / ثبت نسخه، محیط و مسیر بازگردانی.
- [ ] Run automated tests and user-visible smoke; record pass/fail/skip and unsupported paths; distinguish live device/network from simulation. / ثبت نتایج واقعی.
- [ ] Verify checksums against exact downloadable bytes, verify publisher signatures if claimed, and ensure download links work. / هش و امضای واقعی.
- [ ] Update FA/EN README, About, changelog, versioned release notes, site, actual current-build image/demo and known limitations. / هماهنگی تمام مستندات و رسانه‌ها.
- [ ] Check third-party licenses, artwork/fonts, privacy/security documentation and source/asset secret scans; do not publish private data or broaden licensing. / بررسی حقوق، حریم خصوصی و امنیت.
- [ ] Confirm backup/restore where user data is held, accessibility and performance; preserve existing release tags and assets. / حفظ داده و نسخه‌های قبلی.
- [ ] Verify public links and actual release state after publishing, then announce to approved channels; track genuine feedback, issues and traffic. / بررسی پس از انتشار و بازخورد واقعی.

**Release sign-off / تأیید نهایی:** pending for the next release. A documentation audit is not a new binary release, stability claim or security certification.
