# RealVPNX Falcon desktop source — 1.6.4-rc.1

**Source-only candidate.** The current public Windows installer is still the unsigned 1.6.3 evaluation release; no 1.6.4 executable has been published. The [exact historical 1.6.3 desktop source](https://github.com/reallabsprojects/RealVPNX/tree/a6027b40b4697111d6e3a770351597f83313e3dd/source) was rebuilt byte-for-byte, matching the public SHA-256 `399d72d6cbd13e8d0f296d1ebfb3b89a18b53af4f2947c569b8280e5d925305f`. The old tag remains unchanged.

This candidate retains the original UI and adds validation of Windows proxy backup snapshots before switching modes and before restoring: incomplete, contradictory or unreadable records are rejected and retained. The app and setup now include product/version resources in preparation for a trusted signing service. No changes were made to the routing engine. No Xray binary, live connection profile, account, subscription or secret is bundled.

## Build and tests

Install official Go 1.26.12 and Python 3. Go standard library only. Windows x64, CGO disabled. `build.ps1` builds **unsigned test output only**; don't disable Windows protection. On Linux, run these checks and cross-build:

```sh
go test -race ./app
go vet ./app
mkdir -p setup/payload dist
go build -buildvcs=false -trimpath -o dist/RealVPNX-linux-test ./app
RV_APP="$PWD/dist/RealVPNX-linux-test" python3 qa-live-structured.py
python3 scripts/icon_coff.py app/brand/RealVPNX.ico app/branding_windows_amd64.syso RealVPNX.exe
python3 scripts/icon_coff.py app/brand/RealVPNX.ico setup/branding_windows_amd64.syso RealVPNX-1.6.4-rc.1-Setup.exe
export GOOS=windows GOARCH=amd64 CGO_ENABLED=0
go vet ./app
go build -buildvcs=false -trimpath -ldflags '-s -w -H=windowsgui' -o setup/payload/RealVPNX.exe ./app
go vet ./setup
go build -buildvcs=false -trimpath -ldflags '-s -w -H=windowsgui' -o dist/RealVPNX-1.6.4-rc.1-Setup.exe ./setup
python3 qa-pe.py
```

The local test uses a temporary configuration directory and synthetic malformed backup; no connection is made. Source QA recorded 36 Go race tests, Linux and Windows-target vet, local UI/API recovery behavior, and Windows PE resource/embedded-payload checks. Native Windows setup and exit, actual routed traffic and restore after a live connection for **this candidate** are not yet verified. See [source QA](../docs/source-release-qa.md).

## Code signing policy (pending)

Trusted Authenticode signing is not yet available; no signing provider has approved this project. A signed release requires a verifiably built app, explicit release approval, signing and timestamping the app, embedding that exact signed app, then signing and timestamping setup, checking both signatures and generating final SHA-256 values. A checksum, build provenance and signing do not prove safety or real VPN routing. Signing will be applied only after approval and isolated native QA. See [policy](../docs/code-signing-policy.md).

Licensed under [MIT](../LICENSE) for the source and build assets; see [scope and notices](../NOTICE.md).

فارسی: نسخهٔ ۱٫۶٫۴ RC1 فعلاً فقط سورس است. بکاپ ناقص پراکسی پیش از استفاده اعتبارسنجی می‌شود. ۳۶ آزمون، اجرای لوکال و بررسی ساختار نصاب موفق بوده‌اند؛ امضای معتبر و تست نصب و شبکهٔ واقعی این نسخه باقی مانده‌اند. نسخهٔ اجرایی موجود ۱٫۶٫۳ بدون امضا و ارزیابی است.
