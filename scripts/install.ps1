# Quick install of CoreLog with Docker Compose (docker-compose.yaml), for Windows PowerShell 7 and Docker Desktop.
# Run it from anywhere:
#   pwsh -File scripts/install.ps1
#
# First run: creates .env from .env.example and generates the secrets (database password, JWT secret and the two
# encryption keys). A secret that already has a value is never changed, so running it again is safe. Then it builds
# and starts db, migrate, api and ui, and waits until the API is ready. Environment variables such as
# CORELOG_WEB_PORT or COMPOSE_PROJECT_NAME override the values of .env.
$ErrorActionPreference = 'Stop'

$root = Split-Path -Parent $PSScriptRoot
Set-Location -LiteralPath $root

if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
    throw 'docker was not found. Install Docker Desktop and start it.'
}
docker compose version *> $null
if ($LASTEXITCODE -ne 0) {
    throw 'The Docker Compose v2 plugin was not found (docker compose version failed).'
}

$utf8 = [System.Text.UTF8Encoding]::new($false)

if (-not (Test-Path -LiteralPath '.env')) {
    Copy-Item -LiteralPath '.env.example' -Destination '.env'
    Write-Host 'Created .env from .env.example.'
}

function New-RandomHex([int]$Bytes) {
    $buffer = [byte[]]::new($Bytes)
    [System.Security.Cryptography.RandomNumberGenerator]::Fill($buffer)
    return -join ($buffer | ForEach-Object { $_.ToString('x2') })
}

function New-RandomBase64([int]$Bytes) {
    $buffer = [byte[]]::new($Bytes)
    [System.Security.Cryptography.RandomNumberGenerator]::Fill($buffer)
    return [Convert]::ToBase64String($buffer)
}

# Set-IfEmpty KEY VALUE: writes KEY=VALUE into .env unless KEY already has a value.
function Set-IfEmpty([string]$Key, [string]$Value) {
    $lines = @(Get-Content -LiteralPath '.env')
    if ($lines | Where-Object { $_ -match "^$Key=." }) {
        return
    }
    $found = $false
    $updated = @(foreach ($line in $lines) {
        if ($line -match "^$Key=") {
            $found = $true
            "$Key=$Value"
        } else {
            $line
        }
    })
    if (-not $found) {
        $updated += "$Key=$Value"
    }
    [System.IO.File]::WriteAllLines((Join-Path $root '.env'), $updated, $utf8)
    Write-Host "Generated $Key."
}

Set-IfEmpty 'DB_PASSWORD' (New-RandomHex 24)
Set-IfEmpty 'JWT_SECRET' (New-RandomHex 32)
Set-IfEmpty 'TWO_FACTOR_ENCRYPTION_KEY' (New-RandomBase64 32)
Set-IfEmpty 'APP_ENCRYPTION_KEY' (New-RandomBase64 32)

Write-Host 'Building and starting the stack (the first build takes several minutes)...'
docker compose up -d --build --wait
if ($LASTEXITCODE -ne 0) {
    throw 'docker compose up failed. Run: docker compose logs api migrate'
}

function Get-EnvValue([string]$Key, [string]$Default) {
    $fromProcess = [Environment]::GetEnvironmentVariable($Key)
    if ($fromProcess) { return $fromProcess }
    $line = Get-Content -LiteralPath '.env' | Where-Object { $_ -match "^$Key=." } | Select-Object -First 1
    if ($line) { return $line.Substring($Key.Length + 1) }
    return $Default
}

$port = Get-EnvValue 'CORELOG_WEB_PORT' '5173'
$url = Get-EnvValue 'CORELOG_PUBLIC_URL' "http://localhost:$port"

@"

CoreLog is running at $url

First administrator: open the address above and register the first account. The first account created on an empty
installation becomes the platform administrator; later accounts are ordinary users. Do this before anyone else can
reach the site.

Useful commands (run from $root):
  docker compose ps                 status of the services
  docker compose logs -f api        API logs
  docker compose down               stop (keeps the data volumes)
  docker compose down -v            stop and DELETE all data (database, attachments, avatars, logos, imports)

Video meetings are disabled until LIVEKIT_URL, LIVEKIT_API_KEY and LIVEKIT_API_SECRET are set in .env
(see docs/meetings.md), then run: docker compose up -d
"@ | Write-Host
