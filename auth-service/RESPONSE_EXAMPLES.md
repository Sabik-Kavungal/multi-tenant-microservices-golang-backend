# 📋 API Response Examples

Complete response examples for all authentication endpoints.

## 🔐 Registration Response

### Request
```json
{
  "tenant_id": "61b6fb67-471d-40ef-99cb-3d2fbe33c769",
  "email": "sabik@gmail.com",
  "password": "SecurePass123!",
  "first_name": "sabik",
  "last_name": "kavungal",
  "role": "STAFF"
}
```

### Success Response (201 Created)
```json
{
  "success": true,
  "message": "Welcome, sabik kavungal! You have successfully joined Organization 61b6fb67 as a Staff member. You can manage bookings and queue operations.",
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000",
  "token_type": "Bearer",
  "expires_in": 900,
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "tenant_id": "61b6fb67-471d-40ef-99cb-3d2fbe33c769",
    "email": "sabik@gmail.com",
    "first_name": "sabik",
    "last_name": "kavungal",
    "role": "STAFF",
    "is_active": true
  }
}
```

**Message Types:**
- **New Tenant (ADMIN):** "Welcome, [Name]! You have successfully created your organization and been assigned the Administrator role..."
- **Join via Invitation (STAFF):** "Welcome, [Name]! You have successfully joined Organization [ID] as a Staff member..."
- **Join via Invitation (CUSTOMER):** "Welcome, [Name]! You have successfully joined Organization [ID]..."

---

## 🔑 Login Response

### Request
```json
{
  "email": "sabik@gmail.com",
  "password": "SecurePass123!"
}
```

### Success Response (200 OK)
```json
{
  "success": true,
  "message": "Welcome back, sabik kavungal! You are logged in as Staff member of Organization 61b6fb67. You can manage bookings and queue operations.",
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000",
  "token_type": "Bearer",
  "expires_in": 900,
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "tenant_id": "61b6fb67-471d-40ef-99cb-3d2fbe33c769",
    "email": "sabik@gmail.com",
    "first_name": "sabik",
    "last_name": "kavungal",
    "role": "STAFF",
    "is_active": true
  }
}
```

**Login Message Types (Role-Based):**
- **ADMIN:** "Welcome back, [Name]! You are logged in as Administrator of Organization [ID]. You have full access to manage your organization."
- **STAFF:** "Welcome back, [Name]! You are logged in as Staff member of Organization [ID]. You can manage bookings and queue operations."
- **CUSTOMER:** "Welcome back, [Name]! You are logged in to Organization [ID]. You can make bookings and view your booking status."

---

## 🔄 Refresh Token Response

### Request
```json
{
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000"
}
```

### Success Response (200 OK)
```json
{
  "success": true,
  "message": "Welcome back, sabik kavungal! You have successfully logged in.",
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "660e8400-e29b-41d4-a716-446655440001",
  "token_type": "Bearer",
  "expires_in": 900,
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "tenant_id": "61b6fb67-471d-40ef-99cb-3d2fbe33c769",
    "email": "sabik@gmail.com",
    "first_name": "sabik",
    "last_name": "kavungal",
    "role": "STAFF",
    "is_active": true
  }
}
```

---

## Response Fields

| Field | Type | Description |
|-------|------|-------------|
| `success` | boolean | Always `true` for successful responses |
| `message` | string | Welcome message personalized with user name |
| `access_token` | string | JWT access token (15 min expiry) |
| `refresh_token` | string | Refresh token UUID (7 days expiry) |
| `token_type` | string | Always "Bearer" |
| `expires_in` | number | Token expiry in seconds (900 = 15 minutes) |
| `user` | object | Complete user information |

### User Object Fields

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | User UUID |
| `tenant_id` | string | Tenant/Organization UUID |
| `email` | string | User email address |
| `first_name` | string | User's first name |
| `last_name` | string | User's last name |
| `role` | string | User role: `ADMIN`, `STAFF`, or `CUSTOMER` |
| `is_active` | boolean | Account active status |

---

## Error Responses

### Registration Error (400)
```json
{
  "error": "registration_failed",
  "message": "user with email sabik@gmail.com already exists"
}
```

### Login Error (401)
```json
{
  "error": "authentication_failed",
  "message": "invalid credentials"
}
```

---

## Complete Example Flow

### 1. Register User
```bash
curl -X POST http://localhost:8081/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "tenant_id": "61b6fb67-471d-40ef-99cb-3d2fbe33c769",
    "email": "sabik@gmail.com",
    "password": "SecurePass123!",
    "first_name": "sabik",
    "last_name": "kavungal",
    "role": "STAFF"
  }'
```

**Response:**
```json
{
  "success": true,
  "message": "Welcome sabik kavungal! Your account has been created successfully.",
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "...",
  "token_type": "Bearer",
  "expires_in": 900,
  "user": {
    "id": "...",
    "tenant_id": "61b6fb67-471d-40ef-99cb-3d2fbe33c769",
    "email": "sabik@gmail.com",
    "first_name": "sabik",
    "last_name": "kavungal",
    "role": "STAFF",
    "is_active": true
  }
}
```

### 2. Login User
```bash
curl -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "sabik@gmail.com",
    "password": "SecurePass123!"
  }'
```

**Response:**
```json
{
  "success": true,
  "message": "Welcome back, sabik kavungal! You have successfully logged in.",
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "...",
  "token_type": "Bearer",
  "expires_in": 900,
  "user": {
    "id": "...",
    "tenant_id": "61b6fb67-471d-40ef-99cb-3d2fbe33c769",
    "email": "sabik@gmail.com",
    "first_name": "sabik",
    "last_name": "kavungal",
    "role": "STAFF",
    "is_active": true
  }
}
```

---

**All responses are now well-formatted with welcome messages!** 🎉
