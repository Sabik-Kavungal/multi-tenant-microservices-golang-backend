# Resources API Documentation

API documentation for Resources and **Offering–Resource assignment** with JSON examples and UI notes for the frontend.

---

## Overview

Resources are bookable entities: **PERSON** (doctor, stylist, driver), **VEHICLE** (car, bus), **ROOM**. They can be **assigned to offerings** so that offerings with `requires_resource: true` use them for scheduling.

**Base paths**

- Resources: `/api/v1/tenants/:id/catalog/resources`
- Offering–Resource: `/api/v1/tenants/:id/catalog/offerings/:offering_id/resources`

**Flutter path helpers**

```dart
// Resources CRUD
static String resources(String tenantId) => '${catalogBase(tenantId)}/resources';
static String resource(String tenantId, String resourceId) =>
    '${catalogBase(tenantId)}/resources/$resourceId';

// Assignment to offerings
static String offeringResources(String tenantId, String offeringId) =>
    '${catalogBase(tenantId)}/offerings/$offeringId/resources';
static String offeringResource(
        String tenantId, String offeringId, String resourceId) =>
    '${catalogBase(tenantId)}/offerings/$offeringId/resources/$resourceId';
```

**Roles**

- **ADMIN, SUPER_ADMIN**: Full CRUD on resources; assign/unassign to offerings
- **STAFF, CUSTOMER**: Read-only (List, Get)

---

## Base URL & Authentication

**Base URL:** `http://localhost:8000` (Kong) or `http://localhost:8083` (direct)

**Auth:** `Authorization: Bearer <token>`

**Headers (from Kong):** `X-Tenant-ID`, `X-User-ID`, `X-User-Role`

---

## 1. Resources CRUD

### 1.1 Create Resource

**ADMIN, SUPER_ADMIN**

```http
POST /api/v1/tenants/:id/catalog/resources
```

**Request body**

```json
{
  "resource_type": "PERSON",
  "name": "Dr. Jane Smith",
  "metadata": {},
  "is_active": true
}
```

| Field          | Type    | Required | Description                    | Allowed        |
|----------------|---------|----------|--------------------------------|----------------|
| `resource_type`| string  | Yes      | One of: `PERSON`, `VEHICLE`, `ROOM` | PERSON, VEHICLE, ROOM |
| `name`         | string  | Yes      | 1–255 chars                    | "Dr. Jane"     |
| `metadata`     | object  | No       | Custom data                    | `{}`           |
| `is_active`    | boolean | No       | Default: true                  | true, false    |

**Success (201)**

```json
{
  "id": "r1r2r3r4-r5r6-7890-abcd-ef1234567890",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "resource_type": "PERSON",
  "name": "Dr. Jane Smith",
  "metadata": {},
  "is_active": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

**Errors**

```json
{ "error": "validation_error", "message": "..." }
{ "error": "creation_failed", "message": "..." }
```

---

### 1.2 List Resources

**ALL ROLES**

```http
GET /api/v1/tenants/:id/catalog/resources
```

**Query**

| Parameter       | Type    | Required | Description              |
|-----------------|---------|----------|--------------------------|
| `page`          | int     | No       | Default 1                |
| `page_size`     | int     | No       | Default 20, max 100      |
| `resource_type` | string  | No       | PERSON, VEHICLE, ROOM    |
| `is_active`     | boolean | No       | Filter by active         |

**Example**

```http
GET /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/resources?page=1&page_size=20&resource_type=PERSON&is_active=true
```

**Success (200)**

```json
{
  "resources": [
    {
      "id": "r1r2r3r4-r5r6-7890-abcd-ef1234567890",
      "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
      "resource_type": "PERSON",
      "name": "Dr. Jane Smith",
      "metadata": {},
      "is_active": true,
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    },
    {
      "id": "r2r3r4r5-r6r7-8901-bcde-f12345678901",
      "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
      "resource_type": "VEHICLE",
      "name": "Bus A1",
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

**Error**

```json
{ "error": "list_failed", "message": "..." }
```

---

### 1.3 Get Resource

**ALL ROLES**

```http
GET /api/v1/tenants/:id/catalog/resources/:resource_id
```

**Success (200)**

```json
{
  "id": "r1r2r3r4-r5r6-7890-abcd-ef1234567890",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "resource_type": "PERSON",
  "name": "Dr. Jane Smith",
  "metadata": {},
  "is_active": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

**Error (404)**

```json
{ "error": "not_found", "message": "resource not found" }
```

---

### 1.4 Update Resource

**ADMIN, SUPER_ADMIN**

```http
PUT /api/v1/tenants/:id/catalog/resources/:resource_id
```

**Request body (all optional)**

```json
{
  "resource_type": "PERSON",
  "name": "Dr. Jane Smith (Senior)",
  "metadata": { "badge": "Senior" },
  "is_active": true
}
```

**Success (200):** full `ResourceResponse` object.

**Errors**

```json
{ "error": "validation_error", "message": "..." }
{ "error": "update_failed", "message": "..." }
```

---

### 1.5 Delete Resource

**ADMIN, SUPER_ADMIN**

```http
DELETE /api/v1/tenants/:id/catalog/resources/:resource_id
```

**Success (200)**

```json
{ "message": "resource deleted successfully" }
```

**Error (404)**

```json
{ "error": "delete_failed", "message": "resource not found" }
```

---

## 2. Offering–Resource assignment

### 2.1 Assign resources to offering

**ADMIN, SUPER_ADMIN**

```http
POST /api/v1/tenants/:id/catalog/offerings/:offering_id/resources
```

**Request body**

```json
{
  "resource_ids": [
    "r1r2r3r4-r5r6-7890-abcd-ef1234567890",
    "r2r3r4r5-r6r7-8901-bcde-f12345678901"
  ]
}
```

| Field          | Type     | Required | Description        |
|----------------|----------|----------|--------------------|
| `resource_ids` | string[] | Yes      | Array of resource UUIDs, min 1 |

**Success (200)**

```json
{ "message": "resources assigned successfully" }
```

**Errors**

```json
{ "error": "validation_error", "message": "..." }
{ "error": "assignment_failed", "message": "offering not found" }
{ "error": "assignment_failed", "message": "resource not found: <id>" }
{ "error": "assignment_failed", "message": "resource does not belong to this tenant: <id>" }
```

---

### 2.2 Unassign resource from offering

**ADMIN, SUPER_ADMIN**

```http
DELETE /api/v1/tenants/:id/catalog/offerings/:offering_id/resources/:resource_id
```

**Success (200)**

```json
{ "message": "resource unassigned successfully" }
```

**Errors**

```json
{ "error": "unassignment_failed", "message": "offering not found" }
{ "error": "unassignment_failed", "message": "failed to unassign resource" }
```

---

### 2.3 List resources assigned to an offering

There is no `GET /offerings/:offering_id/resources`. Use **offering detail**:

```http
GET /api/v1/tenants/:id/catalog/offerings/:offering_id/detail
```

The response includes a `resources` array of `ResourceResponse` for that offering.

---

## 3. JSON examples

### Create PERSON

```json
POST /api/v1/tenants/{tenantId}/catalog/resources
{ "resource_type": "PERSON", "name": "Stylist John", "is_active": true }
```

### Create VEHICLE

```json
POST /api/v1/tenants/{tenantId}/catalog/resources
{ "resource_type": "VEHICLE", "name": "Bus Route A", "metadata": { "capacity": 40 } }
```

### Create ROOM

```json
POST /api/v1/tenants/{tenantId}/catalog/resources
{ "resource_type": "ROOM", "name": "Room 101" }
```

### List with filters

```http
GET /api/v1/tenants/{tenantId}/catalog/resources?page=1&page_size=10&resource_type=PERSON&is_active=true
```

### Assign resources to offering

```json
POST /api/v1/tenants/{tenantId}/catalog/offerings/{offeringId}/resources
{ "resource_ids": ["r1r2r3r4-r5r6-7890-abcd-ef1234567890", "r2r3r4r5-r6r7-8901-bcde-f12345678901"] }
```

### Unassign

```http
DELETE /api/v1/tenants/{tenantId}/catalog/offerings/{offeringId}/resources/{resourceId}
```

---

## 4. UI concepts

### 4.1 Resource list

```
┌─────────────────────────────────────────────────────────────────┐
│  Resources                                    [+ New] [Filter]  │
├─────────────────────────────────────────────────────────────────┤
│  Type: [All ▼]   Active: [All ▼]   [Search]                     │
├─────────────────────────────────────────────────────────────────┤
│  ┌──────────────────────┐  ┌──────────────────────┐             │
│  │ [PERSON] Dr. Jane    │  │ [VEHICLE] Bus A1     │             │
│  │ ✓ Active             │  │ ✓ Active             │             │
│  │ [View] [Edit] [Del]  │  │ [View] [Edit] [Del]  │             │
│  └──────────────────────┘  └──────────────────────┘             │
│  ┌──────────────────────┐  ┌──────────────────────┐             │
│  │ [ROOM] Room 101      │  │ [PERSON] Stylist M.  │             │
│  │ ✓ Active             │  │ ✗ Inactive           │             │
│  │ [View] [Edit] [Del]  │  │ [View] [Edit] [Del]  │             │
│  └──────────────────────┘  └──────────────────────┘             │
│  Page 1 of 1   [< Prev]  [Next >]                               │
└─────────────────────────────────────────────────────────────────┘
```

- Filters: `resource_type`, `is_active`; optional search by name (client-side or backend if you add it).
- Badge for `resource_type` (PERSON / VEHICLE / ROOM) and status.
- Actions: View, Edit, Delete (ADMIN only).

---

### 4.2 Create/Edit resource form

```
┌─────────────────────────────────────────────────────────────────┐
│  Create Resource                                    [Cancel]    │
├─────────────────────────────────────────────────────────────────┤
│  Resource Type *                                                 │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │ [PERSON ▼]   PERSON | VEHICLE | ROOM                      │   │
│  └──────────────────────────────────────────────────────────┘   │
│                                                                  │
│  Name *                                                          │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │ Dr. Jane Smith                                           │   │
│  └──────────────────────────────────────────────────────────┘   │
│                                                                  │
│  Metadata (optional)                                             │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │ { }                                                       │   │
│  └──────────────────────────────────────────────────────────┘   │
│                                                                  │
│  ☑ Active                                                       │
│                        [Cancel]  [Create Resource]               │
└─────────────────────────────────────────────────────────────────┘
```

- **Resource type**: required; PERSON, VEHICLE, ROOM.
- **Name**: required, 1–255 chars.
- **Metadata**: optional JSON.
- **Active**: optional, default true.

---

### 4.3 Resource card

```
┌─────────────────────────────┐
│  [PERSON]  Dr. Jane Smith   │
│  ─────────────────────────  │
│  ✓ Active                   │
│  [View] [Edit] [Delete]     │
└─────────────────────────────┘
```

- `resource_type` as a colored/chip.
- `is_active` as Active/Inactive.

---

### 4.4 Assign resources to offering (from offering detail)

```
┌─────────────────────────────────────────────────────────────────┐
│  Offering: Haircut – Assign resources                           │
├─────────────────────────────────────────────────────────────────┤
│  Select resources to assign:                                     │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │ ☐ [PERSON] Dr. Jane Smith                                │   │
│  │ ☑ [PERSON] Stylist John      (already assigned)             │   │
│  │ ☐ [PERSON] Stylist Mary                                   │   │
│  │ ☐ [ROOM] Room 101                                        │   │
│  └──────────────────────────────────────────────────────────┘   │
│                                                                  │
│  Assigned: Stylist John  [Unassign]                             │
│                        [Cancel]  [Assign Selected]               │
└─────────────────────────────────────────────────────────────────┘
```

- **Data:** List from `GET /resources`; current assignment from `GET /offerings/:id/detail` → `resources`.
- **Assign:** `POST /offerings/:id/resources` with `resource_ids` of selected.
- **Unassign:** `DELETE /offerings/:id/resources/:resource_id` per resource.

---

### 4.5 Resource picker (for offering / booking)

```
┌──────────────────────────────────┐
│ Select resource           [▼]    │
├──────────────────────────────────┤
│  [PERSON] Dr. Jane Smith         │
│  [PERSON] Stylist John           │
│  [VEHICLE] Bus A1                │
│  [ROOM] Room 101                 │
└──────────────────────────────────┘
```

- Source: `GET /resources` (optionally filtered by `resource_type` or `is_active`).

---

## 5. Resource types

| Type   | Typical use                |
|--------|----------------------------|
| PERSON | Doctor, stylist, driver    |
| VEHICLE| Car, bus, van              |
| ROOM   | Room, cabin, bay           |

---

## 6. Errors

| Status | Error               | When                          |
|--------|---------------------|-------------------------------|
| 400    | validation_error    | Invalid body/params           |
| 400    | creation_failed     | Create resource failed        |
| 400    | update_failed       | Update failed                 |
| 400    | assignment_failed   | Assign to offering failed     |
| 400    | unassignment_failed | Unassign failed               |
| 404    | not_found           | Resource/offering not found   |
| 404    | delete_failed       | Delete (e.g. not found)       |
| 500    | list_failed         | List resources failed         |

---

## 7. Role matrix

| Role        | List | Get | Create | Update | Delete | Assign | Unassign |
|-------------|------|-----|--------|--------|--------|--------|----------|
| ADMIN       | ✓    | ✓   | ✓      | ✓      | ✓      | ✓      | ✓        |
| SUPER_ADMIN | ✓    | ✓   | ✓      | ✓      | ✓      | ✓      | ✓        |
| STAFF       | ✓    | ✓   | —      | —      | —      | —      | —        |
| CUSTOMER    | ✓    | ✓   | —      | —      | —      | —      | —        |

---

## 8. Flutter path usage

```dart
// List
final url = ApiPaths.resources(tenantId);
// GET .../tenants/{id}/catalog/resources?page=1&page_size=20

// Get one
final url = ApiPaths.resource(tenantId, resourceId);
// GET .../tenants/{id}/catalog/resources/{resourceId}

// Assign to offering
final url = ApiPaths.offeringResources(tenantId, offeringId);
// POST .../tenants/{id}/catalog/offerings/{offeringId}/resources
// Body: { "resource_ids": ["uuid", ...] }

// Unassign from offering
final url = ApiPaths.offeringResource(tenantId, offeringId, resourceId);
// DELETE .../tenants/{id}/catalog/offerings/{offeringId}/resources/{resourceId}

// List assigned (via detail)
// GET .../offerings/{offeringId}/detail  → response.resources
```

---

**Last updated:** 2024-01
