# Builds the frontend and compiles the server into a single binary with the frontend embedded.
# Output: bin/dm (linux/amd64 by default), bin/dm.exe with -GOOS windows.
param(
    [string]$GOOS = "linux",
    [string]$GOARCH = "amd64"
)
$ErrorActionPreference = "Stop"
$root = $PSScriptRoot

Push-Location "$root/web"
try {
    npm install
    if ($LASTEXITCODE) { throw "npm install failed" }
    npm run build
    if ($LASTEXITCODE) { throw "npm run build failed" }
} finally {
    Pop-Location
}

$env:GOOS = $GOOS
$env:GOARCH = $GOARCH
$env:CGO_ENABLED = "0"
$exe = if ($GOOS -eq "windows") { "$root/bin/dm.exe" } else { "$root/bin/dm" }
New-Item -ItemType Directory -Force "$root/bin" | Out-Null
go build -trimpath -ldflags "-s -w" -o $exe "$root/cmd/dm"
if ($LASTEXITCODE) { throw "go build failed" }

Write-Host "Built $exe ($GOOS/$GOARCH)"
