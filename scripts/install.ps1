# Install tssh-mcp from GitHub Releases.
#
# Usage:
#   .\scripts\install.ps1                 # install the latest release
#   .\scripts\install.ps1 -Version 1.0.0  # install a specific version
#
# Environment:
#   TSSH_MCP_VERSION       release version (without the leading "v")
#   TSSH_MCP_INSTALL_DIR   target directory
param(
    [string]$Version = $env:TSSH_MCP_VERSION
)

$ErrorActionPreference = "Stop"
$Repo = "Enkialon/tssh-mcp"
$InstallDir = if ($env:TSSH_MCP_INSTALL_DIR) {
    $env:TSSH_MCP_INSTALL_DIR
} else {
    Join-Path $env:LOCALAPPDATA "Programs\tssh-mcp"
}

$arch = switch ($env:PROCESSOR_ARCHITECTURE) {
    "AMD64" { "amd64" }
    "ARM64" { "arm64" }
    default { throw "unsupported architecture: $env:PROCESSOR_ARCHITECTURE" }
}

if (-not $Version) {
    $release = Invoke-RestMethod "https://api.github.com/repos/$Repo/releases/latest"
    $Version = $release.tag_name
}
$Version = $Version -replace '^v', ''

$name = "tssh-mcp_${Version}_windows_${arch}"
$base = "https://github.com/$Repo/releases/download/v$Version"

$tmp = Join-Path ([IO.Path]::GetTempPath()) ("tssh-mcp-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $tmp | Out-Null

try {
    $zip = Join-Path $tmp "$name.zip"
    $sums = Join-Path $tmp "SHA256SUMS.txt"

    Write-Host "==> downloading $name"
    Invoke-WebRequest "$base/$name.zip" -OutFile $zip
    Invoke-WebRequest "$base/SHA256SUMS.txt" -OutFile $sums

    Write-Host "==> verifying checksum"
    $line = Select-String -Path $sums -Pattern ([regex]::Escape("$name.zip")) | Select-Object -First 1
    if (-not $line) { throw "checksum for $name.zip not found in SHA256SUMS.txt" }
    $expected = ($line.Line -split '\s+')[0].ToLower()
    $actual = (Get-FileHash $zip -Algorithm SHA256).Hash.ToLower()
    if ($expected -ne $actual) { throw "sha256 mismatch for $name.zip" }

    Expand-Archive -Path $zip -DestinationPath $tmp -Force
    $binary = Join-Path $tmp "$name\tssh-mcp.exe"
    if (-not (Test-Path $binary)) { throw "binary not found in archive" }

    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    $target = Join-Path $InstallDir "tssh-mcp.exe"
    Copy-Item $binary $target -Force

    Write-Host "==> installed $target"
    & $target -version

    $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
    if (($userPath -split ';') -notcontains $InstallDir) {
        [Environment]::SetEnvironmentVariable("Path", "$userPath;$InstallDir", "User")
        Write-Host ""
        Write-Host "note: added $InstallDir to your user PATH. Open a new terminal for it to take effect."
    }
}
finally {
    Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
}
