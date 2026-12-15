# SPDX-License-Identifier: GPL-3.0
# Run from Windows with Go 1.26.2 or a compatible newer version.
$ErrorActionPreference = "Stop"
Push-Location $PSScriptRoot
try {
    $env:CGO_ENABLED = "0"
    $env:GOOS = "windows"
    $env:GOARCH = "amd64"
    $env:GOTOOLCHAIN = "local"
    $env:GOPROXY = "off"
    go vet ./...
    if ($LASTEXITCODE -ne 0) { throw "go vet failed" }
    go test -count=1 ./...
    if ($LASTEXITCODE -ne 0) { throw "tests failed" }
    New-Item -ItemType Directory -Path out -Force | Out-Null
    go build -trimpath -buildvcs=false -ldflags "-s -w -H=windowsgui" -o out/WildsToolbox.exe .
    if ($LASTEXITCODE -ne 0) { throw "build failed" }
    Get-FileHash -Algorithm SHA256 -LiteralPath out/WildsToolbox.exe
} finally {
    Pop-Location
}
