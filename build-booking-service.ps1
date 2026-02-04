# Build Booking Service
# Run from repo root. If you get "Access is denied" on .docker\buildx\.lock, restart Docker Desktop and retry.

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Building Booking Service" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

Write-Host "Building booking-service Docker image..." -ForegroundColor Yellow
docker compose build booking-service
if ($LASTEXITCODE -ne 0) {
    Write-Host "Error: Failed to build booking-service image" -ForegroundColor Red
    Write-Host "Tip: If you saw 'Access is denied' on .docker\buildx\.lock, restart Docker Desktop and run again." -ForegroundColor Yellow
    exit 1
}
Write-Host "Booking-service image built successfully" -ForegroundColor Green
Write-Host ""

Write-Host "To run: docker compose up -d postgres && docker compose up -d booking-service" -ForegroundColor Cyan
Write-Host "Health: http://localhost:8084/api/v1/health" -ForegroundColor White
