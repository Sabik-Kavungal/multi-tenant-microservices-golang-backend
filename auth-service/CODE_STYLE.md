# 📝 Code Style Guide - Auth Service

This document outlines the coding standards and best practices for the Auth Service codebase.

## Table of Contents

- [General Principles](#general-principles)
- [Naming Conventions](#naming-conventions)
- [Code Organization](#code-organization)
- [Error Handling](#error-handling)
- [Testing Standards](#testing-standards)
- [Documentation](#documentation)

## General Principles

### 1. Clean Code
- **Readability over cleverness** - Code should be easy to understand
- **Small functions** - Functions should do one thing well
- **DRY (Don't Repeat Yourself)** - Avoid code duplication
- **SOLID principles** - Follow object-oriented design principles

### 2. Go-Specific Guidelines
- Follow [Effective Go](https://go.dev/doc/effective_go) guidelines
- Use `gofmt` for formatting
- Use `golint` and `golangci-lint` for linting
- Prefer composition over inheritance

## Naming Conventions

### Packages

✅ **Good:**
```go
package handler
package service
package repository
```

❌ **Bad:**
```go
package handlers  // plural
package authHandler  // mixed case
package auth_handler  // underscores
```

**Rule:** Use lowercase, single-word package names.

---

### Functions

**Exported functions (PascalCase):**
```go
func NewAuthService(...) AuthService
func ValidateToken(token string) (*JWTClaims, error)
```

**Unexported functions (camelCase):**
```go
func generateTokens(ctx context.Context, user *User) (*AuthResponse, error)
func hashPassword(password string) (string, error)
```

**Rule:** 
- Exported: `PascalCase`
- Unexported: `camelCase`
- Use verb-noun pattern: `GetUser`, `CreateSession`

---

### Variables

**Local variables:**
```go
userID := uuid.New()
accessToken := "eyJhbGci..."
err := s.repo.Create(ctx, user)
```

**Package-level variables:**
```go
var (
    defaultExpiration = 15 * time.Minute
    ErrUserNotFound   = errors.New("user not found")
)
```

**Constants:**
```go
const (
    RoleAdmin    Role = "ADMIN"
    RoleStaff    Role = "STAFF"
    RoleCustomer Role = "CUSTOMER"
)
```

**Rule:**
- Use short names for local variables
- Use descriptive names for package-level variables
- Constants: `PascalCase` for exported, `camelCase` for unexported

---

### Types

**Structs:**
```go
type User struct {
    ID        uuid.UUID
    Email     string
    TenantID  uuid.UUID
    Role      Role
    IsActive  bool
    CreatedAt time.Time
}
```

**Interfaces:**
```go
type UserRepository interface {
    Create(ctx context.Context, user *User) error
    FindByID(ctx context.Context, id uuid.UUID) (*User, error)
}
```

**Rule:**
- Use `PascalCase` for all types
- Interface names should end with `-er` when possible: `Reader`, `Writer`, `Repository`
- Keep interfaces small and focused

---

## Code Organization

### File Structure

**One type per file (when possible):**
```
user_repository.go    // UserRepository interface and implementation
session_repository.go // SessionRepository interface and implementation
```

**Group related code:**
```go
// user_repository.go
package repository

// Interface
type UserRepository interface {
    // methods
}

// Implementation
type userRepository struct {
    db *sql.DB
}

// Constructor
func NewUserRepository(db *sql.DB) UserRepository {
    return &userRepository{db: db}
}

// Methods
func (r *userRepository) Create(...) error {
    // implementation
}
```

---

### Function Organization

**Order within a file:**
1. Package declaration
2. Imports (std, third-party, local)
3. Constants
4. Variables
5. Types
6. Constructors
7. Methods (grouped by receiver)

**Example:**
```go
package service

import (
    "context"
    "fmt"
    
    "github.com/google/uuid"
    "go.uber.org/zap"
    
    "github.com/saas-platform/microservices/auth-service/internal/dto"
)

const defaultRole = "CUSTOMER"

type authService struct {
    userRepo repository.UserRepository
    logger   *zap.Logger
}

func NewAuthService(...) AuthService {
    return &authService{...}
}

func (s *authService) Login(...) (*dto.AuthResponse, error) {
    // implementation
}
```

---

### Dependency Injection

✅ **Good: Constructor injection**
```go
type AuthService struct {
    userRepo    repository.UserRepository
    sessionRepo repository.SessionRepository
    jwtService  *security.JWTService
    logger      *zap.Logger
}

func NewAuthService(
    userRepo repository.UserRepository,
    sessionRepo repository.SessionRepository,
    jwtService *security.JWTService,
    logger *zap.Logger,
) AuthService {
    return &AuthService{
        userRepo:    userRepo,
        sessionRepo: sessionRepo,
        jwtService:  jwtService,
        logger:      logger,
    }
}
```

❌ **Bad: Global variables or package-level dependencies**
```go
var db *sql.DB  // Don't do this

func Login(...) {
    // Directly using global db
}
```

---

## Error Handling

### Error Creation

✅ **Good: Wrapped errors with context**
```go
if err != nil {
    return fmt.Errorf("failed to create user: %w", err)
}
```

✅ **Good: Custom error types**
```go
var ErrUserNotFound = errors.New("user not found")

func (r *repo) FindByID(ctx context.Context, id uuid.UUID) (*User, error) {
    // ...
    if err == sql.ErrNoRows {
        return nil, ErrUserNotFound
    }
    return nil, err
}
```

❌ **Bad: Generic errors**
```go
return nil, errors.New("error")  // Too generic
```

---

### Error Checking

✅ **Good: Check errors immediately**
```go
user, err := s.repo.FindByID(ctx, userID)
if err != nil {
    return nil, fmt.Errorf("failed to find user: %w", err)
}
```

❌ **Bad: Ignoring errors**
```go
user, _ := s.repo.FindByID(ctx, userID)  // Don't ignore errors
```

---

### Logging Errors

✅ **Good: Structured logging with context**
```go
if err != nil {
    s.logger.Error("failed to create user",
        zap.Error(err),
        zap.String("email", req.Email),
        zap.String("tenant_id", req.TenantID.String()),
    )
    return nil, fmt.Errorf("failed to create user")
}
```

❌ **Bad: Print statements or unstructured logs**
```go
fmt.Printf("Error: %v\n", err)  // Don't use fmt.Printf
log.Println(err)  // Use structured logging instead
```

---

## Context Usage

### Always Pass Context

✅ **Good: Context in all methods**
```go
func (s *service) GetUser(ctx context.Context, id uuid.UUID) (*User, error) {
    return s.repo.FindByID(ctx, id)
}
```

❌ **Bad: Missing context**
```go
func (s *service) GetUser(id uuid.UUID) (*User, error) {
    return s.repo.FindByID(context.Background(), id)  // Don't create new context
}
```

---

### Context Cancellation

✅ **Good: Respect context cancellation**
```go
func (r *repo) FindByID(ctx context.Context, id uuid.UUID) (*User, error) {
    query := "SELECT * FROM users WHERE id = $1"
    row := r.db.QueryRowContext(ctx, query, id)  // Uses context
    // ...
}
```

---

## Testing Standards

### Test Structure

✅ **Good: Arrange-Act-Assert pattern**
```go
func TestAuthService_Login(t *testing.T) {
    // Arrange
    mockRepo := &MockUserRepository{}
    service := NewAuthService(mockRepo, ...)
    req := &dto.LoginRequest{
        Email:    "test@example.com",
        Password: "password123",
    }
    
    // Act
    result, err := service.Login(context.Background(), req, "", "")
    
    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, result)
    assert.NotEmpty(t, result.AccessToken)
}
```

---

### Test Naming

**Format:** `Test<Type>_<Method>_<Scenario>`

```go
func TestAuthService_Login_Success(t *testing.T) { }
func TestAuthService_Login_InvalidCredentials(t *testing.T) { }
func TestAuthService_Login_InactiveUser(t *testing.T) { }
```

---

### Table-Driven Tests

✅ **Good: Table-driven tests for multiple scenarios**
```go
func TestValidatePassword(t *testing.T) {
    tests := []struct {
        name     string
        password string
        hash     string
        want     bool
    }{
        {"valid password", "password123", "$2a$10$...", true},
        {"invalid password", "wrongpass", "$2a$10$...", false},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := security.VerifyPassword(tt.password, tt.hash)
            assert.Equal(t, tt.want, got)
        })
    }
}
```

---

## Documentation

### Package Documentation

✅ **Good: Package-level documentation**
```go
// Package service provides business logic for authentication.
// It handles user registration, login, token management, and session lifecycle.
package service
```

---

### Function Documentation

✅ **Good: Document exported functions**
```go
// Login authenticates a user and returns access and refresh tokens.
// It validates credentials, checks user status, and creates a new session.
// Returns an error if credentials are invalid or user is inactive.
func (s *authService) Login(
    ctx context.Context,
    req *dto.LoginRequest,
    userAgent, ipAddress string,
) (*dto.AuthResponse, error) {
    // ...
}
```

---

### Inline Comments

✅ **Good: Explain why, not what**
```go
// Check if user is active before allowing login
// Inactive users may be suspended or deleted
if !user.IsActive {
    return nil, fmt.Errorf("user account is inactive")
}

// Rotate refresh token for security
// Old token is invalidated, new token is issued
_ = s.sessionRepo.RevokeSession(ctx, session.ID)
```

❌ **Bad: Obvious comments**
```go
// Get user by email
user, err := s.repo.FindByEmail(ctx, email)  // Comment is redundant
```

---

## Code Examples

### Well-Structured Method

```go
// Login authenticates a user and returns JWT tokens.
// It performs the following steps:
// 1. Validates user credentials
// 2. Checks user account status
// 3. Creates a new session
// 4. Generates access and refresh tokens
func (s *authService) Login(
    ctx context.Context,
    req *dto.LoginRequest,
    userAgent, ipAddress string,
) (*dto.AuthResponse, error) {
    // Step 1: Find user by email
    user, err := s.userRepo.FindByEmail(ctx, req.Email)
    if err != nil {
        // Don't reveal if user exists (security best practice)
        return nil, fmt.Errorf("invalid credentials")
    }

    // Step 2: Check if user is active
    if !user.IsActive {
        return nil, fmt.Errorf("user account is inactive")
    }

    // Step 3: Verify password
    if !security.VerifyPassword(req.Password, user.PasswordHash) {
        return nil, fmt.Errorf("invalid credentials")
    }

    // Step 4: Generate tokens with session
    return s.generateTokens(ctx, user, userAgent, ipAddress)
}
```

---

## Linting and Formatting

### Tools

```bash
# Format code
go fmt ./...

# Run linter
golangci-lint run ./...

# Run vet
go vet ./...
```

### Pre-commit Checklist

- [ ] Code formatted with `go fmt`
- [ ] No linter errors
- [ ] All tests pass
- [ ] Error handling is proper
- [ ] Context is used correctly
- [ ] Logging is structured
- [ ] Documentation is updated

---

## Summary

### Key Takeaways

1. ✅ **Use clear, descriptive names**
2. ✅ **Keep functions small and focused**
3. ✅ **Handle errors explicitly**
4. ✅ **Use context for cancellation**
5. ✅ **Write tests for all functionality**
6. ✅ **Document exported functions**
7. ✅ **Follow Go conventions**
8. ✅ **Use dependency injection**

### Anti-Patterns to Avoid

❌ Global variables  
❌ Ignoring errors  
❌ Missing context  
❌ Long functions (>50 lines)  
❌ Deep nesting (>3 levels)  
❌ Magic numbers (use constants)  
❌ Generic error messages  

---

**Remember:** Code is read more often than it's written. Write for your future self and your teammates! 🚀
