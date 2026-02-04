# Debugging "user ID not found" Error

## Problem
When creating a tenant via `POST /v1/tenants`, you get:
```json
{
    "error": "unauthorized",
    "message": "user ID not found"
}
```

## Root Cause

The `owner_user_id` in your request body **must match** the user ID from the JWT token's `sub` claim.

**Flow:**
1. **Login** → Get JWT token from auth-service
2. **JWT Token** contains `sub` claim = User ID (e.g., `"7ac45b69-b55a-4184-9163-f6bf2ac3eec9"`)
3. **Kong** extracts `sub` from JWT and sets `X-User-ID` header
4. **Tenant Service** reads `X-User-ID` header and uses it as the authenticated user ID
5. **Request body** `owner_user_id` should match the JWT's `sub` claim

## Why "user ID not found"?

This error occurs when:
- Kong is not setting `X-User-ID` header (JWT missing `sub` claim)
- You're calling tenant-service directly (port 8082) instead of through Kong (port 8000)
- The JWT token is invalid or expired

## Solution

### Step 1: Verify JWT Token Structure

Decode your JWT token at https://jwt.io and verify it has:
```json
{
  "sub": "7ac45b69-b55a-4184-9163-f6bf2ac3eec9",  // ← This is your user ID
  "email": "sabikk@gmail.com",
  "role": "ADMIN",
  "tenant_id": "61b6fb67-471d-40ef-99cb-3d2fbe33c769",
  ...
}
```

### Step 2: Use `sub` as `owner_user_id`

The `owner_user_id` in your request **must match** the `sub` claim from the JWT token:

```json
{
    "name": "Downtown Medical Clinic",
    "type": "CLINIC",
    "owner_user_id": "7ac45b69-b55a-4184-9163-f6bf2ac3eec9",  // ← Must match JWT 'sub'
    "timezone": "America/New_York"
}
```

### Step 3: Call Through Kong (Not Directly)

**✅ CORRECT:**
```bash
curl -X POST http://localhost:8000/api/v1/tenants \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  ...
```

**❌ WRONG:**
```bash
curl -X POST http://localhost:8082/api/v1/tenants \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  ...
```

### Step 4: Verify Kong Headers

Check if Kong is forwarding headers:

```bash
# Check Kong logs for header forwarding
docker logs kong-gateway 2>&1 | grep "X-User-ID"

# Test with verbose output
curl -v -X POST http://localhost:8000/api/v1/tenants \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  ...
```

## Common Mistakes

### ❌ Using Different User ID
```json
// JWT 'sub' = "7ac45b69-b55a-4184-9163-f6bf2ac3eec9"
// But request uses:
"owner_user_id": "d639843b-d126-4ab4-8b42-141d254e9322"  // ← WRONG!
```

### ✅ Using Matching User ID
```json
// JWT 'sub' = "7ac45b69-b55a-4184-9163-f6bf2ac3eec9"
// Request uses same ID:
"owner_user_id": "7ac45b69-b55a-4184-9163-f6bf2ac3eec9"  // ← CORRECT!
```

## Debug Steps

1. **Extract User ID from JWT:**
   ```bash
   # Decode JWT at https://jwt.io
   # Copy the 'sub' value
   ```

2. **Use that ID as `owner_user_id`:**
   ```json
   {
     "owner_user_id": "<value-from-jwt-sub>"
   }
   ```

3. **Verify Kong is running:**
   ```bash
   docker ps | grep kong
   ```

4. **Check Kong logs:**
   ```bash
   docker logs kong-gateway --tail 50
   ```

5. **Test the endpoint:**
   ```bash
   curl -X POST http://localhost:8000/api/v1/tenants \
     -H "Content-Type: application/json" \
     -H "Authorization: Bearer YOUR_JWT_TOKEN" \
     -d '{
       "name": "Test Clinic",
       "type": "CLINIC",
       "owner_user_id": "<same-as-jwt-sub>",
       "timezone": "America/New_York"
     }'
   ```

## Quick Fix

**The `owner_user_id` should be the same as the user ID you logged in with!**

When you log in, the response contains:
```json
{
  "user": {
    "id": "7ac45b69-b55a-4184-9163-f6bf2ac3eec9"  // ← Use this as owner_user_id
  }
}
```

Use **that same `user.id`** as `owner_user_id` in the tenant creation request.
