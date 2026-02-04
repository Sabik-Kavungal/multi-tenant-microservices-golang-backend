# 🔍 Code Walkthrough - Step by Step

**Detailed explanation of each file and how they work together.**

## 📂 File-by-File Explanation

### 1. `main.go` - Application Entry Point

**What it does:** Starts the HTTP server and wires everything together.

```go
func main() {
    // 1. Load configuration
    cfg, err := config.Load()
    
    // 2. Initialize logger
    logger, _ := initLogger(cfg.Environment)
    
    // 3. Connect to PostgreSQL
    db, _ := repository.NewPostgresDB(cfg.DatabaseURL)
    defer db.Close()
    
    // 4. Connect to Redis
    redisClient, _ := repository.NewRedisClient(cfg.RedIS_URL)
    defer redisClient.Close()
    
    // 5. Create repositories
    userRepo := repository.NewUserRepository(db)
    sessionRepo := repository.NewSessionRepository(db)
    
    // 6. Create JWT service
    jwtService := security.NewJWTService(cfg.JWTSecret, cfg.JWTExpiration)
    
    // 7. Create auth service (business logic)
    authService := service.NewAuthService(
        userRepo, sessionRepo, redisClient, jwtService, logger,
    )
    
    // 8. Create handler (HTTP layer)
    authHandler := handler.NewAuthHandler(authService, logger)
    
    // 9. Setup routes
    router := setupRouter(authHandler, jwtService, redisClient, logger)
    
    // 10. Start HTTP server
    srv := &http.Server{Addr: ":8081", Handler: router}
    srv.ListenAndServe()
}
```

**Key Concepts:**
- Dependency injection (passing dependencies)
- Graceful shutdown
- Error handling

---

### 2. `internal/dto/auth.go` - Data Transfer Objects

**What it does:** Defines request and response structures.

```go
// RegisterRequest - What client sends
type RegisterRequest struct {
    TenantID  *uuid.UUID `json:"tenant_id,omitempty"` // Optional
    Email     string     `json:"email" binding:"required,email"`
    Password  string     `json:"password" binding:"required,min=8"`
    FirstName string     `json:"first_name" binding:"required"`
    LastName  string     `json:"last_name" binding:"required"`
    Role      string     `json:"role" binding:"omitempty,oneof=ADMIN STAFF CUSTOMER"`
}

// AuthResponse - What server returns
type AuthResponse struct {
    Success      bool      `json:"success"`
    Message      string    `json:"message"`
    AccessToken  string    `json:"access_token"`
    RefreshToken string    `json:"refresh_token"`
    TokenType    string    `json:"token_type"`
    ExpiresIn    int64     `json:"expires_in"`
    User         *UserInfo `json:"user"`
}
```

**Key Concepts:**
- JSON tags for serialization
- Validation tags (`binding:"required"`)
- Pointer types for optional fields

---

### 3. `internal/model/user.go` - Domain Models

**What it does:** Defines business entities.

```go
// Role - Type-safe enum
type Role string

const (
    RoleAdmin    Role = "ADMIN"
    RoleStaff    Role = "STAFF"
    RoleCustomer Role = "CUSTOMER"
)

// User - Core entity
type User struct {
    ID           uuid.UUID
    TenantID     uuid.UUID
    Email        string
    PasswordHash string    `json:"-"` // Hidden in JSON
    FirstName    string
    LastName     string
    Role         Role
    IsActive     bool
    CreatedAt    time.Time
    UpdatedAt    time.Time
}
```

**Key Concepts:**
- Type safety with custom types
- JSON tags control serialization
- Database tags for ORM mapping

---

### 4. `internal/repository/user_repository.go` - Data Access

**What it does:** Handles all database operations for users.

#### Interface Definition

```go
type UserRepository interface {
    Create(ctx context.Context, user *model.User) error
    FindByEmail(ctx context.Context, email string) (*model.User, error)
    FindByID(ctx context.Context, id uuid.UUID) (*model.User, error)
    UpdatePassword(ctx context.Context, userID uuid.UUID, passwordHash string) error
}
```

**Why Interface?**
- Enables testing (can create mock)
- Allows swapping implementations
- Follows dependency inversion principle

#### Implementation

```go
type userRepository struct {
    db *sql.DB
}

func (r *userRepository) Create(ctx context.Context, user *model.User) error {
    query := `
        INSERT INTO users (id, tenant_id, email, password_hash, ...)
        VALUES ($1, $2, $3, $4, ...)
    `
    
    // Parameterized query prevents SQL injection
    _, err := r.db.ExecContext(ctx, query,
        user.ID, user.TenantID, user.Email, user.PasswordHash, ...
    )
    
    return err
}
```

**Key Concepts:**
- Parameterized queries ($1, $2, ...)
- Context for cancellation
- Error translation

---

### 5. `internal/repository/session_repository.go` - Session Management

**What it does:** Manages user sessions.

```go
func (r *sessionRepository) Create(ctx context.Context, session *model.Session) error {
    query := `
        INSERT INTO sessions (id, user_id, refresh_token, user_agent, 
                            ip_address, expires_at, is_revoked, created_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
    `
    // ...
}

func (r *sessionRepository) FindByRefreshToken(ctx context.Context, refreshToken string) (*model.Session, error) {
    query := `
        SELECT id, user_id, refresh_token, user_agent, ip_address,
               expires_at, is_revoked, created_at
        FROM sessions
        WHERE refresh_token = $1 AND is_revoked = false
    `
    // Only return non-revoked sessions
}
```

**Key Concepts:**
- Session lifecycle
- Soft delete (is_revoked flag)
- Refresh token lookup

---

### 6. `internal/repository/redis_client.go` - Token Blacklist

**What it does:** Manages token blacklist in Redis.

```go
// BlacklistToken - Add token to blacklist
func (r *RedisClient) BlacklistToken(ctx context.Context, jti string, expiry time.Duration) error {
    key := fmt.Sprintf("blacklist:%s", jti)
    // Set with TTL (Time To Live)
    return r.client.Set(ctx, key, "1", expiry).Err()
}

// IsTokenBlacklisted - Check if token is blacklisted
func (r *RedisClient) IsTokenBlacklisted(ctx context.Context, jti string) (bool, error) {
    key := fmt.Sprintf("blacklist:%s", jti)
    val, err := r.client.Get(ctx, key).Result()
    if err == redis.Nil {
        return false, nil // Not found = not blacklisted
    }
    return val == "1", nil
}
```

**Key Concepts:**
- Key pattern: `blacklist:{session_id}`
- TTL (Time To Live) for auto-expiry
- Fast O(1) lookups

---

### 7. `internal/security/jwt.go` - JWT Handling

**What it does:** Generates and validates JWT tokens.

#### Token Generation

```go
func (j *JWTService) GenerateAccessToken(user *model.User, sessionID uuid.UUID) (string, error) {
    claims := JWTClaims{
        UserID:    user.ID.String(),
        Email:     user.Email,
        Role:      string(user.Role),
        TenantID:  user.TenantID.String(),
        SessionID: sessionID.String(),
        Type:      "access",
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(now.Add(j.expiration)),
            Issuer:    "booking-platform",
            Subject:   user.ID.String(),
            ID:        sessionID.String(), // jti for blacklist
        },
    }
    
    // Sign with HS256 algorithm
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(j.secret)
}
```

**JWT Structure:**
```
Header: {
  "alg": "HS256",
  "typ": "JWT"
}

Payload: {
  "sub": "user-uuid",
  "email": "user@example.com",
  "role": "ADMIN",
  "tenant_id": "tenant-uuid",
  "session_id": "session-uuid",
  "exp": 1700000000,
  "iss": "booking-platform"
}

Signature: HMAC_SHA256(
  base64(header) + "." + base64(payload),
  secret
)
```

#### Token Validation

```go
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
    
    // Extract claims
    if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
        return claims, nil
    }
    
    return nil, fmt.Errorf("invalid token")
}
```

**Key Concepts:**
- HS256 signing (symmetric key)
- Claims extraction
- Signature verification

---

### 8. `internal/security/password.go` - Password Security

**What it does:** Hashes and verifies passwords.

```go
func HashPassword(password string) (string, error) {
    // bcrypt.DefaultCost = 10
    // This means 2^10 = 1024 iterations
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    return string(bytes), err
}

func VerifyPassword(password, hash string) bool {
    // bcrypt automatically extracts salt from hash
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}
```

**How bcrypt works:**
1. Generates random salt
2. Combines salt + password
3. Hashes multiple times (cost factor)
4. Stores: `$2a$10$salt+hash` format

**Example:**
```
Password: "SecurePass123!"
Hash: "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"
```

**Key Concepts:**
- One-way hashing (cannot reverse)
- Salt prevents rainbow table attacks
- Cost factor controls speed vs security

---

### 9. `internal/service/auth_service.go` - Business Logic

**What it does:** Orchestrates authentication operations.

#### Service Structure

```go
type authService struct {
    userRepo    repository.UserRepository    // User data access
    sessionRepo repository.SessionRepository // Session data access
    redisClient *repository.RedisClient      // Token blacklist
    jwtService  *security.JWTService         // JWT operations
    logger      *zap.Logger                  // Logging
}
```

#### Register Flow

```go
func (s *authService) Register(...) (*dto.AuthResponse, error) {
    // Step 1: Check if user exists
    existingUser, err := s.userRepo.FindByEmail(ctx, req.Email)
    if existingUser != nil {
        return nil, fmt.Errorf("user already exists")
    }
    
    // Step 2: Handle tenant (create new or use existing)
    var tenantID uuid.UUID
    if req.TenantID != nil {
        tenantID = *req.TenantID // Join existing
    } else {
        tenantID = uuid.New() // Create new
    }
    
    // Step 3: Determine role
    role := model.RoleCustomer
    if req.Role != "" {
        role = model.Role(req.Role)
    } else if req.TenantID == nil {
        role = model.RoleAdmin // First user = admin
    }
    
    // Step 4: Hash password
    hashedPassword, err := security.HashPassword(req.Password)
    
    // Step 5: Create user
    user := &model.User{...}
    s.userRepo.Create(ctx, user)
    
    // Step 6: Generate tokens
    return s.generateTokens(ctx, user, userAgent, ipAddress, true, isNewTenant)
}
```

#### Login Flow

```go
func (s *authService) Login(...) (*dto.AuthResponse, error) {
    // Step 1: Find user
    user, err := s.userRepo.FindByEmail(ctx, req.Email)
    if err != nil {
        return nil, fmt.Errorf("invalid credentials") // Don't reveal if user exists
    }
    
    // Step 2: Check active status
    if !user.IsActive {
        return nil, fmt.Errorf("user account is inactive")
    }
    
    // Step 3: Verify password
    if !security.VerifyPassword(req.Password, user.PasswordHash) {
        return nil, fmt.Errorf("invalid credentials")
    }
    
    // Step 4: Generate tokens
    return s.generateTokens(ctx, user, userAgent, ipAddress, false, false)
}
```

#### Token Generation Flow

```go
func (s *authService) generateTokens(...) (*dto.AuthResponse, error) {
    // Step 1: Create session
    sessionID := uuid.New()
    refreshToken := uuid.New().String()
    
    session := &model.Session{
        ID:           sessionID,
        UserID:       user.ID,
        RefreshToken: refreshToken,
        UserAgent:    userAgent,
        IPAddress:    ipAddress,
        ExpiresAt:    time.Now().Add(7 * 24 * time.Hour),
        IsRevoked:    false,
    }
    s.sessionRepo.Create(ctx, session)
    
    // Step 2: Generate JWT
    accessToken, err := s.jwtService.GenerateAccessToken(user, sessionID)
    
    // Step 3: Generate message
    message := s.generateWelcomeMessage(user, isRegistration, isNewTenant)
    
    // Step 4: Return response
    return &dto.AuthResponse{
        Success:      true,
        Message:      message,
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        User:         &dto.UserInfo{...},
    }, nil
}
```

**Key Concepts:**
- Business logic only (no HTTP)
- Coordinates multiple repositories
- Error handling
- Logging

---

### 10. `internal/handler/auth_handler.go` - HTTP Layer

**What it does:** Handles HTTP requests and responses.

```go
func (h *AuthHandler) Login(c *gin.Context) {
    // Step 1: Parse request
    var req dto.LoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, dto.ErrorResponse{
            Error:   "validation_error",
            Message: err.Error(),
        })
        return
    }
    
    // Step 2: Extract metadata
    userAgent := c.GetHeader("User-Agent")
    ipAddress := c.ClientIP()
    
    // Step 3: Call service
    resp, err := h.authService.Login(c.Request.Context(), &req, userAgent, ipAddress)
    
    // Step 4: Handle errors
    if err != nil {
        c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
            Error:   "authentication_failed",
            Message: err.Error(),
        })
        return
    }
    
    // Step 5: Return success
    c.JSON(http.StatusOK, resp)
}
```

**Key Concepts:**
- Request parsing
- HTTP status codes
- Error formatting
- Context propagation

---

### 11. `internal/middleware/rbac.go` - Authentication & Authorization

**What it does:** Validates JWT and enforces RBAC.

#### AuthMiddleware Flow

```go
func AuthMiddleware(...) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Step 1: Extract token
        authHeader := c.GetHeader("Authorization")
        // "Bearer eyJhbGciOiJIUzI1NiIs..."
        
        // Step 2: Parse Bearer token
        parts := strings.Split(authHeader, " ")
        tokenString := parts[1]
        
        // Step 3: Validate JWT
        claims, err := jwtService.ValidateToken(tokenString)
        if err != nil {
            c.JSON(401, gin.H{"error": "invalid token"})
            c.Abort()
            return
        }
        
        // Step 4: Check blacklist
        jti, _ := jwtService.ExtractJTI(tokenString)
        blacklisted, _ := redisClient.IsTokenBlacklisted(ctx, jti)
        if blacklisted {
            c.JSON(401, gin.H{"error": "token revoked"})
            c.Abort()
            return
        }
        
        // Step 5: Set context for handlers
        c.Set("user_id", claims.UserID)
        c.Set("tenant_id", claims.TenantID)
        c.Set("role", claims.Role)
        c.Set("session_id", claims.SessionID)
        
        c.Next() // Continue to handler
    }
}
```

#### RBACMiddleware Flow

```go
func RBACMiddleware(allowedRoles ...model.Role) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Step 1: Get role from context (set by AuthMiddleware)
        roleStr, exists := c.Get("role")
        if !exists {
            c.JSON(401, gin.H{"error": "not authenticated"})
            c.Abort()
            return
        }
        
        // Step 2: Check if role is allowed
        userRole := model.Role(roleStr.(string))
        allowed := false
        for _, role := range allowedRoles {
            if userRole == role {
                allowed = true
                break
            }
        }
        
        // Step 3: Reject if not allowed
        if !allowed {
            c.JSON(403, gin.H{"error": "insufficient permissions"})
            c.Abort()
            return
        }
        
        c.Next()
    }
}
```

**Key Concepts:**
- Middleware chain
- Context setting
- Early return with Abort()
- Role checking

---

## 🔄 Complete Request Flow

### Example: Login Request

```
1. HTTP Request
   POST /api/v1/auth/login
   {
     "email": "user@example.com",
     "password": "SecurePass123!"
   }

2. Router (routes/routes.go)
   → Routes to authHandler.Login

3. Handler (handler/auth_handler.go)
   → Parses JSON
   → Extracts user agent & IP
   → Calls authService.Login()

4. Service (service/auth_service.go)
   → Calls userRepo.FindByEmail()
   → Calls security.VerifyPassword()
   → Calls generateTokens()

5. Repository (repository/user_repository.go)
   → Executes SQL query
   → Returns user from database

6. Security (security/password.go)
   → Compares password with hash
   → Returns true/false

7. Service (service/auth_service.go)
   → Calls sessionRepo.Create()
   → Calls jwtService.GenerateAccessToken()
   → Calls generateWelcomeMessage()

8. Repository (repository/session_repository.go)
   → Inserts session into database

9. Security (security/jwt.go)
   → Creates JWT with claims
   → Signs with secret

10. Service (service/auth_service.go)
    → Creates AuthResponse with user info
    → Returns to handler

11. Handler (handler/auth_handler.go)
    → Formats JSON response
    → Returns HTTP 200

12. HTTP Response
    {
      "success": true,
      "message": "Welcome back, ...",
      "access_token": "...",
      "user": {...}
    }
```

---

## 🎯 Key Design Patterns

### 1. Repository Pattern

**Purpose:** Abstract data access

```go
// Interface defines contract
type UserRepository interface {
    Create(ctx context.Context, user *User) error
}

// Implementation handles details
type userRepository struct {
    db *sql.DB
}
```

**Benefits:**
- Testable (can mock)
- Swappable (can change DB)
- Clean separation

### 2. Service Pattern

**Purpose:** Business logic layer

```go
type AuthService interface {
    Login(...) (*AuthResponse, error)
}

type authService struct {
    userRepo repository.UserRepository
    // ... other dependencies
}
```

**Benefits:**
- Reusable logic
- Testable
- No HTTP coupling

### 3. Dependency Injection

**Purpose:** Pass dependencies, don't create them

```go
// Good - Inject dependencies
func NewAuthService(
    userRepo repository.UserRepository,
    jwtService *security.JWTService,
) AuthService {
    return &authService{
        userRepo: userRepo,
        jwtService: jwtService,
    }
}

// Bad - Create dependencies inside
func NewAuthService() AuthService {
    db := sql.Open(...) // ❌ Hard to test
    return &authService{...}
}
```

---

## 📊 Database Schema Explained

### Users Table

```sql
CREATE TABLE users (
    id UUID PRIMARY KEY,                    -- Unique user ID
    tenant_id UUID NOT NULL,                -- Organization ID
    email VARCHAR(255) UNIQUE NOT NULL,     -- Login email
    password_hash TEXT NOT NULL,            -- Bcrypt hash
    first_name VARCHAR(100) NOT NULL,      -- User's first name
    last_name VARCHAR(100) NOT NULL,        -- User's last name
    role VARCHAR(20) CHECK (role IN ('ADMIN','STAFF','CUSTOMER')), -- RBAC
    is_active BOOLEAN DEFAULT true,         -- Account status
    created_at TIMESTAMP DEFAULT now(),      -- Audit trail
    updated_at TIMESTAMP DEFAULT now()      -- Last update
);
```

**Indexes:**
- `idx_users_email` - Fast email lookup
- `idx_users_tenant_id` - Fast tenant filtering

### Sessions Table

```sql
CREATE TABLE sessions (
    id UUID PRIMARY KEY,                    -- Session ID
    user_id UUID REFERENCES users(id),      -- Owner
    refresh_token TEXT NOT NULL,            -- Refresh token UUID
    user_agent TEXT,                        -- Browser/device info
    ip_address TEXT,                        -- Client IP
    expires_at TIMESTAMP NOT NULL,          -- Expiry time
    is_revoked BOOLEAN DEFAULT false,       -- Revocation flag
    created_at TIMESTAMP DEFAULT now()      -- Creation time
);
```

**Indexes:**
- `idx_sessions_refresh_token` - Fast token lookup
- `idx_sessions_user_id` - Fast user session queries
- `idx_sessions_is_revoked` - Fast revocation checks

---

## 🔐 Security Concepts

### 1. Password Hashing

**Why bcrypt?**
- Slow by design (prevents brute force)
- Includes salt automatically
- Industry standard

**How it works:**
```
Input: "SecurePass123!"
Process:
  1. Generate random salt
  2. Combine: salt + password
  3. Hash 1024 times (cost 10)
  4. Output: "$2a$10$salt+hash"
```

### 2. JWT Security

**Why JWT?**
- Stateless (no DB lookup needed)
- Scalable (works across instances)
- Contains user context

**Security measures:**
- Short expiry (15 minutes)
- Refresh token rotation
- Redis blacklist
- Signature verification

### 3. Token Blacklist

**Why needed?**
- Logout before token expires
- Force password reset
- Admin deactivation

**How it works:**
```
Logout:
  1. Revoke session in DB
  2. Add to Redis: blacklist:{session_id} = "1"
  3. Set TTL = token expiry

Validation:
  1. Extract session_id from JWT
  2. Check Redis: blacklist:{session_id}
  3. If found → reject
```

---

## 🧩 How Components Work Together

### Registration Flow Diagram

```
Client Request
    ↓
Handler (Parse JSON)
    ↓
Service.Register()
    ├──→ Repository.FindByEmail() (Check exists)
    ├──→ Security.HashPassword() (Hash password)
    ├──→ Repository.Create() (Save user)
    ├──→ Repository.Create() (Save session)
    ├──→ Security.GenerateAccessToken() (Create JWT)
    └──→ Service.generateWelcomeMessage() (Create message)
    ↓
Handler (Format JSON)
    ↓
HTTP Response
```

### Login Flow Diagram

```
Client Request
    ↓
Handler (Parse JSON)
    ↓
Service.Login()
    ├──→ Repository.FindByEmail() (Get user)
    ├──→ Security.VerifyPassword() (Check password)
    ├──→ Repository.Create() (Create session)
    ├──→ Security.GenerateAccessToken() (Create JWT)
    └──→ Service.generateWelcomeMessage() (Create message)
    ↓
Handler (Format JSON)
    ↓
HTTP Response
```

### Protected Endpoint Flow

```
Client Request (with JWT)
    ↓
AuthMiddleware
    ├──→ Security.ValidateToken() (Verify JWT)
    ├──→ Redis.IsTokenBlacklisted() (Check blacklist)
    └──→ Set user context
    ↓
Handler (Get user_id from context)
    ↓
Service.GetMe()
    └──→ Repository.FindByID() (Get user)
    ↓
Handler (Format JSON)
    ↓
HTTP Response
```

---

## 💡 Common Questions

### Q: Why separate handler, service, and repository?

**A:** Separation of concerns:
- **Handler:** HTTP-specific (parsing, status codes)
- **Service:** Business logic (validation, orchestration)
- **Repository:** Data access (SQL queries)

### Q: Why use interfaces?

**A:** Enables testing and flexibility:
- Can create mock implementations
- Can swap implementations
- Follows SOLID principles

### Q: Why context everywhere?

**A:** For cancellation, timeout, and tracing:
- Request cancellation
- Database query timeout
- Request ID propagation

### Q: Why Redis for blacklist?

**A:** Performance and scalability:
- O(1) lookup time
- Auto-expiry (TTL)
- Works across instances

### Q: Why session table?

**A:** Better than just refresh tokens:
- Track multiple devices
- Audit trail (IP, user agent)
- Manual revocation
- Expiry management

---

## 🎓 Next Steps

1. **Read the code** - Go through each file
2. **Run the service** - Test with curl/Postman
3. **Add features** - Try adding new endpoints
4. **Write tests** - Practice unit testing
5. **Study patterns** - Learn design patterns used

---

**You're now ready to understand and modify the auth service!** 🚀
