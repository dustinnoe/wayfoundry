<#
.SYNOPSIS
    Compiles the Simverse Incident Response WayFoundry application, runs release checks,
    and builds the self-contained single-executable web console (simops-web.exe).

.EXAMPLE
    .\docs\examples\simverse-incident-response\build-web.ps1
    .\docs\examples\simverse-incident-response\build-web.ps1 -Environment openai
#>
[CmdletBinding()]
param(
    [string]$Environment = "",
    [string]$Output = "",
    [string]$WayfoundryBin = ""
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$RepoDir = $PSScriptRoot
if ([string]::IsNullOrWhiteSpace($Output)) {
    $Output = Join-Path $RepoDir "simops-web.exe"
}

# Locate wayfoundry CLI binary.
if ([string]::IsNullOrWhiteSpace($WayfoundryBin)) {
    $candidates = @(
        (Join-Path $RepoDir "..\..\..\wayfoundry\wayfoundry.exe"),
        (Join-Path $RepoDir "..\..\..\wayfoundry.exe"),
        "wayfoundry.exe",
        "wayfoundry"
    )
    foreach ($c in $candidates) {
        if (Test-Path -LiteralPath $c) {
            $WayfoundryBin = (Resolve-Path -LiteralPath $c).Path
            break
        }
        $cmd = Get-Command $c -ErrorAction SilentlyContinue
        if ($cmd) {
            $WayfoundryBin = $cmd.Source
            break
        }
    }
}
if ([string]::IsNullOrWhiteSpace($WayfoundryBin)) {
    throw "Could not find wayfoundry CLI binary. Build it first via: go -C wayfoundry build -o wayfoundry.exe ./cmd/wayfoundry"
}

Write-Host "[1/3] Checking WayFoundry graphs, tools, contracts, and bindings..." -ForegroundColor Cyan
$checkArgs = @("check", "--repo", $RepoDir, "--release")
if (-not [string]::IsNullOrWhiteSpace($Environment)) {
    $checkArgs += @("--environment", $Environment)
}
$prevPref = $ErrorActionPreference
$ErrorActionPreference = "Continue"
& $WayfoundryBin @checkArgs *> $null
$checkCode = $LASTEXITCODE
$ErrorActionPreference = $prevPref

if ($checkCode -ne 0) {
    Write-Host "      Generated artifacts need compile; running wayfoundry compile..." -ForegroundColor Yellow
    $compileArgs = @("compile", "--repo", $RepoDir)
    if (-not [string]::IsNullOrWhiteSpace($Environment)) {
        $compileArgs += @("--environment", $Environment)
    }
    & $WayfoundryBin @compileArgs
    if ($LASTEXITCODE -ne 0) {
        throw "wayfoundry compile failed (exit $LASTEXITCODE)"
    }
}

Write-Host "[2/3] Verifying WayFoundry release boundary check..." -ForegroundColor Cyan
& $WayfoundryBin @checkArgs
if ($LASTEXITCODE -ne 0) {
    throw "wayfoundry check --release failed (exit $LASTEXITCODE)"
}

Write-Host "[3/3] Building single-executable web console ($Output)..." -ForegroundColor Cyan
go -C $RepoDir build -o $Output ./cmd/simops-web
if ($LASTEXITCODE -ne 0) {
    throw "go build ./cmd/simops-web failed (exit $LASTEXITCODE)"
}

$sizeMB = [Math]::Round((Get-Item -LiteralPath $Output).Length / 1MB, 1)
Write-Host ""
Write-Host "Built standalone executable: $Output ($sizeMB MB)" -ForegroundColor Green
Write-Host "Launch the WayFoundry x Simverse Web Console:" -ForegroundColor White
Write-Host "  `"$Output`" --open" -ForegroundColor Gray
Write-Host "  (Or pass --mock-llm for instant offline/no-Ollama demos)" -ForegroundColor DarkGray
