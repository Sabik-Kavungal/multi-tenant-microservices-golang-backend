# Availability Rules API Documentation

Full API and UI documentation for **Availability Rules** with JSON examples and frontend integration notes.

---

## Overview

Availability rules define **when** an offering can be booked: one rule per **day of week** (0=Sunday … 6=Saturday) per offering. Each rule can have optional `start_time`, `end_time`, `max_bookings`, and `slot_size_minutes`. Used by Booking & Queue services to compute slots.

**Constraint:** At most one availability rule per `(offering_id, day_of_week)`.

**Base paths**

- Availability rules CRUD: `/api/v1/tenants/:id/catalog/availability-rules`
- By offering: `/api/v1/tenants/:id/catalog/offerings/:offering_id/availability-rules`

**Flutter path helpers**

```dart
// ============================================
// AVAILABILITY RULES ENDPOINTS
// ============================================
// Roles: ADMIN, SUPER_ADMIN (CRUD), STAFF, CUSTOMER (Read-only)

static String availabilityRules(String tenantId) =>
    '${catalogBase(tenantId)}/availability-rules';
static String availabilityRule(String tenantId, String ruleId) =>
    '${catalogBase(tenantId)}/availability-rules/$ruleId';
static String offeringAvailabilityRules(String tenantId, String offeringId) =>
    '${catalogBase(tenantId)}/offerings/$offeringId/availability-rules';
```

**Roles**

- **ADMIN, SUPER_ADMIN**: Full CRUD (Create, Read, Update, Delete)
- **STAFF, CUSTOMER**: Read-only (List by offering, Get)

---

## Base URL & Authentication

**Base URL:** `http://localhost:8000` (Kong) or `http://localhost:8083` (direct)

**Auth:** `Authorization: Bearer <token>`

**Headers (from Kong):** `X-Tenant-ID`, `X-User-ID`, `X-User-Role`

---

## 1. Availability Rules CRUD

### 1.1 Create Availability Rule

**ADMIN, SUPER_ADMIN**

```http
POST /api/v1/tenants/:id/catalog/availability-rules
```

**Request body**

```json
{
  "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
  "day_of_week": 1,
  "start_time": "09:00",
  "end_time": "17:00",
  "max_bookings": 8,
  "slot_size_minutes": 30
}
```

| Field              | Type   | Required | Description                                        |
|--------------------|--------|----------|----------------------------------------------------|
| `offering_id`      | string (UUID) | Yes | Offering this rule applies to                      |
| `day_of_week`      | int    | Yes      | 0=Sunday, 1=Monday, … 6=Saturday                   |
| `start_time`       | string | No       | Start of availability, `HH:MM` or `HH:MM:SS`       |
| `end_time`        | string | No       | End of availability, `HH:MM` or `HH:MM:SS`         |
| `max_bookings`     | int    | No       | Max bookings per day/slot; must be ≥ 1             |
| `slot_size_minutes`| int    | No       | Slot duration in minutes; must be ≥ 1              |

**Success (201)**

```json
{
  "id": "a1a2a3a4-a5a6-7890-abcd-ef1234567890",
  "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
  "day_of_week": 1,
  "start_time": "09:00",
  "end_time": "17:00",
  "max_bookings": 8,
  "slot_size_minutes": 30,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

**Errors**

```json
{ "error": "validation_error", "message": "..." }
{ "error": "creation_failed", "message": "invalid offering_id" }
{ "error": "creation_failed", "message": "offering not found" }
{ "error": "creation_failed", "message": "offering does not belong to this tenant" }
{ "error": "creation_failed", "message": "availability rule already exists for this day" }
{ "error": "creation_failed", "message": "failed to create availability rule" }
```

---

### 1.2 List Availability Rules by Offering

**ALL ROLES**

```http
GET /api/v1/tenants/:id/catalog/offerings/:offering_id/availability-rules
```

No query parameters. Returns rules ordered by `day_of_week`.

**Success (200)**

```json
{
  "availability_rules": [
    {
      "id": "a1a2a3a4-a5a6-7890-abcd-ef1234567890",
      "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
      "day_of_week": 1,
      "start_time": "09:00",
      "end_time": "17:00",
      "max_bookings": 8,
      "slot_size_minutes": 30,
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    },
    {
      "id": "a2a3a4a5-a6a7-8901-bcde-f12345678901",
      "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
      "day_of_week": 2,
      "start_time": "09:00",
      "end_time": "17:00",
      "max_bookings": null,
      "slot_size_minutes": 30,
      "created_at": "2024-01-15T11:00:00Z",
      "updated_at": "2024-01-15T11:00:00Z"
    }
  ]
}
```

**Errors**

```json
{ "error": "invalid_offering_id", "message": "..." }
{ "error": "list_failed", "message": "offering not found" }
{ "error": "list_failed", "message": "offering does not belong to this tenant" }
{ "error": "list_failed", "message": "failed to list availability rules" }
```

---

### 1.3 Get Availability Rule

**ALL ROLES**

```http
GET /api/v1/tenants/:id/catalog/availability-rules/:rule_id
```

**Success (200)**

```json
{
  "id": "a1a2a3a4-a5a6-7890-abcd-ef1234567890",
  "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
  "day_of_week": 1,
  "start_time": "09:00",
  "end_time": "17:00",
  "max_bookings": 8,
  "slot_size_minutes": 30,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

**Errors**

```json
{ "error": "invalid_rule_id", "message": "..." }
{ "error": "not_found", "message": "availability rule not found" }
{ "error": "not_found", "message": "offering not found" }
{ "error": "not_found", "message": "availability rule does not belong to this tenant" }
```

---

### 1.4 Update Availability Rule

**ADMIN, SUPER_ADMIN**

```http
PUT /api/v1/tenants/:id/catalog/availability-rules/:rule_id
```

**Request body (all optional)**

```json
{
  "day_of_week": 2,
  "start_time": "08:00",
  "end_time": "18:00",
  "max_bookings": 10,
  "slot_size_minutes": 45
}
```

| Field              | Type   | Required | Description                                        |
|--------------------|--------|----------|----------------------------------------------------|
| `day_of_week`      | int    | No       | 0–6; if changed, must not conflict with existing rule for that day |
| `start_time`       | string | No       | `HH:MM` or `HH:MM:SS`                              |
| `end_time`         | string | No       | `HH:MM` or `HH:MM:SS`                              |
| `max_bookings`     | int    | No       | ≥ 1                                                |
| `slot_size_minutes`| int    | No       | ≥ 1                                                |

**Success (200):** full `AvailabilityRuleResponse`.

**Errors**

```json
{ "error": "validation_error", "message": "..." }
{ "error": "invalid_rule_id", "message": "..." }
{ "error": "update_failed", "message": "availability rule not found" }
{ "error": "update_failed", "message": "offering not found" }
{ "error": "update_failed", "message": "availability rule does not belong to this tenant" }
{ "error": "update_failed", "message": "availability rule already exists for this day" }
{ "error": "update_failed", "message": "failed to update availability rule" }
```

---

### 1.5 Delete Availability Rule

**ADMIN, SUPER_ADMIN**

```http
DELETE /api/v1/tenants/:id/catalog/availability-rules/:rule_id
```

**Success (200)**

```json
{
  "message": "availability rule deleted successfully"
}
```

**Errors**

```json
{ "error": "invalid_rule_id", "message": "..." }
{ "error": "delete_failed", "message": "availability rule not found" }
{ "error": "delete_failed", "message": "offering not found" }
{ "error": "delete_failed", "message": "availability rule does not belong to this tenant" }
{ "error": "delete_failed", "message": "failed to delete availability rule" }
```

---

## 2. Availability Rules in Offering Detail

`GET /api/v1/tenants/:id/catalog/offerings/:offering_id/detail` includes `availability_rules` (array of `AvailabilityRuleResponse`).

---

## 3. Day of week

| Value | Day     |
|-------|---------|
| 0     | Sunday  |
| 1     | Monday  |
| 2     | Tuesday |
| 3     | Wednesday |
| 4     | Thursday  |
| 5     | Friday    |
| 6     | Saturday  |

---

## 4. JSON Examples

### Create – Monday 09:00–17:00, 30‑min slots, max 8

```json
POST /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/availability-rules

{
  "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
  "day_of_week": 1,
  "start_time": "09:00",
  "end_time": "17:00",
  "max_bookings": 8,
  "slot_size_minutes": 30
}
```

### Create – minimal (day only, no times)

```json
POST /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/availability-rules

{
  "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
  "day_of_week": 3
}
```

### List by offering

```http
GET /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/offerings/f1e2d3c4-b5a6-7890-1234-567890abcdef/availability-rules
```

### Update

```json
PUT /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/availability-rules/a1a2a3a4-a5a6-7890-abcd-ef1234567890

{
  "start_time": "08:30",
  "end_time": "18:00",
  "max_bookings": 10
}
```

---

## 5. UI Concepts

### 5.1 Availability rules list (within offering)

```
┌─────────────────────────────────────────────────────────────────┐
│  Offering: Haircut – Availability                [+ Add rule]   │
├─────────────────────────────────────────────────────────────────┤
│  Mon  09:00–17:00   Slot: 30 min   Max: 8     [Edit] [Delete]   │
│  Tue  09:00–17:00   Slot: 30 min   —          [Edit] [Delete]   │
│  Wed  —             —              —          [Edit] [Delete]   │
│  Thu  08:00–18:00   Slot: 45 min   Max: 10    [Edit] [Delete]   │
│  (One rule per day; add only for days not yet defined)          │
└─────────────────────────────────────────────────────────────────┘
```

- **Data:** `GET /offerings/:offering_id/availability-rules` or `.../detail` → `availability_rules`.
- **Add:** only for a `day_of_week` that has no rule yet (avoid "already exists for this day").

---

### 5.2 Create / Edit availability rule form

```
┌─────────────────────────────────────────────────────────────────┐
│  Create Availability Rule                          [Cancel]     │
├─────────────────────────────────────────────────────────────────┤
│  Offering * (prefilled when from offering context)               │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │ Haircut                                            [▼]   │   │
│  └──────────────────────────────────────────────────────────┘   │
│                                                                  │
│  Day of week *                                                   │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │ [Monday ▼]   0=Sun, 1=Mon, 2=Tue, 3=Wed, 4=Thu, 5=Fri, 6=Sat │   │
│  └──────────────────────────────────────────────────────────┘   │
│  (On create: only show days that don’t yet have a rule)          │
│                                                                  │
│  Start time          End time                                    │
│  ┌──────────────┐    ┌──────────────┐                            │
│  │ 09:00        │    │ 17:00        │   HH:MM or HH:MM:SS        │
│  └──────────────┘    └──────────────┘                            │
│                                                                  │
│  Slot size (min)     Max bookings                                │
│  ┌──────────────┐    ┌──────────────┐                            │
│  │ 30           │    │ 8            │   Optional, min 1          │
│  └──────────────┘    └──────────────┘                            │
│                        [Cancel]  [Create Rule]                    │
└─────────────────────────────────────────────────────────────────┘
```

---

### 5.3 Availability rule card

```
┌─────────────────────────────┐
│  Monday                     │
│  09:00 – 17:00              │
│  Slot: 30 min  Max: 8       │
│  [Edit] [Delete]            │
└─────────────────────────────┘
```

---

### 5.4 Availability in offering detail

```
┌─ Availability (4) ──────────────────────────────────────────────┐
│  Mon  09:00–17:00  Slot: 30 min  Max: 8       [Edit] [Delete]   │
│  Tue  09:00–17:00  Slot: 30 min  —            [Edit] [Delete]   │
│  Wed  —            —             —            [Edit] [Delete]   │
│  Thu  08:00–18:00  Slot: 45 min  Max: 10      [Edit] [Delete]   │
│                                            [+ Add availability]   │
└─────────────────────────────────────────────────────────────────┘
```

---

### 5.5 Day selector for “Add rule”

When adding a rule, restrict **day of week** to days that don’t already have one:

- **Data:** `GET /offerings/:id/availability-rules` → collect `day_of_week` values.
- **Dropdown:** only 0–6 that are not in that set. If all 7 exist, hide “Add” or show “One rule per day; all days are set.”

---

## 6. Errors

| Status | Error             | When                                      |
|--------|-------------------|-------------------------------------------|
| 400    | validation_error  | Invalid body or path params               |
| 400    | invalid_tenant_id | Invalid tenant ID                         |
| 400    | invalid_offering_id | Invalid offering_id (List)              |
| 400    | invalid_rule_id   | Invalid rule_id (Get/Update/Delete)       |
| 400    | creation_failed   | Create failed; **already exists for this day** |
| 400    | update_failed     | Update failed; **already exists for this day** when changing day |
| 404    | not_found         | Rule or offering not found / wrong tenant |
| 404    | list_failed       | List failed                               |
| 404    | delete_failed     | Delete failed                             |

---

## 7. Role matrix

| Role        | List (by offering) | Get | Create | Update | Delete |
|-------------|--------------------|-----|--------|--------|--------|
| ADMIN       | ✓                  | ✓   | ✓      | ✓      | ✓      |
| SUPER_ADMIN | ✓                  | ✓   | ✓      | ✓      | ✓      |
| STAFF       | ✓                  | ✓   | —      | —      | —      |
| CUSTOMER    | ✓                  | ✓   | —      | —      | —      |

---

## 8. Flutter path usage

```dart
// Create
final url = ApiPaths.availabilityRules(tenantId);
// POST .../tenants/{id}/catalog/availability-rules
// Body: { "offering_id", "day_of_week", "start_time?", "end_time?", "max_bookings?", "slot_size_minutes?" }

// List by offering
final url = ApiPaths.offeringAvailabilityRules(tenantId, offeringId);
// GET .../tenants/{id}/catalog/offerings/{offeringId}/availability-rules

// Get one
final url = ApiPaths.availabilityRule(tenantId, ruleId);
// GET .../tenants/{id}/catalog/availability-rules/{ruleId}

// Update
final url = ApiPaths.availabilityRule(tenantId, ruleId);
// PUT .../tenants/{id}/catalog/availability-rules/{ruleId}
// Body: { "day_of_week?", "start_time?", "end_time?", "max_bookings?", "slot_size_minutes?" }

// Delete
final url = ApiPaths.availabilityRule(tenantId, ruleId);
// DELETE .../tenants/{id}/catalog/availability-rules/{ruleId}

// In offering detail
// GET .../offerings/{offeringId}/detail  → response.availability_rules
```

---

**Last updated:** 2024-01
