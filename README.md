# SaaS Platform - Microservices Architecture

A production-ready Golang microservices project using Clean Architecture principles.

## 🏗️ Architecture

This project follows **Clean Architecture** with the following layers:

- **Handler Layer**: HTTP request/response handling
- **Service Layer**: Business logic
- **Repository Layer**: Data access
- **Model Layer**: Domain entities
- **DTO Layer**: Data transfer objects

## 📦 Microservices

| Service | Port | Database | Description |
|---------|------|----------|-------------|
| auth-service | 8081 | PostgreSQL | Authentication & authorization (JWT) |
| tenant-service | 8082 | PostgreSQL | Tenant management |
| catalog-service | 8083 | PostgreSQL | Product catalog |
| booking-service | 8084 | PostgreSQL | Booking management |
| queue-service | 8085 | MongoDB | Queue & token management |
| payment-service | 8086 | PostgreSQL | Payment processing |
| ai-service | 8087 | MongoDB | AI/ML predictions (wait time, slot recommendations) |

## 🚀 Quick Start

### Prerequisites

- Docker & Docker Compose
- Go 1.21+ (for local development)

### 1. Clone and Setup

```bash
# Clone the repository
git clone <repository-url>
cd SaaS

# Copy environment file
cp .env.example .env

# Edit .env with your configuration (optional)
# Default values are provided for development
```

### 2. Start All Services

```bash
# Build and start all services
docker-compose up -d

# View logs
docker-compose logs -f

# View logs for specific service
docker-compose logs -f auth-service
```

### 3. Verify Services

```bash
# Check all services are running
docker-compose ps

# Test health endpoints
curl http://localhost:8081/api/v1/health
curl http://localhost:8082/api/v1/health
curl http://localhost:8083/api/v1/health
curl http://localhost:8084/api/v1/health
curl http://localhost:8085/api/v1/health
curl http://localhost:8086/api/v1/health
curl http://localhost:8087/api/v1/health
```

## 🔌 API Gateway (Kong)

Kong API Gateway is configured to route requests to all microservices.

### Kong Endpoints

- **Proxy**: `http://localhost:8000`
- **Admin API**: `http://localhost:8001`

### Access Services via Kong

```bash
# Auth service via Kong
curl http://localhost:8000/api/v1/auth/register
curl http://localhost:8000/api/v1/auth/login

# Health checks (access directly on service ports, not via Kong)
curl http://localhost:8081/api/v1/health
curl http://localhost:8082/api/v1/health
```

### Kong Admin API

```bash
# List services
curl http://localhost:8001/services

# List routes
curl http://localhost:8001/routes
```

## 📡 Request Flow

```
Client Request
    ↓
Kong API Gateway (port 8000)
    ↓
Route Matching
    ↓
Microservice (ports 8081-8087)
    ↓
Handler → Service → Repository → Database
    ↓
Response
```

## 🔐 Auth Service API

The `auth-service` is fully implemented with the following endpoints:

### Register

```bash
curl -X POST http://localhost:8081/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123",
    "first_name": "John",
    "last_name": "Doe"
  }'
```

### Login

```bash
curl -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'
```

Response:
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "uuid-refresh-token",
  "token_type": "Bearer",
  "expires_in": 86400
}
```

### Refresh Token

```bash
curl -X POST http://localhost:8081/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{
    "refresh_token": "your-refresh-token"
  }'
```

## 🤖 AI Service API

The `ai-service` provides ML-powered predictions for wait times and slot recommendations.

### Predict Wait Time

```bash
curl -X POST http://localhost:8087/api/v1/predict-wait-time \
  -H "Content-Type: application/json" \
  -d '{
    "service_type": "consultation",
    "time_of_day": 14,
    "day_of_week": 1,
    "current_queue_length": 3
  }'
```

Response:
```json
{
  "predicted_wait_time_minutes": 45.5,
  "service_type": "consultation",
  "confidence": "high"
}
```

### Recommend Slot

```bash
curl -X POST http://localhost:8087/api/v1/recommend-slot \
  -H "Content-Type: application/json" \
  -d '{
    "service_type": "checkup",
    "preferred_date": "2024-01-15",
    "preferred_time_range": [10, 14],
    "duration_minutes": 30,
    "flexibility_hours": 2
  }'
```

Response:
```json
{
  "recommended_time": "2024-01-15T11:00:00",
  "predicted_wait_time_minutes": 15.0,
  "service_type": "checkup",
  "confidence": "high"
}
```

### Access via Kong

```bash
# Predict wait time via Kong
curl -X POST http://localhost:8000/api/v1/predict-wait-time \
  -H "Content-Type: application/json" \
  -d '{"service_type": "consultation", "time_of_day": 14, "day_of_week": 1, "current_queue_length": 3}'

# Recommend slot via Kong
curl -X POST http://localhost:8000/api/v1/recommend-slot \
  -H "Content-Type: application/json" \
  -d '{"service_type": "checkup", "preferred_date": "2024-01-15", "duration_minutes": 30}'
```

## 🗄️ Database Setup

### PostgreSQL

The database schema is automatically initialized from migrations in `auth-service/migrations/`.

To manually connect:

```bash
docker exec -it saas-postgres psql -U postgres -d saas_db
```

### MongoDB

To connect to MongoDB:

```bash
docker exec -it saas-mongodb mongosh -u admin -p admin
```

## 🛠️ Development

### Local Development (without Docker)

1. **Setup databases** (PostgreSQL, MongoDB, Redis)

2. **Update .env** with local database URLs

3. **Run migrations**:
   ```bash
   psql -U postgres -d saas_db -f auth-service/migrations/001_init_schema.sql
   ```

4. **Run service**:
   ```bash
   cd auth-service
   go run main.go
   ```

### Project Structure

```
.
├── auth-service/          # Fully implemented
│   ├── cmd/
│   ├── internal/
│   │   ├── handler/       # HTTP handlers
│   │   ├── service/       # Business logic
│   │   ├── repository/    # Data access
│   │   ├── model/         # Domain models
│   │   └── dto/           # Data transfer objects
│   ├── config/            # Configuration
│   ├── routes/            # Route definitions
│   ├── migrations/        # Database migrations
│   ├── main.go
│   └── Dockerfile
├── tenant-service/        # Skeleton (ready for implementation)
├── catalog-service/       # Skeleton
├── booking-service/       # Skeleton
├── queue-service/         # Skeleton
├── payment-service/       # Skeleton
├── kong/                  # Kong configuration
│   └── kong.yml
├── docker-compose.yml
├── go.mod
└── README.md
```

## 🔧 Configuration

All services use environment variables for configuration. Key variables:

- `PORT`: Service port (defaults: 8081-8086)
- `ENVIRONMENT`: `development` or `production`
- `DATABASE_URL`: PostgreSQL connection string
- `MONGODB_URL`: MongoDB connection string (queue-service)
- `JWT_SECRET`: Secret key for JWT signing
- `JWT_EXPIRATION_HOURS`: JWT expiration time

## 📝 Code Quality

- ✅ Clean Architecture separation
- ✅ Structured logging (zap)
- ✅ Context propagation
- ✅ Error handling
- ✅ Graceful shutdown
- ✅ Health check endpoints
- ✅ Docker multi-stage builds

## 🚧 Next Steps

1. **Implement remaining services** following the `auth-service` pattern
2. **Add authentication middleware** for protected routes
3. **Implement service-to-service communication** (if needed)
4. **Add OpenAPI/Swagger documentation**
5. **Add unit and integration tests**
6. **Configure CI/CD pipeline**
7. **Add monitoring and observability** (Prometheus, Grafana)

## 🐛 Troubleshooting

### Services not starting

```bash
# Check service logs
docker-compose logs <service-name>

# Check database connectivity
docker-compose exec <service-name> ping postgres
```

### Kong not routing

```bash
# Check Kong status
curl http://localhost:8001/status

# Reload Kong configuration
docker-compose restart kong
```

### Database connection issues

```bash
# Verify database is healthy
docker-compose ps

# Check database logs
docker-compose logs postgres
```

## 📄 License

[Your License Here]

## 👥 Contributors

[Your Team Here]
