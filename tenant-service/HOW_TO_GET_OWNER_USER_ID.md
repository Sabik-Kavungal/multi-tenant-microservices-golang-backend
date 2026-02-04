# How to Get `owner_user_id` for Creating a Tenant

## Understanding `owner_user_id`

The `owner_user_id` is the **UUID of the authenticated user** who is creating the tenant. This is automatically extracted from your **JWT token** after you log in or register.

## Step-by-Step Process

### Step 1: Register or Login to Get JWT Token

#### Option A: Register (Creates New User)

```bash
curl -X POST http://localhost:8081/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "owner@example.com",
    "password": "password123",
    "first_name": "John",
    "last_name": "Doe"
  }'
```

**Response:**
```json
{
  "success": true,
  "message": "Welcome, John Doe!...",
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "abc123...",
  "token_type": "Bearer",
  "expires_in": 900,
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",  ← THIS IS YOUR USER ID
    "tenant_id": "...",
    "email": "owner@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "role": "ADMIN",
    "is_active": true
  }
}
```

#### Option B: Login (Existing User)

```bash
curl -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "owner@example.com",
    "password": "password123"
  }'
```

**Response:** Same format as above with `user.id` containing your user UUID.

### Step 2: Extract `user.id` from Response

From the auth response above, copy the `user.id` value:
- Example: `"550e8400-e29b-41d4-a716-446655440000"`

**Important:** This is your `owner_user_id` for creating a tenant.

### Step 3: Use JWT Token to Create Tenant

The `owner_user_id` in the request body **must match** the user ID in your JWT token.

**Create Tenant Request:**
```bash
curl -X POST http://localhost:8082/api/v1/tenants \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN_FROM_STEP_1" \
  -d '{
    "name": "Downtown Medical Clinic",
    "type": "CLINIC",
    "owner_user_id": "550e8400-e29b-41d4-a716-446655440000",
    "timezone": "America/New_York"
  }'
```

## How It Works Internally

1. **JWT Token Contains User Info:**
   - When you login/register, the JWT token includes:
     - `sub` (subject) = your user ID
     - `tenant_id` = your tenant ID
     - `role` = your role (ADMIN, STAFF, CUSTOMER)
     - `email` = your email

2. **Kong API Gateway Validates JWT:**
   - Kong validates your JWT token
   - Extracts user info and forwards it as headers:
     - `X-User-ID` = your user ID
     - `X-Tenant-ID` = your tenant ID
     - `X-User-Role` = your role

3. **Tenant Service Validates:**
   - Extracts `user_id` from JWT headers
   - Compares with `owner_user_id` in request body
   - Must match, otherwise request is rejected

## Quick Reference

| Source | Value |
|--------|-------|
| **From Auth Response** | `response.user.id` |
| **From JWT Token** | Decode JWT → `sub` claim |
| **In Request Body** | Must match JWT user ID |

## Example Complete Flow

```bash
# 1. Register/Login
AUTH_RESPONSE=$(curl -X POST http://localhost:8081/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123","first_name":"Test","last_name":"User"}')

# 2. Extract tokens (in real app, parse JSON)
ACCESS_TOKEN="YOUR_TOKEN_HERE"
USER_ID="550e8400-e29b-41d4-a716-446655440000"

# 3. Create Tenant
curl -X POST http://localhost:8082/api/v1/tenants \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d "{
    \"name\": \"My Clinic\",
    \"type\": \"CLINIC\",
    \"owner_user_id\": \"$USER_ID\",
    \"timezone\": \"UTC\"
  }"
```

## Important Notes

⚠️ **Security:** The `owner_user_id` in the request **must match** the authenticated user's ID from the JWT token. You cannot create a tenant for someone else.

✅ **Best Practice:** The `owner_user_id` should be the same user who is authenticated (the one in the JWT token).
