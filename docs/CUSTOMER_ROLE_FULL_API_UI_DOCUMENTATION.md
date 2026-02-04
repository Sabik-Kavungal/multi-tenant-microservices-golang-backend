# Customer Role — Full API, Tenant, Catalog, Booking & UI Connection

This document describes the **CUSTOMER** role: what it can access, which features it can use, the full **Tenant**, **Catalog**, and **Booking** APIs (including request/response bodies), and how the **UI** connects to these APIs.

---

## Table of Contents

1. [Customer Role Overview](#1-customer-role-overview)
2. [Customer Access & Features](#2-customer-access--features)
3. [Base URL, Headers & Kong](#3-base-url-headers--kong)
4. [Auth API (Customer)](#4-auth-api-customer)
5. [Tenant API (Full)](#5-tenant-api-full)
6. [Catalog API (Full)](#6-catalog-api-full)
7. [Booking API (Full)](#7-booking-api-full)
8. [UI Connection & Flows](#8-ui-connection--flows)
9. [Quick Reference](#9-quick-reference)

---

## 1. Customer Role Overview

| Property | Value |
|----------|--------|
| **Role** | `CUSTOMER` |
| **Who** | End-users who browse businesses and make bookings |
| **`tenant_id` in JWT** | `null` (customers are not linked to a tenant) |
| **Registration** | Public: `POST /api/v1/auth/register` → always creates `CUSTOMER` |
| **Login** | `POST /api/v1/auth/login` |

Customers:

- Browse tenants (businesses) and see details, working hours, holidays.
- View a business’s **catalog** (categories, services) when choosing what to book.
- Create, view, cancel (and in some UIs complete) **bookings** at a chosen business.

For **Catalog** and **Booking**, the customer’s JWT has no `tenant_id`, so the **UI must send `X-Tenant-ID: <tenant_id>`** for the business the customer is viewing or booking at.

---

## 2. Customer Access & Features

### 2.1 Permissions Matrix (Customer)

| Feature | Access | Notes |
|--------|--------|-------|
| **Auth: Register** | ✅ | Public; creates CUSTOMER |
| **Auth: Login / Refresh / Logout** | ✅ | |
| **Auth: Me / Change Password** | ✅ | Own profile only |
| **Tenants: List** | ✅ | SUPER_ADMIN and CUSTOMER; CUSTOMER defaults to ACTIVE |
| **Tenants: Get by ID** | ✅ | Any tenant (for browsing) |
| **Tenants: Hours** | ✅ | `GET /tenants/:id/hours` |
| **Tenants: Holidays** | ✅ | `GET /tenants/:id/holidays` |
| **Tenants: Create / Update / Delete** | ❌ | ADMIN/SUPER_ADMIN |
| **Tenants: Settings, Staff** | ❌ | ADMIN/SUPER_ADMIN |
| **Catalog: List categories** | ✅ | Read-only; requires `X-Tenant-ID` |
| **Catalog: List / Get services** | ✅ | Read-only; requires `X-Tenant-ID` |
| **Catalog: Create/Update/Delete** | ❌ | ADMIN/STAFF (tenant context) |
| **Booking: Create** | ✅ | Requires `X-Tenant-ID` (business) |
| **Booking: List** | ✅ | Tenant-scoped; requires `X-Tenant-ID`; filter by `user_id` in UI for “My Bookings” |
| **Booking: Get by ID** | ✅ | |
| **Booking: Cancel** | ✅ | Own; only CREATED/CONFIRMED |
| **Booking: Complete** | ✅ | As implemented; product may restrict to staff |
| **Queue, Payments, Admin** | ❌ | Not for CUSTOMER |

### 2.2 Customer Flow (High Level)

```
Login → Browse Businesses (GET /tenants) → Select Business
  → Business Detail (GET /tenants/:id, /hours, /holidays)
  → Catalog (GET /categories, /services with X-Tenant-ID)
  → Create Booking (POST /bookings with X-Tenant-ID + body)
  → My Bookings (GET /bookings with X-Tenant-ID per business, filter by user in UI)
  → Cancel / View
```

---

## 3. Base URL, Headers & Kong

### 3.1 Base URL

- **Via Kong (use this in UI):** `http://localhost:8000` or your deployed domain.
- **API prefix:** `/api/v1`

Example: `http://localhost:8000/api/v1/auth/login`

### 3.2 Headers (UI → API)

| Header | When | Value |
|--------|------|--------|
| **Authorization** | All protected routes | `Bearer <access_token>` |
| **Content-Type** | POST/PUT with body | `application/json` |
| **X-Tenant-ID** | Catalog & Booking for CUSTOMER | `<tenant_uuid>` of the business |

- Kong validates JWT and sets `X-User-ID`, `X-User-Role`, and `X-Tenant-ID` **only when `tenant_id` exists in the JWT**.
- For **CUSTOMER**, `tenant_id` is null, so Kong does **not** set `X-Tenant-ID`. The **UI must send `X-Tenant-ID`** when calling:
  - **Catalog:** `GET /api/v1/categories`, `GET /api/v1/services`, `GET /api/v1/services/:id`
  - **Booking:** `GET /api/v1/bookings`, `POST /api/v1/bookings`, `GET /api/v1/bookings/:id`, `PUT /api/v1/bookings/:id/cancel`, `PUT /api/v1/bookings/:id/complete`

### 3.3 Kong Routing (Summary)

| Path | Service | Auth |
|------|---------|------|
| `/api/v1/auth` | auth-service | Mixed (some public) |
| `/api/v1/tenants` | tenant-service | JWT |
| `/api/v1/categories`, `/api/v1/services` | catalog-service | JWT |
| `/api/v1/tenants/:id/catalog/*` | catalog-service | JWT |
| `/api/v1/bookings` | booking-service | JWT |

---

## 4. Auth API (Customer)

Base: `/api/v1/auth`.  
Auth service: some routes public, some require JWT.

### 4.1 Register (Customer)

**POST** `/api/v1/auth/register`  
**Auth:** None

**Request body:**

| Field | Type | Required | Rules |
|-------|------|----------|-------|
| `email` | string | Yes | Valid email |
| `password` | string | Yes | Min 8 |
| `first_name` | string | Yes | |
| `last_name` | string | Yes | |

```json
{
  "email": "customer@example.com",
  "password": "SecurePass123",
  "first_name": "Jane",
  "last_name": "Smith"
}
```

**Response 201:** `AuthResponse`: `access_token`, `refresh_token`, `expires_in`, `user` (`id`, `tenant_id`, `email`, `first_name`, `last_name`, `role`, `is_active`). For CUSTOMER, `user.tenant_id` is empty/null.

---

### 4.2 Login

**POST** `/api/v1/auth/login`  
**Auth:** None

**Request body:**

| Field | Type | Required |
|-------|------|----------|
| `email` | string | Yes |
| `password` | string | Yes |

```json
{
  "email": "customer@example.com",
  "password": "SecurePass123"
}
```

**Response 200:** `AuthResponse` with `user.role`, `user.tenant_id` (empty for CUSTOMER).

---

### 4.3 Refresh Token

**POST** `/api/v1/auth/refresh`  
**Auth:** None (body only)

**Request body:**

```json
{
  "refresh_token": "<refresh_token>"
}
```

---

### 4.4 Logout

**POST** `/api/v1/auth/logout`  
**Auth:** JWT

**Body:** None (or `{}`).

---

### 4.5 Get Me (Profile)

**GET** `/api/v1/auth/me`  
**Auth:** JWT

**Response 200:** User object (`id`, `tenant_id`, `email`, `first_name`, `last_name`, `role`, `is_active`).

---

### 4.6 Change Password

**POST** `/api/v1/auth/change-password`  
**Auth:** JWT

**Request body:**

| Field | Type | Required |
|-------|------|----------|
| `current_password` | string | Yes |
| `new_password` | string | Yes, min 8 |

```json
{
  "current_password": "OldPass123",
  "new_password": "NewSecure456"
}
```

---

## 5. Tenant API (Full)

Base: `/api/v1/tenants`.  
All under `/tenants` require JWT. Kong forwards `X-User-ID`, `X-User-Role`, `X-Tenant-ID` (if in JWT).

### 5.1 Create Tenant

**POST** `/api/v1/tenants`  
**Auth:** JWT  
**Roles:** ADMIN, SUPER_ADMIN (not CUSTOMER)

**Request body:**

| Field | Type | Required | Rules |
|-------|------|----------|-------|
| `name` | string | Yes | 1–255 |
| `type` | string | Yes | `CLINIC` \| `RESTAURANT` \| `SALON` \| `OTHER` |
| `owner_user_id` | string | For SUPER_ADMIN | UUID; for ADMIN often omitted (uses self) |
| `timezone` | string | Yes | e.g. `Asia/Kolkata` |

```json
{
  "name": "City Clinic",
  "type": "CLINIC",
  "timezone": "Asia/Kolkata"
}
```

**Response 201:** `TenantResponse` (`id`, `name`, `type`, `owner_user_id`, `status`, `timezone`, `created_at`, `updated_at`).

---

### 5.2 List Tenants

**GET** `/api/v1/tenants`  
**Auth:** JWT  
**Roles:** CUSTOMER, SUPER_ADMIN (CUSTOMER sees ACTIVE by default)

**Query:**

| Param | Type | Default | Description |
|-------|------|---------|-------------|
| `page` | int | 1 | |
| `page_size` | int | 20 | Max 100 |
| `status` | string | — | `ACTIVE`, `SUSPENDED` |

**Response 200:**

```json
{
  "tenants": [
    {
      "id": "uuid",
      "name": "City Clinic",
      "type": "CLINIC",
      "owner_user_id": "uuid",
      "status": "ACTIVE",
      "timezone": "Asia/Kolkata",
      "created_at": "...",
      "updated_at": "..."
    }
  ],
  "total": 156,
  "page": 1,
  "page_size": 20,
  "total_pages": 8
}
```

---

### 5.3 Get Tenant

**GET** `/api/v1/tenants/:id`  
**Auth:** JWT  
**Roles:** All (CUSTOMER uses for business detail)

**Response 200:** `TenantResponse`.  
**404:** `{"error":"not_found","message":"tenant not found"}`.

---

### 5.4 Update Tenant

**PUT** `/api/v1/tenants/:id`  
**Auth:** JWT  
**Roles:** ADMIN (for own tenant), SUPER_ADMIN

**Request body (all optional):**

| Field | Type | Rules |
|-------|------|-------|
| `name` | string | 1–255 |
| `type` | string | `CLINIC` \| `RESTAURANT` \| `SALON` \| `OTHER` |
| `status` | string | `ACTIVE` \| `SUSPENDED` |
| `timezone` | string | |

---

### 5.5 Delete Tenant

**DELETE** `/api/v1/tenants/:id`  
**Auth:** JWT  
**Roles:** ADMIN (owner), SUPER_ADMIN

---

### 5.6 Get Settings

**GET** `/api/v1/tenants/:id/settings`  
**Auth:** JWT

**Response 200:**

```json
{
  "tenant_id": "uuid",
  "max_daily_bookings": 100,
  "allow_walkins": true,
  "cancellation_window_minutes": 60,
  "queue_enabled": true,
  "auto_assign_staff": false
}
```

---

### 5.7 Update Settings

**PUT** `/api/v1/tenants/:id/settings`  
**Auth:** JWT  
**Roles:** ADMIN

**Request body (all optional):**

```json
{
  "max_daily_bookings": 100,
  "allow_walkins": true,
  "cancellation_window_minutes": 60,
  "queue_enabled": true,
  "auto_assign_staff": false
}
```

---

### 5.8 Get Working Hours

**GET** `/api/v1/tenants/:id/hours`  
**Auth:** JWT  
**Customer:** ✅ Use for “when is this business open?”

**Response 200:** Array of:

```json
{
  "id": "uuid",
  "tenant_id": "uuid",
  "day_of_week": 1,
  "open_time": "09:00",
  "close_time": "18:00",
  "is_closed": false
}
```

`day_of_week`: 0=Sunday … 6=Saturday; `is_closed: true` → `open_time`/`close_time` null.

---

### 5.9 Update Working Hours

**PUT** `/api/v1/tenants/:id/hours`  
**Auth:** JWT  
**Roles:** ADMIN/STAFF

**Request body:**

```json
{
  "hours": [
    { "day_of_week": 1, "open_time": "09:00", "close_time": "18:00", "is_closed": false },
    { "day_of_week": 0, "is_closed": true }
  ]
}
```

---

### 5.10 Get Holidays

**GET** `/api/v1/tenants/:id/holidays`  
**Auth:** JWT  
**Customer:** ✅ Use for “when is this business closed?”

**Response 200:** Array of `{ "id", "tenant_id", "holiday_date", "reason" }`.

---

### 5.11 Create / Delete Holiday

**POST** `/api/v1/tenants/:id/holidays`  
Body: `{ "holiday_date": "YYYY-MM-DD", "reason": "..." }`.

**DELETE** `/api/v1/tenants/:id/holidays/:holiday_id`  
**Roles:** ADMIN/STAFF

---

### 5.12 Staff (Create / List / Update / Delete)

**POST** `/api/v1/tenants/:id/staff`  
**GET** `/api/v1/tenants/:id/staff`  
**PUT** `/api/v1/tenants/:id/staff/:staff_id`  
**DELETE** `/api/v1/tenants/:id/staff/:staff_id`  

**Roles:** ADMIN (Create/Get); Update/Delete often ADMIN-only.  
**Customer:** ❌

**Create staff body (one of):**

- Existing user: `{ "user_id": "uuid", "designation": "ADMIN"|"STAFF" }`
- New user: `{ "email", "password", "first_name", "last_name", "designation": "ADMIN"|"STAFF" }`

---

## 6. Catalog API (Full)

Base: `/api/v1/categories` and `/api/v1/services`.  
Legacy: `/api/v1/tenants/:tenant_id/catalog/categories`, `/api/v1/tenants/:tenant_id/catalog/services`.

- **All catalog routes** require **JWT** and **X-Tenant-ID** (Catalog middleware reads `X-Tenant-ID`).
- **CUSTOMER:** JWT has no `tenant_id` → **UI must send `X-Tenant-ID: <business_id>`** when viewing that business’s catalog.
- **Customer use:** read-only: List categories, List services, Get service (to choose `service_id` and `booking_type` for booking).

### 6.1 Categories

**POST** `/api/v1/categories`  
**Auth:** JWT + `X-Tenant-ID`  
**Roles:** ADMIN/STAFF (Customer: ❌)

**Request body:**

| Field | Type | Required | Rules |
|-------|------|----------|-------|
| `name` | string | Yes | 1–100 |
| `is_active` | bool | No | default true |

---

**GET** `/api/v1/categories`  
**Auth:** JWT + `X-Tenant-ID`  
**Customer:** ✅ (with `X-Tenant-ID` = selected business)

**Query:** `is_active` (optional bool).

**Response 200:** Array of:

```json
{
  "id": "uuid",
  "tenant_id": "uuid",
  "name": "Consultations",
  "is_active": true,
  "created_at": "..."
}
```

---

**PUT** `/api/v1/categories/:id`  
**DELETE** `/api/v1/categories/:id`  
**Auth:** JWT + `X-Tenant-ID`  
**Roles:** ADMIN/STAFF. **Customer:** ❌

**Update body (optional):** `{ "name": "...", "is_active": true }`

---

### 6.2 Services

**POST** `/api/v1/services`  
**Auth:** JWT + `X-Tenant-ID`  
**Roles:** ADMIN/STAFF

**Request body:**

| Field | Type | Required | Rules |
|-------|------|----------|-------|
| `category_id` | string | Yes | UUID |
| `name` | string | Yes | 1–150 |
| `description` | string | No | |
| `booking_type` | string | Yes | `TIME` \| `TOKEN` \| `SEAT` |
| `duration_minutes` | int | For TIME | > 0 |
| `capacity` | int | For TOKEN/SEAT | |
| `price` | float | Yes | ≥ 0 |
| `is_active` | bool | No | default true |

```json
{
  "category_id": "uuid",
  "name": "General Consultation",
  "booking_type": "TIME",
  "duration_minutes": 30,
  "price": 50.0
}
```

---

**GET** `/api/v1/services`  
**Auth:** JWT + `X-Tenant-ID`  
**Customer:** ✅ (with `X-Tenant-ID`)

**Query:** `category_id` (optional UUID), `is_active` (optional bool).

**Response 200:** Array of `ServiceResponse`:

```json
{
  "id": "uuid",
  "tenant_id": "uuid",
  "category_id": "uuid",
  "name": "General Consultation",
  "description": "...",
  "booking_type": "TIME",
  "duration_minutes": 30,
  "capacity": null,
  "price": 50.0,
  "is_active": true,
  "created_at": "..."
}
```

---

**GET** `/api/v1/services/:id`  
**Auth:** JWT + `X-Tenant-ID`  
**Customer:** ✅ (with `X-Tenant-ID`)

**Response 200:** One `ServiceResponse`.

---

**PUT** `/api/v1/services/:id`  
**DELETE** `/api/v1/services/:id`  
**Auth:** JWT + `X-Tenant-ID`  
**Roles:** ADMIN/STAFF. **Customer:** ❌

**Update body (all optional):** `category_id`, `name`, `description`, `booking_type`, `duration_minutes`, `capacity`, `price`, `is_active`.

---

### 6.3 Legacy Catalog Paths

Same shapes; `X-Tenant-ID` can also be implied from path for some clients, but header is still required by Catalog middleware:

- `GET/POST/PUT/DELETE` `/api/v1/tenants/:tenant_id/catalog/categories` and `.../categories/:id`
- `GET/POST/PUT/DELETE` `/api/v1/tenants/:tenant_id/catalog/services` and `.../services/:id`

---

## 7. Booking API (Full)

Base: `/api/v1/bookings`.  
All booking routes require **JWT** and **X-Tenant-ID** and **X-User-ID** (Kong sets `X-User-ID` from JWT; for CUSTOMER, Kong does not set `X-Tenant-ID` → **UI must send `X-Tenant-ID`** = business being booked).

**Response envelope:**

- Success: `{ "success": true, "data": { ... }, "error": null }`
- Error: `{ "success": false, "data": null, "error": "message" }`

---

### 7.1 Create Booking

**POST** `/api/v1/bookings`  
**Headers:** `Authorization: Bearer <jwt>`, `Content-Type: application/json`, **`X-Tenant-ID: <tenant_uuid>`** (required for CUSTOMER)

**Request body:**

| Field | Type | Required | Rules |
|-------|------|----------|-------|
| `service_id` | string | Yes | UUID (from Catalog) |
| `booking_type` | string | Yes | `TIME` \| `TOKEN` \| `SEAT` |
| `booking_date` | string | For TIME | `YYYY-MM-DD` |
| `start_time` | string | For TIME | `HH:MM` or `HH:MM:SS` |
| `end_time` | string | No | `HH:MM` or `HH:MM:SS` |
| `quantity` | int | No | default 1, min 1 |

**TIME example:**

```json
{
  "service_id": "660e8400-e29b-41d4-a716-446655440001",
  "booking_type": "TIME",
  "booking_date": "2025-01-25",
  "start_time": "10:00",
  "end_time": "10:30",
  "quantity": 1
}
```

**TOKEN example:**

```json
{
  "service_id": "770e8400-e29b-41d4-a716-446655440002",
  "booking_type": "TOKEN",
  "quantity": 2
}
```

**SEAT example:**

```json
{
  "service_id": "880e8400-e29b-41d4-a716-446655440003",
  "booking_type": "SEAT",
  "booking_date": "2025-01-26",
  "quantity": 1
}
```

**Response 201:**

```json
{
  "success": true,
  "data": {
    "id": "uuid",
    "tenant_id": "uuid",
    "user_id": "uuid",
    "service_id": "uuid",
    "booking_type": "TIME",
    "booking_date": "2025-01-25",
    "start_time": "10:00",
    "end_time": "10:30",
    "quantity": 1,
    "status": "CREATED",
    "created_at": "...",
    "updated_at": "..."
  },
  "error": null
}
```

**Typical 400:** `service_id is required`, `booking_type must be TIME, TOKEN, or SEAT`, `booking_date is required for TIME bookings`, `start_time is required for TIME bookings`.  
**401:** `Missing X-Tenant-ID` or `Missing X-User-ID` (or invalid JWT).

---

### 7.2 List Bookings

**GET** `/api/v1/bookings`  
**Headers:** `Authorization: Bearer <jwt>`, **`X-Tenant-ID: <tenant_uuid>`** (required for CUSTOMER)

**Query:**

| Param | Type | Default | Description |
|-------|------|---------|-------------|
| `limit` | int | 50 | 1–100 |
| `offset` | int | 0 | Pagination |

**Response 200:**

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": "uuid",
        "tenant_id": "uuid",
        "user_id": "uuid",
        "service_id": "uuid",
        "booking_type": "TIME",
        "booking_date": "2025-01-25",
        "start_time": "10:00",
        "end_time": "10:30",
        "quantity": 1,
        "status": "CREATED",
        "created_at": "...",
        "updated_at": "..."
      }
    ],
    "total": 42
  },
  "error": null
}
```

- List is **tenant-scoped** (all bookings for that `X-Tenant-ID`).
- For CUSTOMER “My Bookings” for **one** business: call with that business’s `X-Tenant-ID` and **filter `items` by `user_id === current user`** in the UI.
- For “My Bookings” across **many** businesses: call `GET /bookings` once per business with each `X-Tenant-ID`, then merge and filter by `user_id` in the UI (backend does not yet support cross-tenant “my bookings”).

---

### 7.3 Get Booking by ID

**GET** `/api/v1/bookings/:id`  
**Headers:** `Authorization: Bearer <jwt>`, **`X-Tenant-ID: <tenant_uuid>`**

**Response 200:** Single booking in `data`.  
**404:** `booking not found`. **400:** `Invalid id`.

---

### 7.4 Cancel Booking

**PUT** `/api/v1/bookings/:id/cancel`  
**Headers:** `Authorization: Bearer <jwt>`, **`X-Tenant-ID: <tenant_uuid>`**  
**Body:** none or `{}`

**Response 200:** `{ "success": true, "data": { "message": "booking cancelled" }, "error": null }`

**400:** `can only cancel bookings with status CREATED or CONFIRMED`.  
**404:** `booking not found`.

---

### 7.5 Complete Booking

**PUT** `/api/v1/bookings/:id/complete`  
**Headers:** `Authorization: Bearer <jwt>`, **`X-Tenant-ID: <tenant_uuid>`**  
**Body:** none or `{}`

**Response 200:** `{ "success": true, "data": { "message": "booking completed" }, "error": null }`

**400:** `can only complete bookings with status CREATED or CONFIRMED`.  
**404:** `booking not found`.

---

### 7.6 Booking Status Lifecycle

```
CREATED → CONFIRMED → COMPLETED
            ↓
         CANCELLED
```

- **CREATED** after `POST /bookings`.
- **Cancel / Complete** only from **CREATED** or **CONFIRMED**.

---

## 8. UI Connection & Flows

### 8.1 Config (Flutter / Web)

- **Base URL:** `http://localhost:8000` (or env).
- **API prefix:** `/api/v1`
- **Store:** `access_token`, `refresh_token`, `user` (includes `id`, `role`, `tenant_id`).

After login/register, save tokens and user; use `Authorization: Bearer <access_token>` on every protected request.

---

### 8.2 When to Send `X-Tenant-ID` (Customer)

- **Catalog (categories, services):** always, with the **business (tenant) the customer is viewing**.
- **Booking (create, list, get, cancel, complete):** always, with the **business (tenant) the customer is booking at or viewing bookings for**.

`X-Tenant-ID` = `tenants[].id` from `GET /tenants` or `GET /tenants/:id`.

---

### 8.3 Customer UI Flows

**A) Browse & business detail**

1. `GET /api/v1/tenants?page=1&page_size=20&status=ACTIVE`
2. On select: `GET /api/v1/tenants/:id`, `GET /api/v1/tenants/:id/hours`, `GET /api/v1/tenants/:id/holidays`

**B) Catalog (choose service)**

1. Set `tenantId = selected business id`
2. `GET /api/v1/categories` with `X-Tenant-ID: tenantId`
3. `GET /api/v1/services` (optional `?category_id=`) with `X-Tenant-ID: tenantId`
4. Optionally `GET /api/v1/services/:id` with `X-Tenant-ID: tenantId`  
Use `service.id` → `service_id`, `service.booking_type` → `booking_type`, and for TIME `duration_minutes` to build the create form.

**C) Create booking**

1. Build body from form: `service_id`, `booking_type`, and for TIME: `booking_date`, `start_time`, (optional) `end_time`, `quantity`.
2. `POST /api/v1/bookings` with:
   - `Authorization: Bearer <access_token>`
   - `Content-Type: application/json`
   - **`X-Tenant-ID: tenantId`**
   - Body as in [7.1](#71-create-booking)

**D) My Bookings (per business)**

1. `GET /api/v1/bookings?limit=20&offset=0` with **`X-Tenant-ID: tenantId`**
2. In UI: filter `data.items` where `user_id === user.id` to show only “my” bookings for that business.

**E) Cancel / Complete**

1. `PUT /api/v1/bookings/:id/cancel` or `.../complete` with **`X-Tenant-ID: tenantId`** (same as the booking’s `tenant_id`).

---

### 8.4 Example Fetch (Create Booking, Customer)

```js
const tenantId = "d290f1ee-6c54-4b01-90e6-d701748f0851"; // from GET /tenants

const res = await fetch("http://localhost:8000/api/v1/bookings", {
  method: "POST",
  headers: {
    "Authorization": `Bearer ${accessToken}`,
    "Content-Type": "application/json",
    "X-Tenant-ID": tenantId,
  },
  body: JSON.stringify({
    service_id: "660e8400-e29b-41d4-a716-446655440001",
    booking_type: "TIME",
    booking_date: "2025-01-25",
    start_time: "10:00",
    end_time: "10:30",
    quantity: 1,
  }),
});
const json = await res.json();
// json.success, json.data, json.error
```

---

### 8.5 Example Fetch (Catalog for Customer)

```js
const tenantId = "d290f1ee-6c54-4b01-90e6-d701748f0851";

const res = await fetch("http://localhost:8000/api/v1/services?is_active=true", {
  headers: {
    "Authorization": `Bearer ${accessToken}`,
    "X-Tenant-ID": tenantId,
  },
});
const json = await res.json();
// json.data or json success/data/error format
```

---

## 9. Quick Reference

### Customer: Auth

| Method | Path | Auth | Body (key fields) |
|--------|------|------|-------------------|
| POST | `/api/v1/auth/register` | No | `email`, `password`, `first_name`, `last_name` |
| POST | `/api/v1/auth/login` | No | `email`, `password` |
| POST | `/api/v1/auth/refresh` | No | `refresh_token` |
| POST | `/api/v1/auth/logout` | JWT | — |
| GET | `/api/v1/auth/me` | JWT | — |
| POST | `/api/v1/auth/change-password` | JWT | `current_password`, `new_password` |

---

### Customer: Tenant (read-only)

| Method | Path | Auth | Headers | Body |
|--------|------|------|---------|------|
| GET | `/api/v1/tenants` | JWT | — | — |
| GET | `/api/v1/tenants/:id` | JWT | — | — |
| GET | `/api/v1/tenants/:id/hours` | JWT | — | — |
| GET | `/api/v1/tenants/:id/holidays` | JWT | — | — |

---

### Customer: Catalog (read-only, requires `X-Tenant-ID`)

| Method | Path | Auth | Headers | Body |
|--------|------|------|---------|------|
| GET | `/api/v1/categories` | JWT | **X-Tenant-ID** | — |
| GET | `/api/v1/services` | JWT | **X-Tenant-ID** | — |
| GET | `/api/v1/services/:id` | JWT | **X-Tenant-ID** | — |

---

### Customer: Booking (all require `X-Tenant-ID`)

| Method | Path | Auth | Headers | Body (key) |
|--------|------|------|---------|------------|
| POST | `/api/v1/bookings` | JWT | **X-Tenant-ID** | `service_id`, `booking_type`, (TIME: `booking_date`, `start_time`), `end_time?`, `quantity?` |
| GET | `/api/v1/bookings` | JWT | **X-Tenant-ID** | — |
| GET | `/api/v1/bookings/:id` | JWT | **X-Tenant-ID** | — |
| PUT | `/api/v1/bookings/:id/cancel` | JWT | **X-Tenant-ID** | — |
| PUT | `/api/v1/bookings/:id/complete` | JWT | **X-Tenant-ID** | — |

---

**Last updated:** January 2026
