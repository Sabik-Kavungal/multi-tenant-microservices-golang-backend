# SaaS Platform API Documentation

## Overview

This documentation covers the **Auth Service** and **Tenant Service** APIs for the multi-tenant SaaS booking platform.

**Base URLs:**
- Auth Service: `http://your-domain:8000/api/v1/auth`
- Tenant Service: `http://your-domain:8000/api/v1/tenants`

**Authentication:** Most endpoints require a valid JWT token in the `Authorization` header.

```
Authorization: Bearer <your_jwt_token>
```

---

## User Roles & Permissions

| Role | Description | Created By | Needs Tenant? |
|------|-------------|------------|---------------|
| `SUPER_ADMIN` | Platform administrator | System seed / DB bootstrap | No (tenant_id = NULL) |
| `ADMIN` | Business owner/manager | SUPER_ADMIN | Yes (creates own tenant after login) |
| `STAFF` | Business employee | ADMIN | Yes (assigned to ADMIN's tenant) |
| `CUSTOMER` | End user/customer | Self-registration | No (linked when booking) |

---

## Who Creates What?

| Actor | Can Create | Notes |
|-------|-----------|-------|
| `SUPER_ADMIN` | ADMIN users | Platform control, onboards business owners |
| `ADMIN` | Tenant (business) | Creates OWN tenant after login |
| `ADMIN` | STAFF users | Inside own tenant only |
| `CUSTOMER` | Only self (register) | No tenant needed |
| `STAFF` | Nothing | Operates within tenant only |

---

## Role + Tenant Rules

| Role | tenant_id | Notes |
|------|-----------|-------|
| `SUPER_ADMIN` | NULL | Platform level, no tenant |
| `ADMIN` | NULL → assigned | Empty until they create tenant |
| `STAFF` | REQUIRED | Must belong to a tenant |
| `CUSTOMER` | NULL | Linked when booking |

---

## User & Tenant Creation Flows

### STEP 0: SUPER_ADMIN (System Level)

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    SUPER_ADMIN BOOTSTRAP                                 │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  SUPER_ADMIN account is created:                                        │
│  • Via database seed script                                             │
│  • Or environment bootstrap                                              │
│                                                                          │
│  Properties:                                                             │
│  • Does NOT belong to any tenant (tenant_id = NULL)                    │
│  • Controls the entire platform                                         │
│  • Can create ADMIN users                                               │
│  • Can view all tenants                                                 │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### STEP 1: SUPER_ADMIN Creates Business Owner (ADMIN)

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    SUPER_ADMIN CREATES ADMIN                             │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  When a barbershop/clinic/service owner wants your product:             │
│                                                                          │
│  SUPER_ADMIN creates an ADMIN user:                                     │
│  ─────────────────────────────────                                      │
│  POST /api/v1/auth/users                                                │
│  {                                                                       │
│    "email": "owner@business.com",                                       │
│    "password": "securepass123",                                         │
│    "first_name": "John",                                                │
│    "last_name": "Doe",                                                  │
│    "role": "ADMIN"                                                      │
│  }                                                                       │
│                                                                          │
│  Result:                                                                 │
│  • ADMIN user is created                                                │
│  • tenant_id = NULL (no tenant yet!)                                    │
│  • Credentials given to business owner                                  │
│                                                                          │
│  IMPORTANT: At this stage, ADMIN exists but has NO tenant yet          │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### STEP 2: ADMIN Creates Tenant (Their Own Business)

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    ADMIN CREATES OWN TENANT                              │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  The business owner logs in with credentials from SUPER_ADMIN          │
│  Then creates their business:                                           │
│                                                                          │
│  POST /api/v1/tenants                                                   │
│  Authorization: Bearer <ADMIN_TOKEN>                                    │
│  {                                                                       │
│    "name": "John's Barbershop",                                         │
│    "type": "SALON",                                                     │
│    "timezone": "Asia/Kolkata"                                           │
│  }                                                                       │
│                                                                          │
│  NOTE: owner_user_id is NOT required for ADMIN!                        │
│        It's automatically set to the logged-in user's ID               │
│                                                                          │
│  Result:                                                                 │
│  • Tenant is created                                                    │
│  • Tenant ID is generated                                               │
│  • Response includes tenant details                                     │
│                                                                          │
│  NEXT: Update ADMIN's tenant_id (Step 2.5)                             │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### STEP 2.5: Link ADMIN to Tenant

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    LINK USER TO TENANT                                   │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  After tenant is created, update the ADMIN's tenant_id:                │
│                                                                          │
│  PUT /api/v1/auth/users/tenant                                          │
│  Authorization: Bearer <SUPER_ADMIN_TOKEN> or <ADMIN_TOKEN>            │
│  {                                                                       │
│    "user_id": "admin-user-id",                                          │
│    "tenant_id": "newly-created-tenant-id"                              │
│  }                                                                       │
│                                                                          │
│  Result:                                                                 │
│  • ADMIN's tenant_id is now set                                         │
│  • ADMIN can now fully manage their business                           │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### STEP 3: ADMIN Creates STAFF

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    ADMIN CREATES STAFF                                   │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  Now the business is live. ADMIN can add staff:                        │
│                                                                          │
│  POST /api/v1/tenants/{tenant_id}/staff                                 │
│  Authorization: Bearer <ADMIN_TOKEN>                                    │
│  {                                                                       │
│    "user_id": "staff-user-id",                                          │
│    "designation": "STAFF"                                               │
│  }                                                                       │
│                                                                          │
│  Rules:                                                                  │
│  • STAFF automatically inherits tenant_id from ADMIN                   │
│  • STAFF cannot exist without a tenant                                  │
│  • ADMIN can only add staff to their OWN tenant                        │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

### STEP 4: CUSTOMER Registration (Public)

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    CUSTOMER SELF-REGISTRATION                            │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  Customers are completely separate from business users.                 │
│                                                                          │
│  POST /api/v1/auth/register                                             │
│  {                                                                       │
│    "email": "customer@email.com",                                       │
│    "password": "mypassword",                                            │
│    "first_name": "Jane",                                                │
│    "last_name": "Smith"                                                 │
│  }                                                                       │
│                                                                          │
│  Result:                                                                 │
│  • Role is ALWAYS set to CUSTOMER (cannot choose other roles)          │
│  • tenant_id = NULL (customers don't need a tenant)                    │
│                                                                          │
│  CUSTOMERS:                                                              │
│  • Do NOT create tenants                                                │
│  • Do NOT manage staff                                                  │
│  • Get linked to tenant only when making a BOOKING                     │
│                                                                          │
│  NOTE: To create ADMIN/STAFF, SUPER_ADMIN must use:                    │
│        POST /api/v1/auth/users (protected endpoint)                    │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## Interview-Ready Explanation

> "In our system, users are created first. A business owner (ADMIN) is onboarded by the SUPER_ADMIN, and only after login does that ADMIN create a tenant. This ensures clear ownership, clean multi-tenancy, and strong access control."

---

## Table of Contents

### Auth Service APIs
1. [Public Auth APIs](#1-public-auth-apis)
   - [Register (Customer)](#11-register-customer)
   - [Login](#12-login)
   - [Refresh Token](#13-refresh-token)
2. [Protected Auth APIs](#2-protected-auth-apis)
   - [Get Current User](#21-get-current-user)
   - [Logout](#22-logout)
   - [Change Password](#23-change-password)
3. [SUPER_ADMIN User Management](#3-super_admin-user-management)
   - [List Users](#31-list-users)
   - [Create User](#32-create-user)

### Tenant Service APIs
4. [Health Check](#4-health-check)
5. [Tenant Management](#5-tenant-management)
   - [List All Tenants (SUPER_ADMIN)](#51-list-all-tenants-super_admin-only)
   - [Create Tenant](#52-create-tenant)
   - [Get Tenant](#53-get-tenant)
   - [Update Tenant](#54-update-tenant)
   - [Delete Tenant](#55-delete-tenant)
6. [Tenant Settings](#6-tenant-settings)
   - [Get Settings](#61-get-settings)
   - [Update Settings](#62-update-settings)
7. [Working Hours](#7-working-hours)
   - [Get Working Hours](#71-get-working-hours)
   - [Update Working Hours](#72-update-working-hours)
8. [Holidays](#8-holidays)
   - [Create Holiday](#81-create-holiday)
   - [Get Holidays](#82-get-holidays)
   - [Delete Holiday](#83-delete-holiday)
9. [Staff Management](#9-staff-management)
   - [Create Staff](#91-create-staff)
   - [Get Staff](#92-get-staff)
   - [Update Staff](#93-update-staff)
   - [Delete Staff](#94-delete-staff)
10. [Error Responses](#10-error-responses)
11. [Frontend Integration Examples](#11-frontend-integration-examples)

---

# Auth Service APIs

## 1. Public Auth APIs

### 1.1 Register (Customer)

### POST `/api/v1/auth/register`

**What it does:** Registers a new CUSTOMER user. This is public registration - anyone can register as a customer.

**Authentication:** Not required

**Note:** This endpoint only creates CUSTOMER users. ADMIN/STAFF users must be created by SUPER_ADMIN.

**Request Body:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `email` | string | Yes | User's email address |
| `password` | string | Yes | Password (min 8 characters) |
| `first_name` | string | Yes | User's first name |
| `last_name` | string | Yes | User's last name |

**Request:**
```json
POST /api/v1/auth/register
Content-Type: application/json

{
  "email": "customer@example.com",
  "password": "securepass123",
  "first_name": "Jane",
  "last_name": "Smith"
}
```

**Response (201 Created):**
```json
{
  "success": true,
  "message": "User registered successfully",
  "user": {
    "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "tenant_id": "00000000-0000-0000-0000-000000000000",
    "email": "customer@example.com",
    "first_name": "Jane",
    "last_name": "Smith",
    "role": "CUSTOMER",
    "is_active": true
  },
  "tokens": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
    "expires_in": 900
  }
}
```

**Frontend Example (React):**
```typescript
const registerCustomer = async (data: {
  email: string;
  password: string;
  first_name: string;
  last_name: string;
}) => {
  const response = await fetch('/api/v1/auth/register', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  });
  return response.json();
};
```

**Frontend Example (Flutter):**
```dart
Future<AuthResponse> registerCustomer({
  required String email,
  required String password,
  required String firstName,
  required String lastName,
}) async {
  final response = await http.post(
    Uri.parse('$baseUrl/api/v1/auth/register'),
    headers: {'Content-Type': 'application/json'},
    body: json.encode({
      'email': email,
      'password': password,
      'first_name': firstName,
      'last_name': lastName,
    }),
  );
  return AuthResponse.fromJson(json.decode(response.body));
}
```

---

### 1.2 Login

### POST `/api/v1/auth/login`

**What it does:** Authenticates a user and returns JWT tokens.

**Authentication:** Not required

**Request Body:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `email` | string | Yes | User's email address |
| `password` | string | Yes | User's password |

**Request:**
```json
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "securepass123"
}
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Login successful",
  "user": {
    "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "tenant_id": "xyz789...",
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "role": "ADMIN",
    "is_active": true
  },
  "tokens": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
    "expires_in": 900
  }
}
```

---

### 1.3 Refresh Token

### POST `/api/v1/auth/refresh`

**What it does:** Refreshes an expired access token using a valid refresh token.

**Authentication:** Not required (uses refresh token in body)

**Request:**
```json
POST /api/v1/auth/refresh
Content-Type: application/json

{
  "refresh_token": "eyJhbGciOiJIUzI1NiIs..."
}
```

**Response (200 OK):**
```json
{
  "success": true,
  "tokens": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
    "expires_in": 900
  }
}
```

---

## 2. Protected Auth APIs

### 2.1 Get Current User

### GET `/api/v1/auth/me`

**What it does:** Returns the currently authenticated user's information.

**Authentication:** Required (JWT token)

**Request:**
```
GET /api/v1/auth/me
Authorization: Bearer <access_token>
```

**Response (200 OK):**
```json
{
  "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "tenant_id": "xyz789...",
  "email": "user@example.com",
  "first_name": "John",
  "last_name": "Doe",
  "role": "ADMIN",
  "is_active": true
}
```

---

### 2.2 Logout

### POST `/api/v1/auth/logout`

**What it does:** Logs out the current user and invalidates their tokens.

**Authentication:** Required (JWT token)

**Request:**
```
POST /api/v1/auth/logout
Authorization: Bearer <access_token>
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Logged out successfully"
}
```

---

### 2.3 Change Password

### POST `/api/v1/auth/change-password`

**What it does:** Changes the current user's password.

**Authentication:** Required (JWT token)

**Request:**
```json
POST /api/v1/auth/change-password
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "current_password": "oldpassword",
  "new_password": "newpassword123"
}
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Password changed successfully"
}
```

---

## 3. SUPER_ADMIN User Management

### 3.1 List Users

### GET `/api/v1/auth/users`

**What it does:** Lists all users. Can filter by role and tenant status.

**Authentication:** Required (JWT token)

**Who can use:** SUPER_ADMIN only

**Query Parameters:**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `role` | string | No | Filter by role: `ADMIN`, `STAFF`, `CUSTOMER` |
| `without_tenant` | boolean | No | If `true`, only show users without a tenant |

**Use Case:** Populate dropdown when creating a tenant - show ADMIN users without a tenant.

**Request:**
```
GET /api/v1/auth/users?role=ADMIN&without_tenant=true
Authorization: Bearer <SUPER_ADMIN_TOKEN>
```

**Response (200 OK):**
```json
{
  "users": [
    {
      "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
      "tenant_id": "00000000-0000-0000-0000-000000000000",
      "email": "john@business.com",
      "first_name": "John",
      "last_name": "Doe",
      "role": "ADMIN",
      "is_active": true
    },
    {
      "id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
      "tenant_id": "00000000-0000-0000-0000-000000000000",
      "email": "jane@clinic.com",
      "first_name": "Jane",
      "last_name": "Smith",
      "role": "ADMIN",
      "is_active": true
    }
  ],
  "total": 2
}
```

**Frontend Example (Flutter) - For Dropdown:**
```dart
Future<List<UserInfo>> getAdminUsersWithoutTenant() async {
  final response = await http.get(
    Uri.parse('$baseUrl/api/v1/auth/users?role=ADMIN&without_tenant=true'),
    headers: {'Authorization': 'Bearer $superAdminToken'},
  );
  
  final data = json.decode(response.body);
  return (data['users'] as List)
      .map((u) => UserInfo.fromJson(u))
      .toList();
}

// In UI - Dropdown
DropdownButton<String>(
  hint: Text('Select Business Owner'),
  value: selectedUserId,
  items: users.map((user) => DropdownMenuItem(
    value: user.id,
    child: Text('${user.firstName} ${user.lastName} (${user.email})'),
  )).toList(),
  onChanged: (userId) => setState(() => selectedUserId = userId),
)
```

---

### 3.2 Create User

### POST `/api/v1/auth/users`

**What it does:** Creates a new user with any role. Used by SUPER_ADMIN to create ADMIN users who will own tenants.

**Authentication:** Required (JWT token)

**Who can use:** SUPER_ADMIN only

**Request Body:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `email` | string | Yes | User's email address |
| `password` | string | Yes | Password (min 8 characters) |
| `first_name` | string | Yes | User's first name |
| `last_name` | string | Yes | User's last name |
| `role` | string | Yes | Role: `SUPER_ADMIN`, `ADMIN`, `STAFF`, `CUSTOMER` |

**Request:**
```json
POST /api/v1/auth/users
Authorization: Bearer <SUPER_ADMIN_TOKEN>
Content-Type: application/json

{
  "email": "newadmin@business.com",
  "password": "securepass123",
  "first_name": "John",
  "last_name": "Doe",
  "role": "ADMIN"
}
```

**Response (201 Created):**
```json
{
  "success": true,
  "message": "User John Doe created successfully",
  "user": {
    "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "tenant_id": "00000000-0000-0000-0000-000000000000",
    "email": "newadmin@business.com",
    "first_name": "John",
    "last_name": "Doe",
    "role": "ADMIN",
    "is_active": true
  }
}
```

**Note:** The created user has `tenant_id = 00000000-0000-0000-0000-000000000000` (empty). The SUPER_ADMIN should then create a tenant for this user.

---

### 3.3 Update User's Tenant

### PUT `/api/v1/auth/users/tenant`

**What it does:** Updates a user's tenant_id. Used by SUPER_ADMIN after creating a tenant to link the owner user to that tenant.

**Authentication:** Required (JWT token)

**Who can use:** SUPER_ADMIN only

**Request Body:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `user_id` | string (UUID) | Yes | User's ID |
| `tenant_id` | string (UUID) | Yes | Tenant's ID to assign |

**Request:**
```json
PUT /api/v1/auth/users/tenant
Authorization: Bearer <SUPER_ADMIN_TOKEN>
Content-Type: application/json

{
  "user_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851"
}
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "User's tenant updated successfully"
}
```

**Frontend Example (Flutter) - Complete SUPER_ADMIN Flow:**
```dart
// Step 1: Create User
Future<CreateUserResponse> createUser(CreateUserRequest request) async {
  final response = await http.post(
    Uri.parse('$baseUrl/api/v1/auth/users'),
    headers: {
      'Content-Type': 'application/json',
      'Authorization': 'Bearer $superAdminToken',
    },
    body: json.encode(request.toJson()),
  );
  return CreateUserResponse.fromJson(json.decode(response.body));
}

// Step 2: Create Tenant
Future<TenantResponse> createTenant(CreateTenantRequest request) async {
  final response = await http.post(
    Uri.parse('$baseUrl/api/v1/tenants'),
    headers: {
      'Content-Type': 'application/json',
      'Authorization': 'Bearer $superAdminToken',
    },
    body: json.encode(request.toJson()),
  );
  return TenantResponse.fromJson(json.decode(response.body));
}

// Step 3: Link User to Tenant
Future<void> updateUserTenant(String userId, String tenantId) async {
  final response = await http.put(
    Uri.parse('$baseUrl/api/v1/auth/users/tenant'),
    headers: {
      'Content-Type': 'application/json',
      'Authorization': 'Bearer $superAdminToken',
    },
    body: json.encode({
      'user_id': userId,
      'tenant_id': tenantId,
    }),
  );
  
  if (response.statusCode != 200) {
    throw Exception('Failed to update user tenant');
  }
}

// Complete Flow
Future<void> createBusinessWithOwner() async {
  // Step 1: Create the business owner
  final userResponse = await createUser(CreateUserRequest(
    email: 'owner@business.com',
    password: 'securepass123',
    firstName: 'John',
    lastName: 'Doe',
    role: 'ADMIN',
  ));
  
  final userId = userResponse.user!.id;
  
  // Step 2: Create the tenant
  final tenantResponse = await createTenant(CreateTenantRequest(
    name: "John's Clinic",
    type: 'CLINIC',
    ownerUserId: userId,
    timezone: 'Asia/Kolkata',
  ));
  
  final tenantId = tenantResponse.id;
  
  // Step 3: Link user to tenant
  await updateUserTenant(userId, tenantId);
  
  print('Business created successfully!');
  print('Owner: $userId');
  print('Tenant: $tenantId');
}
```

---

# Tenant Service APIs

## 4. Health Check

### GET `/api/v1/health`

**What it does:** Checks if the tenant service is running and healthy.

**Authentication:** Not required

**Request:**
```javascript
fetch('http://localhost:8000/api/v1/health')
```

**Response (200 OK):**
```json
{
  "status": "healthy",
  "service": "tenant-service"
}
```

---

## 5. Tenant Management

### 5.1 List All Tenants (SUPER_ADMIN Only)

### GET `/api/v1/tenants`

**What it does:** Retrieves a paginated list of ALL tenants in the system. This is an administrative endpoint for Super Admins to view and manage all businesses.

**Authentication:** Required (JWT token)

**Who can use:** SUPER_ADMIN role only

**Query Parameters:**

| Parameter | Type | Required | Default | Description |
|-----------|------|----------|---------|-------------|
| `page` | number | No | 1 | Page number |
| `page_size` | number | No | 20 | Items per page (max: 100) |
| `status` | string | No | - | Filter by status: `ACTIVE`, `SUSPENDED` |

**Request:**
```javascript
// Get all tenants (page 1, 20 items)
fetch('http://localhost:8000/api/v1/tenants', {
  headers: {
    'Authorization': `Bearer ${token}`,
  },
})

// Get page 2 with 50 items, only active tenants
fetch('http://localhost:8000/api/v1/tenants?page=2&page_size=50&status=ACTIVE', {
  headers: {
    'Authorization': `Bearer ${token}`,
  },
})
```

**Response (200 OK):**
```json
{
  "tenants": [
    {
      "id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
      "name": "City Clinic",
      "type": "CLINIC",
      "owner_user_id": "550e8400-e29b-41d4-a716-446655440000",
      "status": "ACTIVE",
      "timezone": "Asia/Kolkata",
      "created_at": "2026-01-15T10:30:00Z",
      "updated_at": "2026-01-15T10:30:00Z"
    },
    {
      "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
      "name": "Downtown Restaurant",
      "type": "RESTAURANT",
      "owner_user_id": "660e8400-e29b-41d4-a716-446655440001",
      "status": "ACTIVE",
      "timezone": "America/New_York",
      "created_at": "2026-01-10T08:00:00Z",
      "updated_at": "2026-01-10T08:00:00Z"
    },
    {
      "id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
      "name": "Beauty Salon",
      "type": "SALON",
      "owner_user_id": "770e8400-e29b-41d4-a716-446655440002",
      "status": "SUSPENDED",
      "timezone": "Europe/London",
      "created_at": "2026-01-05T14:00:00Z",
      "updated_at": "2026-01-18T09:00:00Z"
    }
  ],
  "total": 156,
  "page": 1,
  "page_size": 20,
  "total_pages": 8
}
```

| Field | Type | Description |
|-------|------|-------------|
| `tenants` | array | List of tenant objects |
| `total` | number | Total number of tenants |
| `page` | number | Current page number |
| `page_size` | number | Items per page |
| `total_pages` | number | Total number of pages |

**Response (403 Forbidden) - Not Super Admin:**
```json
{
  "error": "list_failed",
  "message": "only SUPER_ADMIN can list all tenants"
}
```

**Frontend Example (React/TypeScript):**
```typescript
interface TenantListResponse {
  tenants: TenantResponse[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

const listAllTenants = async (
  page: number = 1, 
  pageSize: number = 20, 
  status?: string
): Promise<TenantListResponse> => {
  const params = new URLSearchParams({
    page: page.toString(),
    page_size: pageSize.toString(),
  });
  
  if (status) {
    params.append('status', status);
  }

  const response = await fetch(`http://localhost:8000/api/v1/tenants?${params}`, {
    headers: {
      'Authorization': `Bearer ${localStorage.getItem('token')}`,
    },
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message);
  }

  return response.json();
};

// Usage - Get first page of all tenants
const allTenants = await listAllTenants();

// Usage - Get active tenants only, page 2
const activeTenants = await listAllTenants(2, 50, 'ACTIVE');

// Usage - Get suspended tenants
const suspendedTenants = await listAllTenants(1, 20, 'SUSPENDED');
```

---

### 5.2 Create Tenant

### POST `/api/v1/tenants`

**What it does:** Creates a new business/organization (tenant).

**Authentication:** Required (JWT token)

**Who can use:**

| Role | Can Create Tenant? | owner_user_id |
|------|-------------------|---------------|
| `ADMIN` | Yes - their OWN tenant | Optional (auto-set to their ID) |
| `SUPER_ADMIN` | Yes - for any ADMIN user | Required |
| `STAFF` | No | - |
| `CUSTOMER` | No | - |

---

### Method 1: ADMIN Creates Their Own Tenant (RECOMMENDED)

The business owner (ADMIN) logs in and creates their own business:

```
POST /api/v1/tenants
Authorization: Bearer <ADMIN_TOKEN>
Content-Type: application/json
```

```json
{
  "name": "John's Barbershop",
  "type": "SALON",
  "timezone": "Asia/Kolkata"
}
```

**Note:** `owner_user_id` is NOT required for ADMIN. It's automatically set to the logged-in user's ID.

**Response (201 Created):**
```json
{
  "id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "name": "John's Barbershop",
  "type": "SALON",
  "owner_user_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "status": "ACTIVE",
  "timezone": "Asia/Kolkata",
  "created_at": "2026-01-20T10:30:00Z",
  "updated_at": "2026-01-20T10:30:00Z"
}
```

**After Creating Tenant:** Update the ADMIN's tenant_id:
```
PUT /api/v1/auth/users/tenant
Authorization: Bearer <ADMIN_TOKEN> or <SUPER_ADMIN_TOKEN>
```
```json
{
  "user_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851"
}
```

---

### Method 2: SUPER_ADMIN Creates Tenant for ADMIN User

SUPER_ADMIN can create a tenant for any ADMIN user (useful for onboarding):

```
POST /api/v1/tenants
Authorization: Bearer <SUPER_ADMIN_TOKEN>
Content-Type: application/json
```

```json
{
  "name": "John's Clinic",
  "type": "CLINIC",
  "owner_user_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "timezone": "Asia/Kolkata"
}
```

**Note:** `owner_user_id` is REQUIRED for SUPER_ADMIN.

---

### Request Body

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `name` | string | Yes | Business name (1-255 characters) |
| `type` | string | Yes | Business type: `CLINIC`, `RESTAURANT`, `SALON`, `OTHER` |
| `owner_user_id` | string (UUID) | ADMIN: No, SUPER_ADMIN: Yes | User ID who will own the tenant |
| `timezone` | string | Yes | Timezone (e.g., `Asia/Kolkata`, `America/New_York`) |

---

### Error Responses

| Status | Error | Message |
|--------|-------|---------|
| 400 | `creation_failed` | `STAFF cannot create tenants - they are assigned to existing tenants` |
| 400 | `creation_failed` | `CUSTOMER cannot create tenants` |
| 400 | `creation_failed` | `owner_user_id is required for SUPER_ADMIN` |
| 400 | `creation_failed` | `ADMIN can only create tenant for themselves` |

---

### Complete ADMIN Flow (Flutter Example)

```dart
// ADMIN creates their own business after login
class TenantService {
  final String baseUrl;
  final String adminToken;
  
  TenantService(this.baseUrl, this.adminToken);
  
  // Step 1: ADMIN creates their tenant (no owner_user_id needed!)
  Future<TenantResponse> createMyTenant({
    required String name,
    required String type,
    required String timezone,
  }) async {
    final response = await http.post(
      Uri.parse('$baseUrl/api/v1/tenants'),
      headers: {
        'Content-Type': 'application/json',
        'Authorization': 'Bearer $adminToken',
      },
      body: json.encode({
        'name': name,
        'type': type,
        'timezone': timezone,
        // owner_user_id is automatically set to logged-in ADMIN's ID
      }),
    );
    
    if (response.statusCode != 201) {
      throw Exception('Failed to create tenant');
    }
    
    return TenantResponse.fromJson(json.decode(response.body));
  }
  
  // Step 2: Link ADMIN to their new tenant
  Future<void> linkMeToTenant(String userId, String tenantId) async {
    final response = await http.put(
      Uri.parse('$baseUrl/api/v1/auth/users/tenant'),
      headers: {
        'Content-Type': 'application/json',
        'Authorization': 'Bearer $adminToken',
      },
      body: json.encode({
        'user_id': userId,
        'tenant_id': tenantId,
      }),
    );
    
    if (response.statusCode != 200) {
      throw Exception('Failed to link user to tenant');
    }
  }
}

// Usage
void onboardBusiness() async {
  final service = TenantService(baseUrl, adminToken);
  
  // Create tenant
  final tenant = await service.createMyTenant(
    name: "John's Barbershop",
    type: 'SALON',
    timezone: 'Asia/Kolkata',
  );
  
  // Get my user ID from JWT
  final myUserId = getUserIdFromToken(adminToken);
  
  // Link me to the tenant
  await service.linkMeToTenant(myUserId, tenant.id);
  
  print('Business created! Tenant ID: ${tenant.id}');
}
```

---

### Complete SUPER_ADMIN Flow (React/TypeScript)

```typescript
// SUPER_ADMIN onboards a new business owner
async function onboardNewBusiness() {
  // Step 1: Create ADMIN user
  const userResponse = await fetch('/api/v1/auth/users', {
    method: 'POST',
    headers: {
      'Authorization': `Bearer ${superAdminToken}`,
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      email: 'owner@business.com',
      password: 'SecurePass123',
      first_name: 'John',
      last_name: 'Doe',
      role: 'ADMIN',
    }),
  });
  const { user } = await userResponse.json();
  
  // Step 2: Create tenant for that user
  const tenantResponse = await fetch('/api/v1/tenants', {
    method: 'POST',
    headers: {
      'Authorization': `Bearer ${superAdminToken}`,
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      name: "John's Clinic",
      type: 'CLINIC',
      owner_user_id: user.id,  // Required for SUPER_ADMIN
      timezone: 'Asia/Kolkata',
    }),
  });
  const tenant = await tenantResponse.json();
  
  // Step 3: Link user to tenant
  await fetch('/api/v1/auth/users/tenant', {
    method: 'PUT',
    headers: {
      'Authorization': `Bearer ${superAdminToken}`,
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      user_id: user.id,
      tenant_id: tenant.id,
    }),
  });
  
  console.log('Business onboarded!');
  console.log('Owner:', user.email);
  console.log('Tenant:', tenant.name);
}

// Complete flow: Create user and tenant together
const createBusinessOwnerWithTenant = async () => {
  // Step 1: Create the user
  const userResponse = await createUser({
    email: 'newowner@business.com',
    password: 'SecurePass123',
    first_name: 'John',
    last_name: 'Doe',
    role: 'ADMIN',
  });
  
  const newUserId = userResponse.user.id;  // <-- Get the user ID
  console.log('Created user:', newUserId);
  
  // Step 2: Create tenant for this user
  const tenant = await createTenantForUser(newUserId, {
    name: "John's Clinic",
    type: 'CLINIC',
    timezone: 'Asia/Kolkata',
  });
  
  console.log('Created tenant:', tenant.id);
  return { user: userResponse.user, tenant };
};
```

**Flutter/Dart Example - SUPER_ADMIN Flow:**
```dart
import 'dart:convert';
import 'package:http/http.dart' as http;

class TenantService {
  final String baseUrl;
  final String superAdminToken;
  
  TenantService({required this.baseUrl, required this.superAdminToken});
  
  // Step 1: Create a new user (business owner) - PROTECTED ENDPOINT
  Future<Map<String, dynamic>> createUser({
    required String email,
    required String password,
    required String firstName,
    required String lastName,
    String role = 'ADMIN',
  }) async {
    final response = await http.post(
      Uri.parse('$baseUrl/api/v1/auth/users'),  // <-- Protected endpoint
      headers: {
        'Authorization': 'Bearer $superAdminToken',  // <-- SUPER_ADMIN token required!
        'Content-Type': 'application/json',
      },
      body: json.encode({
        'email': email,
        'password': password,
        'first_name': firstName,
        'last_name': lastName,
        'role': role,
      }),
    );
    
    if (response.statusCode != 201) {
      throw Exception('Failed to create user: ${response.body}');
    }
    
    return json.decode(response.body);
  }
  
  // Step 2: Create tenant using the new user's ID
  Future<Map<String, dynamic>> createTenant({
    required String ownerUserId,  // <-- From createUser response
    required String name,
    required String type,
    required String timezone,
  }) async {
    final response = await http.post(
      Uri.parse('$baseUrl/api/v1/tenants'),
      headers: {
        'Authorization': 'Bearer $superAdminToken',
        'Content-Type': 'application/json',
      },
      body: json.encode({
        'name': name,
        'type': type,
        'owner_user_id': ownerUserId,  // <-- User ID from Step 1
        'timezone': timezone,
      }),
    );
    
    if (response.statusCode != 201) {
      throw Exception('Failed to create tenant: ${response.body}');
    }
    
    return json.decode(response.body);
  }
  
  // Complete flow: Create user and tenant together
  Future<Map<String, dynamic>> createBusinessOwnerWithTenant({
    required String email,
    required String password,
    required String firstName,
    required String lastName,
    required String businessName,
    required String businessType,
    required String timezone,
  }) async {
    // Step 1: Create the user
    final userResponse = await createUser(
      email: email,
      password: password,
      firstName: firstName,
      lastName: lastName,
      role: 'ADMIN',
    );
    
    final newUserId = userResponse['user']['id'] as String;  // <-- Get user ID
    print('Created user: $newUserId');
    
    // Step 2: Create tenant for this user
    final tenant = await createTenant(
      ownerUserId: newUserId,  // <-- Use the user ID from Step 1
      name: businessName,
      type: businessType,
      timezone: timezone,
    );
    
    print('Created tenant: ${tenant['id']}');
    
    return {
      'user': userResponse['user'],
      'tenant': tenant,
    };
  }
}

// Usage
void main() async {
  final service = TenantService(
    baseUrl: 'http://192.168.1.5:8000',
    superAdminToken: 'your_super_admin_token_here',
  );
  
  final result = await service.createBusinessOwnerWithTenant(
    email: 'owner@newclinic.com',
    password: 'SecurePass123',
    firstName: 'John',
    lastName: 'Doe',
    businessName: "John's Medical Clinic",
    businessType: 'CLINIC',
    timezone: 'Asia/Kolkata',
  );
  
  print('User ID: ${result['user']['id']}');
  print('Tenant ID: ${result['tenant']['id']}');
}
```

---

### 5.3 Get Tenant

### GET `/api/v1/tenants/:id`

**What it does:** Retrieves details of a specific tenant. Users can only access tenants they belong to.

**Authentication:** Required (JWT token)

**Who can use:** Any user who belongs to the tenant (owner, admin, or staff)

**Request:**
```javascript
fetch('http://localhost:8000/api/v1/tenants/d290f1ee-6c54-4b01-90e6-d701748f0851', {
  headers: {
    'Authorization': `Bearer ${token}`,
  },
})
```

**Response (200 OK):**
```json
{
  "id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "name": "My Clinic",
  "type": "CLINIC",
  "owner_user_id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "ACTIVE",
  "timezone": "Asia/Kolkata",
  "created_at": "2026-01-20T10:30:00Z",
  "updated_at": "2026-01-20T10:30:00Z"
}
```

**Frontend Example:**
```typescript
const getTenant = async (tenantId: string): Promise<TenantResponse> => {
  const response = await fetch(`http://localhost:8000/api/v1/tenants/${tenantId}`, {
    headers: {
      'Authorization': `Bearer ${localStorage.getItem('token')}`,
    },
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message);
  }

  return response.json();
};
```

---

### 5.4 Update Tenant

### PUT `/api/v1/tenants/:id`

**What it does:** Updates tenant details like name, type, status, or timezone. Only ADMIN users can update tenant information.

**Authentication:** Required (JWT token)

**Who can use:** ADMIN role only

**Request Body (all fields optional):**
```json
{
  "name": "Updated Clinic Name",
  "type": "SALON",
  "status": "ACTIVE",
  "timezone": "America/New_York"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `name` | string | No | New business name (1-255 characters) |
| `type` | string | No | New business type: `CLINIC`, `RESTAURANT`, `SALON`, `OTHER` |
| `status` | string | No | Status: `ACTIVE`, `SUSPENDED` |
| `timezone` | string | No | New timezone |

**Response (200 OK):**
```json
{
  "message": "tenant updated successfully"
}
```

**Response (403 Forbidden) - Not Admin:**
```json
{
  "error": "update_failed",
  "message": "only ADMIN can update tenant"
}
```

**Frontend Example:**
```typescript
const updateTenant = async (tenantId: string, updates: UpdateTenantRequest): Promise<void> => {
  const response = await fetch(`http://localhost:8000/api/v1/tenants/${tenantId}`, {
    method: 'PUT',
    headers: {
      'Authorization': `Bearer ${localStorage.getItem('token')}`,
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(updates),
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message);
  }
};

// Usage - Update only the name
await updateTenant('d290f1ee-6c54-4b01-90e6-d701748f0851', {
  name: 'New Clinic Name',
});
```

---

### 5.5 Delete Tenant

### DELETE `/api/v1/tenants/:id`

**What it does:** Soft deletes a tenant (marks as DELETED, doesn't permanently remove data). Only ADMIN users can delete tenants.

**Authentication:** Required (JWT token)

**Who can use:** ADMIN role only

**Request:**
```javascript
fetch('http://localhost:8000/api/v1/tenants/d290f1ee-6c54-4b01-90e6-d701748f0851', {
  method: 'DELETE',
  headers: {
    'Authorization': `Bearer ${token}`,
  },
})
```

**Response (200 OK):**
```json
{
  "message": "tenant deleted successfully"
}
```

**Frontend Example:**
```typescript
const deleteTenant = async (tenantId: string): Promise<void> => {
  const response = await fetch(`http://localhost:8000/api/v1/tenants/${tenantId}`, {
    method: 'DELETE',
    headers: {
      'Authorization': `Bearer ${localStorage.getItem('token')}`,
    },
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message);
  }
};
```

---

## 6. Tenant Settings

### 6.1 Get Settings

### GET `/api/v1/tenants/:id/settings`

**What it does:** Retrieves the configuration settings for a tenant (booking limits, walk-in policies, queue settings, etc.).

**Authentication:** Required (JWT token)

**Who can use:** Any user who belongs to the tenant

**Response (200 OK):**
```json
{
  "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "max_daily_bookings": 50,
  "allow_walkins": true,
  "cancellation_window_minutes": 60,
  "queue_enabled": true,
  "auto_assign_staff": false
}
```

| Field | Type | Description |
|-------|------|-------------|
| `tenant_id` | string (UUID) | Tenant identifier |
| `max_daily_bookings` | number | Maximum bookings allowed per day |
| `allow_walkins` | boolean | Whether walk-in customers are allowed |
| `cancellation_window_minutes` | number | Minutes before appointment when cancellation is allowed |
| `queue_enabled` | boolean | Whether queue management is enabled |
| `auto_assign_staff` | boolean | Whether to auto-assign staff to bookings |

**Frontend Example:**
```typescript
interface TenantSettings {
  tenant_id: string;
  max_daily_bookings: number | null;
  allow_walkins: boolean | null;
  cancellation_window_minutes: number | null;
  queue_enabled: boolean | null;
  auto_assign_staff: boolean | null;
}

const getSettings = async (tenantId: string): Promise<TenantSettings> => {
  const response = await fetch(`http://localhost:8000/api/v1/tenants/${tenantId}/settings`, {
    headers: {
      'Authorization': `Bearer ${localStorage.getItem('token')}`,
    },
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message);
  }

  return response.json();
};
```

---

### 6.2 Update Settings

### PUT `/api/v1/tenants/:id/settings`

**What it does:** Updates tenant configuration settings. Only ADMIN users can modify settings.

**Authentication:** Required (JWT token)

**Who can use:** ADMIN role only

**Request Body (all fields optional):**
```json
{
  "max_daily_bookings": 100,
  "allow_walkins": false,
  "cancellation_window_minutes": 120,
  "queue_enabled": true,
  "auto_assign_staff": true
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `max_daily_bookings` | number | No | Max bookings per day (minimum: 1) |
| `allow_walkins` | boolean | No | Allow walk-in customers |
| `cancellation_window_minutes` | number | No | Minutes before appointment for cancellation (minimum: 0) |
| `queue_enabled` | boolean | No | Enable queue management |
| `auto_assign_staff` | boolean | No | Auto-assign staff to bookings |

**Response (200 OK):**
```json
{
  "message": "settings updated successfully"
}
```

**Frontend Example:**
```typescript
const updateSettings = async (tenantId: string, settings: Partial<TenantSettings>): Promise<void> => {
  const response = await fetch(`http://localhost:8000/api/v1/tenants/${tenantId}/settings`, {
    method: 'PUT',
    headers: {
      'Authorization': `Bearer ${localStorage.getItem('token')}`,
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(settings),
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message);
  }
};

// Usage - Enable queue and increase daily bookings
await updateSettings('d290f1ee-6c54-4b01-90e6-d701748f0851', {
  queue_enabled: true,
  max_daily_bookings: 100,
});
```

---

## 7. Working Hours

### 7.1 Get Working Hours

### GET `/api/v1/tenants/:id/hours`

**What it does:** Retrieves the working hours for each day of the week for a tenant. Used to display business hours and validate booking times.

**Authentication:** Required (JWT token)

**Who can use:** Any user who belongs to the tenant

**Response (200 OK):**
```json
[
  {
    "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 0,
    "open_time": null,
    "close_time": null,
    "is_closed": true
  },
  {
    "id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 1,
    "open_time": "09:00",
    "close_time": "18:00",
    "is_closed": false
  },
  {
    "id": "c3d4e5f6-a7b8-9012-cdef-123456789012",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 2,
    "open_time": "09:00",
    "close_time": "18:00",
    "is_closed": false
  },
  {
    "id": "d4e5f6a7-b8c9-0123-defa-234567890123",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 3,
    "open_time": "09:00",
    "close_time": "18:00",
    "is_closed": false
  },
  {
    "id": "e5f6a7b8-c9d0-1234-efab-345678901234",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 4,
    "open_time": "09:00",
    "close_time": "18:00",
    "is_closed": false
  },
  {
    "id": "f6a7b8c9-d0e1-2345-fabc-456789012345",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 5,
    "open_time": "10:00",
    "close_time": "16:00",
    "is_closed": false
  },
  {
    "id": "a7b8c9d0-e1f2-3456-abcd-567890123456",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 6,
    "open_time": null,
    "close_time": null,
    "is_closed": true
  }
]
```

| Field | Type | Description |
|-------|------|-------------|
| `id` | string (UUID) | Working hours record ID |
| `tenant_id` | string (UUID) | Tenant identifier |
| `day_of_week` | number | Day of week (0=Sunday, 1=Monday, ..., 6=Saturday) |
| `open_time` | string | Opening time in HH:MM format (24-hour), null if closed |
| `close_time` | string | Closing time in HH:MM format (24-hour), null if closed |
| `is_closed` | boolean | Whether the business is closed on this day |

**Frontend Example:**
```typescript
interface WorkingHours {
  id: string;
  tenant_id: string;
  day_of_week: number;
  open_time: string | null;
  close_time: string | null;
  is_closed: boolean;
}

const dayNames = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];

const getWorkingHours = async (tenantId: string): Promise<WorkingHours[]> => {
  const response = await fetch(`http://localhost:8000/api/v1/tenants/${tenantId}/hours`, {
    headers: {
      'Authorization': `Bearer ${localStorage.getItem('token')}`,
    },
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message);
  }

  return response.json();
};

// Display working hours
const hours = await getWorkingHours(tenantId);
hours.forEach(h => {
  console.log(`${dayNames[h.day_of_week]}: ${h.is_closed ? 'Closed' : `${h.open_time} - ${h.close_time}`}`);
});
```

---

### 7.2 Update Working Hours

### PUT `/api/v1/tenants/:id/hours`

**What it does:** Updates working hours for one or more days. You can update multiple days in a single request.

**Authentication:** Required (JWT token)

**Who can use:** Any user who belongs to the tenant

**Request Body:**
```json
{
  "hours": [
    {
      "day_of_week": 0,
      "is_closed": true
    },
    {
      "day_of_week": 1,
      "open_time": "08:00",
      "close_time": "20:00",
      "is_closed": false
    },
    {
      "day_of_week": 2,
      "open_time": "08:00",
      "close_time": "20:00",
      "is_closed": false
    },
    {
      "day_of_week": 6,
      "is_closed": true
    }
  ]
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `hours` | array | Yes | Array of working hours (1-7 items) |
| `hours[].day_of_week` | number | Yes | Day of week (0-6) |
| `hours[].open_time` | string | Conditional | Opening time in HH:MM format (required if not closed) |
| `hours[].close_time` | string | Conditional | Closing time in HH:MM format (required if not closed) |
| `hours[].is_closed` | boolean | Yes | Whether closed on this day |

**Response (200 OK):**
```json
{
  "message": "working hours updated successfully"
}
```

**Frontend Example:**
```typescript
interface WorkingHoursInput {
  day_of_week: number;
  open_time?: string;
  close_time?: string;
  is_closed: boolean;
}

const updateWorkingHours = async (tenantId: string, hours: WorkingHoursInput[]): Promise<void> => {
  const response = await fetch(`http://localhost:8000/api/v1/tenants/${tenantId}/hours`, {
    method: 'PUT',
    headers: {
      'Authorization': `Bearer ${localStorage.getItem('token')}`,
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ hours }),
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message);
  }
};

// Usage - Set Monday-Friday 9am-6pm, Saturday 10am-4pm, Sunday closed
await updateWorkingHours('d290f1ee-6c54-4b01-90e6-d701748f0851', [
  { day_of_week: 0, is_closed: true },
  { day_of_week: 1, open_time: '09:00', close_time: '18:00', is_closed: false },
  { day_of_week: 2, open_time: '09:00', close_time: '18:00', is_closed: false },
  { day_of_week: 3, open_time: '09:00', close_time: '18:00', is_closed: false },
  { day_of_week: 4, open_time: '09:00', close_time: '18:00', is_closed: false },
  { day_of_week: 5, open_time: '10:00', close_time: '16:00', is_closed: false },
  { day_of_week: 6, is_closed: true },
]);
```

---

## 8. Holidays

### 8.1 Create Holiday

### POST `/api/v1/tenants/:id/holidays`

**What it does:** Adds a holiday or closure day for the tenant. On holidays, the business is closed and no bookings can be made.

**Authentication:** Required (JWT token)

**Who can use:** Any user who belongs to the tenant

**Request Body:**
```json
{
  "holiday_date": "2026-12-25",
  "reason": "Christmas Day"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `holiday_date` | string | Yes | Date in YYYY-MM-DD format |
| `reason` | string | Yes | Reason for the holiday (minimum 1 character) |

**Response (201 Created):**
```json
{
  "id": "h1234567-89ab-cdef-0123-456789abcdef",
  "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "holiday_date": "2026-12-25T00:00:00Z",
  "reason": "Christmas Day"
}
```

**Frontend Example:**
```typescript
interface Holiday {
  id: string;
  tenant_id: string;
  holiday_date: string;
  reason: string;
}

const createHoliday = async (tenantId: string, date: string, reason: string): Promise<Holiday> => {
  const response = await fetch(`http://localhost:8000/api/v1/tenants/${tenantId}/holidays`, {
    method: 'POST',
    headers: {
      'Authorization': `Bearer ${localStorage.getItem('token')}`,
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      holiday_date: date,
      reason: reason,
    }),
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message);
  }

  return response.json();
};

// Usage
await createHoliday('d290f1ee-6c54-4b01-90e6-d701748f0851', '2026-12-25', 'Christmas Day');
await createHoliday('d290f1ee-6c54-4b01-90e6-d701748f0851', '2026-01-01', 'New Year');
```

---

### 8.2 Get Holidays

### GET `/api/v1/tenants/:id/holidays`

**What it does:** Retrieves all holidays for a tenant. Used to display closure days in calendar and prevent bookings.

**Authentication:** Required (JWT token)

**Who can use:** Any user who belongs to the tenant

**Response (200 OK):**
```json
[
  {
    "id": "h1234567-89ab-cdef-0123-456789abcdef",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "holiday_date": "2026-12-25T00:00:00Z",
    "reason": "Christmas Day"
  },
  {
    "id": "h2345678-9abc-def0-1234-56789abcdef0",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "holiday_date": "2026-01-01T00:00:00Z",
    "reason": "New Year"
  },
  {
    "id": "h3456789-abcd-ef01-2345-6789abcdef01",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "holiday_date": "2026-08-15T00:00:00Z",
    "reason": "Independence Day"
  }
]
```

**Frontend Example:**
```typescript
const getHolidays = async (tenantId: string): Promise<Holiday[]> => {
  const response = await fetch(`http://localhost:8000/api/v1/tenants/${tenantId}/holidays`, {
    headers: {
      'Authorization': `Bearer ${localStorage.getItem('token')}`,
    },
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message);
  }

  return response.json();
};

// Check if a date is a holiday
const isHoliday = (holidays: Holiday[], date: Date): boolean => {
  const dateStr = date.toISOString().split('T')[0];
  return holidays.some(h => h.holiday_date.startsWith(dateStr));
};
```

---

### 8.3 Delete Holiday

### DELETE `/api/v1/tenants/:id/holidays/:holiday_id`

**What it does:** Removes a holiday from the tenant's calendar.

**Authentication:** Required (JWT token)

**Who can use:** Any user who belongs to the tenant

**Request:**
```javascript
fetch('http://localhost:8000/api/v1/tenants/d290f1ee-6c54-4b01-90e6-d701748f0851/holidays/h1234567-89ab-cdef-0123-456789abcdef', {
  method: 'DELETE',
  headers: {
    'Authorization': `Bearer ${token}`,
  },
})
```

**Response (200 OK):**
```json
{
  "message": "holiday deleted successfully"
}
```

**Frontend Example:**
```typescript
const deleteHoliday = async (tenantId: string, holidayId: string): Promise<void> => {
  const response = await fetch(`http://localhost:8000/api/v1/tenants/${tenantId}/holidays/${holidayId}`, {
    method: 'DELETE',
    headers: {
      'Authorization': `Bearer ${localStorage.getItem('token')}`,
    },
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message);
  }
};
```

---

## 9. Staff Management

### 9.1 Create Staff

### POST `/api/v1/tenants/:id/staff`

**What it does:** Assigns a user as staff or admin to a tenant. The user must already have an account in the system.

**Authentication:** Required (JWT token)

**Who can use:** Any user who belongs to the tenant

**Request Body:**
```json
{
  "user_id": "u1234567-89ab-cdef-0123-456789abcdef",
  "designation": "STAFF"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `user_id` | string (UUID) | Yes | User ID to assign as staff |
| `designation` | string | Yes | Role: `ADMIN` or `STAFF` |

**Designations:**
- `ADMIN`: Full access to manage tenant settings, staff, and all operations
- `STAFF`: Limited access, can manage bookings and view data

**Response (201 Created):**
```json
{
  "id": "s1234567-89ab-cdef-0123-456789abcdef",
  "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "user_id": "u1234567-89ab-cdef-0123-456789abcdef",
  "designation": "STAFF",
  "is_active": true,
  "joined_at": "2026-01-20T10:30:00Z"
}
```

**Frontend Example:**
```typescript
interface Staff {
  id: string;
  tenant_id: string;
  user_id: string;
  designation: 'ADMIN' | 'STAFF';
  is_active: boolean;
  joined_at: string;
}

const createStaff = async (tenantId: string, userId: string, designation: 'ADMIN' | 'STAFF'): Promise<Staff> => {
  const response = await fetch(`http://localhost:8000/api/v1/tenants/${tenantId}/staff`, {
    method: 'POST',
    headers: {
      'Authorization': `Bearer ${localStorage.getItem('token')}`,
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      user_id: userId,
      designation: designation,
    }),
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message);
  }

  return response.json();
};

// Usage - Add a staff member
await createStaff('d290f1ee-6c54-4b01-90e6-d701748f0851', 'u1234567-89ab-cdef-0123-456789abcdef', 'STAFF');

// Usage - Add an admin
await createStaff('d290f1ee-6c54-4b01-90e6-d701748f0851', 'u2345678-9abc-def0-1234-56789abcdef0', 'ADMIN');
```

---

### 9.2 Get Staff

### GET `/api/v1/tenants/:id/staff`

**What it does:** Retrieves all staff members for a tenant, including their roles and status.

**Authentication:** Required (JWT token)

**Who can use:** Any user who belongs to the tenant

**Response (200 OK):**
```json
[
  {
    "id": "s1234567-89ab-cdef-0123-456789abcdef",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "user_id": "u1234567-89ab-cdef-0123-456789abcdef",
    "designation": "ADMIN",
    "is_active": true,
    "joined_at": "2026-01-15T08:00:00Z"
  },
  {
    "id": "s2345678-9abc-def0-1234-56789abcdef0",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "user_id": "u2345678-9abc-def0-1234-56789abcdef0",
    "designation": "STAFF",
    "is_active": true,
    "joined_at": "2026-01-18T09:30:00Z"
  },
  {
    "id": "s3456789-abcd-ef01-2345-6789abcdef01",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "user_id": "u3456789-abcd-ef01-2345-6789abcdef01",
    "designation": "STAFF",
    "is_active": false,
    "joined_at": "2026-01-10T14:00:00Z"
  }
]
```

**Frontend Example:**
```typescript
const getStaff = async (tenantId: string): Promise<Staff[]> => {
  const response = await fetch(`http://localhost:8000/api/v1/tenants/${tenantId}/staff`, {
    headers: {
      'Authorization': `Bearer ${localStorage.getItem('token')}`,
    },
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message);
  }

  return response.json();
};

// Get active staff only
const staff = await getStaff(tenantId);
const activeStaff = staff.filter(s => s.is_active);
const admins = staff.filter(s => s.designation === 'ADMIN');
```

---

### 9.3 Update Staff

### PUT `/api/v1/tenants/:id/staff/:staff_id`

**What it does:** Updates a staff member's designation or active status. Only ADMIN users can modify staff.

**Authentication:** Required (JWT token)

**Who can use:** ADMIN role only

**Request Body (all fields optional):**
```json
{
  "designation": "ADMIN",
  "is_active": false
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `designation` | string | No | New role: `ADMIN` or `STAFF` |
| `is_active` | boolean | No | Whether staff member is active |

**Response (200 OK):**
```json
{
  "message": "staff updated successfully"
}
```

**Response (403 Forbidden):**
```json
{
  "error": "update_staff_failed",
  "message": "only ADMIN can update staff"
}
```

**Frontend Example:**
```typescript
const updateStaff = async (
  tenantId: string, 
  staffId: string, 
  updates: { designation?: 'ADMIN' | 'STAFF'; is_active?: boolean }
): Promise<void> => {
  const response = await fetch(`http://localhost:8000/api/v1/tenants/${tenantId}/staff/${staffId}`, {
    method: 'PUT',
    headers: {
      'Authorization': `Bearer ${localStorage.getItem('token')}`,
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(updates),
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message);
  }
};

// Promote staff to admin
await updateStaff(tenantId, staffId, { designation: 'ADMIN' });

// Deactivate a staff member
await updateStaff(tenantId, staffId, { is_active: false });
```

---

### 9.4 Delete Staff

### DELETE `/api/v1/tenants/:id/staff/:staff_id`

**What it does:** Removes a staff member from the tenant. Only ADMIN users can delete staff.

**Authentication:** Required (JWT token)

**Who can use:** ADMIN role only

**Request:**
```javascript
fetch('http://localhost:8000/api/v1/tenants/d290f1ee-6c54-4b01-90e6-d701748f0851/staff/s1234567-89ab-cdef-0123-456789abcdef', {
  method: 'DELETE',
  headers: {
    'Authorization': `Bearer ${token}`,
  },
})
```

**Response (200 OK):**
```json
{
  "message": "staff deleted successfully"
}
```

**Frontend Example:**
```typescript
const deleteStaff = async (tenantId: string, staffId: string): Promise<void> => {
  const response = await fetch(`http://localhost:8000/api/v1/tenants/${tenantId}/staff/${staffId}`, {
    method: 'DELETE',
    headers: {
      'Authorization': `Bearer ${localStorage.getItem('token')}`,
    },
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.message);
  }
};
```

---

## 10. Error Responses

All API endpoints return consistent error responses:

### Error Response Format
```json
{
  "error": "error_code",
  "message": "Human readable error message"
}
```

### Common Error Codes

| HTTP Status | Error Code | Description |
|-------------|------------|-------------|
| 400 | `validation_error` | Invalid request body or parameters |
| 400 | `invalid_id` | Invalid UUID format for ID |
| 400 | `invalid_user_id` | Invalid user ID format |
| 401 | `unauthorized` | Missing or invalid JWT token |
| 403 | `forbidden` | User doesn't have permission |
| 404 | `not_found` | Resource not found |
| 500 | `internal_error` | Server error |

### Example Error Responses

**400 Bad Request - Validation Error:**
```json
{
  "error": "validation_error",
  "message": "Key: 'CreateTenantRequest.Name' Error:Field validation for 'Name' failed on the 'required' tag"
}
```

**401 Unauthorized:**
```json
{
  "error": "unauthorized",
  "message": "user ID not found"
}
```

**403 Forbidden:**
```json
{
  "error": "update_failed",
  "message": "only ADMIN can update tenant"
}
```

**404 Not Found:**
```json
{
  "error": "not_found",
  "message": "tenant not found"
}
```

---

## 11. Frontend Integration Examples

### Complete React Hook Example

```typescript
// hooks/useTenant.ts
import { useState, useCallback } from 'react';

const API_BASE = 'http://localhost:8000/api/v1';

const getAuthHeaders = () => ({
  'Authorization': `Bearer ${localStorage.getItem('token')}`,
  'Content-Type': 'application/json',
});

export const useTenant = () => {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const apiCall = useCallback(async <T>(
    url: string,
    options?: RequestInit
  ): Promise<T> => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await fetch(`${API_BASE}${url}`, {
        ...options,
        headers: {
          ...getAuthHeaders(),
          ...options?.headers,
        },
      });

      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.message || 'API call failed');
      }

      return response.json();
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Unknown error';
      setError(message);
      throw err;
    } finally {
      setLoading(false);
    }
  }, []);

  // Tenant CRUD
  const createTenant = useCallback((data: CreateTenantRequest) => 
    apiCall<TenantResponse>('/tenants', {
      method: 'POST',
      body: JSON.stringify(data),
    }), [apiCall]);

  const getTenant = useCallback((id: string) => 
    apiCall<TenantResponse>(`/tenants/${id}`), [apiCall]);

  const updateTenant = useCallback((id: string, data: UpdateTenantRequest) => 
    apiCall<{ message: string }>(`/tenants/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }), [apiCall]);

  const deleteTenant = useCallback((id: string) => 
    apiCall<{ message: string }>(`/tenants/${id}`, { method: 'DELETE' }), [apiCall]);

  // Settings
  const getSettings = useCallback((id: string) => 
    apiCall<TenantSettings>(`/tenants/${id}/settings`), [apiCall]);

  const updateSettings = useCallback((id: string, data: Partial<TenantSettings>) => 
    apiCall<{ message: string }>(`/tenants/${id}/settings`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }), [apiCall]);

  // Working Hours
  const getWorkingHours = useCallback((id: string) => 
    apiCall<WorkingHours[]>(`/tenants/${id}/hours`), [apiCall]);

  const updateWorkingHours = useCallback((id: string, hours: WorkingHoursInput[]) => 
    apiCall<{ message: string }>(`/tenants/${id}/hours`, {
      method: 'PUT',
      body: JSON.stringify({ hours }),
    }), [apiCall]);

  // Holidays
  const getHolidays = useCallback((id: string) => 
    apiCall<Holiday[]>(`/tenants/${id}/holidays`), [apiCall]);

  const createHoliday = useCallback((id: string, date: string, reason: string) => 
    apiCall<Holiday>(`/tenants/${id}/holidays`, {
      method: 'POST',
      body: JSON.stringify({ holiday_date: date, reason }),
    }), [apiCall]);

  const deleteHoliday = useCallback((tenantId: string, holidayId: string) => 
    apiCall<{ message: string }>(`/tenants/${tenantId}/holidays/${holidayId}`, {
      method: 'DELETE',
    }), [apiCall]);

  // Staff
  const getStaff = useCallback((id: string) => 
    apiCall<Staff[]>(`/tenants/${id}/staff`), [apiCall]);

  const createStaff = useCallback((id: string, userId: string, designation: 'ADMIN' | 'STAFF') => 
    apiCall<Staff>(`/tenants/${id}/staff`, {
      method: 'POST',
      body: JSON.stringify({ user_id: userId, designation }),
    }), [apiCall]);

  const updateStaff = useCallback((tenantId: string, staffId: string, data: UpdateStaffRequest) => 
    apiCall<{ message: string }>(`/tenants/${tenantId}/staff/${staffId}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }), [apiCall]);

  const deleteStaff = useCallback((tenantId: string, staffId: string) => 
    apiCall<{ message: string }>(`/tenants/${tenantId}/staff/${staffId}`, {
      method: 'DELETE',
    }), [apiCall]);

  return {
    loading,
    error,
    // Tenant
    createTenant,
    getTenant,
    updateTenant,
    deleteTenant,
    // Settings
    getSettings,
    updateSettings,
    // Working Hours
    getWorkingHours,
    updateWorkingHours,
    // Holidays
    getHolidays,
    createHoliday,
    deleteHoliday,
    // Staff
    getStaff,
    createStaff,
    updateStaff,
    deleteStaff,
  };
};
```

### TypeScript Interfaces

```typescript
// types/tenant.ts

export interface CreateTenantRequest {
  name: string;
  type: 'CLINIC' | 'RESTAURANT' | 'SALON' | 'OTHER';
  owner_user_id: string;
  timezone: string;
}

export interface UpdateTenantRequest {
  name?: string;
  type?: 'CLINIC' | 'RESTAURANT' | 'SALON' | 'OTHER';
  status?: 'ACTIVE' | 'SUSPENDED';
  timezone?: string;
}

export interface TenantResponse {
  id: string;
  name: string;
  type: string;
  owner_user_id: string;
  status: string;
  timezone: string;
  created_at: string;
  updated_at: string;
}

export interface TenantSettings {
  tenant_id: string;
  max_daily_bookings: number | null;
  allow_walkins: boolean | null;
  cancellation_window_minutes: number | null;
  queue_enabled: boolean | null;
  auto_assign_staff: boolean | null;
}

export interface WorkingHours {
  id: string;
  tenant_id: string;
  day_of_week: number;
  open_time: string | null;
  close_time: string | null;
  is_closed: boolean;
}

export interface WorkingHoursInput {
  day_of_week: number;
  open_time?: string;
  close_time?: string;
  is_closed: boolean;
}

export interface Holiday {
  id: string;
  tenant_id: string;
  holiday_date: string;
  reason: string;
}

export interface Staff {
  id: string;
  tenant_id: string;
  user_id: string;
  designation: 'ADMIN' | 'STAFF';
  is_active: boolean;
  joined_at: string;
}

export interface UpdateStaffRequest {
  designation?: 'ADMIN' | 'STAFF';
  is_active?: boolean;
}

export interface ErrorResponse {
  error: string;
  message: string;
}
```

### Axios Service Example

```typescript
// services/tenantService.ts
import axios from 'axios';

const API = axios.create({
  baseURL: 'http://localhost:8000/api/v1',
});

API.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

export const tenantService = {
  // Tenant
  create: (data: CreateTenantRequest) => API.post<TenantResponse>('/tenants', data),
  get: (id: string) => API.get<TenantResponse>(`/tenants/${id}`),
  update: (id: string, data: UpdateTenantRequest) => API.put(`/tenants/${id}`, data),
  delete: (id: string) => API.delete(`/tenants/${id}`),

  // Settings
  getSettings: (id: string) => API.get<TenantSettings>(`/tenants/${id}/settings`),
  updateSettings: (id: string, data: Partial<TenantSettings>) => API.put(`/tenants/${id}/settings`, data),

  // Working Hours
  getHours: (id: string) => API.get<WorkingHours[]>(`/tenants/${id}/hours`),
  updateHours: (id: string, hours: WorkingHoursInput[]) => API.put(`/tenants/${id}/hours`, { hours }),

  // Holidays
  getHolidays: (id: string) => API.get<Holiday[]>(`/tenants/${id}/holidays`),
  createHoliday: (id: string, date: string, reason: string) => 
    API.post<Holiday>(`/tenants/${id}/holidays`, { holiday_date: date, reason }),
  deleteHoliday: (tenantId: string, holidayId: string) => 
    API.delete(`/tenants/${tenantId}/holidays/${holidayId}`),

  // Staff
  getStaff: (id: string) => API.get<Staff[]>(`/tenants/${id}/staff`),
  createStaff: (id: string, userId: string, designation: 'ADMIN' | 'STAFF') => 
    API.post<Staff>(`/tenants/${id}/staff`, { user_id: userId, designation }),
  updateStaff: (tenantId: string, staffId: string, data: UpdateStaffRequest) => 
    API.put(`/tenants/${tenantId}/staff/${staffId}`, data),
  deleteStaff: (tenantId: string, staffId: string) => 
    API.delete(`/tenants/${tenantId}/staff/${staffId}`),
};
```

---

## Quick Reference Table

### Auth Service APIs

| Endpoint | Method | Auth | Role Required | Description |
|----------|--------|------|---------------|-------------|
| `/api/v1/auth/register` | POST | No | - | Register CUSTOMER only (public) |
| `/api/v1/auth/login` | POST | No | - | Login |
| `/api/v1/auth/refresh` | POST | No | - | Refresh token |
| `/api/v1/auth/me` | GET | Yes | Any | Get current user |
| `/api/v1/auth/logout` | POST | Yes | Any | Logout |
| `/api/v1/auth/change-password` | POST | Yes | Any | Change password |
| `/api/v1/auth/users` | GET | Yes | **SUPER_ADMIN** | List users (for dropdown) |
| `/api/v1/auth/users` | POST | Yes | **SUPER_ADMIN** | Create user (any role) |
| `/api/v1/auth/users/tenant` | PUT | Yes | **SUPER_ADMIN** | Update user's tenant_id |

### Tenant Service APIs

| Endpoint | Method | Auth | Role Required | Description |
|----------|--------|------|---------------|-------------|
| `/api/v1/health` | GET | No | - | Health check |
| `/api/v1/tenants` | GET | Yes | **SUPER_ADMIN** | List all tenants |
| `/api/v1/tenants` | POST | Yes | Any | Create tenant |
| `/api/v1/tenants/:id` | GET | Yes | Any | Get tenant |
| `/api/v1/tenants/:id` | PUT | Yes | ADMIN/SUPER_ADMIN | Update tenant |
| `/api/v1/tenants/:id` | DELETE | Yes | ADMIN/SUPER_ADMIN | Delete tenant |
| `/api/v1/tenants/:id/settings` | GET | Yes | Any | Get settings |
| `/api/v1/tenants/:id/settings` | PUT | Yes | ADMIN/SUPER_ADMIN | Update settings |
| `/api/v1/tenants/:id/hours` | GET | Yes | Any | Get working hours |
| `/api/v1/tenants/:id/hours` | PUT | Yes | Any | Update working hours |
| `/api/v1/tenants/:id/holidays` | GET | Yes | Any | Get holidays |
| `/api/v1/tenants/:id/holidays` | POST | Yes | Any | Create holiday |
| `/api/v1/tenants/:id/holidays/:holiday_id` | DELETE | Yes | Any | Delete holiday |
| `/api/v1/tenants/:id/staff` | GET | Yes | Any | Get staff |
| `/api/v1/tenants/:id/staff` | POST | Yes | Any | Create staff |
| `/api/v1/tenants/:id/staff/:staff_id` | PUT | Yes | ADMIN/SUPER_ADMIN | Update staff |
| `/api/v1/tenants/:id/staff/:staff_id` | DELETE | Yes | ADMIN/SUPER_ADMIN | Delete staff |
