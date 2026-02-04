@echo off
REM Build and run Docker containers for Catalog Service

echo Building and starting Docker containers...

docker-compose up -d --build

echo Waiting for services to be healthy...
timeout /t 10 /nobreak >nul

echo.
echo Service Status:
docker-compose ps

echo.
echo Services started!
echo.
echo Service Endpoints:
echo   - Catalog Service: http://localhost:8083
echo   - Kong Gateway: http://localhost:8000
echo   - Kong Admin: http://localhost:8001
echo   - PostgreSQL: localhost:5433
echo   - pgAdmin: http://localhost:5051
echo.
echo View logs: docker-compose logs -f catalog-service
echo Stop services: docker-compose down

pause
