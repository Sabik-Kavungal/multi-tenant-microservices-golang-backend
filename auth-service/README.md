# 🔐 Auth Service - Complete Documentation

**Enterprise-grade authentication service for multi-tenant SaaS platform**

## 📋 Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Architecture](#architecture)
- [Quick Start](#quick-start)
- [API Documentation](#api-documentation)
- [Configuration](#configuration)
- [Security Features](#security-features)
- [Folder Structure](#folder-structure)
- [Code Style Guide](#code-style-guide)
- [Testing](#testing)

## 🎯 Overview

The Auth Service is a production-ready, secure authentication microservice built with Go, PostgreSQL, and Redis. It provides:

- **Multi-tenant identity management** with tenant isolation
- **JWT-based authentication** with refresh token rotation
- **Session lifecycle management** for secure session tracking
- **Role-based access control (RBAC)** with ADMIN, STAFF, CUSTOMER roles
- **Token blacklisting** via Redis for secure logout
- **Enterprise security practices** following industry standards

## ✨ Features

### Core Features

✅ **User Registration & Login**
- Secure user registration with tenant association
- Email-based login with password verification
- Automatic session creation on login

✅ **JWT Token Management**
- Short-lived access tokens (15 minutes)
- Long-lived refresh tokens (7 days)
- Refresh token rotation on each refresh
- Token blacklisting for secure logout

✅ **Session Management**
- Session tracking with user agent and IP address
- Multiple device support
- Session revocation on logout
- Session expiry management

✅ **Role-Based Access Control (RBAC)**
- Three roles: ADMIN, STAFF, CUSTOMER
- Role-based middleware for endpoint protection
- Tenant-aware role enforcement

✅ **Multi-Tenant Support**
- Tenant ID in JWT claims
- Database-level tenant isolation
- Tenant-aware user queries

✅ **Security Features**
- bcrypt password hashing (cost 10)
- Redis-backed token blacklist
- Session-based revocation
- Password change with session invalidation

## 🏗️ Architecture

### High-Level Flow

```
Client Request
    ↓
Kong Gateway (Rate Limiting, JWT Validation)
    ↓
Auth Service
    ├── Handler Layer (HTTP request/response)
    ├── Service Layer (Business logic)
    ├── Repository Layer (Data access)
    └── Security Layer (JWT, Password hashing)
    ↓
PostgreSQL (User & Session data)
Redis (Token blacklist)
```

### Component Architecture

```
┌─────────────────────────────────────────┐
│           HTTP Handler Layer            │
│  (Request validation, Response format) │
└─────────────────┬───────────────────────┘
                   │
┌──────────────────▼───────────────────────┐
│          Service Layer                   │
│  (Business logic, Token generation)      │
└──────────────────┬───────────────────────┘
                   │
┌──────────────────▼───────────────────────┐
│        Repository Layer                  │
│  (Database operations, Redis ops)        │
└──────────────────┬───────────────────────┘
                   │
        ┌──────────┴──────────┐
        │                      │
┌───────▼────────┐   ┌────────▼────────┐
│  PostgreSQL    │   │     Redis      │
│  (Users,       │   │  (Blacklist)   │
│   Sessions)    │   │                │
└────────────────┘   └────────────────┘
```

## 🚀 Quick Start

### Prerequisites

- Go 1.21+
- Docker & Docker Compose
- PostgreSQL 15+
- Redis 7+

### Environment Setup

1. **Copy environment file:**
```bash
cp env.example .env
```

2. **Configure environment variables:**
```env
DATABASE_URL=postgres://postgres:postgres@localhost:5432/saas_db?sslmode=disable
REDIS_URL=redis://localhost:6379/0
JWT_SECRET=your-super-secret-jwt-key-change-in-production-min-32-chars
JWT_EXPIRATION_MINUTES=15
```

3. **Start services with Docker Compose:**
```bash
docker-compose up -d postgres redis
```

4. **Run migrations:**
```bash
# Migrations run automatically on postgres startup
# Or manually:
psql $DATABASE_URL -f migrations/001_init_schema.sql
```

5. **Run the service:**
```bash
go run main.go
```

### Docker Deployment

```bash
# Build and run
docker-compose up -d auth-service

# View logs
docker-compose logs -f auth-service
```

## 📚 API Documentation

### Base URL
```
http://localhost:8081/v1
```

### Public Endpoints

#### 1. Register User
```http
POST /auth/register
Content-Type: application/json

{
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "password": "SecurePass123!",
  "first_name": "John",
  "last_name": "Doe",
  "role": "CUSTOMER"  // Optional: ADMIN, STAFF, CUSTOMER
}
```

**Response (201):**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000",
  "token_type": "Bearer",
  "expires_in": 900
}
```

#### 2. Login
```http
POST /auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "SecurePass123!"
}
```

**Response (200):** Same as Register

#### 3. Refresh Token
```http
POST /auth/refresh
Content-Type: application/json

{
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Response (200):** New access and refresh tokens

### Protected Endpoints

All protected endpoints require `Authorization: Bearer <access_token>` header.

#### 4. Get Current User
```http
GET /auth/me
Authorization: Bearer <access_token>
```

**Response (200):**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "first_name": "John",
  "last_name": "Doe",
  "role": "CUSTOMER",
  "is_active": true
}
```

#### 5. Logout
```http
POST /auth/logout
Authorization: Bearer <access_token>
```

**Response (200):**
```json
{
  "message": "logged out successfully"
}
```

#### 6. Change Password
```http
POST /auth/change-password
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "current_password": "OldPass123!",
  "new_password": "NewSecurePass123!"
}
```

**Response (200):**
```json
{
  "message": "password changed successfully"
}
```

### Error Responses

All endpoints return errors in this format:

```json
{
  "error": "error_code",
  "message": "Human readable error message"
}
```

**Common Status Codes:**
- `400` - Bad Request (validation errors)
- `401` - Unauthorized (invalid/expired token)
- `403` - Forbidden (insufficient permissions)
- `500` - Internal Server Error

## ⚙️ Configuration

### Environment Variables

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `PORT` | Service port | `8081` | No |
| `ENVIRONMENT` | Environment (development/production) | `development` | No |
| `DATABASE_URL` | PostgreSQL connection string | - | **Yes** |
| `REDIS_URL` | Redis connection string | `redis://localhost:6379/0` | No |
| `JWT_SECRET` | JWT signing secret | - | **Yes** |
| `JWT_EXPIRATION_MINUTES` | Access token expiry (minutes) | `15` | No |

### JWT Token Structure

```json
{
  "sub": "user_id",
  "email": "user@example.com",
  "role": "CUSTOMER",
  "tenant_id": "tenant_uuid",
  "session_id": "session_uuid",
  "type": "access",
  "exp": 1700000000,
  "iat": 1700000000,
  "iss": "auth-service"
}
```

## 🔒 Security Features

### Password Security
- **Hashing**: bcrypt with cost factor 10
- **Minimum Length**: 8 characters
- **Storage**: Never stored in plain text

### Token Security
- **Access Token**: 15-minute expiry
- **Refresh Token**: 7-day expiry with rotation
- **Blacklist**: Redis-backed token revocation
- **Claims**: Include tenant_id for multi-tenant isolation

### Session Security
- **Tracking**: User agent and IP address
- **Revocation**: Immediate on logout
- **Rotation**: New session on token refresh
- **Expiry**: Automatic cleanup of expired sessions

### Best Practices
✅ Short-lived access tokens  
✅ Refresh token rotation  
✅ Token blacklisting  
✅ Session-based revocation  
✅ Multi-tenant isolation  
✅ Role-based access control  
✅ Secure password hashing  

## 📁 Folder Structure

```
auth-service/
├── cmd/                    # Application entry point (if using cmd pattern)
├── config/                 # Configuration management
│   └── config.go          # Environment variable loading
├── internal/              # Internal application code
│   ├── dto/              # Data Transfer Objects
│   │   └── auth.go       # Request/Response DTOs
│   ├── handler/          # HTTP handlers
│   │   └── auth_handler.go
│   ├── middleware/       # HTTP middleware
│   │   └── rbac.go      # RBAC & Auth middleware
│   ├── model/           # Domain models
│   │   └── user.go      # User & Session models
│   ├── repository/      # Data access layer
│   │   ├── db.go        # Database connection
│   │   ├── user_repository.go
│   │   ├── session_repository.go
│   │   └── redis_client.go
│   ├── security/        # Security utilities
│   │   ├── jwt.go       # JWT generation & validation
│   │   └── password.go  # Password hashing
│   └── service/         # Business logic
│       └── auth_service.go
├── migrations/          # Database migrations
│   └── 001_init_schema.sql
├── routes/             # Route definitions
│   └── routes.go
├── Dockerfile          # Docker build file
├── main.go            # Application entry point
└── README.md          # This file
```

## 📝 Code Style Guide

### Naming Conventions

**Packages:**
- Use lowercase, single-word names
- Avoid underscores or mixedCaps
- Examples: `handler`, `service`, `repository`

**Functions:**
- Use camelCase for unexported functions
- Use PascalCase for exported functions
- Examples: `generateTokens()`, `ValidateToken()`

**Variables:**
- Use camelCase
- Short names for local variables
- Descriptive names for package-level variables
- Examples: `userID`, `accessToken`, `db`

**Types:**
- Use PascalCase
- Interface names should end with `-er` when possible
- Examples: `UserRepository`, `AuthService`, `JWTService`

### Code Organization

**1. Package Structure:**
```go
// Good: Clear separation of concerns
package handler

type AuthHandler struct {
    authService service.AuthService
    logger      *zap.Logger
}
```

**2. Error Handling:**
```go
// Good: Explicit error handling
if err != nil {
    logger.Error("operation failed", zap.Error(err))
    return fmt.Errorf("failed to perform operation: %w", err)
}
```

**3. Context Usage:**
```go
// Good: Always pass context for cancellation/timeout
func (s *service) GetUser(ctx context.Context, id uuid.UUID) (*User, error) {
    return s.repo.FindByID(ctx, id)
}
```

**4. Interface Design:**
```go
// Good: Small, focused interfaces
type UserRepository interface {
    Create(ctx context.Context, user *User) error
    FindByID(ctx context.Context, id uuid.UUID) (*User, error)
    FindByEmail(ctx context.Context, email string) (*User, error)
}
```

### Best Practices

✅ **Use interfaces for dependencies** - Enables testing and flexibility  
✅ **Pass context everywhere** - For cancellation and timeouts  
✅ **Return errors, don't panic** - Except in truly unrecoverable cases  
✅ **Log with structured logging** - Use zap for structured logs  
✅ **Validate input early** - In handlers, before service layer  
✅ **Keep functions small** - Single responsibility principle  
✅ **Use dependency injection** - Pass dependencies via constructors  

### Example: Well-Structured Method

```go
// ✅ Good: Clear, focused, well-documented
func (s *authService) Login(
    ctx context.Context,
    req *dto.LoginRequest,
    userAgent, ipAddress string,
) (*dto.AuthResponse, error) {
    // 1. Find user
    user, err := s.userRepo.FindByEmail(ctx, req.Email)
    if err != nil {
        return nil, fmt.Errorf("invalid credentials")
    }

    // 2. Validate user status
    if !user.IsActive {
        return nil, fmt.Errorf("user account is inactive")
    }

    // 3. Verify password
    if !security.VerifyPassword(req.Password, user.PasswordHash) {
        return nil, fmt.Errorf("invalid credentials")
    }

    // 4. Generate tokens with session
    return s.generateTokens(ctx, user, userAgent, ipAddress)
}
```

## 🧪 Testing

### Running Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific package
go test ./internal/service
```

### Test Structure

```go
func TestAuthService_Login(t *testing.T) {
    // Arrange
    mockRepo := &MockUserRepository{}
    service := NewAuthService(mockRepo, ...)
    
    // Act
    result, err := service.Login(ctx, req, "", "")
    
    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, result)
}
```

## 🔗 Related Documentation

- [API Documentation](./API_DOCUMENTATION.md) - Detailed API reference
- [Architecture Guide](./ARCHITECTURE.md) - System design and patterns
- [Code Style Guide](./CODE_STYLE.md) - Detailed coding standards

## 📞 Support

For issues or questions, please refer to the main project documentation or create an issue in the repository.

---

**Built with ❤️ for enterprise SaaS platforms**
