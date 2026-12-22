$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
New-Item -ItemType Directory -Force setup/payload, dist | Out-Null
python scripts/icon_coff.py app/brand/RealVPNX.ico app/branding_windows_amd64.syso RealVPNX.exe
if ($LASTEXITCODE -ne 0) { throw 'App metadata generation failed' }
python scripts/icon_coff.py app/brand/RealVPNX.ico setup/branding_windows_amd64.syso RealVPNX-1.6.4-rc.1-Setup.exe
if ($LASTEXITCODE -ne 0) { throw 'Setup metadata generation failed' }
go build -buildvcs=false -trimpath -ldflags '-s -w -H=windowsgui' -o setup/payload/RealVPNX.exe ./app
if ($LASTEXITCODE -ne 0) { throw 'App build failed' }
Copy-Item setup/payload/RealVPNX.exe dist/RealVPNX.exe -Force
go build -buildvcs=false -trimpath -ldflags '-s -w -H=windowsgui' -o dist/RealVPNX-1.6.4-rc.1-Setup.exe ./setup
if ($LASTEXITCODE -ne 0) { throw 'Setup build failed' }
