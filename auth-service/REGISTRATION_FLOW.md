# 🔄 Registration Flow - Tenant ID Handling

## Problem

**Original Issue:** Users had to provide `tenant_id` during registration, which is not user-friendly because:
- Users don't know their tenant_id before registering
- It's a technical detail that shouldn't be exposed to end users
- Creates friction in the signup process

## Solution

**Updated Flow:** `tenant_id` is now **optional** with smart defaults:

### Scenario 1: Self-Signup (No tenant_id provided)

**Request:**
```json
{
  "email": "user@example.com",
  "password": "SecurePass123!",
  "first_name": "John",
  "last_name": "Doe"
}
```

**What Happens:**
1. ✅ System automatically creates a new tenant
2. ✅ User becomes **ADMIN** of the new tenant (first user)
3. ✅ Registration succeeds

**Use Case:** New organization signing up

---

### Scenario 2: Team Invitation (tenant_id provided)

**Request:**
```json
{
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "newuser@company.com",
  "password": "SecurePass123!",
  "first_name": "Jane",
  "last_name": "Smith",
  "role": "STAFF"
}
```

**What Happens:**
1. ✅ User joins existing tenant
2. ✅ Role can be specified (defaults to CUSTOMER)
3. ✅ Registration succeeds

**Use Case:** Inviting team members to existing organization

---

## Updated API Examples

### Simple Registration (No tenant_id)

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

**Result:**
- New tenant created automatically
- User becomes ADMIN
- Returns tokens with new tenant_id

---

### Registration with Existing Tenant

```bash
curl -X POST http://localhost:8081/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "staff@example.com",
    "password": "StaffPass123!",
    "first_name": "Staff",
    "last_name": "Member",
    "role": "STAFF"
  }'
```

**Result:**
- User joins existing tenant
- Role is STAFF (or CUSTOMER if not specified)

---

## Field Requirements (Updated)

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `tenant_id` | UUID | ❌ **Optional** | If not provided, new tenant is created |
| `email` | string | ✅ Yes | Valid email address |
| `password` | string | ✅ Yes | Min 8 characters |
| `first_name` | string | ✅ Yes | User's first name |
| `last_name` | string | ✅ Yes | User's last name |
| `role` | string | ❌ No | `ADMIN`, `STAFF`, or `CUSTOMER` |

---

## Role Logic

### When tenant_id is NOT provided (New Tenant):
- **Default Role:** `ADMIN` (first user of new organization)
- **Override:** Can specify `role: "CUSTOMER"` if needed

### When tenant_id IS provided (Existing Tenant):
- **Default Role:** `CUSTOMER`
- **Override:** Can specify `role: "ADMIN"` or `"STAFF"` (if allowed)

---

## Response

Both scenarios return the same response format:

```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000",
  "token_type": "Bearer",
  "expires_in": 900
}
```

The JWT token will contain the `tenant_id` (either newly created or provided).

---

## Future Enhancements

1. **Tenant Service Integration:** Call tenant-service to create proper tenant records
2. **Email Domain Matching:** Auto-detect tenant from email domain
3. **Invitation Links:** Generate tenant_id from invitation token
4. **Organization Name:** Allow specifying organization name during signup

---

## Benefits

✅ **User-Friendly:** No need to know tenant_id  
✅ **Flexible:** Supports both self-signup and team invitations  
✅ **Smart Defaults:** First user becomes admin automatically  
✅ **Backward Compatible:** Still accepts tenant_id if provided  

---

**Registration is now much simpler!** 🎉
