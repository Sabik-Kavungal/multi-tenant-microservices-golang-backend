# Build Catalog Service Step by Step
# Run this script after restarting Docker Desktop if you encounter connection issues

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Building Catalog Service Step by Step" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# Step 1: Build the catalog-service Docker image
Write-Host "Step 1: Building catalog-service Docker image..." -ForegroundColor Yellow
docker-compose build catalog-service
if ($LASTEXITCODE -ne 0) {
    Write-Host "Error: Failed to build catalog-service image" -ForegroundColor Red
    exit 1
}
Write-Host "✓ Catalog-service image built successfully" -ForegroundColor Green
Write-Host ""

# Step 2: Start PostgreSQL (which automatically runs the migration)
Write-Host "Step 2: Starting PostgreSQL container..." -ForegroundColor Yellow
docker-compose up -d postgres
if ($LASTEXITCODE -ne 0) {
    Write-Host "Error: Failed to start PostgreSQL" -ForegroundColor Red
    exit 1
}

Write-Host "Waiting for PostgreSQL to be healthy..." -ForegroundColor Yellow
$maxAttempts = 30
$attempt = 0
do {
    Start-Sleep -Seconds 2
    $health = docker inspect --format='{{.State.Health.Status}}' saas-postgres 2>$null
    $attempt++
    if ($attempt -ge $maxAttempts) {
        Write-Host "Warning: PostgreSQL health check timeout" -ForegroundColor Yellow
        break
    }
} while ($health -ne "healthy")

if ($health -eq "healthy") {
    Write-Host "✓ PostgreSQL is healthy" -ForegroundColor Green
} else {
    Write-Host "⚠ PostgreSQL started but health check incomplete" -ForegroundColor Yellow
}

Write-Host "Waiting 5 seconds for migration to complete..." -ForegroundColor Yellow
Start-Sleep -Seconds 5

# Verify tables were created
Write-Host "Verifying migration (checking for catalog tables)..." -ForegroundColor Yellow
$tables = docker exec saas-postgres psql -U postgres -d saas_db -t -c "SELECT tablename FROM pg_tables WHERE schemaname='public' AND tablename IN ('categories', 'offerings', 'resources');" 2>$null
if ($tables -match "categories|offerings|resources") {
    Write-Host "✓ Migration completed - Catalog tables created" -ForegroundColor Green
} else {
    Write-Host "⚠ Could not verify tables (they may still be creating)" -ForegroundColor Yellow
}
Write-Host ""

# Step 3: Start the catalog-service container
Write-Host "Step 3: Starting catalog-service container..." -ForegroundColor Yellow
docker-compose up -d catalog-service
if ($LASTEXITCODE -ne 0) {
    Write-Host "Error: Failed to start catalog-service" -ForegroundColor Red
    exit 1
}
Write-Host "✓ Catalog-service container started" -ForegroundColor Green
Write-Host ""

# Final status
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Build Complete!" -ForegroundColor Green
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Service Status:" -ForegroundColor Cyan
docker-compose ps catalog-service postgres
Write-Host ""
Write-Host "Service Endpoints:" -ForegroundColor Cyan
Write-Host "  - Catalog Service: http://localhost:8083" -ForegroundColor White
Write-Host "  - PostgreSQL: localhost:5433" -ForegroundColor White
Write-Host ""
Write-Host "View logs:" -ForegroundColor Cyan
Write-Host "  docker-compose logs -f catalog-service" -ForegroundColor White
Write-Host ""
