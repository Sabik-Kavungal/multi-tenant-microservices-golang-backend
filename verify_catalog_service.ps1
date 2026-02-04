# Catalog Service Restart and Verification Script
# Run this script after applying the fixes

Write-Host "=== Catalog Service Fix Verification ===" -ForegroundColor Cyan
Write-Host ""

# Check if Docker is running
Write-Host "1. Checking Docker status..." -ForegroundColor Yellow
$dockerRunning = docker ps 2>&1
if ($LASTEXITCODE -ne 0) {
    Write-Host "   ERROR: Docker Desktop is not running or not accessible" -ForegroundColor Red
    Write-Host "   Please start Docker Desktop and try again" -ForegroundColor Red
    exit 1
}
Write-Host "   Docker is running" -ForegroundColor Green
Write-Host ""

# Check if catalog-service container exists
Write-Host "2. Checking catalog-service container..." -ForegroundColor Yellow
$container = docker ps -a --filter "name=catalog-service" --format "{{.Names}}"
if ($container -eq "catalog-service") {
    Write-Host "   Container found: catalog-service" -ForegroundColor Green
} else {
    Write-Host "   WARNING: catalog-service container not found" -ForegroundColor Yellow
}
Write-Host ""

# Restart the service
Write-Host "3. Restarting catalog-service..." -ForegroundColor Yellow
docker restart catalog-service
if ($LASTEXITCODE -eq 0) {
    Write-Host "   Service restarted successfully" -ForegroundColor Green
} else {
    Write-Host "   WARNING: Could not restart service (Docker Desktop may need to be restarted)" -ForegroundColor Yellow
}
Write-Host ""

# Wait for service to start
Write-Host "4. Waiting for service to start (5 seconds)..." -ForegroundColor Yellow
Start-Sleep -Seconds 5
Write-Host ""

# Check service logs
Write-Host "5. Recent service logs (last 30 lines):" -ForegroundColor Yellow
Write-Host "   " -NoNewline
docker logs catalog-service --tail 30 2>&1 | ForEach-Object {
    if ($_ -match "error|Error|ERROR|failed|Failed|FAILED") {
        Write-Host $_ -ForegroundColor Red
    } elseif ($_ -match "Starting|started|ready|Ready") {
        Write-Host $_ -ForegroundColor Green
    } else {
        Write-Host $_
    }
}
Write-Host ""

# Verify database tables
Write-Host "6. Verifying database tables..." -ForegroundColor Yellow
$tables = docker exec saas-postgres psql -U postgres -d saas_db -t -c "SELECT tablename FROM pg_tables WHERE schemaname = 'public' AND tablename IN ('categories', 'offerings', 'resources');" 2>&1
if ($tables -match "categories") {
    Write-Host "   ✅ categories table exists" -ForegroundColor Green
} else {
    Write-Host "   ❌ categories table NOT found" -ForegroundColor Red
}
if ($tables -match "offerings") {
    Write-Host "   ✅ offerings table exists" -ForegroundColor Green
}
if ($tables -match "resources") {
    Write-Host "   ✅ resources table exists" -ForegroundColor Green
}
Write-Host ""

# Check service health
Write-Host "7. Checking service health endpoint..." -ForegroundColor Yellow
try {
    $health = Invoke-WebRequest -Uri "http://localhost:8083/api/v1/health" -TimeoutSec 5 -UseBasicParsing 2>&1
    if ($health.StatusCode -eq 200) {
        Write-Host "   ✅ Service is healthy and responding" -ForegroundColor Green
    } else {
        Write-Host "   ⚠️  Service responded with status: $($health.StatusCode)" -ForegroundColor Yellow
    }
} catch {
    Write-Host "   ⚠️  Could not reach health endpoint: $_" -ForegroundColor Yellow
    Write-Host "   This might be normal if the service is still starting up" -ForegroundColor Yellow
}
Write-Host ""

Write-Host "=== Verification Complete ===" -ForegroundColor Cyan
Write-Host ""
Write-Host "Next steps:" -ForegroundColor Yellow
Write-Host "1. Test the API endpoints that were failing" -ForegroundColor White
Write-Host "2. Check logs if errors persist: docker logs catalog-service --tail 100" -ForegroundColor White
Write-Host "3. Review verify_catalog_fix.md for detailed information" -ForegroundColor White
