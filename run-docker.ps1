# Run Docker Compose - use in PowerShell or CMD (e.g. outside Cursor)
# Ensure Docker Desktop is running first.

Set-Location $PSScriptRoot

Write-Host "Starting Docker Compose..." -ForegroundColor Cyan
docker compose up -d

if ($LASTEXITCODE -eq 0) {
    Write-Host "`nServices started. Check status:" -ForegroundColor Green
    docker compose ps
    Write-Host "`nCatalog health: http://localhost:8083/api/v1/health" -ForegroundColor Yellow
} else {
    Write-Host "`nIf you see 'Access is denied' or pipe errors: run this script in a normal PowerShell/CMD (not inside Cursor) and ensure Docker Desktop is running." -ForegroundColor Red
}
