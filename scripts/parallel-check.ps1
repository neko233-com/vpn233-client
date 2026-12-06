param(
    [Parameter(Mandatory = $true)]
    [string]$Lane,
    [switch]$SkipTests
)

$ErrorActionPreference = "Stop"
$repo = Split-Path -Parent $PSScriptRoot
$configPath = Join-Path $repo ".agents\parallel\lanes.json"
if (-not (Test-Path -LiteralPath $configPath)) {
    throw "lane config not found: $configPath"
}

$config = Get-Content -LiteralPath $configPath -Raw | ConvertFrom-Json
$item = $config.lanes | Where-Object { $_.id -eq $Lane } | Select-Object -First 1
if ($null -eq $item) {
    throw "unknown lane: $Lane"
}

Push-Location $repo
try {
    $changed = @(git status --porcelain -uall | ForEach-Object {
        $line = $_
        if ($line.Length -lt 4) { return }
        $path = $line.Substring(3).Trim()
        if ($path -match " -> ") { $path = ($path -split " -> ")[-1] }
        $path -replace "\\", "/"
    } | Where-Object { $_ })

    if ($item.owns -notcontains "*") {
        $bad = @()
        foreach ($path in $changed) {
            $owned = $false
            foreach ($own in $item.owns) {
                $o = $own -replace "\\", "/"
                if ($o.EndsWith("/")) {
                    if ($path.StartsWith($o)) { $owned = $true; break }
                } elseif ($path -eq $o) {
                    $owned = $true; break
                }
            }
            if (-not $owned) { $bad += $path }
        }
        if ($bad.Count -gt 0) {
            throw ("lane {0} touched files outside its ownership:`n  {1}" -f $Lane, ($bad -join "`n  "))
        }
    }

    Write-Host ("lane {0} ({1}) changed {2} file(s)" -f $item.id, $item.name, $changed.Count)
    if ($changed.Count -gt 0) { $changed | ForEach-Object { Write-Host "  $_" } }

    if (-not $SkipTests) {
        & go test ./...
        if ($LASTEXITCODE -ne 0) { throw "go test failed" }

        & go tool mygo vet .
        if ($LASTEXITCODE -ne 0) { throw "mygo vet failed" }

        $env:OPENSPEC_CONCURRENCY = "32"
        & openspec validate --all --strict --concurrency 32
        if ($LASTEXITCODE -ne 0) { throw "openspec validate failed" }
    }

    Write-Host "lane $Lane gate passed"
} finally {
    Pop-Location
}
