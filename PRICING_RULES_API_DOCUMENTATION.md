# Pricing Rules API Documentation

Full API and UI documentation for **Pricing Rules** with JSON examples and frontend integration notes.

---

## Overview

Pricing rules define how an offering is priced: **FLAT** (fixed), **TIME_BASED** (peak/off-peak), or **CAPACITY** (e.g. per seat). They can be scoped by **variant** and/or **resource** (optional). Each rule belongs to one offering.

**Base paths**

- Pricing rules CRUD: `/api/v1/tenants/:id/catalog/pricing-rules`
- By offering: `/api/v1/tenants/:id/catalog/offerings/:offering_id/pricing-rules`

**Flutter path helpers**

```dart
// ============================================
// PRICING RULES ENDPOINTS
// ============================================
// Roles: ADMIN, SUPER_ADMIN (CRUD), STAFF, CUSTOMER (Read-only)

static String pricingRules(String tenantId) =>
    '${catalogBase(tenantId)}/pricing-rules';
static String pricingRule(String tenantId, String ruleId) =>
    '${catalogBase(tenantId)}/pricing-rules/$ruleId';
static String offeringPricingRules(String tenantId, String offeringId) =>
    '${catalogBase(tenantId)}/offerings/$offeringId/pricing-rules';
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

## 1. Pricing Rules CRUD

### 1.1 Create Pricing Rule

**ADMIN, SUPER_ADMIN**

```http
POST /api/v1/tenants/:id/catalog/pricing-rules
```

**Request body**

```json
{
  "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
  "variant_id": "v1v2v3v4-v5v6-7890-abcd-ef1234567890",
  "resource_id": null,
  "price": "25.00",
  "currency": "USD",
  "rule_type": "FLAT"
}
```

| Field          | Type   | Required | Description                                                 |
|----------------|--------|----------|-------------------------------------------------------------|
| `offering_id`  | string (UUID) | Yes | Offering this rule belongs to                               |
| `variant_id`   | string (UUID) | No  | Variant-specific price; must belong to the same offering    |
| `resource_id`  | string (UUID) | No  | Resource-specific price; must belong to the same tenant     |
| `price`       | string | Yes      | Decimal as string (e.g. `"25.00"`, `"10.5"`), must be ≥ 0   |
| `currency`     | string | Yes      | ISO 3-letter code (e.g. `USD`, `INR`)                       |
| `rule_type`    | string | Yes      | `FLAT`, `TIME_BASED`, or `CAPACITY`                         |

**Success (201)**

```json
{
  "id": "p1p2p3p4-p5p6-7890-abcd-ef1234567890",
  "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
  "variant_id": "v1v2v3v4-v5v6-7890-abcd-ef1234567890",
  "resource_id": null,
  "price": "25.00",
  "currency": "USD",
  "rule_type": "FLAT",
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
{ "error": "creation_failed", "message": "invalid price format" }
{ "error": "creation_failed", "message": "invalid variant_id" }
{ "error": "creation_failed", "message": "variant not found" }
{ "error": "creation_failed", "message": "variant does not belong to this offering" }
{ "error": "creation_failed", "message": "invalid resource_id" }
{ "error": "creation_failed", "message": "resource not found" }
{ "error": "creation_failed", "message": "resource does not belong to this tenant" }
{ "error": "creation_failed", "message": "failed to create pricing rule" }
```

---

### 1.2 List Pricing Rules by Offering

**ALL ROLES**

```http
GET /api/v1/tenants/:id/catalog/offerings/:offering_id/pricing-rules
```

No query parameters.

**Success (200)**

```json
{
  "pricing_rules": [
    {
      "id": "p1p2p3p4-p5p6-7890-abcd-ef1234567890",
      "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
      "variant_id": "v1v2v3v4-v5v6-7890-abcd-ef1234567890",
      "resource_id": null,
      "price": "25.00",
      "currency": "USD",
      "rule_type": "FLAT",
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    },
    {
      "id": "p2p3p4p5-p6p7-8901-bcde-f12345678901",
      "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
      "variant_id": null,
      "resource_id": null,
      "price": "15.00",
      "currency": "USD",
      "rule_type": "FLAT",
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
{ "error": "list_failed", "message": "failed to list pricing rules" }
```

---

### 1.3 Get Pricing Rule

**ALL ROLES**

```http
GET /api/v1/tenants/:id/catalog/pricing-rules/:rule_id
```

**Success (200)**

```json
{
  "id": "p1p2p3p4-p5p6-7890-abcd-ef1234567890",
  "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
  "variant_id": "v1v2v3v4-v5v6-7890-abcd-ef1234567890",
  "resource_id": null,
  "price": "25.00",
  "currency": "USD",
  "rule_type": "FLAT",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

**Errors**

```json
{ "error": "invalid_rule_id", "message": "..." }
{ "error": "not_found", "message": "pricing rule not found" }
{ "error": "not_found", "message": "offering not found" }
{ "error": "not_found", "message": "pricing rule does not belong to this tenant" }
```

---

### 1.4 Update Pricing Rule

**ADMIN, SUPER_ADMIN**

```http
PUT /api/v1/tenants/:id/catalog/pricing-rules/:rule_id
```

**Request body (all optional)**

```json
{
  "variant_id": "v1v2v3v4-v5v6-7890-abcd-ef1234567890",
  "resource_id": null,
  "price": "30.00",
  "currency": "USD",
  "rule_type": "FLAT"
}
```

| Field         | Type   | Required | Description                                      |
|---------------|--------|----------|--------------------------------------------------|
| `variant_id`  | string (UUID) | No | Must belong to same offering; omit to clear      |
| `resource_id` | string (UUID) | No | Must belong to tenant; omit to clear             |
| `price`       | string | No       | Decimal, ≥ 0                                     |
| `currency`    | string | No       | 3-letter ISO                                     |
| `rule_type`   | string | No       | `FLAT`, `TIME_BASED`, `CAPACITY`                 |

**Success (200):** full `PricingRuleResponse`.

**Errors**

```json
{ "error": "validation_error", "message": "..." }
{ "error": "invalid_rule_id", "message": "..." }
{ "error": "update_failed", "message": "pricing rule not found" }
{ "error": "update_failed", "message": "offering not found" }
{ "error": "update_failed", "message": "pricing rule does not belong to this tenant" }
{ "error": "update_failed", "message": "invalid variant_id" }
{ "error": "update_failed", "message": "variant not found" }
{ "error": "update_failed", "message": "variant does not belong to this offering" }
{ "error": "update_failed", "message": "invalid resource_id" }
{ "error": "update_failed", "message": "resource not found" }
{ "error": "update_failed", "message": "resource does not belong to this tenant" }
{ "error": "update_failed", "message": "invalid price format" }
{ "error": "update_failed", "message": "failed to update pricing rule" }
```

---

### 1.5 Delete Pricing Rule

**ADMIN, SUPER_ADMIN**

```http
DELETE /api/v1/tenants/:id/catalog/pricing-rules/:rule_id
```

**Success (200)**

```json
{
  "message": "pricing rule deleted successfully"
}
```

**Errors**

```json
{ "error": "invalid_rule_id", "message": "..." }
{ "error": "delete_failed", "message": "pricing rule not found" }
{ "error": "delete_failed", "message": "offering not found" }
{ "error": "delete_failed", "message": "pricing rule does not belong to this tenant" }
{ "error": "delete_failed", "message": "failed to delete pricing rule" }
```

---

## 2. Pricing Rules in Offering Detail

`GET /api/v1/tenants/:id/catalog/offerings/:offering_id/detail` includes `pricing_rules` (array of `PricingRuleResponse`).

---

## 3. Rule types

| Type         | Use case                          |
|--------------|-----------------------------------|
| `FLAT`       | Fixed price per booking           |
| `TIME_BASED` | Peak/off-peak (e.g. peak hours)    |
| `CAPACITY`   | Price varies by capacity (e.g. bus seats) |

---

## 4. JSON Examples

### Create – FLAT, base price (no variant/resource)

```json
POST /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/pricing-rules

{
  "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
  "price": "20.00",
  "currency": "USD",
  "rule_type": "FLAT"
}
```

### Create – FLAT, variant-specific

```json
POST /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/pricing-rules

{
  "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
  "variant_id": "v1v2v3v4-v5v6-7890-abcd-ef1234567890",
  "price": "35.00",
  "currency": "USD",
  "rule_type": "FLAT"
}
```

### Create – with resource

```json
POST /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/pricing-rules

{
  "offering_id": "f1e2d3c4-b5a6-7890-1234-567890abcdef",
  "resource_id": "r1r2r3r4-r5r6-7890-abcd-ef1234567890",
  "price": "50.00",
  "currency": "USD",
  "rule_type": "FLAT"
}
```

### List by offering

```http
GET /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/offerings/f1e2d3c4-b5a6-7890-1234-567890abcdef/pricing-rules
```

### Update

```json
PUT /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/pricing-rules/p1p2p3p4-p5p6-7890-abcd-ef1234567890

{
  "price": "28.00",
  "currency": "USD"
}
```

---

## 5. UI Concepts

### 5.1 Pricing rules list (within offering)

```
┌─────────────────────────────────────────────────────────────────┐
│  Offering: Haircut – Pricing Rules              [+ Add rule]     │
├─────────────────────────────────────────────────────────────────┤
│  ┌──────────────────────┐  ┌──────────────────────┐             │
│  │ FLAT  $25.00 USD     │  │ FLAT  $15.00 USD     │             │
│  │ Variant: Premium     │  │ (base)                │             │
│  │ [View] [Edit] [Del]  │  │ [View] [Edit] [Del]   │             │
│  └──────────────────────┘  └──────────────────────┘             │
│  ┌──────────────────────┐                                        │
│  │ TIME_BASED  $30 USD  │  Resource: Dr. Jane                    │
│  │ [View] [Edit] [Del]  │                                        │
│  └──────────────────────┘                                        │
└─────────────────────────────────────────────────────────────────┘
```

- **Data:** `GET /offerings/:offering_id/pricing-rules` or `.../detail` → `pricing_rules`.
- **Add:** Create form; `offering_id` = current offering.
- **Actions:** View, Edit, Delete (ADMIN only).

---

### 5.2 Create / Edit pricing rule form

```
┌─────────────────────────────────────────────────────────────────┐
│  Create Pricing Rule                                [Cancel]    │
├─────────────────────────────────────────────────────────────────┤
│  Offering * (prefilled when from offering context)               │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │ Haircut                                            [▼]   │   │
│  └──────────────────────────────────────────────────────────┘   │
│                                                                  │
│  Rule Type *                                                     │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │ [FLAT ▼]   FLAT | TIME_BASED | CAPACITY                   │   │
│  └──────────────────────────────────────────────────────────┘   │
│                                                                  │
│  Price *           Currency *                                     │
│  ┌──────────────┐  ┌──────────────┐                              │
│  │ 25.00        │  │ USD          │                              │
│  └──────────────┘  └──────────────┘                              │
│                                                                  │
│  Variant (optional)         Resource (optional)                   │
│  ┌──────────────────────┐  ┌──────────────────────┐              │
│  │ Premium        [▼]   │  │ Dr. Jane       [▼]   │              │
│  └──────────────────────┘  └──────────────────────┘              │
│  Variants from same offering. Resources from tenant.              │
│                        [Cancel]  [Create Pricing Rule]            │
└─────────────────────────────────────────────────────────────────┘
```

- **Price:** string, decimal, ≥ 0.
- **Currency:** 3 chars (USD, INR, etc.).
- **Variant / Resource:** optional; dropdowns from `GET /offerings/:id/variants` and `GET /resources`.

---

### 5.3 Pricing rule card

```
┌─────────────────────────────┐
│  [FLAT]  $25.00 USD         │
│  ─────────────────────────  │
│  Variant: Premium           │
│  [View] [Edit] [Delete]     │
└─────────────────────────────┘
```

---

### 5.4 Pricing in offering detail

In offering detail, the **Pricing** block can list rules and link to edit:

```
┌─ Pricing (2) ───────────────────────────────────────────────────┐
│  FLAT  $25.00 USD  (Variant: Premium)          [Edit] [Delete]   │
│  FLAT  $15.00 USD  (base)                      [Edit] [Delete]   │
│                                            [+ Add pricing rule]  │
└─────────────────────────────────────────────────────────────────┘
```

---

## 6. Errors

| Status | Error             | When                                      |
|--------|-------------------|-------------------------------------------|
| 400    | validation_error  | Invalid body or path params               |
| 400    | invalid_tenant_id | Invalid tenant ID                         |
| 400    | invalid_offering_id | Invalid offering_id (List)              |
| 400    | invalid_rule_id   | Invalid rule_id (Get/Update/Delete)       |
| 400    | creation_failed   | Create failed (offering, variant, resource, price, DB) |
| 400    | update_failed     | Update failed                             |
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
final url = ApiPaths.pricingRules(tenantId);
// POST .../tenants/{id}/catalog/pricing-rules
// Body: { "offering_id", "variant_id?", "resource_id?", "price", "currency", "rule_type" }

// List by offering
final url = ApiPaths.offeringPricingRules(tenantId, offeringId);
// GET .../tenants/{id}/catalog/offerings/{offeringId}/pricing-rules

// Get one
final url = ApiPaths.pricingRule(tenantId, ruleId);
// GET .../tenants/{id}/catalog/pricing-rules/{ruleId}

// Update
final url = ApiPaths.pricingRule(tenantId, ruleId);
// PUT .../tenants/{id}/catalog/pricing-rules/{ruleId}
// Body: { "variant_id?", "resource_id?", "price?", "currency?", "rule_type?" }

// Delete
final url = ApiPaths.pricingRule(tenantId, ruleId);
// DELETE .../tenants/{id}/catalog/pricing-rules/{ruleId}

// In offering detail
// GET .../offerings/{offeringId}/detail  → response.pricing_rules
```

---

**Last updated:** 2024-01
