$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
New-Item -ItemType Directory -Force setup/payload, dist | Out-Null
go build -buildvcs=false -trimpath -ldflags '-s -w -H=windowsgui' -o setup/payload/RealVPNX.exe ./app
if ($LASTEXITCODE -ne 0) { throw 'App build failed' }
Copy-Item setup/payload/RealVPNX.exe dist/RealVPNX.exe -Force
go build -buildvcs=false -trimpath -ldflags '-s -w -H=windowsgui' -o dist/RealVPNX-Setup.exe ./setup
if ($LASTEXITCODE -ne 0) { throw 'Setup build failed' }
