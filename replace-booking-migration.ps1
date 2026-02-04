# Replace booking schema: DROP booking CASCADE, then rerun 001_create_bookings.sql
# Use when you want a clean slate (all booking data removed) and a fresh schema/table.
# Requires: Postgres container "saas-postgres" running.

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

Write-Host "Dropping booking schema (CASCADE)..." -ForegroundColor Yellow
$drop = "DROP SCHEMA IF EXISTS booking CASCADE;"
$drop | docker exec -i $container psql -U postgres -d saas_db -v ON_ERROR_STOP=1
if ($LASTEXITCODE -ne 0) {
    Write-Host "Drop failed. Check output above." -ForegroundColor Red
    exit 1
}

Write-Host "Rerunning booking migration (001_create_bookings.sql)..." -ForegroundColor Cyan
Get-Content $migrationPath -Raw | docker exec -i $container psql -U postgres -d saas_db -v ON_ERROR_STOP=1

if ($LASTEXITCODE -eq 0) {
    Write-Host "Replace complete: booking schema dropped and recreated." -ForegroundColor Green
} else {
    Write-Host "Migration reported errors. Check output above." -ForegroundColor Red
    exit 1
}
