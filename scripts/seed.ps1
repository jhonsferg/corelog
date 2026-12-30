# Seeds the CoreLog database through cmd/seed.
#
#   $env:SEED_PASSWORD = "..."; .\scripts\seed.ps1 --scenario demo
#
# SEED_PASSWORD is required and is never printed. All other arguments are
# forwarded to cmd/seed unchanged.
$ErrorActionPreference = "Stop"

if (-not $env:SEED_PASSWORD) {
    Write-Host "SEED_PASSWORD is required: set the password of the test accounts." -ForegroundColor Red
    exit 1
}

$root = Split-Path -Parent $PSScriptRoot
Push-Location $root
try {
    Write-Host "==> Seeding the CoreLog database..." -ForegroundColor Cyan
    & go run ./cmd/seed @args
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}
finally {
    Pop-Location
}
