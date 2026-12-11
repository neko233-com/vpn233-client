# Build a local MSI from an already built Windows app directory.
# Usage:
#   .\scripts\build-msi.ps1 -Version 0.9.20 -SourceDir build/windows-amd64 -OutDir build/msi
# Windows x86/x64 release gate: install the resulting MSI locally and verify
# the VPN switch, nodes, probe and tray before pushing a release tag.
param(
    [string]$Version = "",
    [string]$SourceDir = "build/windows-amd64",
    [string]$OutDir = "build/msi",
    [ValidateSet("perUser", "perMachine")]
    [string]$Scope = "perUser"
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot

function Resolve-RepoPath([string]$p) {
    if ([System.IO.Path]::IsPathRooted($p)) { return $p }
    return (Join-Path $root $p)
}
function XmlEscape([string]$s) {
    return [System.Security.SecurityElement]::Escape($s)
}

$SourceDir = Resolve-RepoPath $SourceDir
$OutDir = Resolve-RepoPath $OutDir

if (-not (Test-Path (Join-Path $SourceDir "VPN233.exe"))) {
    throw "missing $SourceDir\VPN233.exe; run 'go tool mygo build -version vX.Y.Z' first"
}
if (-not (Test-Path (Join-Path $SourceDir "mihomo.exe"))) {
    throw "missing $SourceDir\mihomo.exe; fetch the pinned core before packaging"
}

if (-not $Version) {
    $Version = (Get-Content (Join-Path $root "mygo.json") -Raw | ConvertFrom-Json).version
}
$Version = $Version.TrimStart("v")
$parts = $Version.Split(".")
while ($parts.Count -lt 4) { $parts += "0" }
$numericVersion = ($parts[0..3] -join ".")

$wixDir = Join-Path $root ".local_data\wix"
$candle = Join-Path $wixDir "candle.exe"
$light = Join-Path $wixDir "light.exe"
if (-not (Test-Path $candle) -or -not (Test-Path $light)) {
    New-Item -ItemType Directory -Force -Path $wixDir | Out-Null
    $zip = Join-Path $root ".local_data\wix311-binaries.zip"
    if (-not (Test-Path $zip)) {
        Write-Host "downloading WiX 3.11 binaries..."
        Invoke-WebRequest -Uri "https://github.com/wixtoolset/wix3/releases/download/wix3112rtm/wix311-binaries.zip" -OutFile $zip
    }
    Expand-Archive -Path $zip -DestinationPath $wixDir -Force
}

New-Item -ItemType Directory -Force -Path $OutDir | Out-Null
$work = Join-Path $root "build\.msi"
New-Item -ItemType Directory -Force -Path $work | Out-Null
$wxsPath = Join-Path $work "VPN233.wxs"
$wixobj = Join-Path $work "VPN233.wixobj"
$msiPath = Join-Path $OutDir ("VPN233-" + $Version + "-x64.msi")

if ($Scope -eq "perUser") {
    $directory = @'
      <Directory Id="LocalAppDataFolder">
        <Directory Id="INSTALLFOLDER" Name="VPN233">
          <Directory Id="GeoFolder" Name="geo" />
        </Directory>
      </Directory>
'@
    $registryRoot = "HKCU"
} else {
    $directory = @'
      <Directory Id="ProgramFiles64Folder">
        <Directory Id="INSTALLFOLDER" Name="VPN233">
          <Directory Id="GeoFolder" Name="geo" />
        </Directory>
      </Directory>
'@
    $registryRoot = "HKLM"
}

$sb = New-Object System.Text.StringBuilder
[void]$sb.AppendLine('<ComponentGroup Id="ProductComponents" Directory="INSTALLFOLDER">')
[void]$sb.AppendLine('  <Component Id="MainExecutable" Guid="{A1111111-1111-4111-8111-111111111111}">')
[void]$sb.AppendLine(('    <File Id="VPN233Exe" Source="{0}">' -f (XmlEscape (Join-Path $SourceDir "VPN233.exe"))))
[void]$sb.AppendLine('      <Shortcut Id="DesktopShortcut" Directory="DesktopFolder" Name="VPN233" WorkingDirectory="INSTALLFOLDER" />')
[void]$sb.AppendLine('      <Shortcut Id="StartMenuShortcut" Directory="ApplicationProgramsFolder" Name="VPN233" WorkingDirectory="INSTALLFOLDER" />')
[void]$sb.AppendLine('    </File>')
[void]$sb.AppendLine('    <RegistryValue Root="__REGISTRY__" Key="Software\neko233\VPN233" Name="MainExecutable" Type="integer" Value="1" KeyPath="yes" />')
[void]$sb.AppendLine('    <RemoveFolder Id="RemoveInstallFolder" On="uninstall" />')
[void]$sb.AppendLine('  </Component>')
[void]$sb.AppendLine('  <Component Id="CoreExecutable" Guid="{A2222222-2222-4222-8222-222222222222}">')
[void]$sb.AppendLine(('    <File Id="MihomoExe" Source="{0}" />' -f (XmlEscape (Join-Path $SourceDir "mihomo.exe"))))
[void]$sb.AppendLine('    <RegistryValue Root="__REGISTRY__" Key="Software\neko233\VPN233" Name="CoreExecutable" Type="integer" Value="1" KeyPath="yes" />')
[void]$sb.AppendLine('  </Component>')
$icon = Join-Path $SourceDir "icon.png"
if (Test-Path $icon) {
    [void]$sb.AppendLine('  <Component Id="AppIcon" Guid="{A3333333-3333-4333-8333-333333333333}">')
    [void]$sb.AppendLine(('    <File Id="IconPng" Source="{0}" />' -f (XmlEscape $icon)))
    [void]$sb.AppendLine('    <RegistryValue Root="__REGISTRY__" Key="Software\neko233\VPN233" Name="AppIcon" Type="integer" Value="1" KeyPath="yes" />')
    [void]$sb.AppendLine('  </Component>')
}
[void]$sb.AppendLine('</ComponentGroup>')

$geo = Join-Path $SourceDir "geo"
$geoSb = New-Object System.Text.StringBuilder
[void]$geoSb.AppendLine('<ComponentGroup Id="GeoComponents" Directory="GeoFolder">')
$geoFiles = @("Country.mmdb", "geosite.dat", "geoip.metadb")
for ($i = 0; $i -lt $geoFiles.Count; $i++) {
    $p = Join-Path $geo $geoFiles[$i]
    if (-not (Test-Path $p)) {
        throw "missing rule database $p; build the Windows resources first"
    }
    [void]$geoSb.AppendLine('  <Component Id="Geo' + $i + '" Guid="{A4444444-4444-4444-8444-44444444444' + $i + '}">')
    [void]$geoSb.AppendLine(('    <File Id="GeoFile{0}" Source="{1}" />' -f $i, (XmlEscape $p)))
    [void]$geoSb.AppendLine(('    <RegistryValue Root="__REGISTRY__" Key="Software\neko233\VPN233" Name="Geo{0}" Type="integer" Value="1" KeyPath="yes" />' -f $i))
    if ($i -eq 0) {
        [void]$geoSb.AppendLine('    <RemoveFolder Id="RemoveGeoFolder" On="uninstall" />')
    }
    [void]$geoSb.AppendLine('  </Component>')
}
[void]$geoSb.AppendLine('</ComponentGroup>')

$template = @'
<?xml version="1.0" encoding="utf-8"?>
<Wix xmlns="http://schemas.microsoft.com/wix/2006/wi">
  <Product Id="*" Name="VPN233" Language="2052" Version="__VERSION__" Manufacturer="neko233" UpgradeCode="{B7B4C2C1-6F5E-4B7A-9C3D-2E1F0A9B8C7D}">
    <Package Id="*" InstallerVersion="500" Compressed="yes" InstallScope="__SCOPE__" />
    <MajorUpgrade DowngradeErrorMessage="A newer version of VPN233 is already installed." />
    <MediaTemplate EmbedCab="yes" CompressionLevel="high" />
    <Property Id="ARPNOMODIFY" Value="1" />
    <Directory Id="TARGETDIR" Name="SourceDir">
__DIRECTORY__
      <Directory Id="ProgramMenuFolder">
        <Directory Id="ApplicationProgramsFolder" Name="VPN233" />
      </Directory>
      <Directory Id="DesktopFolder" />
    </Directory>
    <Feature Id="MainFeature" Title="VPN233" Level="1">
      <ComponentGroupRef Id="ProductComponents" />
      <ComponentGroupRef Id="GeoComponents" />
      <ComponentRef Id="ApplicationShortcut" />
    </Feature>
  </Product>
  <Fragment>
__COMPONENTS__
__GEOCOMPONENTS__
    <DirectoryRef Id="ApplicationProgramsFolder">
      <Component Id="ApplicationShortcut" Guid="{A5555555-5555-4555-8555-555555555555}">
        <RemoveFolder Id="RemoveApplicationProgramsFolder" On="uninstall" />
        <RegistryValue Root="__REGISTRY__" Key="Software\neko233\VPN233" Name="startmenu" Type="integer" Value="1" KeyPath="yes" />
      </Component>
    </DirectoryRef>
  </Fragment>
</Wix>
'@
$wxs = $template.Replace("__VERSION__", $numericVersion).Replace("__SCOPE__", $Scope).Replace("__DIRECTORY__", $directory).Replace("__COMPONENTS__", $sb.ToString()).Replace("__GEOCOMPONENTS__", $geoSb.ToString()).Replace("__REGISTRY__", $registryRoot)
Set-Content -Path $wxsPath -Value $wxs -Encoding UTF8

if (Test-Path $msiPath) { Remove-Item $msiPath -Force }
& $candle -nologo -arch x64 -out $wixobj $wxsPath
if ($LASTEXITCODE -ne 0) { throw "candle failed" }
& $light -nologo -out $msiPath $wixobj
if ($LASTEXITCODE -ne 0) { throw "light failed" }

Write-Host ("built " + $msiPath + " (" + [math]::Round((Get-Item $msiPath).Length / 1MB, 1) + " MB, " + $Scope + ")")
Write-Host ("sha256 " + (Get-FileHash $msiPath -Algorithm SHA256).Hash)