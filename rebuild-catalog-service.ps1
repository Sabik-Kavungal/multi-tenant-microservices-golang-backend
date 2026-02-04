# Rebuild and restart catalog-service
# Run: .\rebuild-catalog-service.ps1

$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot

Write-Host "Rebuilding catalog-service (no cache)..." -ForegroundColor Cyan
docker-compose build --no-cache catalog-service
if ($LASTEXITCODE -ne 0) {
    Write-Host "Build failed. Ensure Docker Desktop is running." -ForegroundColor Red
    exit 1
}

Write-Host "Recreating catalog-service container..." -ForegroundColor Cyan
docker-compose up -d --force-recreate catalog-service

Write-Host "Done. Logs: docker logs catalog-service --tail 20" -ForegroundColor Green
