# Falcon desktop source — 1.6.3

This historical source snapshot reproduces the public unsigned Windows 1.6.3 preview. It is not a new binary release. The original source base and project patch were reconstructed, all changed file hashes matched, and Go 1.26.12 rebuilt the installer byte-for-byte with SHA-256 `399d72d6cbd13e8d0f296d1ebfb3b89a18b53af4f2947c569b8280e5d925305f`. The old GitHub release tag is unchanged; the historical auto-generated source archive at that tag does not contain this desktop source.

Install Go 1.26.12 from the official Go distribution and use the standard library only. On Linux, run `go test -race ./app` and `go vet ./app`. On Windows run `build.ps1` using normal PowerShell permissions; do not bypass protections. For a reproducible Windows x64 cross-build in Linux:

```sh
export GOOS=windows GOARCH=amd64 CGO_ENABLED=0
mkdir -p setup/payload dist
go build -buildvcs=false -trimpath -ldflags '-s -w -H=windowsgui' -o setup/payload/RealVPNX.exe ./app
go build -buildvcs=false -trimpath -ldflags '-s -w -H=windowsgui' -o dist/RealVPNX-1.6.3-Setup.exe ./setup
sha256sum dist/RealVPNX-1.6.3-Setup.exe
```

This produces an **unsigned** test binary. Do not treat it as a stable VPN, submit real credentials, or bypass security warnings. Network routing and real proxy restoration remain unverified. Only approved isolated test environments should be used. No Xray core is bundled. See [license scope and notices](../NOTICE.md), [privacy](../PRIVACY.md) and [security](../SECURITY.md).

فارسی: سورس تاریخی ۱٫۶٫۳ با هش نصاب منتشرشده کاملاً برابر بازسازی شد. این بازسازی مستقل امضای دیجیتال یا آزمون شبکهٔ واقعی نیست. نسخه‌های آینده باید جداگانه تست و امضا شوند.
