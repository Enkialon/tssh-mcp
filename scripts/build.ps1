# Build tssh-mcp release archives for Linux and Windows locally.
#
# Usage:
#   .\scripts\build.ps1                 # version from git describe (v1.0.0 -> 1.0.0)
#   .\scripts\build.ps1 -Version 1.0.0  # explicit version
#
# Output: dist\tssh-mcp_<version>_<os>_<arch>.{tar.gz,zip} + dist\SHA256SUMS.txt
param(
    [string]$Version = ""
)

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
Set-Location $Root

if (-not $Version) {
    $Version = (git describe --tags --always --dirty 2>$null)
    if (-not $Version) { $Version = "0.0.0-dev" }
    $Version = $Version -replace '^v', ''
    if ($Version -notmatch 'dev') { $Version = ($Version -split '-')[0] }
}

$Out = Join-Path $Root "dist"
if (Test-Path $Out) { Remove-Item -Recurse -Force $Out }
New-Item -ItemType Directory -Path $Out | Out-Null

$targets = @(
    @{ GOOS = "linux";   GOARCH = "amd64" },
    @{ GOOS = "linux";   GOARCH = "arm64" },
    @{ GOOS = "windows"; GOARCH = "amd64" },
    @{ GOOS = "windows"; GOARCH = "arm64" }
)

foreach ($t in $targets) {
    $ext = if ($t.GOOS -eq "windows") { ".exe" } else { "" }
    $name = "tssh-mcp_${Version}_$($t.GOOS)_$($t.GOARCH)"
    $stage = Join-Path $Out $name
    New-Item -ItemType Directory -Path $stage | Out-Null

    Write-Host "==> building $name"
    $env:CGO_ENABLED = "0"
    $env:GOOS = $t.GOOS
    $env:GOARCH = $t.GOARCH
    go build -trimpath -ldflags "-s -w -X main.version=$Version" -o (Join-Path $stage "tssh-mcp$ext") ./cmd/tssh-mcp
    if ($LASTEXITCODE -ne 0) { throw "go build failed for $name" }

    Copy-Item README.md, INSTALL.md $stage
    if ($t.GOOS -eq "windows") {
        Compress-Archive -Path $stage -DestinationPath (Join-Path $Out "$name.zip") -Force
    }
    else {
        tar -czf (Join-Path $Out "$name.tar.gz") -C $Out $name
        if ($LASTEXITCODE -ne 0) { throw "tar failed for $name" }
    }
    Remove-Item -Recurse -Force $stage
}

Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction SilentlyContinue

$hashLines = Get-ChildItem $Out -File | Where-Object { $_.Extension -in ".gz", ".zip" } |
    Sort-Object Name |
    ForEach-Object { "$((Get-FileHash $_.FullName -Algorithm SHA256).Hash.ToLower())  $($_.Name)" }
$hashLines | Set-Content -Path (Join-Path $Out "SHA256SUMS.txt") -Encoding ASCII

Write-Host ""
Write-Host "done: $Out"
Get-ChildItem $Out | Format-Table Name, Length -AutoSize
