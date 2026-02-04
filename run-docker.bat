@echo off
cd /d "%~dp0"
echo Starting Docker Compose...
docker compose up -d
if %errorlevel% equ 0 (
    echo.
    echo Services started.
    docker compose ps
    echo.
    echo Catalog health: http://localhost:8083/api/v1/health
) else (
    echo.
    echo If Docker fails: start Docker Desktop, then run this again from CMD or by double-clicking.
)
pause
