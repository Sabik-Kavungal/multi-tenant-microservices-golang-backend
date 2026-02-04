# Troubleshooting Guide

## Error: "user ID not found" or "unauthorized"

### Problem
When creating a tenant, you get:
```json
{
    "error": "unauthorized",
    "message": "user ID not found"
}
```

### Root Cause
You're calling the tenant-service **directly** (port 8082), bypassing Kong API Gateway. Kong is responsible for:
- Validating JWT tokens
- Extracting user info from JWT
- Setting headers (`X-User-ID`, `X-Tenant-ID`, `X-User-Role`)

### Solution

**❌ WRONG - Direct to Service:**
```bash
curl -X POST http://localhost:8082/api/v1/tenants \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{...}'
```

**✅ CORRECT - Via Kong Gateway:**
```bash
curl -X POST http://localhost:8000/api/v1/tenants \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{...}'
```

## Complete Example

### Step 1: Login via Kong
```bash
curl -X POST http://localhost:8000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "sabikk@gmail.com",
    "password": "your_password"
  }'
```

### Step 2: Extract Token
From the response, copy the `access_token`:
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": "7ac45b69-b55a-4184-9163-f6bf2ac3eec9",
    ...
  }
}
```

### Step 3: Create Tenant via Kong
```bash
curl -X POST http://localhost:8000/api/v1/tenants \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -d '{
    "name": "Downtown Medical Clinic",
    "type": "CLINIC",
    "owner_user_id": "7ac45b69-b55a-4184-9163-f6bf2ac3eec9",
    "timezone": "America/New_York"
  }'
```

## Port Reference

| Service | Port | Usage |
|---------|------|-------|
| **Kong API Gateway** | **8000** | ✅ **Use this for all API calls** |
| tenant-service (direct) | 8082 | ❌ Internal only - don't use |
| auth-service (direct) | 8081 | ❌ Internal only - don't use |

## Verify Kong is Running

```bash
docker ps | grep kong
```

Should show `kong-gateway` container running.

If Kong is not running:
```bash
docker-compose up -d kong
```

## Architecture Flow

```
Client Request
    ↓
Kong API Gateway (Port 8000)
    ├─ Validates JWT
    ├─ Extracts user info
    ├─ Sets headers: X-User-ID, X-Tenant-ID, X-User-Role
    ↓
Tenant Service (Port 8082) - Internal
    ├─ Reads headers from Kong
    └─ Processes request
```

**Always use Kong (port 8000) for API calls!**
