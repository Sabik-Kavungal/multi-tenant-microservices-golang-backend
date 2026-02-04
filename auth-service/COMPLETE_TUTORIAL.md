# 📚 Complete Auth Service Tutorial

**Learn every component of the authentication service from scratch!**

## 📋 Table of Contents

1. [Project Structure](#project-structure)
2. [Database Configuration](#database-configuration)
3. [Models & Domain Entities](#models--domain-entities)
4. [Repository Layer](#repository-layer)
5. [Security Layer (JWT & Password)](#security-layer)
6. [Service Layer (Business Logic)](#service-layer)
7. [Handler Layer (HTTP)](#handler-layer)
8. [Middleware (RBAC & Auth)](#middleware)
9. [Routes & API Endpoints](#routes--api-endpoints)
10. [Redis Integration](#redis-integration)
11. [Session Management](#session-management)
12. [Complete Flow Examples](#complete-flow-examples)

---

## 📁 Project Structure

```
auth-service/
├── main.go                    # Application entry point
├── config/
│   └── config.go             # Environment configuration
├── internal/                  # Internal application code
│   ├── dto/                  # Data Transfer Objects
│   │   └── auth.go          # Request/Response DTOs
│   ├── model/                # Domain models
│   │   └── user.go          # User & Session models
│   ├── repository/           # Data access layer
│   │   ├── db.go            # Database connection
│   │   ├── user_repository.go
│   │   ├── session_repository.go
│   │   └── redis_client.go
│   ├── security/             # Security utilities
│   │   ├── jwt.go           # JWT generation & validation
│   │   └── password.go      # Password hashing
│   ├── service/              # Business logic
│   │   └── auth_service.go
│   ├── handler/              # HTTP handlers
│   │   └── auth_handler.go
│   └── middleware/           # HTTP middleware
│       └── rbac.go          # RBAC & Auth middleware
├── routes/
│   └── routes.go            # Route definitions
├── migrations/
│   └── 001_init_schema.sql  # Database schema
└── Dockerfile
```

---

## 🗄️ Database Configuration

### File: `config/config.go`

**Purpose:** Loads environment variables and creates configuration object.

```go
package config

import (
    "fmt"
    "os"
    "time"
    "github.com/joho/godotenv"
)

type Config struct {
    Port          string        // Service port (8081)
    Environment   string        // development/production
    DatabaseURL   string        // PostgreSQL connection string
    RedisURL      string        // Redis connection string
    JWTSecret     string        // Secret for JWT signing
    JWTExpiration time.Duration // Token expiry (15 minutes)
}

func Load() (*Config, error) {
    // Load .env file
    _ = godotenv.Load()
    
    // Read environment variables
    port := getEnv("PORT", "8081")
    dbURL := getEnv("DATABASE_URL", "")
    redisURL := getEnv("REDIS_URL", "redis://localhost:6379/0")
    jwtSecret := getEnv("JWT_SECRET", "")
    jwtExpirationMinutes := getEnv("JWT_EXPIRATION_MINUTES", "15")
    
    // Validate required fields
    if dbURL == "" {
        return nil, fmt.Errorf("DATABASE_URL is required")
    }
    
    // Parse and return config
    return &Config{...}, nil
}
```

**Key Points:**
- ✅ Loads from `.env` file or environment variables
- ✅ Provides defaults for optional values
- ✅ Validates required configuration
- ✅ Returns structured config object

---

## 📊 Models & Domain Entities

### File: `internal/model/user.go`

**Purpose:** Defines domain models (User, Session, Role).

```go
package model

import (
    "time"
    "github.com/google/uuid"
)

// Role type for type safety
type Role string

const (
    RoleAdmin    Role = "ADMIN"    // Full access
    RoleStaff    Role = "STAFF"    // Manage bookings
    RoleCustomer Role = "CUSTOMER" // Book & view
)

// User represents a user in the system
type User struct {
    ID           uuid.UUID `json:"id" db:"id"`
    TenantID     uuid.UUID `json:"tenant_id" db:"tenant_id"`
    Email        string    `json:"email" db:"email"`
    PasswordHash string    `json:"-" db:"password_hash"` // Hidden in JSON
    FirstName    string    `json:"first_name" db:"first_name"`
    LastName     string    `json:"last_name" db:"last_name"`
    Role         Role      `json:"role" db:"role"`
    IsActive     bool      `json:"is_active" db:"is_active"`
    CreatedAt    time.Time `json:"created_at" db:"created_at"`
    UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// Session represents a user session
type Session struct {
    ID           uuid.UUID `json:"id" db:"id"`
    UserID       uuid.UUID `json:"user_id" db:"user_id"`
    RefreshToken string    `json:"-" db:"refresh_token"`
    UserAgent    string    `json:"user_agent" db:"user_agent"`
    IPAddress    string    `json:"ip_address" db:"ip_address"`
    ExpiresAt    time.Time `json:"expires_at" db:"expires_at"`
    IsRevoked    bool      `json:"is_revoked" db:"is_revoked"`
    CreatedAt    time.Time `json:"created_at" db:"created_at"`
}
```

**Key Points:**
- ✅ Type-safe Role enum
- ✅ UUID for IDs (better than auto-increment)
- ✅ `json:"-"` hides sensitive fields
- ✅ Database tags for mapping

---

## 🔐 Security Layer

### File: `internal/security/jwt.go`

**Purpose:** JWT token generation and validation.

```go
package security

import (
    "github.com/golang-jwt/jwt/v5"
    "github.com/google/uuid"
)

// JWTClaims - Custom claims structure
type JWTClaims struct {
    UserID    string `json:"sub"`         // Subject (user ID)
    Email     string `json:"email"`       // User email
    Role      string `json:"role"`        // User role
    TenantID  string `json:"tenant_id"`   // Tenant ID
    SessionID string `json:"session_id"`  // Session ID (for blacklist)
    Type      string `json:"type"`        // Token type (access)
    jwt.RegisteredClaims                  // Standard JWT claims
}

type JWTService struct {
    secret     []byte        // Secret key for signing
    expiration time.Duration // Token expiry time
}

// GenerateAccessToken creates a JWT with all required claims
func (j *JWTService) GenerateAccessToken(user *model.User, sessionID uuid.UUID) (string, error) {
    now := time.Now()
    claims := JWTClaims{
        UserID:    user.ID.String(),
        Email:     user.Email,
        Role:      string(user.Role),
        TenantID:  user.TenantID.String(),
        SessionID: sessionID.String(),
        Type:      "access",
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(now.Add(j.expiration)),
            IssuedAt:  jwt.NewNumericDate(now),
            Issuer:    "booking-platform",
            Subject:   user.ID.String(),
            ID:        sessionID.String(), // jti claim for blacklist
        },
    }
    
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(j.secret)
}

// ValidateToken validates and parses JWT
func (j *JWTService) ValidateToken(tokenString string) (*JWTClaims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
        // Verify signing method
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method")
        }
        return j.secret, nil
    })
    
    if err != nil {
        return nil, err
    }
    
    if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
        return claims, nil
    }
    
    return nil, fmt.Errorf("invalid token")
}
```

**JWT Token Structure:**
```json
{
  "sub": "user-uuid",
  "email": "user@example.com",
  "role": "ADMIN",
  "tenant_id": "tenant-uuid",
  "session_id": "session-uuid",
  "type": "access",
  "iss": "booking-platform",
  "exp": 1700000000,
  "iat": 1700000000,
  "jti": "session-uuid"
}
```

**Key Points:**
- ✅ HS256 signing (HMAC with SHA-256)
- ✅ Custom claims for user context
- ✅ Session ID as JTI (for blacklist)
- ✅ Issuer validation

---

### File: `internal/security/password.go`

**Purpose:** Password hashing and verification.

```go
package security

import "golang.org/x/crypto/bcrypt"

// HashPassword hashes password using bcrypt
func HashPassword(password string) (string, error) {
    // bcrypt.DefaultCost = 10 (2^10 = 1024 iterations)
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    return string(bytes), err
}

// VerifyPassword compares password with hash
func VerifyPassword(password, hash string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}
```

**Key Points:**
- ✅ bcrypt with cost 10 (industry standard)
- ✅ One-way hashing (cannot reverse)
- ✅ Salt included automatically
- ✅ Constant-time comparison (prevents timing attacks)

---

## 💾 Repository Layer

### File: `internal/repository/db.go`

**Purpose:** Database connection management.

```go
package repository

import (
    "database/sql"
    _ "github.com/lib/pq" // PostgreSQL driver
)

func NewPostgresDB(databaseURL string) (*sql.DB, error) {
    // Open connection
    db, err := sql.Open("postgres", databaseURL)
    if err != nil {
        return nil, fmt.Errorf("failed to open database: %w", err)
    }
    
    // Test connection
    if err := db.Ping(); err != nil {
        return nil, fmt.Errorf("failed to ping database: %w", err)
    }
    
    return db, nil
}
```

**Key Points:**
- ✅ Uses `database/sql` (standard library)
- ✅ PostgreSQL driver (`lib/pq`)
- ✅ Connection pooling handled by driver
- ✅ Ping to verify connection

---

### File: `internal/repository/user_repository.go`

**Purpose:** User data access operations.

```go
package repository

type UserRepository interface {
    Create(ctx context.Context, user *model.User) error
    FindByEmail(ctx context.Context, email string) (*model.User, error)
    FindByID(ctx context.Context, id uuid.UUID) (*model.User, error)
    UpdatePassword(ctx context.Context, userID uuid.UUID, passwordHash string) error
}

type userRepository struct {
    db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
    return &userRepository{db: db}
}

// Create inserts a new user
func (r *userRepository) Create(ctx context.Context, user *model.User) error {
    query := `
        INSERT INTO users (id, tenant_id, email, password_hash, first_name, 
                          last_name, role, is_active, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
    `
    
    now := time.Now()
    user.CreatedAt = now
    user.UpdatedAt = now
    
    _, err := r.db.ExecContext(ctx, query,
        user.ID, user.TenantID, user.Email, user.PasswordHash,
        user.FirstName, user.LastName, user.Role,
        user.IsActive, user.CreatedAt, user.UpdatedAt,
    )
    
    return err
}

// FindByEmail finds user by email
func (r *userRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
    query := `
        SELECT id, tenant_id, email, password_hash, first_name, last_name,
               role, is_active, created_at, updated_at
        FROM users
        WHERE email = $1
    `
    
    user := &model.User{}
    err := r.db.QueryRowContext(ctx, query, email).Scan(
        &user.ID, &user.TenantID, &user.Email, &user.PasswordHash,
        &user.FirstName, &user.LastName, &user.Role,
        &user.IsActive, &user.CreatedAt, &user.UpdatedAt,
    )
    
    if err == sql.ErrNoRows {
        return nil, ErrUserNotFound
    }
    if err != nil {
        return nil, err
    }
    
    return user, nil
}
```

**Key Points:**
- ✅ Interface-based design (enables testing)
- ✅ Context for cancellation/timeout
- ✅ Parameterized queries (prevents SQL injection)
- ✅ Error translation (DB errors → domain errors)

---

### File: `internal/repository/session_repository.go`

**Purpose:** Session data access operations.

```go
package repository

type SessionRepository interface {
    Create(ctx context.Context, session *model.Session) error
    FindByRefreshToken(ctx context.Context, refreshToken string) (*model.Session, error)
    RevokeSession(ctx context.Context, sessionID uuid.UUID) error
    RevokeAllUserSessions(ctx context.Context, userID uuid.UUID) error
}

type sessionRepository struct {
    db *sql.DB
}

// Create inserts a new session
func (r *sessionRepository) Create(ctx context.Context, session *model.Session) error {
    query := `
        INSERT INTO sessions (id, user_id, refresh_token, user_agent, 
                            ip_address, expires_at, is_revoked, created_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
    `
    
    session.CreatedAt = time.Now()
    _, err := r.db.ExecContext(ctx, query,
        session.ID, session.UserID, session.RefreshToken,
        session.UserAgent, session.IPAddress, session.ExpiresAt,
        session.IsRevoked, session.CreatedAt,
    )
    
    return err
}

// FindByRefreshToken finds session by refresh token
func (r *sessionRepository) FindByRefreshToken(ctx context.Context, refreshToken string) (*model.Session, error) {
    query := `
        SELECT id, user_id, refresh_token, user_agent, ip_address,
               expires_at, is_revoked, created_at
        FROM sessions
        WHERE refresh_token = $1 AND is_revoked = false
    `
    
    session := &model.Session{}
    err := r.db.QueryRowContext(ctx, query, refreshToken).Scan(...)
    
    if err == sql.ErrNoRows {
        return nil, ErrSessionNotFound
    }
    
    return session, err
}

// RevokeSession marks session as revoked
func (r *sessionRepository) RevokeSession(ctx context.Context, sessionID uuid.UUID) error {
    query := `UPDATE sessions SET is_revoked = true WHERE id = $1`
    _, err := r.db.ExecContext(ctx, query, sessionID)
    return err
}
```

**Key Points:**
- ✅ Session lifecycle management
- ✅ Soft delete (is_revoked flag)
- ✅ Tracks user agent and IP
- ✅ Expiry management

---

### File: `internal/repository/redis_client.go`

**Purpose:** Redis client for token blacklist.

```go
package repository

import (
    "github.com/redis/go-redis/v9"
)

type RedisClient struct {
    client *redis.Client
}

func NewRedisClient(redisURL string) (*RedisClient, error) {
    // Parse Redis URL
    opt, err := redis.ParseURL(redisURL)
    if err != nil {
        return nil, fmt.Errorf("failed to parse redis URL: %w", err)
    }
    
    // Create client
    client := redis.NewClient(opt)
    
    // Test connection
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    
    if err := client.Ping(ctx).Err(); err != nil {
        return nil, fmt.Errorf("failed to connect to redis: %w", err)
    }
    
    return &RedisClient{client: client}, nil
}

// BlacklistToken adds token to blacklist
func (r *RedisClient) BlacklistToken(ctx context.Context, jti string, expiry time.Duration) error {
    key := fmt.Sprintf("blacklist:%s", jti)
    return r.client.Set(ctx, key, "1", expiry).Err()
}

// IsTokenBlacklisted checks if token is blacklisted
func (r *RedisClient) IsTokenBlacklisted(ctx context.Context, jti string) (bool, error) {
    key := fmt.Sprintf("blacklist:%s", jti)
    val, err := r.client.Get(ctx, key).Result()
    if err == redis.Nil {
        return false, nil // Not found = not blacklisted
    }
    if err != nil {
        return false, err
    }
    return val == "1", nil
}
```

**Key Points:**
- ✅ Fast lookups (O(1) complexity)
- ✅ Auto-expiry (Redis TTL)
- ✅ Key pattern: `blacklist:{session_id}`
- ✅ Used for logout and token revocation

---

## 🔧 Service Layer

### File: `internal/service/auth_service.go`

**Purpose:** Business logic and orchestration.

```go
package service

type AuthService interface {
    Register(ctx context.Context, req *dto.RegisterRequest, userAgent, ipAddress string) (*dto.AuthResponse, error)
    Login(ctx context.Context, req *dto.LoginRequest, userAgent, ipAddress string) (*dto.AuthResponse, error)
    RefreshToken(ctx context.Context, refreshToken string, userAgent, ipAddress string) (*dto.AuthResponse, error)
    Logout(ctx context.Context, sessionID uuid.UUID, accessToken string) error
    GetMe(ctx context.Context, userID uuid.UUID) (*dto.UserResponse, error)
    ChangePassword(ctx context.Context, userID uuid.UUID, req *dto.ChangePasswordRequest) error
}

type authService struct {
    userRepo    repository.UserRepository
    sessionRepo repository.SessionRepository
    redisClient *repository.RedisClient
    jwtService  *security.JWTService
    logger      *zap.Logger
}
```

#### Register Method

```go
func (s *authService) Register(ctx context.Context, req *dto.RegisterRequest, userAgent, ipAddress string) (*dto.AuthResponse, error) {
    // 1. Check if user exists
    existingUser, err := s.userRepo.FindByEmail(ctx, req.Email)
    if err == nil && existingUser != nil {
        return nil, fmt.Errorf("user with email %s already exists", req.Email)
    }
    
    // 2. Handle tenant_id (create new or use existing)
    var tenantID uuid.UUID
    if req.TenantID != nil {
        tenantID = *req.TenantID // Join existing tenant
    } else {
        tenantID = uuid.New() // Create new tenant
    }
    
    // 3. Set role (default or provided)
    role := model.RoleCustomer
    if req.Role != "" {
        role = model.Role(req.Role)
    } else if req.TenantID == nil {
        role = model.RoleAdmin // First user = admin
    }
    
    // 4. Hash password
    hashedPassword, err := security.HashPassword(req.Password)
    if err != nil {
        return nil, fmt.Errorf("failed to process password")
    }
    
    // 5. Create user
    user := &model.User{
        ID:           uuid.New(),
        TenantID:     tenantID,
        Email:        req.Email,
        PasswordHash: hashedPassword,
        FirstName:    req.FirstName,
        LastName:     req.LastName,
        Role:         role,
        IsActive:     true,
    }
    
    if err := s.userRepo.Create(ctx, user); err != nil {
        return nil, fmt.Errorf("failed to create user")
    }
    
    // 6. Generate tokens
    isNewTenant := req.TenantID == nil
    return s.generateTokens(ctx, user, userAgent, ipAddress, true, isNewTenant)
}
```

#### Login Method

```go
func (s *authService) Login(ctx context.Context, req *dto.LoginRequest, userAgent, ipAddress string) (*dto.AuthResponse, error) {
    // 1. Find user by email
    user, err := s.userRepo.FindByEmail(ctx, req.Email)
    if err != nil {
        return nil, fmt.Errorf("invalid credentials") // Don't reveal if user exists
    }
    
    // 2. Check if user is active
    if !user.IsActive {
        return nil, fmt.Errorf("user account is inactive")
    }
    
    // 3. Verify password
    if !security.VerifyPassword(req.Password, user.PasswordHash) {
        return nil, fmt.Errorf("invalid credentials")
    }
    
    // 4. Generate tokens
    return s.generateTokens(ctx, user, userAgent, ipAddress, false, false)
}
```

#### Generate Tokens Method

```go
func (s *authService) generateTokens(ctx context.Context, user *model.User, userAgent, ipAddress string, isRegistration bool, isNewTenant bool) (*dto.AuthResponse, error) {
    // 1. Create session
    sessionID := uuid.New()
    refreshToken := uuid.New().String()
    refreshTokenExpiry := time.Now().Add(7 * 24 * time.Hour) // 7 days
    
    session := &model.Session{
        ID:           sessionID,
        UserID:       user.ID,
        RefreshToken: refreshToken,
        UserAgent:    userAgent,
        IPAddress:    ipAddress,
        ExpiresAt:    refreshTokenExpiry,
        IsRevoked:    false,
    }
    
    if err := s.sessionRepo.Create(ctx, session); err != nil {
        return nil, fmt.Errorf("failed to create session")
    }
    
    // 2. Generate JWT access token
    accessToken, err := s.jwtService.GenerateAccessToken(user, sessionID)
    if err != nil {
        return nil, fmt.Errorf("failed to generate access token")
    }
    
    // 3. Generate professional message
    message := s.generateWelcomeMessage(user, isRegistration, isNewTenant)
    
    // 4. Return response with user info
    return &dto.AuthResponse{
        Success:      true,
        Message:      message,
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        TokenType:    "Bearer",
        ExpiresIn:    900, // 15 minutes
        User: &dto.UserInfo{
            ID:        user.ID.String(),
            TenantID:  user.TenantID.String(),
            Email:     user.Email,
            FirstName: user.FirstName,
            LastName:  user.LastName,
            Role:      string(user.Role),
            IsActive:  user.IsActive,
        },
    }, nil
}
```

**Key Points:**
- ✅ Business logic only (no HTTP concerns)
- ✅ Coordinates repositories
- ✅ Error handling and logging
- ✅ Token generation and session creation

---

## 🌐 Handler Layer

### File: `internal/handler/auth_handler.go`

**Purpose:** HTTP request/response handling.

```go
package handler

type AuthHandler struct {
    authService service.AuthService
    logger      *zap.Logger
}

// Login handles login requests
func (h *AuthHandler) Login(c *gin.Context) {
    // 1. Parse request body
    var req dto.LoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, dto.ErrorResponse{
            Error:   "validation_error",
            Message: err.Error(),
        })
        return
    }
    
    // 2. Extract metadata
    userAgent := c.GetHeader("User-Agent")
    ipAddress := c.ClientIP()
    
    // 3. Call service
    resp, err := h.authService.Login(c.Request.Context(), &req, userAgent, ipAddress)
    if err != nil {
        c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
            Error:   "authentication_failed",
            Message: err.Error(),
        })
        return
    }
    
    // 4. Return response
    c.JSON(http.StatusOK, resp)
}
```

**Key Points:**
- ✅ Request validation
- ✅ HTTP status codes
- ✅ Error formatting
- ✅ Context propagation

---

## 🛡️ Middleware

### File: `internal/middleware/rbac.go`

**Purpose:** Authentication and authorization middleware.

```go
package middleware

// AuthMiddleware validates JWT and sets user context
func AuthMiddleware(jwtService *security.JWTService, redisClient *repository.RedisClient, logger *zap.Logger) gin.HandlerFunc {
    return func(c *gin.Context) {
        // 1. Extract token from header
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization header required"})
            c.Abort()
            return
        }
        
        // 2. Parse Bearer token
        parts := strings.Split(authHeader, " ")
        if len(parts) != 2 || parts[0] != "Bearer" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header format"})
            c.Abort()
            return
        }
        
        tokenString := parts[1]
        
        // 3. Validate JWT
        claims, err := jwtService.ValidateToken(tokenString)
        if err != nil {
            logger.Warn("Invalid token", zap.Error(err))
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
            c.Abort()
            return
        }
        
        // 4. Check Redis blacklist
        jti, err := jwtService.ExtractJTI(tokenString)
        if err == nil {
            blacklisted, err := redisClient.IsTokenBlacklisted(context.Background(), jti)
            if err == nil && blacklisted {
                c.JSON(http.StatusUnauthorized, gin.H{"error": "token has been revoked"})
                c.Abort()
                return
            }
        }
        
        // 5. Set user context for downstream handlers
        c.Set("user_id", claims.UserID)
        c.Set("tenant_id", claims.TenantID)
        c.Set("role", claims.Role)
        c.Set("session_id", claims.SessionID)
        c.Set("email", claims.Email)
        
        c.Next() // Continue to next handler
    }
}

// RBACMiddleware checks if user has required role
func RBACMiddleware(allowedRoles ...model.Role) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Get role from context (set by AuthMiddleware)
        roleStr, exists := c.Get("role")
        if !exists {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
            c.Abort()
            return
        }
        
        // Check if role is allowed
        userRole := model.Role(roleStr.(string))
        allowed := false
        for _, role := range allowedRoles {
            if userRole == role {
                allowed = true
                break
            }
        }
        
        if !allowed {
            c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
            c.Abort()
            return
        }
        
        c.Next()
    }
}
```

**Key Points:**
- ✅ JWT validation
- ✅ Redis blacklist check
- ✅ Context setting
- ✅ Role-based access control

---

## 🛣️ Routes & API Endpoints

### File: `routes/routes.go`

**Purpose:** Route definitions and middleware setup.

```go
package routes

func SetupAuthRoutes(router *gin.Engine, authHandler *handler.AuthHandler, jwtService *security.JWTService, redisClient *repository.RedisClient, logger *zap.Logger) {
    api := router.Group("/api/v1")
    {
        // Public endpoints
        auth := api.Group("/auth")
        {
            auth.POST("/register", authHandler.Register)
            auth.POST("/login", authHandler.Login)
            auth.POST("/refresh", authHandler.RefreshToken)
        }
        
        // Protected endpoints (require authentication)
        protected := api.Group("/auth")
        protected.Use(middleware.AuthMiddleware(jwtService, redisClient, logger))
        {
            protected.POST("/logout", authHandler.Logout)
            protected.GET("/me", authHandler.GetMe)
            protected.POST("/change-password", authHandler.ChangePassword)
        }
    }
}
```

**Route Structure:**
```
/api/v1/auth/register      → Public (no auth)
/api/v1/auth/login         → Public (no auth)
/api/v1/auth/refresh      → Public (no auth)
/api/v1/auth/logout       → Protected (JWT required)
/api/v1/auth/me           → Protected (JWT required)
/api/v1/auth/change-password → Protected (JWT required)
```

---

## 🔴 Redis Integration

### Purpose: Token Blacklist

**Why Redis?**
- ✅ Ultra-fast lookups (O(1))
- ✅ Auto-expiry (TTL)
- ✅ Distributed (works across instances)

**How it works:**

1. **On Logout:**
```go
// Blacklist access token
jti := sessionID // From JWT claims
expiry := time.Until(tokenExpiry)
redisClient.BlacklistToken(ctx, jti, expiry)
// Stores: blacklist:{session_id} = "1" with TTL
```

2. **On Token Validation:**
```go
// Check if blacklisted
blacklisted, _ := redisClient.IsTokenBlacklisted(ctx, jti)
if blacklisted {
    return error("token revoked")
}
```

**Redis Key Pattern:**
```
blacklist:{session_id} → "1" (with TTL = token expiry)
```

---

## 📝 Session Management

### Session Lifecycle

1. **Creation (Login/Register):**
   - Generate session ID (UUID)
   - Generate refresh token (UUID)
   - Store in database
   - Include session_id in JWT

2. **Validation (Token Refresh):**
   - Find session by refresh token
   - Check if revoked
   - Check if expired
   - Revoke old session (rotation)
   - Create new session

3. **Revocation (Logout):**
   - Mark session as revoked in DB
   - Blacklist access token in Redis

**Session Table:**
```sql
CREATE TABLE sessions (
    id UUID PRIMARY KEY,
    user_id UUID REFERENCES users(id),
    refresh_token TEXT NOT NULL,
    user_agent TEXT,
    ip_address TEXT,
    expires_at TIMESTAMP,
    is_revoked BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT now()
);
```

---

## 🔄 Complete Flow Examples

### Flow 1: User Registration

```
1. Client → POST /api/v1/auth/register
   {
     "email": "user@example.com",
     "password": "SecurePass123!",
     "first_name": "John",
     "last_name": "Doe"
   }

2. Handler → Parse request, extract user agent & IP

3. Service → Register()
   - Check if user exists
   - Create new tenant (if no tenant_id)
   - Hash password
   - Create user in DB
   - Generate tokens

4. Repository → Create user in PostgreSQL

5. Security → Hash password (bcrypt)

6. Security → Generate JWT with claims

7. Repository → Create session in PostgreSQL

8. Response → Return tokens + user info
```

### Flow 2: User Login

```
1. Client → POST /api/v1/auth/login
   {
     "email": "user@example.com",
     "password": "SecurePass123!"
   }

2. Handler → Parse request

3. Service → Login()
   - Find user by email
   - Verify password
   - Check if active
   - Generate tokens

4. Repository → Find user in PostgreSQL

5. Security → Verify password (bcrypt)

6. Security → Generate JWT

7. Repository → Create session

8. Response → Return tokens + user info
```

### Flow 3: Protected Endpoint Access

```
1. Client → GET /api/v1/auth/me
   Authorization: Bearer <token>

2. Middleware → AuthMiddleware()
   - Extract token
   - Validate JWT
   - Check Redis blacklist
   - Set user context

3. Handler → GetMe()
   - Get user_id from context
   - Call service

4. Service → GetMe()
   - Find user by ID

5. Repository → Query PostgreSQL

6. Response → Return user info
```

### Flow 4: Logout

```
1. Client → POST /api/v1/auth/logout
   Authorization: Bearer <token>

2. Middleware → Validate token, set context

3. Handler → Logout()
   - Get session_id from context
   - Call service

4. Service → Logout()
   - Revoke session in DB
   - Blacklist token in Redis

5. Repository → Update session (is_revoked = true)

6. Redis → Set blacklist:{session_id} = "1"

7. Response → Success message
```

---

## 🎯 Key Concepts Explained

### 1. Dependency Injection

**Why?** Makes code testable and flexible.

```go
// Instead of creating dependencies inside
func NewAuthService() {
    db := sql.Open(...) // ❌ Hard to test
}

// Inject dependencies
func NewAuthService(
    userRepo repository.UserRepository,  // ✅ Can mock
    sessionRepo repository.SessionRepository,
    redisClient *repository.RedisClient,
) AuthService {
    return &authService{
        userRepo: userRepo,  // ✅ Testable
    }
}
```

### 2. Interface-Based Design

**Why?** Enables testing and flexibility.

```go
type UserRepository interface {
    Create(ctx context.Context, user *User) error
    FindByEmail(ctx context.Context, email string) (*User, error)
}

// Real implementation
type userRepository struct {
    db *sql.DB
}

// Mock implementation (for testing)
type mockUserRepository struct {
    users map[string]*User
}
```

### 3. Context Usage

**Why?** Cancellation, timeout, request tracing.

```go
// Always pass context
func (r *repo) FindByID(ctx context.Context, id uuid.UUID) (*User, error) {
    // Context can be cancelled
    // Context can have timeout
    // Context can carry request ID
    return r.db.QueryRowContext(ctx, query, id).Scan(...)
}
```

### 4. Error Handling

**Pattern:** Return errors, don't panic.

```go
// Good
if err != nil {
    return nil, fmt.Errorf("failed to create user: %w", err)
}

// Bad
if err != nil {
    panic(err) // ❌ Don't do this
}
```

### 5. Logging

**Pattern:** Structured logging with context.

```go
// Good
s.logger.Error("Failed to create user",
    zap.Error(err),
    zap.String("email", req.Email),
    zap.String("tenant_id", tenantID.String()),
)

// Bad
fmt.Printf("Error: %v\n", err) // ❌ Don't do this
```

---

## 🧪 Testing Concepts

### Unit Testing Example

```go
func TestAuthService_Login(t *testing.T) {
    // Arrange
    mockRepo := &MockUserRepository{}
    mockSessionRepo := &MockSessionRepository{}
    mockRedis := &MockRedisClient{}
    jwtService := security.NewJWTService("secret", 15*time.Minute)
    logger := zap.NewNop()
    
    service := NewAuthService(mockRepo, mockSessionRepo, mockRedis, jwtService, logger)
    
    // Act
    resp, err := service.Login(ctx, &dto.LoginRequest{
        Email:    "test@example.com",
        Password: "password123",
    }, "", "")
    
    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, resp)
    assert.NotEmpty(t, resp.AccessToken)
}
```

---

## 📚 Best Practices Summary

### ✅ DO

1. **Use interfaces** for dependencies
2. **Pass context** everywhere
3. **Return errors**, don't panic
4. **Log with structure** (zap)
5. **Validate input** early (in handlers)
6. **Hash passwords** with bcrypt
7. **Use parameterized queries** (prevent SQL injection)
8. **Set timeouts** on database queries
9. **Use UUIDs** for IDs
10. **Separate concerns** (handler → service → repository)

### ❌ DON'T

1. **Don't store passwords** in plain text
2. **Don't expose** internal errors to clients
3. **Don't ignore** errors
4. **Don't use** global variables
5. **Don't hardcode** secrets
6. **Don't skip** input validation
7. **Don't use** string concatenation for SQL
8. **Don't log** sensitive data
9. **Don't create** dependencies inside functions
10. **Don't mix** business logic with HTTP handling

---

## 🎓 Learning Path

1. **Start with Models** - Understand data structures
2. **Learn Repository** - How data is stored/retrieved
3. **Study Security** - JWT and password hashing
4. **Understand Service** - Business logic flow
5. **Review Handler** - HTTP layer
6. **Explore Middleware** - Authentication/Authorization
7. **See Routes** - How everything connects

---

## 🔗 Related Files

- `README.md` - Overview and quick start
- `API_DOCUMENTATION.md` - Complete API reference
- `ARCHITECTURE.md` - System design
- `CODE_STYLE.md` - Coding standards
- `REGISTRATION_FLOW.md` - Registration logic
- `RESPONSE_EXAMPLES.md` - Response formats

---

**You now understand the complete auth service!** 🎉
