# Run / Rerun Booking migration (001_create_bookings.sql) against Postgres in Docker
# Idempotent (IF NOT EXISTS): safe to rerun. For drop+recreate, use .\replace-booking-migration.ps1
# Requires: Postgres container "saas-postgres" running. Start with: docker compose up -d postgres

$ErrorActionPreference = "Stop"
$migrationPath = ".\booking-service\migrations\001_create_bookings.sql"
$container = "saas-postgres"

if (-not (Test-Path $migrationPath)) {
    Write-Host "Error: Migration not found at $migrationPath. Run from repo root." -ForegroundColor Red
    exit 1
}

$running = docker inspect -f '{{.State.Running}}' $container 2>$null
if ($running -ne "true") {
    Write-Host "Starting Postgres..." -ForegroundColor Yellow
    docker compose up -d postgres
    Write-Host "Waiting for Postgres to be ready..." -ForegroundColor Yellow
    Start-Sleep -Seconds 5
}

Write-Host "Running booking migration (001_create_bookings.sql) on saas-postgres..." -ForegroundColor Cyan
Get-Content $migrationPath -Raw | docker exec -i $container psql -U postgres -d saas_db -v ON_ERROR_STOP=1

if ($LASTEXITCODE -eq 0) {
    Write-Host "Booking migration completed." -ForegroundColor Green
} else {
    Write-Host "Migration reported errors (e.g. objects already exist). Check output above." -ForegroundColor Yellow
}
