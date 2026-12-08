# Validate VPN233's runtime overlay against a real Clash Verge config.
# Usage: pwsh -NoProfile -File scripts/verify-verge-config.ps1
# Proves that a Clash Verge generated config, after core.PatchConfig, still
# loads in mihomo -t for both rule mode and TUN mode.
param(
  [string]$VergeDir = "$env:APPDATA\io.github.clash-verge-rev.clash-verge-rev",
  [string]$Mihomo = "$env:APPDATA\VPN233\core\mihomo.exe"
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

$src = Join-Path $VergeDir "clash-verge.yaml"
if (-not (Test-Path $src)) { throw "no clash-verge.yaml in $VergeDir" }
if (-not (Test-Path $Mihomo)) { throw "no mihomo at $Mihomo" }

$work = Join-Path $env:TEMP "vpn233-verge"
New-Item -ItemType Directory -Force -Path $work | Out-Null

# mihomo needs GeoIP data; reuse what Clash Verge already downloaded.
foreach ($f in @("Country.mmdb", "geoip.dat", "ASN.mmdb")) {
  $p = Join-Path $VergeDir $f
  if (Test-Path $p) { Copy-Item $p $work -Force }
}

$fail = 0
foreach ($case in @(@{ Name = "rule"; Tun = "false" }, @{ Name = "tun"; Tun = "true" })) {
  $out = Join-Path $work "$($case.Name).yaml"
  go run ./scripts/vergecheck $src $out $case.Tun
  $log = & $Mihomo -t -d $work -f $out 2>&1
  if ($LASTEXITCODE -eq 0) {
    "OK   $($case.Name) mode"
  } else {
    $fail++
    "FAIL $($case.Name) mode"
    $log | Select-Object -Last 8
  }
}

if ($fail -gt 0) { exit 1 }
"verge config verified: rule + tun"
