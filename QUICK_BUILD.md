# Quick Docker Build Guide

## Step 1: Start Docker Desktop
- Open Docker Desktop application
- Wait until it shows "Docker Desktop is running" in the system tray

## Step 2: Build Catalog Service

### Option A: Build only catalog-service
```bash
docker-compose build catalog-service
```

### Option B: Build and start all services
```bash
docker-compose up -d --build
```

### Option C: Use the build script (Windows)
```bash
build-docker.bat
```

## Step 3: Verify Build
```bash
docker images | findstr catalog-service
```

## Step 4: Start Services
```bash
docker-compose up -d
```

## Step 5: Check Status
```bash
docker-compose ps
```

## Step 6: View Logs
```bash
docker-compose logs -f catalog-service
```

## Troubleshooting

### If "Access is denied" error:
1. Make sure Docker Desktop is running
2. Run PowerShell/CMD as Administrator
3. Restart Docker Desktop

### If port conflicts:
```bash
# Check what's using the ports
netstat -ano | findstr :8083
netstat -ano | findstr :5433
netstat -ano | findstr :8000
```

### Clean build (if needed):
```bash
docker-compose down
docker-compose build --no-cache catalog-service
docker-compose up -d
```
