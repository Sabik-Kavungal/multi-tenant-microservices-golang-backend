# 💬 Professional API Response Messages

Complete guide to role-based and context-aware response messages.

## 📋 Message Types

### Registration Messages

#### 1. New Tenant Creation (ADMIN - No tenant_id provided)

**Request:**
```json
{
  "email": "admin@example.com",
  "password": "AdminPass123!",
  "first_name": "John",
  "last_name": "Doe"
}
```

**Response Message:**
```
"Welcome, John Doe! You have successfully created your organization and been assigned the Administrator role. You now have full access to manage your organization."
```

---

#### 2. Join via Invitation (ADMIN - With tenant_id)

**Request:**
```json
{
  "tenant_id": "61b6fb67-471d-40ef-99cb-3d2fbe33c769",
  "email": "admin@example.com",
  "password": "AdminPass123!",
  "first_name": "John",
  "last_name": "Doe",
  "role": "ADMIN"
}
```

**Response Message:**
```
"Welcome, John Doe! You have successfully joined Organization 61b6fb67 as an Administrator. You have full access to manage the organization."
```

---

#### 3. Join via Invitation (STAFF - With tenant_id)

**Request:**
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

**Response Message:**
```
"Welcome, sabik kavungal! You have successfully joined Organization 61b6fb67 as a Staff member. You can manage bookings and queue operations."
```

---

#### 4. Join via Invitation (CUSTOMER - With tenant_id)

**Request:**
```json
{
  "tenant_id": "61b6fb67-471d-40ef-99cb-3d2fbe33c769",
  "email": "customer@example.com",
  "password": "SecurePass123!",
  "first_name": "Jane",
  "last_name": "Smith"
}
```

**Response Message:**
```
"Welcome, Jane Smith! You have successfully joined Organization 61b6fb67. You can now make bookings and view your booking status."
```

---

### Login Messages

#### 1. Login as ADMIN

**Request:**
```json
{
  "email": "admin@example.com",
  "password": "AdminPass123!"
}
```

**Response Message:**
```
"Welcome back, John Doe! You are logged in as Administrator of Organization 61b6fb67. You have full access to manage your organization."
```

---

#### 2. Login as STAFF

**Request:**
```json
{
  "email": "sabik@gmail.com",
  "password": "SecurePass123!"
}
```

**Response Message:**
```
"Welcome back, sabik kavungal! You are logged in as Staff member of Organization 61b6fb67. You can manage bookings and queue operations."
```

---

#### 3. Login as CUSTOMER

**Request:**
```json
{
  "email": "customer@example.com",
  "password": "SecurePass123!"
}
```

**Response Message:**
```
"Welcome back, Jane Smith! You are logged in to Organization 61b6fb67. You can make bookings and view your booking status."
```

---

## 🎯 Message Logic

### Registration Messages

| Scenario | Role | Message Type |
|----------|------|--------------|
| No tenant_id (new org) | ADMIN | "You have successfully created your organization..." |
| With tenant_id (invitation) | ADMIN | "You have successfully joined Organization [ID] as an Administrator..." |
| With tenant_id (invitation) | STAFF | "You have successfully joined Organization [ID] as a Staff member..." |
| With tenant_id (invitation) | CUSTOMER | "You have successfully joined Organization [ID]..." |

### Login Messages

| Role | Message |
|------|---------|
| ADMIN | "You are logged in as Administrator of Organization [ID]. You have full access..." |
| STAFF | "You are logged in as Staff member of Organization [ID]. You can manage bookings..." |
| CUSTOMER | "You are logged in to Organization [ID]. You can make bookings..." |

---

## 📝 Complete Response Examples

### Registration - New Organization (ADMIN)

```json
{
  "success": true,
  "message": "Welcome, John Doe! You have successfully created your organization and been assigned the Administrator role. You now have full access to manage your organization.",
  "access_token": "...",
  "refresh_token": "...",
  "token_type": "Bearer",
  "expires_in": 900,
  "user": {
    "id": "...",
    "tenant_id": "...",
    "email": "admin@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "role": "ADMIN",
    "is_active": true
  }
}
```

### Registration - Join via Invitation (STAFF)

```json
{
  "success": true,
  "message": "Welcome, sabik kavungal! You have successfully joined Organization 61b6fb67 as a Staff member. You can manage bookings and queue operations.",
  "access_token": "...",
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

### Login - STAFF

```json
{
  "success": true,
  "message": "Welcome back, sabik kavungal! You are logged in as Staff member of Organization 61b6fb67. You can manage bookings and queue operations.",
  "access_token": "...",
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

## ✨ Features

✅ **Role-Based Messages** - Different messages for ADMIN, STAFF, CUSTOMER  
✅ **Context-Aware** - Different messages for registration vs login  
✅ **Invitation Support** - Messages indicate if joining via invitation  
✅ **Professional Language** - Business-appropriate messaging  
✅ **Organization Reference** - Includes organization/tenant identifier  
✅ **Permission Hints** - Messages indicate what user can do based on role  

---

**All messages are professional and role-appropriate!** 🎯
