# Offerings API Documentation

Complete API documentation for Offerings (catalog/offerings) with full JSON examples and UI concepts for frontend integration.

---

## Overview

Offerings API manages bookable items (services, products, seats) in the catalog. Each offering belongs to a category and supports **TIME** (appointment slots), **TOKEN** (queue number), or **SEAT** (reservation) booking types.

**Base Path:** `/api/v1/tenants/:id/catalog/offerings`

**Flutter path helpers:**
```dart
static String offerings(String tenantId) => '${catalogBase(tenantId)}/offerings';
static String offering(String tenantId, String offeringId) =>
    '${catalogBase(tenantId)}/offerings/$offeringId';
static String offeringDetail(String tenantId, String offeringId) =>
    '${catalogBase(tenantId)}/offerings/$offeringId/detail';
```

**Roles:**
- **ADMIN, SUPER_ADMIN**: Full CRUD (Create, Read, Update, Delete)
- **STAFF, CUSTOMER**: Read-only (List, Get, Get Detail)

---

## Base URL & Authentication

**Base URL:** `http://localhost:8000` (via Kong Gateway) or `http://localhost:8083` (direct)

**Authentication:** All endpoints require JWT token:
```
Authorization: Bearer <token>
```

**Headers (set by Kong Gateway):**
- `X-Tenant-ID`: Tenant UUID from JWT
- `X-User-ID`: User UUID from JWT
- `X-User-Role`: User role (SUPER_ADMIN, ADMIN, STAFF, CUSTOMER)

---

## API Endpoints

### 1. Create Offering
**ADMIN, SUPER_ADMIN**

**Endpoint:**
```http
POST /api/v1/tenants/:id/catalog/offerings
```

**Request Headers:**
```json
{
  "Authorization": "Bearer <token>",
  "Content-Type": "application/json"
}
```

**Request Body:**
```json
{
  "category_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "name": "Haircut",
  "description": "Standard haircut with wash",
  "booking_type": "TIME",
  "duration_minutes": 30,
  "capacity": 1,
  "requires_resource": false,
  "metadata": {},
  "is_active": true
}
```

**Field Descriptions:**

| Field | Type | Required | Description | Example / Allowed |
|-------|------|----------|-------------|-------------------|
| `category_id` | string (UUID) | Yes | Category this offering belongs to | Valid category UUID |
| `name` | string | Yes | Offering name (1–255 chars) | "Haircut", "Consultation" |
| `description` | string | No | Description text | "Standard haircut with wash" |
| `booking_type` | string | Yes | One of: `TIME`, `TOKEN`, `SEAT` | "TIME", "TOKEN", "SEAT" |
| `duration_minutes` | integer | No | Slot/booking duration (min 1) | 15, 30, 60 |
| `capacity` | integer | No | Max capacity per slot (min 1) | 1, 4, 10 |
| `requires_resource` | boolean | No | Whether it needs a resource (default: false) | true, false |
| `metadata` | object | No | Custom key-value data | `{"notes": "..."}` |
| `is_active` | boolean | No | Active status (default: true) | true, false |

**Success Response (201 Created):**
```json
{
  "id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "category_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "name": "Haircut",
  "description": "Standard haircut with wash",
  "booking_type": "TIME",
  "duration_minutes": 30,
  "capacity": 1,
  "requires_resource": false,
  "metadata": {},
  "is_active": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

**Error Responses:**

**400 Bad Request - Validation:**
```json
{
  "error": "validation_error",
  "message": "Key: 'CreateOfferingRequest.Name' Error:Field validation for 'Name' failed on the 'required' tag"
}
```

**400 Bad Request - Category not found:**
```json
{
  "error": "creation_failed",
  "message": "category not found"
}
```

---

### 2. List Offerings
**ALL ROLES** (ADMIN, SUPER_ADMIN, STAFF, CUSTOMER)

**Endpoint:**
```http
GET /api/v1/tenants/:id/catalog/offerings
```

**Query Parameters:**

| Parameter | Type | Required | Description | Example |
|-----------|------|----------|-------------|---------|
| `page` | integer | No | Page number (default: 1) | 1, 2, 3 |
| `page_size` | integer | No | Items per page (default: 20, max: 100) | 20, 50, 100 |
| `category_id` | string (UUID) | No | Filter by category | Category UUID |
| `is_active` | boolean | No | Filter by active status | true, false |

**Request Example:**
```http
GET /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/offerings?page=1&page_size=20&category_id=a1b2c3d4-e5f6-7890-abcd-ef1234567890&is_active=true
Authorization: Bearer <token>
```

**Success Response (200 OK):**
```json
{
  "offerings": [
    {
      "id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
      "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
      "category_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
      "name": "Haircut",
      "description": "Standard haircut with wash",
      "booking_type": "TIME",
      "duration_minutes": 30,
      "capacity": 1,
      "requires_resource": false,
      "metadata": {},
      "is_active": true,
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    },
    {
      "id": "e2d3c4b5-a6f7-8901-2345-67890abcdef1",
      "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
      "category_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
      "name": "Hair Coloring",
      "description": "Full hair coloring service",
      "booking_type": "TIME",
      "duration_minutes": 90,
      "capacity": 1,
      "requires_resource": true,
      "metadata": {},
      "is_active": true,
      "created_at": "2024-01-15T11:00:00Z",
      "updated_at": "2024-01-15T11:00:00Z"
    }
  ],
  "total": 2,
  "page": 1,
  "page_size": 20,
  "total_pages": 1
}
```

**Response Fields:**

| Field | Type | Description |
|-------|------|-------------|
| `offerings` | array | Array of offering objects |
| `total` | integer | Total count of offerings |
| `page` | integer | Current page |
| `page_size` | integer | Items per page |
| `total_pages` | integer | Total number of pages |

---

### 3. Get Offering
**ALL ROLES** (ADMIN, SUPER_ADMIN, STAFF, CUSTOMER)

**Endpoint:**
```http
GET /api/v1/tenants/:id/catalog/offerings/:offering_id
```

**Request Example:**
```http
GET /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/offerings/f1e2d3c4-b5a6-7890-1234-567890abcdef
Authorization: Bearer <token>
```

**Success Response (200 OK):**
```json
{
  "id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "category_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "name": "Haircut",
  "description": "Standard haircut with wash",
  "booking_type": "TIME",
  "duration_minutes": 30,
  "capacity": 1,
  "requires_resource": false,
  "metadata": {},
  "is_active": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

**Error Response (404 Not Found):**
```json
{
  "error": "not_found",
  "message": "offering not found"
}
```

---

### 4. Get Offering Detail
**ALL ROLES** (ADMIN, SUPER_ADMIN, STAFF, CUSTOMER)

Returns the offering plus **category**, **resources**, **variants**, **pricing_rules**, and **availability_rules**.

**Endpoint:**
```http
GET /api/v1/tenants/:id/catalog/offerings/:offering_id/detail
```

**Request Example:**
```http
GET /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/offerings/f1e2d3c4-b5a6-7890-1234-567890abcdef/detail
Authorization: Bearer <token>
```

**Success Response (200 OK):**
```json
{
  "id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "category_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "name": "Haircut",
  "description": "Standard haircut with wash",
  "booking_type": "TIME",
  "duration_minutes": 30,
  "capacity": 1,
  "requires_resource": false,
  "metadata": {},
  "is_active": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z",
  "category": {
    "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Hair Services",
    "code": "HAIR",
    "icon": "scissors",
    "color": "#FF5733",
    "sort_order": 1,
    "is_active": true,
    "created_at": "2024-01-15T10:00:00Z",
    "updated_at": "2024-01-15T10:00:00Z"
  },
  "resources": [
    {
      "id": "r1r2r3r4-r5r6-7890-abcd-ef1234567890",
      "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
      "resource_type": "PERSON",
      "name": "Stylist John",
      "metadata": {},
      "is_active": true,
      "created_at": "2024-01-15T09:00:00Z",
      "updated_at": "2024-01-15T09:00:00Z"
    }
  ],
  "variants": [
    {
      "id": "v1v2v3v4-v5v6-7890-abcd-ef1234567890",
      "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
      "name": "Senior Stylist",
      "metadata": {},
      "created_at": "2024-01-15T10:35:00Z",
      "updated_at": "2024-01-15T10:35:00Z"
    }
  ],
  "pricing_rules": [
    {
      "id": "p1p2p3p4-p5p6-7890-abcd-ef1234567890",
      "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
      "variant_id": "v1v2v3v4-v5v6-7890-abcd-ef1234567890",
      "resource_id": null,
      "price": "25.00",
      "currency": "USD",
      "rule_type": "FLAT",
      "created_at": "2024-01-15T10:40:00Z",
      "updated_at": "2024-01-15T10:40:00Z"
    }
  ],
  "availability_rules": [
    {
      "id": "a1a2a3a4-a5a6-7890-abcd-ef1234567890",
      "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
      "day_of_week": 1,
      "start_time": "09:00:00",
      "end_time": "17:00:00",
      "max_bookings": 8,
      "slot_size_minutes": 30,
      "created_at": "2024-01-15T10:45:00Z",
      "updated_at": "2024-01-15T10:45:00Z"
    }
  ]
}
```

**Detail-specific fields:**

| Field | Type | Description |
|-------|------|-------------|
| `category` | object | Category (CategoryResponse) |
| `resources` | array | Assigned resources (ResourceResponse) |
| `variants` | array | Variants (VariantResponse) |
| `pricing_rules` | array | PricingRuleResponse |
| `availability_rules` | array | AvailabilityRuleResponse |

**Error Response (404 Not Found):**
```json
{
  "error": "not_found",
  "message": "offering not found"
}
```

---

### 5. Update Offering
**ADMIN, SUPER_ADMIN**

**Endpoint:**
```http
PUT /api/v1/tenants/:id/catalog/offerings/:offering_id
```

**Request Headers:**
```json
{
  "Authorization": "Bearer <token>",
  "Content-Type": "application/json"
}
```

**Request Body (all fields optional):**
```json
{
  "category_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "name": "Premium Haircut",
  "description": "Premium haircut with wash and styling",
  "booking_type": "TIME",
  "duration_minutes": 45,
  "capacity": 1,
  "requires_resource": true,
  "metadata": { "premium": true },
  "is_active": true
}
```

**Success Response (200 OK):**
```json
{
  "id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "category_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "name": "Premium Haircut",
  "description": "Premium haircut with wash and styling",
  "booking_type": "TIME",
  "duration_minutes": 45,
  "capacity": 1,
  "requires_resource": true,
  "metadata": { "premium": true },
  "is_active": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T12:00:00Z"
}
```

**Error Responses:**

**400 - Validation / category not found / update_failed:**
```json
{
  "error": "update_failed",
  "message": "category not found"
}
```

**404 Not Found:**
```json
{
  "error": "update_failed",
  "message": "offering not found"
}
```

---

### 6. Delete Offering
**ADMIN, SUPER_ADMIN**

**Endpoint:**
```http
DELETE /api/v1/tenants/:id/catalog/offerings/:offering_id
```

**Request Example:**
```http
DELETE /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/offerings/f1e2d3c4-b5a6-7890-1234-567890abcdef
Authorization: Bearer <token>
```

**Success Response (200 OK):**
```json
{
  "message": "offering deleted successfully"
}
```

**Error Response (404 Not Found):**
```json
{
  "error": "delete_failed",
  "message": "offering not found"
}
```

---

## Complete JSON Examples

### Create – TIME booking (e.g. salon)
```json
POST /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/offerings

{
  "category_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "name": "Haircut",
  "description": "Standard haircut",
  "booking_type": "TIME",
  "duration_minutes": 30,
  "capacity": 1,
  "requires_resource": false,
  "is_active": true
}
```

### Create – TOKEN booking (e.g. queue)
```json
POST /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/offerings

{
  "category_id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
  "name": "General Consultation",
  "description": "Walk-in consultation",
  "booking_type": "TOKEN",
  "capacity": 1,
  "requires_resource": false,
  "is_active": true
}
```

### Create – SEAT booking (e.g. transport)
```json
POST /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/offerings

{
  "category_id": "c3d4e5f6-a7b8-9012-cdef-123456789012",
  "name": "Bus Seat - Route A",
  "description": "One seat on Route A",
  "booking_type": "SEAT",
  "capacity": 40,
  "requires_resource": true,
  "is_active": true
}
```

### List with filters
```http
GET /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/offerings?page=1&page_size=10&category_id=a1b2c3d4-e5f6-7890-abcd-ef1234567890&is_active=true
```

### Get detail (full JSON shape)
```http
GET /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/offerings/f1e2d3c4-b5a6-7890-1234-567890abcdef/detail
```

---

## UI Concepts & Design

### 1. Offering List View

**Layout:**
```
┌─────────────────────────────────────────────────────────────────────┐
│  Offerings                                          [+ New] [Filter]│
├─────────────────────────────────────────────────────────────────────┤
│  Category: [All ▼]   Type: [All ▼]   Active: [All ▼]   [Search]     │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│  ┌──────────────────────┐  ┌──────────────────────┐                 │
│  │ HAIRCUT              │  │ HAIR COLORING        │                 │
│  │ TIME • 30 min        │  │ TIME • 90 min        │                 │
│  │ Hair Services        │  │ Hair Services        │                 │
│  │ [View] [Edit] [Del]  │  │ [View] [Edit] [Del]  │                 │
│  └──────────────────────┘  └──────────────────────┘                 │
│                                                                      │
│  ┌──────────────────────┐  ┌──────────────────────┐                 │
│  │ CONSULTATION         │  │ BUS SEAT ROUTE A     │                 │
│  │ TOKEN                │  │ SEAT • Cap: 40       │                 │
│  │ General              │  │ Transport            │                 │
│  │ [View] [Edit] [Del]  │  │ [View] [Edit] [Del]  │                 │
│  └──────────────────────┘  └──────────────────────┘                 │
│                                                                      │
│  Page 1 of 2   [< Prev]  [Next >]                                   │
└─────────────────────────────────────────────────────────────────────┘
```

**Features:**
- Filter by `category_id`, `is_active`; optional search on name
- Badge for `booking_type` (TIME / TOKEN / SEAT)
- For TIME: show `duration_minutes`; for SEAT: show `capacity`
- Quick actions: View (detail), Edit, Delete (ADMIN only)
- Pagination from `page`, `page_size`, `total`, `total_pages`

---

### 2. Create / Edit Offering Form

**Layout:**
```
┌─────────────────────────────────────────────────────────────────────┐
│  Create Offering                                        [Cancel]    │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│  Category *                                                          │
│  ┌──────────────────────────────────────────────────────────────┐   │
│  │ Hair Services                                          [▼]   │   │
│  └──────────────────────────────────────────────────────────────┘   │
│                                                                      │
│  Name *                                                              │
│  ┌──────────────────────────────────────────────────────────────┐   │
│  │ Haircut                                                       │   │
│  └──────────────────────────────────────────────────────────────┘   │
│                                                                      │
│  Description                                                         │
│  ┌──────────────────────────────────────────────────────────────┐   │
│  │ Standard haircut with wash                                    │   │
│  └──────────────────────────────────────────────────────────────┘   │
│                                                                      │
│  Booking Type *                                                      │
│  ┌──────────────────────────────────────────────────────────────┐   │
│  │ [TIME ▼]  TIME | TOKEN | SEAT                                 │   │
│  └──────────────────────────────────────────────────────────────┘   │
│  TIME=slots, TOKEN=queue, SEAT=reservation                           │
│                                                                      │
│  Duration (min)          Capacity          Requires resource         │
│  ┌──────────────┐       ┌──────────────┐   ☐ Yes                    │
│  │ 30           │       │ 1            │                            │
│  └──────────────┘       └──────────────┘                            │
│  (TIME/SEAT)            (SEAT or group)                              │
│                                                                      │
│  ☑ Active                                                           │
│                                                                      │
│                        [Cancel]  [Create Offering]                   │
└─────────────────────────────────────────────────────────────────────┘
```

**Form rules:**
- **Category**: required; load from `GET /categories`, store `category_id`.
- **Name**: required, 1–255 chars.
- **Description**: optional.
- **Booking type**: required; one of TIME, TOKEN, SEAT. Show/hide duration, capacity, requires_resource by type.
- **Duration**: optional, min 1; relevant for TIME.
- **Capacity**: optional, min 1; relevant for SEAT or group.
- **Requires resource**: optional, default false.
- **Is active**: optional, default true.

---

### 3. Offering Card (List / Grid)

**Design:**
```
┌─────────────────────────────┐
│  [TIME]  Haircut            │
│          Hair Services      │
│  ─────────────────────────  │
│  30 min • Cap: 1            │
│  Resource: No               │
│  ✓ Active                   │
│                             │
│  [View Detail] [Edit] [Del] │
└─────────────────────────────┘
```

**Elements:**
- `booking_type` badge (TIME / TOKEN / SEAT) with color.
- Name (primary), category name (secondary).
- TIME: `duration_minutes`; SEAT: `capacity`; TOKEN: hide or “Queue”.
- `requires_resource`: “Resource: Yes/No”.
- Active/Inactive.
- Actions: View Detail (`/detail`), Edit, Delete (ADMIN).

---

### 4. Offering Detail View (from `/detail`)

**Layout:**
```
┌─────────────────────────────────────────────────────────────────────┐
│  Haircut                                              [Edit] [Del]  │
│  TIME • 30 min • Hair Services                                       │
├─────────────────────────────────────────────────────────────────────┤
│  Description                                                         │
│  Standard haircut with wash                                          │
│                                                                      │
│  ┌─ Category ──────────────────────────────────────────────────┐   │
│  │ Hair Services  #FF5733  scissors                             │   │
│  └──────────────────────────────────────────────────────────────┘   │
│                                                                      │
│  ┌─ Resources (1) ─────────────────────────────────────────────┐   │
│  │ PERSON • Stylist John                          [Active]      │   │
│  └──────────────────────────────────────────────────────────────┘   │
│                                                                      │
│  ┌─ Variants (1) ──────────────────────────────────────────────┐   │
│  │ Senior Stylist                                               │   │
│  └──────────────────────────────────────────────────────────────┘   │
│                                                                      │
│  ┌─ Pricing (1) ───────────────────────────────────────────────┐   │
│  │ FLAT  $25.00 USD  (Variant: Senior Stylist)                  │   │
│  └──────────────────────────────────────────────────────────────┘   │
│                                                                      │
│  ┌─ Availability (1) ──────────────────────────────────────────┐   │
│  │ Mon  09:00–17:00  Slot: 30 min  Max: 8                       │   │
│  └──────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────┘
```

**Sections from `/detail` JSON:**
- **Category**: `category` (name, color, icon).
- **Resources**: `resources` (type, name, is_active).
- **Variants**: `variants` (name).
- **Pricing**: `pricing_rules` (price, currency, rule_type, variant_id, resource_id).
- **Availability**: `availability_rules` (day_of_week, start_time, end_time, slot_size_minutes, max_bookings).

---

### 5. Offering Picker / Dropdown (for booking flow)

**Layout:**
```
┌──────────────────────────────────┐
│ Select service / offering  [▼]   │
├──────────────────────────────────┤
│  ✂️ Haircut         TIME  30m    │
│  🎨 Hair Coloring   TIME  90m    │
│  📋 Consultation    TOKEN        │
│  🚌 Bus Seat A      SEAT  40     │
└──────────────────────────────────┘
```

**Data from:** `GET /offerings` (optionally filtered by `category_id`). Show name, `booking_type`, and for TIME `duration_minutes`, for SEAT `capacity`.

---

## Booking Types Quick Reference

| Type  | Use case        | Typical fields used      |
|-------|------------------|--------------------------|
| TIME  | Appointments     | duration_minutes         |
| TOKEN | Queue / tickets  | capacity (optional)      |
| SEAT  | Reservations     | capacity, requires_resource |

---

## Error Handling

| Status | Error Code       | Description        | Action                    |
|--------|------------------|--------------------|---------------------------|
| 400    | validation_error | Invalid body/query | Check fields and types    |
| 400    | creation_failed  | e.g. category not found | Use valid category_id |
| 400    | update_failed    | Invalid update     | Check category_id, body   |
| 404    | not_found        | Offering not found | Valid offering_id         |
| 404    | delete_failed    | Offering not found | Valid offering_id         |
| 500    | list_failed      | Server error       | Retry; check logs         |

---

## Role Summary

| Role        | List | Get | Get Detail | Create | Update | Delete |
|-------------|------|-----|------------|--------|--------|--------|
| ADMIN       | ✓    | ✓   | ✓          | ✓      | ✓      | ✓      |
| SUPER_ADMIN | ✓    | ✓   | ✓          | ✓      | ✓      | ✓      |
| STAFF       | ✓    | ✓   | ✓          | —      | —      | —      |
| CUSTOMER    | ✓    | ✓   | ✓          | —      | —      | —      |

---

## Flutter Path Usage

```dart
// List
final url = ApiPaths.offerings(tenantId);
// GET .../tenants/{id}/catalog/offerings?page=1&page_size=20&category_id=...

// Get one
final url = ApiPaths.offering(tenantId, offeringId);
// GET .../tenants/{id}/catalog/offerings/{offeringId}

// Get detail (category, resources, variants, pricing, availability)
final url = ApiPaths.offeringDetail(tenantId, offeringId);
// GET .../tenants/{id}/catalog/offerings/{offeringId}/detail
```

---

**Last updated:** 2024-01
