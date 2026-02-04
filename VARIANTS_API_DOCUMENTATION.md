# Variants API Documentation

Full API and UI documentation for **Variants** (catalog variants) with JSON examples and frontend integration notes.

---

## Overview

Variants represent different options for the same offering (e.g. AC/Non-AC bus, Premium/Normal salon service, Express/Regular). Each variant belongs to a single offering and can be used by **pricing rules** for variant-specific prices.

**Base paths**

- Variants CRUD: `/api/v1/tenants/:id/catalog/variants`
- By offering: `/api/v1/tenants/:id/catalog/offerings/:offering_id/variants`

**Flutter path helpers**

```dart
// ============================================
// VARIANTS ENDPOINTS
// ============================================
// Roles: ADMIN, SUPER_ADMIN (CRUD), STAFF, CUSTOMER (Read-only)

static String variants(String tenantId) => '${catalogBase(tenantId)}/variants';
static String variant(String tenantId, String variantId) =>
    '${catalogBase(tenantId)}/variants/$variantId';
static String offeringVariants(String tenantId, String offeringId) =>
    '${catalogBase(tenantId)}/offerings/$offeringId/variants';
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

## 1. Variants CRUD

### 1.1 Create Variant

**ADMIN, SUPER_ADMIN**

```http
POST /api/v1/tenants/:id/catalog/variants
```

**Request body**

```json
{
  "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
  "name": "Premium",
  "metadata": {}
}
```

| Field          | Type   | Required | Description                    |
|----------------|--------|----------|--------------------------------|
| `offering_id`  | string (UUID) | Yes | Offering this variant belongs to |
| `name`         | string | Yes      | 1–255 chars                    |
| `metadata`     | object | No       | Custom key-value data          |

**Success (201)**

```json
{
  "id": "v1v2v3v4-v5v6-7890-abcd-ef1234567890",
  "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
  "name": "Premium",
  "metadata": {},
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
{ "error": "creation_failed", "message": "failed to create variant" }
```

---

### 1.2 List Variants by Offering

**ALL ROLES**

```http
GET /api/v1/tenants/:id/catalog/offerings/:offering_id/variants
```

No query parameters. Returns all variants for the offering.

**Success (200)**

```json
{
  "variants": [
    {
      "id": "v1v2v3v4-v5v6-7890-abcd-ef1234567890",
      "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
      "name": "Premium",
      "metadata": {},
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    },
    {
      "id": "v2v3v4v5-v6v7-8901-bcde-f12345678901",
      "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
      "name": "Standard",
      "metadata": {},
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
{ "error": "list_failed", "message": "failed to list variants" }
```

---

### 1.3 Get Variant

**ALL ROLES**

```http
GET /api/v1/tenants/:id/catalog/variants/:variant_id
```

**Success (200)**

```json
{
  "id": "v1v2v3v4-v5v6-7890-abcd-ef1234567890",
  "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
  "name": "Premium",
  "metadata": { "tier": "high" },
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T12:00:00Z"
}
```

**Errors**

```json
{ "error": "invalid_variant_id", "message": "..." }
{ "error": "not_found", "message": "variant not found" }
{ "error": "not_found", "message": "offering not found" }
{ "error": "not_found", "message": "variant does not belong to this tenant" }
```

---

### 1.4 Update Variant

**ADMIN, SUPER_ADMIN**

```http
PUT /api/v1/tenants/:id/catalog/variants/:variant_id
```

**Request body (all optional)**

```json
{
  "name": "Premium Plus",
  "metadata": { "tier": "high", "feature": "extras" }
}
```

| Field      | Type   | Required | Description     |
|------------|--------|----------|-----------------|
| `name`     | string | No       | 1–255 chars     |
| `metadata` | object | No       | Replace metadata|

**Success (200):** full `VariantResponse` object.

**Errors**

```json
{ "error": "validation_error", "message": "..." }
{ "error": "invalid_variant_id", "message": "..." }
{ "error": "update_failed", "message": "variant not found" }
{ "error": "update_failed", "message": "offering not found" }
{ "error": "update_failed", "message": "variant does not belong to this tenant" }
{ "error": "update_failed", "message": "failed to update variant" }
```

---

### 1.5 Delete Variant

**ADMIN, SUPER_ADMIN**

```http
DELETE /api/v1/tenants/:id/catalog/variants/:variant_id
```

**Success (200)**

```json
{
  "message": "variant deleted successfully"
}
```

**Errors**

```json
{ "error": "invalid_variant_id", "message": "..." }
{ "error": "delete_failed", "message": "variant not found" }
{ "error": "delete_failed", "message": "offering not found" }
{ "error": "delete_failed", "message": "variant does not belong to this tenant" }
{ "error": "delete_failed", "message": "failed to delete variant" }
```

---

## 2. Variants in Offering Detail

There is no separate “list all variants across offerings” endpoint. To see variants for an offering, use either:

- **List by offering:**  
  `GET /api/v1/tenants/:id/catalog/offerings/:offering_id/variants`  
  → `{ "variants": [...] }`

- **Offering detail:**  
  `GET /api/v1/tenants/:id/catalog/offerings/:offering_id/detail`  
  → `response.variants` (array of `VariantResponse`)

---

## 3. JSON Examples

### Create

```json
POST /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/variants

{
  "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
  "name": "AC",
  "metadata": { "has_ac": true }
}
```

### Create (minimal)

```json
POST /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/variants

{
  "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
  "name": "Standard"
}
```

### List by offering

```http
GET /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/offerings/f1e2d3c4-b5a6-7890-1234-567890abcdef/variants
```

### Get one

```http
GET /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/variants/v1v2v3v4-v5v6-7890-abcd-ef1234567890
```

### Update

```json
PUT /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/variants/v1v2v3v4-v5v6-7890-abcd-ef1234567890

{
  "name": "AC (Premium)",
  "metadata": { "has_ac": true, "priority": 1 }
}
```

### Delete

```http
DELETE /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/variants/v1v2v3v4-v5v6-7890-abcd-ef1234567890
```

---

## 4. UI Concepts

### 4.1 Variant list (within offering)

Variants are typically shown **inside an offering’s detail or edit screen**, not as a standalone list.

```
┌─────────────────────────────────────────────────────────────────┐
│  Offering: Haircut – Variants                    [+ Add variant] │
├─────────────────────────────────────────────────────────────────┤
│  ┌──────────────────────┐  ┌──────────────────────┐             │
│  │ Premium              │  │ Standard             │             │
│  │ offering: Haircut    │  │ offering: Haircut    │             │
│  │ [View] [Edit] [Del]  │  │ [View] [Edit] [Del]  │             │
│  └──────────────────────┘  └──────────────────────┘             │
│  ┌──────────────────────┐                                        │
│  │ Express              │                                        │
│  │ offering: Haircut    │                                        │
│  │ [View] [Edit] [Del]  │                                        │
│  └──────────────────────┘                                        │
└─────────────────────────────────────────────────────────────────┘
```

- **Data:** `GET /offerings/:offering_id/variants` or `GET /offerings/:offering_id/detail` → `variants`.
- **Add:** open Create form; `offering_id` = current offering (from URL or context).
- **Actions:** View (Get), Edit, Delete (ADMIN only).

---

### 4.2 Create / Edit variant form

```
┌─────────────────────────────────────────────────────────────────┐
│  Create Variant                                     [Cancel]    │
├─────────────────────────────────────────────────────────────────┤
│  Offering *                                                      │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │ Haircut                                            [▼]   │   │
│  └──────────────────────────────────────────────────────────┘   │
│  (Only when creating; disabled or hidden when opened from        │
│   offering context — prefill offering_id)                        │
│                                                                  │
│  Name *                                                          │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │ Premium                                                   │   │
│  └──────────────────────────────────────────────────────────┘   │
│                                                                  │
│  Metadata (optional)                                             │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │ { "tier": "high" }                                        │   │
│  └──────────────────────────────────────────────────────────┘   │
│                        [Cancel]  [Create Variant]                │
└─────────────────────────────────────────────────────────────────┘
```

- **Create:** `offering_id` required; from dropdown (`GET /offerings`) or pre-filled when opened from offering.
- **Edit:** only `name` and `metadata`; `offering_id` not in request body.
- **Name:** required, 1–255 chars.
- **Metadata:** optional JSON object.

---

### 4.3 Variant card

```
┌─────────────────────────────┐
│  Premium                    │
│  ─────────────────────────  │
│  Offering: Haircut          │
│  [View] [Edit] [Delete]     │
└─────────────────────────────┘
```

- Use in offering-detail “Variants” section or in a list-by-offering.
- Optional: show `metadata` summary or a “Used in X pricing rules” if you get that from pricing APIs.

---

### 4.4 Variant picker (for pricing / booking)

```
┌──────────────────────────────────┐
│ Select variant            [▼]    │
├──────────────────────────────────┤
│  (None / Base price)             │
│  Premium                         │
│  Standard                        │
│  Express                         │
└──────────────────────────────────┘
```

- **Source:** `GET /offerings/:offering_id/variants` for the selected offering.
- **Use:** pricing rule form (`variant_id`), or booking flow when the product supports variants.

---

### 4.5 Variants in offering detail

On the offering detail view, the **Variants** block can look like:

```
┌─ Variants (2) ──────────────────────────────────────────────────┐
│  Premium                                    [Edit] [Delete]      │
│  Standard                                   [Edit] [Delete]      │
│                                            [+ Add variant]       │
└─────────────────────────────────────────────────────────────────┘
```

- **Data:** `GET /offerings/:offering_id/detail` → `variants`.
- **Add / Edit / Delete:** call Variants CRUD as in sections 1.1–1.5.

---

## 5. Errors

| Status | Error             | When                                      |
|--------|-------------------|-------------------------------------------|
| 400    | validation_error  | Invalid body or path params               |
| 400    | invalid_tenant_id | Invalid tenant ID in path                 |
| 400    | invalid_offering_id | Invalid offering_id in path (List)      |
| 400    | invalid_variant_id | Invalid variant_id in path (Get/Update/Delete) |
| 400    | creation_failed   | Create failed (offering, tenant, DB)      |
| 400    | update_failed     | Update failed                             |
| 404    | not_found         | Variant or offering not found / wrong tenant |
| 404    | list_failed       | List failed (e.g. offering not found)     |
| 404    | delete_failed     | Delete failed (e.g. variant not found)    |

---

## 6. Role matrix

| Role        | List (by offering) | Get | Create | Update | Delete |
|-------------|--------------------|-----|--------|--------|--------|
| ADMIN       | ✓                  | ✓   | ✓      | ✓      | ✓      |
| SUPER_ADMIN | ✓                  | ✓   | ✓      | ✓      | ✓      |
| STAFF       | ✓                  | ✓   | —      | —      | —      |
| CUSTOMER    | ✓                  | ✓   | —      | —      | —      |

---

## 7. Flutter path usage

```dart
// Create
final url = ApiPaths.variants(tenantId);
// POST .../tenants/{id}/catalog/variants
// Body: { "offering_id": "<uuid>", "name": "...", "metadata": {} }

// List by offering
final url = ApiPaths.offeringVariants(tenantId, offeringId);
// GET .../tenants/{id}/catalog/offerings/{offeringId}/variants

// Get one
final url = ApiPaths.variant(tenantId, variantId);
// GET .../tenants/{id}/catalog/variants/{variantId}

// Update
final url = ApiPaths.variant(tenantId, variantId);
// PUT .../tenants/{id}/catalog/variants/{variantId}
// Body: { "name": "...", "metadata": {} }

// Delete
final url = ApiPaths.variant(tenantId, variantId);
// DELETE .../tenants/{id}/catalog/variants/{variantId}

// Variants in offering detail
// GET .../offerings/{offeringId}/detail  → response.variants
```

---

**Last updated:** 2024-01
