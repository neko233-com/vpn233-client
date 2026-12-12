# Stage the pinned mihomo build into resources so the installer ships with a
# working core. The binary is ignored by git; CI runs the same staging step.
$ErrorActionPreference = 'Stop'

$root = Split-Path -Parent $PSScriptRoot

$arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'amd64' }
$asset = if ($arch -eq 'arm64') {
    'clash-rs-aarch64-pc-windows-msvc-static-crt.exe'
} else {
    'clash-rs-x86_64-pc-windows-msvc-static-crt.exe'
}
$destDir = Join-Path $root "resources\windows-$arch"
$dest = Join-Path $destDir 'vpn233-engine.exe'
$url = "https://github.com/Watfaq/clash-rs/releases/download/v0.12.0/$asset"

New-Item -ItemType Directory -Force -Path $destDir | Out-Null
Write-Host "Downloading $asset ..."
Invoke-WebRequest -Uri $url -OutFile $dest -UseBasicParsing
Write-Host "Staged $dest"

# Rule databases sit next to the core so a fresh install serves rule mode
# without reaching GitHub at runtime. Failure here is not fatal: the core can
# still download them itself, it just may not work on a blocked network.
$geoDir = Join-Path $root 'resources\geo'
New-Item -ItemType Directory -Force -Path $geoDir | Out-Null
$geoBase = 'https://github.com/MetaCubeX/meta-rules-dat/releases/download/latest'
foreach ($f in @('Country.mmdb', 'geosite.dat', 'geoip.metadb')) {
    $target = Join-Path $geoDir $f
    if (Test-Path $target) { continue }
    try {
        Write-Host "Downloading $f ..."
        Invoke-WebRequest -Uri "$geoBase/$f" -OutFile $target -UseBasicParsing
    } catch {
        Write-Warning "geo $f not staged: $($_.Exception.Message)"
    }
}