# 📡 Auth Service API Documentation

Complete API reference for the Authentication Service.

## Base URL

```
http://localhost:8081/v1
```

## Authentication

Protected endpoints require a JWT access token in the Authorization header:

```
Authorization: Bearer <access_token>
```

## Endpoints

### Public Endpoints

#### 1. Register User

Create a new user account.

**Endpoint:** `POST /auth/register`

**Request Body:**
```json
{
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "password": "SecurePass123!",
  "first_name": "John",
  "last_name": "Doe",
  "role": "CUSTOMER"
}
```

**Field Descriptions:**
- `tenant_id` (required, UUID): Tenant/organization ID
- `email` (required, string, email format): User email address
- `password` (required, string, min 8 chars): User password
- `first_name` (required, string): User's first name
- `last_name` (required, string): User's last name
- `role` (optional, string): User role - `ADMIN`, `STAFF`, or `CUSTOMER` (default: `CUSTOMER`)

**Success Response (201 Created):**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000",
  "token_type": "Bearer",
  "expires_in": 900,
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "role": "CUSTOMER",
    "is_active": true
  }
}
```

**Error Responses:**

| Status | Error Code | Description |
|--------|-----------|-------------|
| 400 | `validation_error` | Invalid request body |
| 400 | `registration_failed` | Email already exists |

**Example cURL:**
```bash
curl -X POST http://localhost:8081/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "password": "SecurePass123!",
    "first_name": "John",
    "last_name": "Doe"
  }'
```

---

#### 2. Login

Authenticate user and receive tokens.

**Endpoint:** `POST /auth/login`

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "SecurePass123!"
}
```

**Field Descriptions:**
- `email` (required, string, email format): User email
- `password` (required, string): User password

**Success Response (200 OK):**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000",
  "token_type": "Bearer",
  "expires_in": 900,
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "role": "ADMIN",
    "is_active": true
  }
}
```

**Error Responses:**

| Status | Error Code | Description |
|--------|-----------|-------------|
| 400 | `validation_error` | Invalid request body |
| 401 | `authentication_failed` | Invalid credentials or inactive account |

**Example cURL:**
```bash
curl -X POST http://localhost:8081/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "SecurePass123!"
  }'
```

---

#### 3. Refresh Token

Get new access token using refresh token.

**Endpoint:** `POST /auth/refresh`

**Request Body:**
```json
{
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Field Descriptions:**
- `refresh_token` (required, string, UUID): Valid refresh token

**Success Response (200 OK):**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "660e8400-e29b-41d4-a716-446655440001",
  "token_type": "Bearer",
  "expires_in": 900,
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "role": "ADMIN",
    "is_active": true
  }
}
```

**Note:** Refresh token is rotated - old token becomes invalid.

**Error Responses:**

| Status | Error Code | Description |
|--------|-----------|-------------|
| 400 | `validation_error` | Invalid request body |
| 401 | `token_refresh_failed` | Invalid or expired refresh token |

**Example cURL:**
```bash
curl -X POST http://localhost:8081/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{
    "refresh_token": "550e8400-e29b-41d4-a716-446655440000"
  }'
```

---

### Protected Endpoints

All protected endpoints require authentication via JWT token.

#### 4. Get Current User

Retrieve authenticated user's information.

**Endpoint:** `GET /auth/me`

**Headers:**
```
Authorization: Bearer <access_token>
```

**Success Response (200 OK):**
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

**Error Responses:**

| Status | Error Code | Description |
|--------|-----------|-------------|
| 401 | `unauthorized` | Missing or invalid token |
| 500 | `get_me_failed` | Internal server error |

**Example cURL:**
```bash
curl -X GET http://localhost:8081/v1/auth/me \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

---

#### 5. Logout

Invalidate current session and blacklist access token.

**Endpoint:** `POST /auth/logout`

**Headers:**
```
Authorization: Bearer <access_token>
```

**Success Response (200 OK):**
```json
{
  "message": "logged out successfully"
}
```

**What happens:**
1. Session is revoked in database
2. Access token is blacklisted in Redis
3. Refresh token becomes invalid

**Error Responses:**

| Status | Error Code | Description |
|--------|-----------|-------------|
| 401 | `unauthorized` | Missing or invalid token |
| 500 | `logout_failed` | Internal server error |

**Example cURL:**
```bash
curl -X POST http://localhost:8081/v1/auth/logout \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

---

#### 6. Change Password

Update user password and invalidate all sessions.

**Endpoint:** `POST /auth/change-password`

**Headers:**
```
Authorization: Bearer <access_token>
```

**Request Body:**
```json
{
  "current_password": "OldPass123!",
  "new_password": "NewSecurePass123!"
}
```

**Field Descriptions:**
- `current_password` (required, string): Current password
- `new_password` (required, string, min 8 chars): New password

**Success Response (200 OK):**
```json
{
  "message": "password changed successfully"
}
```

**Security Note:** All user sessions are revoked after password change.

**Error Responses:**

| Status | Error Code | Description |
|--------|-----------|-------------|
| 400 | `validation_error` | Invalid request body |
| 400 | `change_password_failed` | Current password incorrect |
| 401 | `unauthorized` | Missing or invalid token |

**Example cURL:**
```bash
curl -X POST http://localhost:8081/v1/auth/change-password \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -H "Content-Type: application/json" \
  -d '{
    "current_password": "OldPass123!",
    "new_password": "NewSecurePass123!"
  }'
```

---

### Health Check

#### 7. Health Check

Check service health status.

**Endpoint:** `GET /health`

**Success Response (200 OK):**
```json
{
  "status": "healthy",
  "service": "auth-service"
}
```

**Example cURL:**
```bash
curl -X GET http://localhost:8081/v1/health
```

---

## Error Response Format

All error responses follow this structure:

```json
{
  "error": "error_code",
  "message": "Human readable error message"
}
```

## JWT Token Structure

Access tokens contain the following claims:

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

## Token Usage

### Access Token
- **Lifetime:** 15 minutes
- **Storage:** Client memory (not localStorage)
- **Usage:** Include in `Authorization: Bearer <token>` header
- **Refresh:** Use refresh token when expired

### Refresh Token
- **Lifetime:** 7 days
- **Storage:** Secure storage (httpOnly cookie recommended for web)
- **Usage:** Send to `/auth/refresh` endpoint
- **Rotation:** New token issued on each refresh

## Rate Limiting

Rate limiting is handled by Kong Gateway:
- Login/Register: 5 requests per minute per IP
- Refresh: 10 requests per minute per IP
- Protected endpoints: Based on JWT validation

## Status Codes

| Code | Meaning |
|------|---------|
| 200 | Success |
| 201 | Created |
| 400 | Bad Request (validation error) |
| 401 | Unauthorized (invalid/missing token) |
| 403 | Forbidden (insufficient permissions) |
| 500 | Internal Server Error |

---

**Last Updated:** 2024
