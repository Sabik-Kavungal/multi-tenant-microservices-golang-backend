# Docker Setup Guide for Catalog Service

This guide explains how to build and run the catalog service with PostgreSQL and Kong API Gateway using Docker.

## Prerequisites

- Docker Desktop installed and running
- Docker Compose installed (comes with Docker Desktop)

## Quick Start

### 1. Build and Start All Services

```bash
docker-compose up -d --build
```

This will:
- Build PostgreSQL database container
- Build Kong API Gateway container
- Build catalog-service container
- Run database migrations automatically
- Start all services

### 2. Check Service Status

```bash
docker-compose ps
```

### 3. View Logs

```bash
# View all logs
docker-compose logs -f

# View catalog-service logs only
docker-compose logs -f catalog-service

# View PostgreSQL logs
docker-compose logs -f postgres

# View Kong logs
docker-compose logs -f kong
```

## Service Endpoints

### Direct Service Access (for testing)
- **Catalog Service**: http://localhost:8083
- **PostgreSQL**: localhost:5433
- **Kong Admin API**: http://localhost:8001
- **pgAdmin**: http://localhost:5051

### Through Kong Gateway (for production)
- **Kong Proxy**: http://localhost:8000
- **Catalog API**: http://localhost:8000/api/v1/tenants/{tenant_id}/catalog

## Database Setup

### Migrations
Migrations are automatically run when PostgreSQL container starts for the first time:
- `001_auth_schema.sql` - Auth service tables
- `002_catalog_schema.sql` - Catalog service tables

### Accessing PostgreSQL

```bash
# Connect via Docker
docker exec -it saas-postgres psql -U postgres -d saas_db

# Or use pgAdmin web interface
# URL: http://localhost:5051
# Email: admin@example.com
# Password: admin
```

## Kong Configuration

Kong is configured in DB-less mode using declarative configuration:
- Config file: `kong/kong.yml`
- Catalog service routes: `/api/v1/tenants/*`
- JWT authentication enabled
- CORS configured for all origins

## Environment Variables

Create a `.env` file in the root directory:

```env
# Database
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
POSTGRES_DB=saas_db
POSTGRES_PORT=5433

# JWT
JWT_SECRET=your-super-secret-jwt-key-change-in-production

# Environment
ENVIRONMENT=development
```

## Troubleshooting

### Service Won't Start

1. Check if ports are already in use:
```bash
# Windows
netstat -ano | findstr :8083
netstat -ano | findstr :5433
netstat -ano | findstr :8000

# Linux/Mac
lsof -i :8083
lsof -i :5433
lsof -i :8000
```

2. Check container logs:
```bash
docker-compose logs catalog-service
```

### Database Connection Issues

1. Ensure PostgreSQL is healthy:
```bash
docker-compose ps postgres
```

2. Check database logs:
```bash
docker-compose logs postgres
```

3. Verify connection string in catalog-service:
```bash
docker-compose exec catalog-service env | grep DATABASE_URL
```

### Kong Not Routing Requests

1. Check Kong health:
```bash
curl http://localhost:8001/status
```

2. Verify Kong configuration:
```bash
curl http://localhost:8001/config
```

3. Check Kong logs:
```bash
docker-compose logs kong
```

## Rebuilding Services

### Rebuild Catalog Service Only
```bash
docker-compose build catalog-service
docker-compose up -d catalog-service
```

### Rebuild All Services
```bash
docker-compose build --no-cache
docker-compose up -d
```

## Stopping Services

```bash
# Stop all services
docker-compose down

# Stop and remove volumes (WARNING: deletes database data)
docker-compose down -v
```

## Health Checks

### Catalog Service Health
```bash
curl http://localhost:8083/api/v1/health
```

### Through Kong
```bash
curl http://localhost:8000/api/v1/tenants/{tenant_id}/catalog/health
```

## Development Workflow

1. Make code changes
2. Rebuild service: `docker-compose build catalog-service`
3. Restart service: `docker-compose restart catalog-service`
4. Check logs: `docker-compose logs -f catalog-service`

## Production Considerations

1. **Change JWT_SECRET** in `.env` file
2. **Use strong PostgreSQL password**
3. **Enable SSL** for database connections
4. **Configure Kong** with proper rate limiting
5. **Set up monitoring** and logging
6. **Use secrets management** for sensitive data
7. **Configure backup** strategy for PostgreSQL
