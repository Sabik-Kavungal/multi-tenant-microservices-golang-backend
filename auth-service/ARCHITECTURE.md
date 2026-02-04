# 🏗️ Auth Service Architecture

Complete architecture documentation for the Authentication Service.

## Table of Contents

- [System Overview](#system-overview)
- [Architecture Layers](#architecture-layers)
- [Design Patterns](#design-patterns)
- [Data Flow](#data-flow)
- [Security Architecture](#security-architecture)
- [Database Schema](#database-schema)
- [Token Flow](#token-flow)
- [Session Management](#session-management)

## System Overview

The Auth Service is built using a **layered architecture** pattern with clear separation of concerns:

```
┌─────────────────────────────────────────────────────────┐
│                    Client (Flutter)                     │
└───────────────────────┬─────────────────────────────────┘
                        │
┌───────────────────────▼─────────────────────────────────┐
│                 Kong API Gateway                        │
│  • Rate Limiting                                       │
│  • JWT Validation                                      │
│  • Request Routing                                     │
└───────────────────────┬─────────────────────────────────┘
                        │
┌───────────────────────▼─────────────────────────────────┐
│                  Auth Service                           │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐ │
│  │   Handler    │→ │   Service    │→ │  Repository  │ │
│  │   Layer      │  │   Layer      │  │   Layer     │ │
│  └──────────────┘  └──────────────┘  └──────────────┘ │
│         │                  │                  │         │
│         └──────────────────┼──────────────────┘         │
│                            │                            │
│                   ┌────────▼────────┐                   │
│                   │  Security Layer │                   │
│                   │  (JWT, Password)│                   │
│                   └─────────────────┘                   │
└───────────────────────┬─────────────────────────────────┘
                        │
        ┌───────────────┼───────────────┐
        │               │               │
┌───────▼──────┐ ┌──────▼──────┐ ┌─────▼──────┐
│  PostgreSQL  │ │    Redis    │ │   Logger   │
│  (Users,     │ │  (Blacklist) │ │   (Zap)    │
│   Sessions)  │ │              │ │            │
└──────────────┘ └──────────────┘ └────────────┘
```

## Architecture Layers

### 1. Handler Layer (`internal/handler/`)

**Responsibility:** HTTP request/response handling

**Responsibilities:**
- Parse and validate HTTP requests
- Extract request data (body, headers, query params)
- Call service layer
- Format HTTP responses
- Handle HTTP status codes

**Example:**
```go
func (h *AuthHandler) Login(c *gin.Context) {
    // 1. Parse request
    var req dto.LoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, dto.ErrorResponse{...})
        return
    }
    
    // 2. Extract metadata
    userAgent := c.GetHeader("User-Agent")
    ipAddress := c.ClientIP()
    
    // 3. Call service
    resp, err := h.authService.Login(c.Request.Context(), &req, userAgent, ipAddress)
    
    // 4. Format response
    if err != nil {
        c.JSON(http.StatusUnauthorized, dto.ErrorResponse{...})
        return
    }
    c.JSON(http.StatusOK, resp)
}
```

**Key Points:**
- ✅ No business logic
- ✅ Input validation only
- ✅ Error formatting
- ✅ Context propagation

---

### 2. Service Layer (`internal/service/`)

**Responsibility:** Business logic and orchestration

**Responsibilities:**
- Implement business rules
- Coordinate between repositories
- Token generation
- Session management
- Password validation

**Example:**
```go
func (s *authService) Login(
    ctx context.Context,
    req *dto.LoginRequest,
    userAgent, ipAddress string,
) (*dto.AuthResponse, error) {
    // 1. Business logic: Find user
    user, err := s.userRepo.FindByEmail(ctx, req.Email)
    if err != nil {
        return nil, fmt.Errorf("invalid credentials")
    }
    
    // 2. Business logic: Validate status
    if !user.IsActive {
        return nil, fmt.Errorf("user account is inactive")
    }
    
    // 3. Business logic: Verify password
    if !security.VerifyPassword(req.Password, user.PasswordHash) {
        return nil, fmt.Errorf("invalid credentials")
    }
    
    // 4. Orchestration: Generate tokens
    return s.generateTokens(ctx, user, userAgent, ipAddress)
}
```

**Key Points:**
- ✅ Contains all business logic
- ✅ Coordinates repositories
- ✅ No direct database access
- ✅ Transaction management (if needed)

---

### 3. Repository Layer (`internal/repository/`)

**Responsibility:** Data access and persistence

**Responsibilities:**
- Database queries
- Redis operations
- Data mapping
- Error translation

**Example:**
```go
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
- ✅ Only data access
- ✅ No business logic
- ✅ Error translation
- ✅ Context usage for cancellation

---

### 4. Security Layer (`internal/security/`)

**Responsibility:** Security utilities

**Components:**
- **JWT Service:** Token generation and validation
- **Password Service:** Hashing and verification

**JWT Service:**
```go
type JWTService struct {
    secret     []byte
    expiration time.Duration
}

func (j *JWTService) GenerateAccessToken(user *model.User, sessionID uuid.UUID) (string, error) {
    claims := JWTClaims{
        UserID:    user.ID.String(),
        Email:     user.Email,
        Role:      string(user.Role),
        TenantID:  user.TenantID.String(),
        SessionID: sessionID.String(),
        Type:      "access",
        // ... registered claims
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(j.secret)
}
```

**Password Service:**
```go
func HashPassword(password string) (string, error) {
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    return string(bytes), err
}

func VerifyPassword(password, hash string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}
```

---

## Design Patterns

### 1. Dependency Injection

**Pattern:** Constructor injection

**Why:** Enables testing, flexibility, and clear dependencies

```go
type authService struct {
    userRepo    repository.UserRepository
    sessionRepo repository.SessionRepository
    redisClient *repository.RedisClient
    jwtService  *security.JWTService
    logger      *zap.Logger
}

func NewAuthService(
    userRepo repository.UserRepository,
    sessionRepo repository.SessionRepository,
    redisClient *repository.RedisClient,
    jwtService *security.JWTService,
    logger *zap.Logger,
) AuthService {
    return &authService{
        userRepo:    userRepo,
        sessionRepo: sessionRepo,
        redisClient: redisClient,
        jwtService:  jwtService,
        logger:      logger,
    }
}
```

---

### 2. Repository Pattern

**Pattern:** Abstract data access behind interfaces

**Why:** Decouples business logic from data storage

```go
type UserRepository interface {
    Create(ctx context.Context, user *model.User) error
    FindByEmail(ctx context.Context, email string) (*model.User, error)
    FindByID(ctx context.Context, id uuid.UUID) (*model.User, error)
}

type userRepository struct {
    db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
    return &userRepository{db: db}
}
```

---

### 3. Service Pattern

**Pattern:** Business logic in service layer

**Why:** Centralizes business rules, reusable across handlers

```go
type AuthService interface {
    Register(...) (*dto.AuthResponse, error)
    Login(...) (*dto.AuthResponse, error)
    RefreshToken(...) (*dto.AuthResponse, error)
    Logout(...) error
}
```

---

### 4. Middleware Pattern

**Pattern:** Cross-cutting concerns via middleware

**Why:** Reusable authentication and authorization

```go
func AuthMiddleware(jwtService *security.JWTService, redisClient *repository.RedisClient, logger *zap.Logger) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Validate token
        // Check blacklist
        // Set user context
        c.Next()
    }
}
```

---

## Data Flow

### Login Flow

```
1. Client Request
   POST /v1/auth/login
   { "email": "...", "password": "..." }
   ↓
2. Handler Layer
   - Parse request
   - Extract user agent & IP
   - Validate input
   ↓
3. Service Layer
   - Find user by email
   - Verify password
   - Check user status
   - Create session
   - Generate tokens
   ↓
4. Repository Layer
   - Query database (user)
   - Insert session
   ↓
5. Security Layer
   - Hash password verification
   - Generate JWT tokens
   ↓
6. Response
   { "access_token": "...", "refresh_token": "..." }
```

### Protected Endpoint Flow

```
1. Client Request
   GET /v1/auth/me
   Authorization: Bearer <token>
   ↓
2. Middleware
   - Extract token
   - Validate JWT
   - Check Redis blacklist
   - Set user context
   ↓
3. Handler Layer
   - Get user_id from context
   - Call service
   ↓
4. Service Layer
   - Get user by ID
   ↓
5. Repository Layer
   - Query database
   ↓
6. Response
   { "id": "...", "email": "...", ... }
```

---

## Security Architecture

### Token Security

```
┌─────────────────────────────────────────┐
│         Access Token (JWT)              │
│  • Lifetime: 15 minutes                │
│  • Claims: user_id, email, role,       │
│    tenant_id, session_id               │
│  • Storage: Client memory              │
│  • Validation: Signature + Expiry      │
└─────────────────────────────────────────┘
                │
                │ Expired?
                ▼
┌─────────────────────────────────────────┐
│      Refresh Token (UUID)               │
│  • Lifetime: 7 days                    │
│  • Storage: Database (sessions table)   │
│  • Rotation: New token on each refresh │
│  • Revocation: Session is_revoked flag │
└─────────────────────────────────────────┘
```

### Blacklist Architecture

```
Logout Request
    ↓
1. Revoke session in database
   UPDATE sessions SET is_revoked = true
    ↓
2. Blacklist access token in Redis
   SET blacklist:<session_id> "1" EX <expiry>
    ↓
3. Token validation checks Redis
   GET blacklist:<session_id>
    ↓
4. If found → Token is invalid
```

---

## Database Schema

### Users Table

```sql
CREATE TABLE users (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    role VARCHAR(20) CHECK (role IN ('ADMIN','STAFF','CUSTOMER')),
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT now(),
    updated_at TIMESTAMP DEFAULT now()
);
```

**Indexes:**
- `idx_users_email` on `email`
- `idx_users_tenant_id` on `tenant_id`

---

### Sessions Table

```sql
CREATE TABLE sessions (
    id UUID PRIMARY KEY,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    refresh_token TEXT NOT NULL,
    user_agent TEXT,
    ip_address TEXT,
    expires_at TIMESTAMP NOT NULL,
    is_revoked BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT now()
);
```

**Indexes:**
- `idx_sessions_user_id` on `user_id`
- `idx_sessions_refresh_token` on `refresh_token`
- `idx_sessions_is_revoked` on `is_revoked`

---

## Token Flow

### Initial Authentication

```
1. User Login
   ↓
2. Create Session
   - Generate session_id (UUID)
   - Generate refresh_token (UUID)
   - Store in sessions table
   ↓
3. Generate Access Token
   - Include session_id in JWT claims
   - Sign with secret
   - 15-minute expiry
   ↓
4. Return Tokens
   - access_token (JWT)
   - refresh_token (UUID)
```

### Token Refresh

```
1. Client sends refresh_token
   ↓
2. Validate refresh_token
   - Check if exists in sessions
   - Check if not revoked
   - Check if not expired
   ↓
3. Revoke old session
   - Set is_revoked = true
   ↓
4. Create new session
   - New session_id
   - New refresh_token
   ↓
5. Generate new access_token
   - With new session_id
   ↓
6. Return new tokens
```

---

## Session Management

### Session Lifecycle

```
┌─────────────┐
│   Created   │  ← Login/Register
└──────┬──────┘
       │
       ▼
┌─────────────┐
│   Active    │  ← Token refresh
└──────┬──────┘
       │
       ├───► Expired (auto cleanup)
       │
       └───► Revoked (logout/password change)
```

### Session Revocation Scenarios

1. **Logout:** User explicitly logs out
2. **Password Change:** Security measure - revoke all sessions
3. **Admin Action:** Admin deactivates user
4. **Token Refresh:** Old session revoked, new one created

---

## Scalability Considerations

### Horizontal Scaling

- **Stateless Service:** No in-memory state
- **Database:** PostgreSQL with connection pooling
- **Redis:** Distributed cache for blacklist
- **Load Balancer:** Kong Gateway handles routing

### Performance Optimizations

- **Database Indexes:** On frequently queried columns
- **Connection Pooling:** Reuse database connections
- **Redis Caching:** Fast blacklist lookups
- **JWT Validation:** Stateless, no database lookup needed

---

## Monitoring & Observability

### Logging

- **Structured Logging:** Using zap
- **Log Levels:** Debug, Info, Warn, Error
- **Context:** Request ID, user ID, tenant ID

### Metrics (Future)

- Login success/failure rate
- Token refresh rate
- Session creation rate
- Blacklist operations

---

**Architecture designed for:**
- ✅ Security
- ✅ Scalability
- ✅ Maintainability
- ✅ Testability
