# 📝 API Request Examples - Auth Service

Complete examples for registration and login requests.

## 🔐 Registration Request

### Simple Registration (Recommended - No tenant_id needed!)

**Endpoint:** `POST http://localhost:8081/api/v1/auth/register`

**Request Body:**
```json
{
  "email": "admin@example.com",
  "password": "AdminPass123!",
  "first_name": "Admin",
  "last_name": "User"
}
```

**What Happens:**
- ✅ New tenant is created automatically
- ✅ User becomes **ADMIN** (first user of new organization)
- ✅ No need to know tenant_id!

**cURL Command:**
```bash
curl -X POST http://localhost:8081/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "password": "AdminPass123!",
    "first_name": "Admin",
    "last_name": "User"
  }'
```

---

### Register with Existing Tenant (Optional)

**Request Body:**
```json
{
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "staff@example.com",
  "password": "StaffPass123!",
  "first_name": "Staff",
  "last_name": "Member",
  "role": "STAFF"
}
```

**Use Case:** Joining an existing organization/team

**Success Response (201):**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000",
  "token_type": "Bearer",
  "expires_in": 900,
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "admin@example.com",
    "first_name": "Admin",
    "last_name": "User",
    "role": "ADMIN",
    "is_active": true
  }
}
```

---

### Register as STAFF

**Request Body:**
```json
{
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "staff@example.com",
  "password": "StaffPass123!",
  "first_name": "Staff",
  "last_name": "Member",
  "role": "STAFF"
}
```

---

### Register as CUSTOMER (Default)

**Request Body:**
```json
{
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "customer@example.com",
  "password": "CustomerPass123!",
  "first_name": "John",
  "last_name": "Doe"
}
```

**Note:** If `role` is not provided, defaults to `CUSTOMER`.

---

## 🔑 Login Request

### Login as ADMIN

**Endpoint:** `POST http://localhost:8081/api/v1/auth/login`

**Request Body:**
```json
{
  "email": "admin@example.com",
  "password": "AdminPass123!"
}
```

**cURL Command:**
```bash
curl -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "password": "AdminPass123!"
  }'
```

**Success Response (200):**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000",
  "token_type": "Bearer",
  "expires_in": 900,
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "admin@example.com",
    "first_name": "Admin",
    "last_name": "User",
    "role": "ADMIN",
    "is_active": true
  }
}
```

---

### Login as STAFF

**Request Body:**
```json
{
  "email": "staff@example.com",
  "password": "StaffPass123!"
}
```

---

### Login as CUSTOMER

**Request Body:**
```json
{
  "email": "customer@example.com",
  "password": "CustomerPass123!"
}
```

---

## 📋 Complete Workflow: Register and Login as Admin

### Step 1: Register Admin User (Simple - No tenant_id needed!)

```bash
curl -X POST http://localhost:8081/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "password": "AdminPass123!",
    "first_name": "Admin",
    "last_name": "User"
  }'
```

**What Happens:**
- New tenant is automatically created
- User becomes ADMIN (first user)
- Returns tokens with tenant_id

**Save the response tokens!**

---

### Step 2: Login as Admin (Alternative)

If you already registered, just login:

```bash
curl -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "password": "AdminPass123!"
  }'
```

---

### Step 3: Use Protected Endpoints

**Get Current User Info:**
```bash
curl -X GET http://localhost:8081/api/v1/auth/me \
  -H "Authorization: Bearer <access_token>"
```

**Response:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "admin@example.com",
  "first_name": "Admin",
  "last_name": "User",
  "role": "ADMIN",
  "is_active": true
}
```

---

## 🔧 Field Requirements

### Registration Fields

| Field | Type | Required | Description | Example |
|-------|------|----------|-------------|---------|
| `tenant_id` | UUID | ❌ **Optional** | If not provided, new tenant is created automatically | `"550e8400-e29b-41d4-a716-446655440000"` |
| `email` | string | ✅ Yes | Valid email address | `"admin@example.com"` |
| `password` | string | ✅ Yes | Min 8 characters | `"AdminPass123!"` |
| `first_name` | string | ✅ Yes | User's first name | `"Admin"` |
| `last_name` | string | ✅ Yes | User's last name | `"User"` |
| `role` | string | ❌ No | `ADMIN`, `STAFF`, or `CUSTOMER`. If no tenant_id, defaults to ADMIN | `"ADMIN"` |

**Note:** If `tenant_id` is not provided, a new tenant is created and the user becomes ADMIN automatically.

### Login Fields

| Field | Type | Required | Description | Example |
|-------|------|----------|-------------|---------|
| `email` | string | ✅ Yes | User email | `"admin@example.com"` |
| `password` | string | ✅ Yes | User password | `"AdminPass123!"` |

---

## 🎯 Role Values

- **ADMIN** - Full access, can manage everything
- **STAFF** - Can manage bookings, queue, etc.
- **CUSTOMER** - Can book and view status (default)

---

## ⚠️ Error Responses

### Registration Errors

**Email Already Exists (400):**
```json
{
  "error": "registration_failed",
  "message": "user with email admin@example.com already exists"
}
```

**Validation Error (400):**
```json
{
  "error": "validation_error",
  "message": "Key: 'RegisterRequest.Password' Error:Field validation for 'Password' failed on the 'min' tag"
}
```

### Login Errors

**Invalid Credentials (401):**
```json
{
  "error": "authentication_failed",
  "message": "invalid credentials"
}
```

**Inactive Account (401):**
```json
{
  "error": "authentication_failed",
  "message": "user account is inactive"
}
```

---

## 🧪 Quick Test Script

### PowerShell Script

```powershell
# Register Admin
$registerBody = @{
    tenant_id = "550e8400-e29b-41d4-a716-446655440000"
    email = "admin@example.com"
    password = "AdminPass123!"
    first_name = "Admin"
    last_name = "User"
    role = "ADMIN"
} | ConvertTo-Json

$registerResponse = Invoke-RestMethod -Uri "http://localhost:8081/api/v1/auth/register" `
    -Method POST `
    -ContentType "application/json" `
    -Body $registerBody

Write-Host "Registration successful!"
Write-Host "Access Token: $($registerResponse.access_token)"

# Login
$loginBody = @{
    email = "admin@example.com"
    password = "AdminPass123!"
} | ConvertTo-Json

$loginResponse = Invoke-RestMethod -Uri "http://localhost:8081/api/v1/auth/login" `
    -Method POST `
    -ContentType "application/json" `
    -Body $loginBody

Write-Host "Login successful!"
Write-Host "Access Token: $($loginResponse.access_token)"
```

---

## 📝 Notes

1. **Tenant ID**: You need a valid UUID for `tenant_id`. Generate one or use a fixed one for testing.
2. **Password**: Must be at least 8 characters long.
3. **Role**: Optional, defaults to `CUSTOMER` if not provided.
4. **Tokens**: Access token expires in 15 minutes, refresh token in 7 days.
5. **JWT Claims**: Token includes `sub`, `email`, `role`, `tenant_id`, `session_id`, and `iss: "booking-platform"`.

---

**Ready to test!** 🚀
