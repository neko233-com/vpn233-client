param(
    [Parameter(Mandatory = $true)]
    [string]$Lane,
    [Parameter(Mandatory = $true)]
    [string]$Slug
)

$ErrorActionPreference = "Stop"
$repo = Split-Path -Parent $PSScriptRoot
$configPath = Join-Path $repo ".agents\parallel\lanes.json"
$config = Get-Content -LiteralPath $configPath -Raw | ConvertFrom-Json
$item = $config.lanes | Where-Object { $_.id -eq $Lane } | Select-Object -First 1
if ($null -eq $item) { throw "unknown lane: $Lane" }

$safeSlug = ($Slug.ToLower() -replace "[^a-z0-9-]", "-").Trim("-")
if (-not $safeSlug) { throw "slug is empty after sanitizing" }

$worktreeRoot = Join-Path (Split-Path -Parent $repo) "vpn233-lanes"
New-Item -ItemType Directory -Force $worktreeRoot | Out-Null
$dir = Join-Path $worktreeRoot ("{0}-{1}" -f $Lane, $safeSlug)
$branch = "lane/{0}-{1}" -f $Lane, $safeSlug

if (Test-Path -LiteralPath $dir) { throw "worktree already exists: $dir" }

Push-Location $repo
try {
    $existing = git branch --list $branch
    if ($existing) {
        git worktree add $dir $branch
    } else {
        git worktree add $dir -b $branch
    }
    if ($LASTEXITCODE -ne 0) { throw "git worktree add failed" }
    Write-Host "created $dir on $branch"
    Write-Host "next: cd `"$dir`"; read .agents/parallel/lanes.md; edit only $($item.owns -join ', ')"
} finally {
    Pop-Location
}
