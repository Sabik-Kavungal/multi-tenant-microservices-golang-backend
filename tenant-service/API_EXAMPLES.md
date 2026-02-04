# Tenant Service - API Examples

Complete request/response examples for all endpoints.

## Base URL

**⚠️ IMPORTANT: Use Kong API Gateway (port 8000), not direct service (8082)**

```
http://localhost:8000/api/v1
```

All requests (except health check) require JWT authentication via `Authorization: Bearer <token>` header.

**Note:** Kong validates JWT and forwards user info as headers. Don't call the service directly on port 8082.

## Health Check

### GET /health

**Request:**
```bash
curl http://localhost:8082/api/v1/health
```

**Response (200):**
```json
{
  "status": "healthy",
  "service": "tenant-service"
}
```

## Tenant Management

### 1. Create Tenant

**POST /v1/tenants**

**Prerequisites:**
- You must first login/register via auth-service to get a JWT token
- **Who Can Create:** ANY authenticated user (ADMIN, STAFF, or CUSTOMER) - no role restriction
- The `owner_user_id` is the user ID from your auth response (`user.id` field)
- The `owner_user_id` in the request must match the user ID in your JWT token

**Authorization:** No role restriction - any authenticated user can create a tenant.

**Request:**
```bash
curl -X POST http://localhost:8082/api/v1/tenants \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "name": "Downtown Medical Clinic",
    "type": "CLINIC",
    "owner_user_id": "550e8400-e29b-41d4-a716-446655440000",
    "timezone": "America/New_York"
  }'
```

**How to get `owner_user_id`:**
1. Register/Login via `POST /api/v1/auth/register` or `/api/v1/auth/login`
2. Extract `user.id` from the auth response
3. Use that UUID as `owner_user_id` (must match the user in JWT token)

See `HOW_TO_GET_OWNER_USER_ID.md` for detailed instructions.

**Response (201):**
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "name": "Downtown Medical Clinic",
  "type": "CLINIC",
  "owner_user_id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "ACTIVE",
  "timezone": "America/New_York",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

### 2. Get Tenant

**GET /v1/tenants/{id}**

**Request:**
```bash
curl http://localhost:8082/api/v1/tenants/123e4567-e89b-12d3-a456-426614174000 \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

**Response (200):**
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "name": "Downtown Medical Clinic",
  "type": "CLINIC",
  "owner_user_id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "ACTIVE",
  "timezone": "America/New_York",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

### 3. Update Tenant (ADMIN only)

**PUT /v1/tenants/{id}**

**Request:**
```bash
curl -X PUT http://localhost:8082/api/v1/tenants/123e4567-e89b-12d3-a456-426614174000 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "name": "Downtown Medical & Wellness Clinic",
    "status": "ACTIVE"
  }'
```

**Response (200):**
```json
{
  "message": "tenant updated successfully"
}
```

### 4. Delete Tenant (ADMIN only)

**DELETE /v1/tenants/{id}**

**Request:**
```bash
curl -X DELETE http://localhost:8082/api/v1/tenants/123e4567-e89b-12d3-a456-426614174000 \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

**Response (200):**
```json
{
  "message": "tenant deleted successfully"
}
```

## Settings Management

### 1. Get Settings

**GET /v1/tenants/{id}/settings**

**Request:**
```bash
curl http://localhost:8082/api/v1/tenants/123e4567-e89b-12d3-a456-426614174000/settings \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

**Response (200):**
```json
{
  "tenant_id": "123e4567-e89b-12d3-a456-426614174000",
  "max_daily_bookings": 100,
  "allow_walkins": true,
  "cancellation_window_minutes": 60,
  "queue_enabled": true,
  "auto_assign_staff": false
}
```

### 2. Update Settings (ADMIN only)

**PUT /v1/tenants/{id}/settings**

**Request:**
```bash
curl -X PUT http://localhost:8082/api/v1/tenants/123e4567-e89b-12d3-a456-426614174000/settings \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "max_daily_bookings": 150,
    "allow_walkins": false,
    "cancellation_window_minutes": 120,
    "queue_enabled": true,
    "auto_assign_staff": true
  }'
```

**Response (200):**
```json
{
  "message": "settings updated successfully"
}
```

## Working Hours

### 1. Get Working Hours

**GET /v1/tenants/{id}/hours**

**Request:**
```bash
curl http://localhost:8082/api/v1/tenants/123e4567-e89b-12d3-a456-426614174000/hours \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

**Response (200):**
```json
[
  {
    "id": "abc123",
    "tenant_id": "123e4567-e89b-12d3-a456-426614174000",
    "day_of_week": 0,
    "open_time": null,
    "close_time": null,
    "is_closed": true
  },
  {
    "id": "def456",
    "tenant_id": "123e4567-e89b-12d3-a456-426614174000",
    "day_of_week": 1,
    "open_time": "09:00",
    "close_time": "17:00",
    "is_closed": false
  },
  {
    "id": "ghi789",
    "tenant_id": "123e4567-e89b-12d3-a456-426614174000",
    "day_of_week": 2,
    "open_time": "09:00",
    "close_time": "17:00",
    "is_closed": false
  }
]
```

### 2. Update Working Hours

**PUT /v1/tenants/{id}/hours**

**Request:**
```bash
curl -X PUT http://localhost:8082/api/v1/tenants/123e4567-e89b-12d3-a456-426614174000/hours \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "hours": [
      {
        "day_of_week": 0,
        "is_closed": true
      },
      {
        "day_of_week": 1,
        "open_time": "09:00",
        "close_time": "17:00",
        "is_closed": false
      },
      {
        "day_of_week": 2,
        "open_time": "09:00",
        "close_time": "17:00",
        "is_closed": false
      },
      {
        "day_of_week": 3,
        "open_time": "09:00",
        "close_time": "17:00",
        "is_closed": false
      },
      {
        "day_of_week": 4,
        "open_time": "09:00",
        "close_time": "17:00",
        "is_closed": false
      },
      {
        "day_of_week": 5,
        "open_time": "09:00",
        "close_time": "15:00",
        "is_closed": false
      },
      {
        "day_of_week": 6,
        "is_closed": true
      }
    ]
  }'
```

**Response (200):**
```json
{
  "message": "working hours updated successfully"
}
```

## Holidays

### 1. Create Holiday

**POST /v1/tenants/{id}/holidays**

**Request:**
```bash
curl -X POST http://localhost:8082/api/v1/tenants/123e4567-e89b-12d3-a456-426614174000/holidays \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "holiday_date": "2024-12-25",
    "reason": "Christmas Day"
  }'
```

**Response (201):**
```json
{
  "id": "holiday123",
  "tenant_id": "123e4567-e89b-12d3-a456-426614174000",
  "holiday_date": "2024-12-25T00:00:00Z",
  "reason": "Christmas Day"
}
```

### 2. Get Holidays

**GET /v1/tenants/{id}/holidays**

**Request:**
```bash
curl http://localhost:8082/api/v1/tenants/123e4567-e89b-12d3-a456-426614174000/holidays \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

**Response (200):**
```json
[
  {
    "id": "holiday123",
    "tenant_id": "123e4567-e89b-12d3-a456-426614174000",
    "holiday_date": "2024-12-25T00:00:00Z",
    "reason": "Christmas Day"
  },
  {
    "id": "holiday456",
    "tenant_id": "123e4567-e89b-12d3-a456-426614174000",
    "holiday_date": "2024-01-01T00:00:00Z",
    "reason": "New Year's Day"
  }
]
```

### 3. Delete Holiday

**DELETE /v1/tenants/{id}/holidays/{holiday_id}**

**Request:**
```bash
curl -X DELETE http://localhost:8082/api/v1/tenants/123e4567-e89b-12d3-a456-426614174000/holidays/holiday123 \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

**Response (200):**
```json
{
  "message": "holiday deleted successfully"
}
```

## Staff Management

### 1. Create Staff

**POST /v1/tenants/{id}/staff**

**Request:**
```bash
curl -X POST http://localhost:8082/api/v1/tenants/123e4567-e89b-12d3-a456-426614174000/staff \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "user_id": "660e8400-e29b-41d4-a716-446655440000",
    "designation": "STAFF"
  }'
```

**Response (201):**
```json
{
  "id": "staff123",
  "tenant_id": "123e4567-e89b-12d3-a456-426614174000",
  "user_id": "660e8400-e29b-41d4-a716-446655440000",
  "designation": "STAFF",
  "is_active": true,
  "joined_at": "2024-01-15T11:00:00Z"
}
```

### 2. Get Staff

**GET /v1/tenants/{id}/staff**

**Request:**
```bash
curl http://localhost:8082/api/v1/tenants/123e4567-e89b-12d3-a456-426614174000/staff \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

**Response (200):**
```json
[
  {
    "id": "staff123",
    "tenant_id": "123e4567-e89b-12d3-a456-426614174000",
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "designation": "ADMIN",
    "is_active": true,
    "joined_at": "2024-01-15T10:30:00Z"
  },
  {
    "id": "staff456",
    "tenant_id": "123e4567-e89b-12d3-a456-426614174000",
    "user_id": "660e8400-e29b-41d4-a716-446655440000",
    "designation": "STAFF",
    "is_active": true,
    "joined_at": "2024-01-15T11:00:00Z"
  }
]
```

### 3. Update Staff (ADMIN only)

**PUT /v1/tenants/{id}/staff/{staff_id}**

**Request:**
```bash
curl -X PUT http://localhost:8082/api/v1/tenants/123e4567-e89b-12d3-a456-426614174000/staff/staff456 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "designation": "ADMIN",
    "is_active": true
  }'
```

**Response (200):**
```json
{
  "message": "staff updated successfully"
}
```

### 4. Delete Staff (ADMIN only)

**DELETE /v1/tenants/{id}/staff/{staff_id}**

**Request:**
```bash
curl -X DELETE http://localhost:8082/api/v1/tenants/123e4567-e89b-12d3-a456-426614174000/staff/staff456 \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

**Response (200):**
```json
{
  "message": "staff deleted successfully"
}
```

## Error Responses

### Validation Error (400)
```json
{
  "error": "validation_error",
  "message": "Key: 'CreateTenantRequest.Name' Error:Field validation for 'Name' failed on the 'required' tag"
}
```

### Not Found (404)
```json
{
  "error": "not_found",
  "message": "tenant not found"
}
```

### Forbidden (403)
```json
{
  "error": "forbidden",
  "message": "only ADMIN can update tenant"
}
```

### Unauthorized (401)
```json
{
  "error": "unauthorized",
  "message": "user ID not found"
}
```
