# Tenant Service

Production-ready multi-tenant Tenant (Organization/Business) Service for the Smart Service Booking & Queue Management Platform.

## 🏗️ Architecture

This service follows **Clean Architecture** principles with clear separation of concerns:

```
tenant-service/
├── cmd/                    # Application entry point (optional for CLI)
├── internal/
│   ├── handler/           # HTTP request/response handling
│   ├── service/           # Business logic layer
│   ├── repository/        # Data access layer
│   ├── model/             # Domain models
│   ├── dto/               # Data transfer objects
│   └── middleware/        # HTTP middleware (auth, tenant isolation)
├── config/                # Configuration management
├── routes/                # Route definitions
├── migrations/            # Database migrations
├── docs/                  # API documentation
├── main.go                # Application entry point
└── Dockerfile             # Container definition
```

### Layer Responsibilities

1. **Handler Layer**: Thin HTTP handlers that validate input, call service layer, and format responses
2. **Service Layer**: Business logic, validation, authorization checks
3. **Repository Layer**: Database operations, SQL queries
4. **Model Layer**: Domain entities matching database schema
5. **DTO Layer**: Request/response structures for API contracts

## 🔐 Security & Multi-Tenancy

### Tenant Isolation

- **JWT-Based**: Tenant ID is extracted from JWT claims (validated by Kong API Gateway)
- **Path Validation**: Request tenant ID from path parameter must match JWT tenant ID
- **Automatic Enforcement**: Middleware ensures users can only access their own tenant's data

### Authorization Rules

- **ADMIN Role Required**: Only users with `ADMIN` role can:
  - Update tenant details
  - Delete tenants
  - Update tenant settings
  - Update/delete staff

- **STAFF Role**: Can read tenant information and manage bookings/queue (handled by other services)

### JWT Integration

The service expects JWT to be validated by Kong API Gateway. JWT claims should include:
- `tenant_id`: UUID of the tenant
- `user_id`: UUID of the authenticated user
- `role`: User role (ADMIN, STAFF, CUSTOMER)

These are extracted from headers (`X-Tenant-ID`, `X-User-ID`, `X-User-Role`) set by Kong, or from Gin context if using AuthMiddleware.

## 📊 Database Schema

### Core Tables

1. **tenants**: Main tenant/business information
   - `id` (UUID, PK)
   - `name` (VARCHAR 255)
   - `type` (CLINIC, RESTAURANT, SALON, OTHER)
   - `owner_user_id` (UUID)
   - `status` (ACTIVE, SUSPENDED, DELETED)
   - `timezone` (VARCHAR 50)

2. **tenant_settings**: Configuration per tenant
   - `max_daily_bookings`
   - `allow_walkins`
   - `cancellation_window_minutes`
   - `queue_enabled`
   - `auto_assign_staff`

3. **tenant_working_hours**: Weekly schedule
   - Days 0-6 (Sunday-Saturday)
   - `open_time`, `close_time` (TIME)
   - `is_closed` (BOOLEAN)

4. **tenant_holidays**: Holiday/closure dates
   - `holiday_date` (DATE)
   - `reason` (TEXT)

5. **tenant_staff**: Staff assignments
   - `user_id` (UUID)
   - `designation` (ADMIN, STAFF)
   - `is_active` (BOOLEAN)

## 🚀 API Endpoints

### Base URL

```
/api/v1
```

### Tenant Management

#### Create Tenant
```http
POST /v1/tenants
```

**Request:**
```json
{
  "name": "Downtown Clinic",
  "type": "CLINIC",
  "owner_user_id": "550e8400-e29b-41d4-a716-446655440000",
  "timezone": "America/New_York"
}
```

**Response (201):**
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "name": "Downtown Clinic",
  "type": "CLINIC",
  "owner_user_id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "ACTIVE",
  "timezone": "America/New_York",
  "created_at": "2024-01-15T10:00:00Z",
  "updated_at": "2024-01-15T10:00:00Z"
}
```

#### Get Tenant
```http
GET /v1/tenants/{id}
```

#### Update Tenant (ADMIN only)
```http
PUT /v1/tenants/{id}
```

**Request:**
```json
{
  "name": "Downtown Medical Clinic",
  "status": "ACTIVE",
  "timezone": "America/New_York"
}
```

#### Delete Tenant (ADMIN only)
```http
DELETE /v1/tenants/{id}
```

### Settings Management

#### Get Settings
```http
GET /v1/tenants/{id}/settings
```

**Response:**
```json
{
  "tenant_id": "123e4567-e89b-12d3-a456-426614174000",
  "max_daily_bookings": 100,
  "allow_walkins": true,
  "cancellation_window_minutes": 60,
  "queue_enabled": true,
  "auto_assign_staff": false
}
```

#### Update Settings (ADMIN only)
```http
PUT /v1/tenants/{id}/settings
```

**Request:**
```json
{
  "max_daily_bookings": 150,
  "allow_walkins": false,
  "cancellation_window_minutes": 120
}
```

### Working Hours

#### Get Working Hours
```http
GET /v1/tenants/{id}/hours
```

**Response:**
```json
[
  {
    "id": "...",
    "tenant_id": "...",
    "day_of_week": 1,
    "open_time": "09:00",
    "close_time": "17:00",
    "is_closed": false
  },
  {
    "id": "...",
    "tenant_id": "...",
    "day_of_week": 0,
    "open_time": null,
    "close_time": null,
    "is_closed": true
  }
]
```

#### Update Working Hours
```http
PUT /v1/tenants/{id}/hours
```

**Request:**
```json
{
  "hours": [
    {
      "day_of_week": 1,
      "open_time": "09:00",
      "close_time": "17:00",
      "is_closed": false
    },
    {
      "day_of_week": 0,
      "is_closed": true
    }
  ]
}
```

### Holidays

#### Create Holiday
```http
POST /v1/tenants/{id}/holidays
```

**Request:**
```json
{
  "holiday_date": "2024-12-25",
  "reason": "Christmas Day"
}
```

#### Get Holidays
```http
GET /v1/tenants/{id}/holidays
```

#### Delete Holiday
```http
DELETE /v1/tenants/{id}/holidays/{holiday_id}
```

### Staff Management

#### Create Staff
```http
POST /v1/tenants/{id}/staff
```

**Request:**
```json
{
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "designation": "STAFF"
}
```

#### Get Staff
```http
GET /v1/tenants/{id}/staff
```

**Response:**
```json
[
  {
    "id": "...",
    "tenant_id": "...",
    "user_id": "...",
    "designation": "ADMIN",
    "is_active": true,
    "joined_at": "2024-01-15T10:00:00Z"
  }
]
```

#### Update Staff (ADMIN only)
```http
PUT /v1/tenants/{id}/staff/{staff_id}
```

**Request:**
```json
{
  "designation": "STAFF",
  "is_active": false
}
```

#### Delete Staff (ADMIN only)
```http
DELETE /v1/tenants/{id}/staff/{staff_id}
```

## 🛠️ Development

### Prerequisites

- Go 1.21+
- PostgreSQL 13+
- Docker & Docker Compose (optional)

### Local Setup

1. **Set Environment Variables**
```bash
export DATABASE_URL="postgres://user:password@localhost:5432/saas_db?sslmode=disable"
export PORT="8082"
export ENVIRONMENT="development"
```

2. **Run Migrations**
```bash
psql $DATABASE_URL -f tenant-service/migrations/001_init_tenant_schema.sql
```

3. **Run Service**
```bash
cd tenant-service
go run main.go
```

### Testing with cURL

```bash
# Health check
curl http://localhost:8082/api/v1/health

# Create tenant (requires JWT token in Authorization header)
curl -X POST http://localhost:8082/api/v1/tenants \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "name": "Test Clinic",
    "type": "CLINIC",
    "owner_user_id": "550e8400-e29b-41d4-a716-446655440000",
    "timezone": "UTC"
  }'
```

## 🐳 Docker

### Build Image
```bash
docker build -t tenant-service:latest -f tenant-service/Dockerfile .
```

### Run Container
```bash
docker run -p 8082:8082 \
  -e DATABASE_URL="postgres://..." \
  -e PORT="8082" \
  tenant-service:latest
```

## 📝 Configuration

Environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `DATABASE_URL` | PostgreSQL connection string | **Required** |
| `PORT` | HTTP server port | `8082` |
| `ENVIRONMENT` | Environment (development/production) | `development` |

## 🔍 Error Handling

All errors follow a consistent format:

```json
{
  "error": "error_code",
  "message": "Human-readable error message"
}
```

### Common Error Codes

- `validation_error`: Request validation failed
- `not_found`: Resource not found
- `forbidden`: Insufficient permissions
- `unauthorized`: Authentication required
- `creation_failed`: Failed to create resource
- `update_failed`: Failed to update resource

## 📚 Design Decisions

### Why Clean Architecture?

- **Testability**: Business logic independent of frameworks
- **Maintainability**: Clear boundaries between layers
- **Flexibility**: Easy to swap implementations (database, HTTP framework)

### Tenant Isolation Strategy

- **JWT-Based**: Leverages Kong's JWT validation
- **Path Validation**: Middleware enforces tenant_id match
- **No Cross-Tenant Access**: Impossible to access other tenants' data

### Soft Delete vs Hard Delete

- **Tenants**: Soft delete (status = DELETED) to preserve audit trail
- **Staff/Holidays**: Hard delete for simplicity (can be recovered from audit logs if needed)

### Default Settings

- Created automatically when tenant is created
- Sensible defaults:
  - `allow_walkins`: false
  - `cancellation_window_minutes`: 30
  - `queue_enabled`: true
  - `auto_assign_staff`: false

## 🚨 Production Considerations

1. **Database Indexes**: All foreign keys and frequently queried fields are indexed
2. **Connection Pooling**: Configure PostgreSQL max_connections appropriately
3. **Logging**: Structured logging with zap for production
4. **Graceful Shutdown**: Server handles SIGTERM/SIGINT gracefully
5. **Timeout Handling**: Request timeouts configured (15s read, 15s write)
6. **Validation**: Input validation on all endpoints
7. **Error Sanitization**: No sensitive data in error messages

## 📖 Related Services

This service integrates with:

- **auth-service**: User authentication (validates user_id exists)
- **booking-service**: Uses tenant settings and working hours
- **queue-service**: Uses tenant settings for queue configuration

---

**Status**: ✅ Production Ready

**Version**: 1.0.0

**Maintained By**: SaaS Platform Team
