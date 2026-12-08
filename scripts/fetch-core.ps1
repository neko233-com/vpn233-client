# Stage the pinned mihomo build into resources so the installer ships with a
# working core. The binary is ignored by git; CI runs the same staging step.
$ErrorActionPreference = 'Stop'

$root = Split-Path -Parent $PSScriptRoot
$manager = Get-Content (Join-Path $root 'internal\core\manager.go') -Raw
$m = [regex]::Match($manager, 'PinnedCoreVersion\s*=\s*"(v[0-9.]+)"')
if (-not $m.Success) { throw 'PinnedCoreVersion not found in internal/core/manager.go' }
$version = $m.Groups[1].Value

$arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'amd64' }
$asset = if ($arch -eq 'arm64') {
    "mihomo-windows-arm64-$version.zip"
} else {
    "mihomo-windows-amd64-compatible-$version.zip"
}
$destDir = Join-Path $root "resources\windows-$arch"
$dest = Join-Path $destDir 'mihomo.exe'
$url = "https://github.com/MetaCubeX/mihomo/releases/download/$version/$asset"

New-Item -ItemType Directory -Force -Path $destDir | Out-Null
$tmp = Join-Path ([IO.Path]::GetTempPath()) ("vpn233-core-" + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $tmp | Out-Null
try {
    $zip = Join-Path $tmp 'core.zip'
    Write-Host "Downloading $asset ..."
    Invoke-WebRequest -Uri $url -OutFile $zip -UseBasicParsing
    Expand-Archive -LiteralPath $zip -DestinationPath $tmp -Force
    $exe = Get-ChildItem -Path $tmp -Recurse -Filter '*.exe' | Select-Object -First 1
    if (-not $exe) { throw "core executable not found in $asset" }
    Copy-Item -LiteralPath $exe.FullName -Destination $dest -Force
    Write-Host "Staged $dest"
} finally {
    Remove-Item -LiteralPath $tmp -Recurse -Force -ErrorAction SilentlyContinue
}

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
