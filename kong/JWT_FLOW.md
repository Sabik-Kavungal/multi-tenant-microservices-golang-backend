# 🔐 JWT Flow Documentation - Kong Gateway

## Core Concept (1-Line Answer)

**User logs in ONCE with Auth Service → Gets JWT → Kong validates JWT → Kong forwards user info to services → Services trust Kong**

## Complete Flow

### 🟢 STEP 1: User Login (ONLY ONCE)

**Request:**
```http
POST http://kong:8000/v1/auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "SecurePass123!"
}
```

**What Happens:**
1. Request goes to Kong Gateway
2. Kong routes to Auth Service (no JWT validation - public endpoint)
3. Auth Service verifies credentials
4. Auth Service generates JWT token
5. Auth Service returns tokens

**JWT Payload Structure:**
```json
{
  "sub": "user-uuid",
  "tenant_id": "tenant-uuid",
  "role": "ADMIN",
  "email": "user@example.com",
  "session_id": "session-uuid",
  "exp": 1710000000,
  "iat": 1709990000,
  "iss": "auth-service"
}
```

**Response:**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000",
  "token_type": "Bearer",
  "expires_in": 900
}
```

**📌 Auth Service job ends here!**

---

### 🟢 STEP 2: All Other API Calls

**Request:**
```http
GET http://kong:8000/api/v1/bookings
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**What Happens:**

1. **Client sends request to Kong** with JWT in Authorization header

2. **Kong validates JWT:**
   - Extracts token from `Authorization: Bearer <token>`
   - Verifies signature using `JWT_SECRET`
   - Checks expiration
   - Validates token structure

3. **Kong extracts user info from JWT:**
   - `sub` → User ID
   - `tenant_id` → Tenant ID
   - `role` → User Role
   - `email` → User Email
   - `session_id` → Session ID

4. **Kong forwards request to service with headers:**
   ```http
   GET http://booking-service:8084/api/v1/bookings
   X-User-ID: user-uuid
   X-Tenant-ID: tenant-uuid
   X-User-Role: ADMIN
   X-User-Email: user@example.com
   X-Session-ID: session-uuid
   Authorization: Bearer <original-token>
   ```

5. **Service receives request:**
   - Service **trusts Kong** (Kong already validated the token)
   - Service extracts user info from headers
   - Service processes request with user context

---

## Kong Configuration

### Auth Service (Public - No JWT)

```yaml
- name: auth-service
  url: http://auth-service:8081
  routes:
    - paths: ["/v1/auth"]
  plugins:
    - name: rate-limiting  # Rate limit login attempts
    - name: cors            # CORS for web clients
```

**No JWT plugin** - Auth endpoints are public!

---

### Protected Services (JWT Required)

```yaml
- name: booking-service
  plugins:
    - name: jwt              # Validates JWT token
      config:
        header_names: ["authorization"]
    - name: serverless-function  # Extracts JWT claims
      config:
        functions:
          - |-
            return function()
              local jwt_token = ngx.ctx.authenticated_jwt_token
              if jwt_token then
                ngx.req.set_header("X-User-ID", jwt_token.sub or "")
                ngx.req.set_header("X-Tenant-ID", jwt_token.tenant_id or "")
                ngx.req.set_header("X-User-Role", jwt_token.role or "")
                ngx.req.set_header("X-User-Email", jwt_token.email or "")
                ngx.req.set_header("X-Session-ID", jwt_token.session_id or "")
              end
            end
    - name: rate-limiting    # Rate limit API calls
```

---

## How Services Use User Info

### Example: Booking Service Handler

```go
func (h *BookingHandler) CreateBooking(c *gin.Context) {
    // Extract user info from headers (set by Kong)
    userID := c.GetHeader("X-User-ID")
    tenantID := c.GetHeader("X-Tenant-ID")
    role := c.GetHeader("X-User-Role")
    
    // Service trusts Kong - no need to validate JWT again!
    // Kong already validated the token
    
    // Use user info for business logic
    booking := &Booking{
        UserID:   userID,
        TenantID: tenantID,
        // ...
    }
    
    // Process booking...
}
```

---

## Key Points

### ✅ What Kong Does

1. **Validates JWT** - Signature, expiration, structure
2. **Extracts claims** - User ID, tenant ID, role, etc.
3. **Forwards headers** - Services get user info automatically
4. **Rate limiting** - Protects services from abuse
5. **CORS handling** - For web clients

### ✅ What Services Do

1. **Trust Kong** - If request reaches service, JWT is valid
2. **Extract headers** - Get user info from `X-User-*` headers
3. **Business logic** - Use user context for operations
4. **No JWT validation** - Kong already did it!

### ✅ What Auth Service Does

1. **Login only** - User authenticates once
2. **Issue JWT** - Generate and return tokens
3. **Token refresh** - Issue new tokens when needed
4. **That's it!** - No involvement in other API calls

---

## Error Handling

### Invalid JWT

**Kong Response (401):**
```json
{
  "message": "No JWT found in request"
}
```

**Kong Response (401):**
```json
{
  "message": "Invalid JWT"
}
```

**Kong Response (401):**
```json
{
  "message": "JWT expired"
}
```

**Service never receives the request** - Kong blocks it!

---

## Security Benefits

1. **Single Point of Validation** - Kong validates all JWTs
2. **Services Don't Need JWT Secret** - Only Kong needs it
3. **Centralized Rate Limiting** - Kong protects all services
4. **Consistent User Context** - All services get same headers
5. **No Service-to-Auth Calls** - Services never call Auth Service

---

## Flow Diagram

```
┌─────────┐
│ Client  │
└────┬────┘
     │
     │ 1. POST /v1/auth/login
     ▼
┌─────────┐
│  Kong   │ ────► Auth Service (no JWT check)
└────┬────┘       Returns JWT
     │
     │ 2. GET /api/v1/bookings
     │    Authorization: Bearer <JWT>
     ▼
┌─────────┐
│  Kong   │
│  • Validates JWT
│  • Extracts claims
│  • Adds headers
└────┬────┘
     │
     │ X-User-ID: ...
     │ X-Tenant-ID: ...
     │ X-User-Role: ...
     ▼
┌──────────────┐
│ Booking      │
│ Service      │ ────► Trusts Kong, uses headers
└──────────────┘
```

---

## Testing

### Test Login (Get JWT)

```bash
curl -X POST http://localhost:8000/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "SecurePass123!"
  }'
```

### Test Protected Endpoint

```bash
curl -X GET http://localhost:8000/api/v1/bookings \
  -H "Authorization: Bearer <access_token>"
```

### Test Without JWT (Should Fail)

```bash
curl -X GET http://localhost:8000/api/v1/bookings
# Returns 401 Unauthorized
```

---

**This is the industry standard approach!** 🚀
