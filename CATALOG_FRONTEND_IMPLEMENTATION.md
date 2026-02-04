# Catalog Service – Frontend Implementation Guide

Full guide to connect and implement the Catalog API in the frontend: diagrams, data flow, and feature-by-feature steps.

**Base:** `/api/v1/tenants/:id/catalog` · **Auth:** `Authorization: Bearer <token>`

---

## 1. Diagrams

### 1.1 Entity relationship

```
                    ┌─────────────┐
                    │  CATEGORY   │
                    │ name, code  │
                    └──────┬──────┘
                           │ 1
                           │
                           │ N
              ┌────────────▼────────────┐
              │      OFFERING           │
              │ (main service/product)  │
              │ category_id, name,      │
              │ booking_type, duration  │
              └────┬────┬────┬────┬─────┘
                   │    │    │    │
         ┌─────────┘    │    │    └─────────┐
         │              │    │              │
    N    │         N    │    │    N         │   N
┌───▼────▼──┐  ┌──▼────▼──┐ │  ┌─▼─────┐  ┌─▼──────────┐
│ RESOURCES │  │ VARIANTS │ │  │PRICING│  │ AVAILABILITY│
│ (M:N via  │  │ (1 per   │ │  │ RULES │  │  RULES      │
│ assign)   │  │ offering)│ │  │(1 per │  │ (1 per day  │
│           │  │          │ │  │offer) │  │  per offer) │
└───────────┘  └──────────┘ │  └───────┘  └─────────────┘
  PERSON,                    │
  VEHICLE,                   └──► variant_id, resource_id
  ROOM                         (optional on pricing)
```

**Mermaid (if your viewer supports it):**

```mermaid
erDiagram
    CATEGORY ||--o{ OFFERING : has
    OFFERING ||--o{ VARIANT : has
    OFFERING ||--o{ PRICING_RULE : has
    OFFERING ||--o{ AVAILABILITY_RULE : has
    OFFERING }o--o{ RESOURCE : "assigned to"
    VARIANT ||--o| PRICING_RULE : "optional"
    RESOURCE ||--o| PRICING_RULE : "optional"

    CATEGORY { uuid id string name string code }
    OFFERING { uuid id uuid category_id string name string booking_type }
    RESOURCE { uuid id string resource_type string name }
    VARIANT { uuid id uuid offering_id string name }
    PRICING_RULE { uuid id uuid offering_id string price string rule_type }
    AVAILABILITY_RULE { uuid id uuid offering_id int day_of_week }
```

---

### 1.2 Implementation order (what to create first)

```
  Step 1          Step 2           Step 3              Step 4
  ───────         ───────          ───────             ───────
  Categories      Resources        Offerings           Per-Offering
  (no deps)       (no deps)        (needs category)    (needs offering)

  ┌──────────┐    ┌──────────┐     ┌──────────┐       ┌──────────────┐
  │ Category │    │ Resource │     │ Offering │       │ Variants     │
  │  (list,  │    │ (list,   │     │ (list,   │       │ Pricing      │
  │  form)   │    │  form)   │     │  form,   │──────►│ Availability │
  └──────────┘    └────┬─────┘     │  detail) │       │ Resources    │
       │               │           └────┬─────┘       │ (assign)     │
       │               │                │             └──────────────┘
       └───────────────┴────────────────┘
                    used when creating
                    / editing offering
```

**Order:** Categories, Resources → Offerings → Variants, Pricing, Availability, Resource assignment (all from Offering Detail).

---

### 1.3 UI → API flow

```
┌─────────────────────────────────────────────────────────────────────────────┐
│  CATALOG SCREENS                        │  API CALLS                         │
├─────────────────────────────────────────┼────────────────────────────────────┤
│  Catalog Home / Tabs                    │  GET /categories                   │
│  [Categories] [Offerings] [Resources]   │  GET /offerings?category_id=       │
│                                         │  GET /resources                    │
├─────────────────────────────────────────┼────────────────────────────────────┤
│  Categories List                        │  GET /categories                   │
│  [Card] [Card] [+ Add]                  │  POST /categories                  │
│  Category Form (Create/Edit)            │  GET /categories/:id               │
│                                         │  PUT /categories/:id, DELETE       │
├─────────────────────────────────────────┼────────────────────────────────────┤
│  Offerings List (filter by category)    │  GET /offerings?category_id=       │
│  [Card] [Card] [+ Add]  [Category ▼]    │  POST /offerings                   │
│  Offering Form (Create/Edit)            │  GET /offerings/:id                │
│  - category_id from GET /categories     │  PUT /offerings/:id, DELETE        │
├─────────────────────────────────────────┼────────────────────────────────────┤
│  Offering Detail (HUB)                  │  GET /offerings/:id/detail         │
│  ┌─ Resources ─────────────────────┐   │  (returns: offering + resources +   │
│  │  [List] [+ Assign] [Unassign]   │   │    variants + pricing_rules +       │
│  └─────────────────────────────────┘   │    availability_rules)              │
│  ┌─ Variants ──────────────────────┐   │  POST /offerings/:id/resources      │
│  │  [List] [+ Add] [Edit] [Delete]  │   │  DELETE /offerings/:id/resources/:r │
│  └─────────────────────────────────┘   │  GET/POST /offerings/:id/variants   │
│  ┌─ Pricing ───────────────────────┐   │  GET/POST /offerings/:id/           │
│  │  [List] [+ Add] [Edit] [Delete]  │   │    pricing-rules                    │
│  └─────────────────────────────────┘   │  GET/POST /offerings/:id/           │
│  ┌─ Availability ──────────────────┐   │    availability-rules               │
│  │  [List] [+ Add] [Edit] [Delete]  │   │  (+ global /variants, /pricing-rules,│
│  └─────────────────────────────────┘   │   /availability-rules for CRUD)     │
├─────────────────────────────────────────┼────────────────────────────────────┤
│  Resources List                         │  GET /resources                    │
│  [Card] [Card] [+ Add] [Type ▼]         │  POST /resources                   │
│  Resource Form                          │  GET /resources/:id                │
│  (Assign to offering from Detail)       │  PUT, DELETE                       │
└─────────────────────────────────────────┴────────────────────────────────────┘
```

---

## 2. Full implementation by feature

### 2.1 Setup

- **Base URL:** `http://localhost:8000` or `http://localhost:8083` (catalog-service).
- **Tenant ID:** From route or context, e.g. `/tenants/:id/catalog` → `id`.
- **Headers:** `Authorization: Bearer <token>`, `Content-Type: application/json`.
- **Catalog base path:** `catalogBase = /api/v1/tenants/${tenantId}/catalog`.

---

### 2.2 Categories

**Screens:** List, Create form, Edit form.

**APIs:**

| Action     | Method | Path                     | Body (create)                          |
|------------|--------|--------------------------|----------------------------------------|
| List       | GET    | `catalogBase/categories` | —                                      |
| Create     | POST   | `catalogBase/categories` | `name`, `code`; `icon`, `color`, `is_active` |
| Get        | GET    | `catalogBase/categories/:id` | —                                  |
| Update     | PUT    | `catalogBase/categories/:id` | same as create, all optional      |
| Delete     | DELETE | `catalogBase/categories/:id` | —                                 |

**Implementation:**
1. List: on screen load, `GET /categories` → show cards. Use for Offering form **category** dropdown.
2. Create: form → `POST /categories` → on success go to list or stay and reset.
3. Edit: `GET /categories/:id` → prefill form → `PUT /categories/:id`.
4. Delete: confirm → `DELETE /categories/:id` → refresh list.

**Create example:** `{"name":"Hair","code":"HAIR","is_active":true}`

---

### 2.3 Resources

**Screens:** List, Create form, Edit form. **Assign** is from Offering Detail.

**APIs:**

| Action   | Method | Path                                      | Body (create)                                    |
|----------|--------|-------------------------------------------|--------------------------------------------------|
| List     | GET    | `catalogBase/resources`                   | Query: `page`, `page_size`, `resource_type`, `is_active` |
| Create   | POST   | `catalogBase/resources`                   | `resource_type` (PERSON\|VEHICLE\|ROOM), `name`; `metadata`, `is_active` |
| Get      | GET    | `catalogBase/resources/:id`               | —                                                |
| Update   | PUT    | `catalogBase/resources/:id`               | same, optional                                   |
| Delete   | DELETE | `catalogBase/resources/:id`               | —                                                |
| Assign   | POST   | `catalogBase/offerings/:oid/resources`    | `{"resource_ids":["uuid",...]}`                  |
| Unassign | DELETE | `catalogBase/offerings/:oid/resources/:rid` | —                                              |

**Implementation:**
1. List: `GET /resources` (optional filters) → cards. Reuse this list in **Offering Detail → Assign resources** (multi-select or checkboxes).
2. Create: form → `POST /resources`.
3. Assign: from Detail, pick from `GET /resources` → `POST /offerings/:id/resources` with selected `resource_ids`. Unassign: `DELETE /offerings/:id/resources/:rid`.

**Create example:** `{"resource_type":"PERSON","name":"Dr. Jane","is_active":true}`

---

### 2.4 Offerings (main service)

**Screens:** List, Create form, Edit form, **Detail** (hub for resources, variants, pricing, availability).

**APIs:**

| Action | Method | Path                             | Body (create) |
|--------|--------|----------------------------------|---------------|
| List   | GET    | `catalogBase/offerings`          | `page`, `page_size`, `category_id`, `is_active` |
| Create | POST   | `catalogBase/offerings`          | `category_id`, `name`, `booking_type`; `description`, `duration_minutes`, `capacity`, `requires_resource`, `metadata`, `is_active` |
| Get    | GET    | `catalogBase/offerings/:id`      | —             |
| Detail | GET    | `catalogBase/offerings/:id/detail` | —           |
| Update | PUT    | `catalogBase/offerings/:id`      | same, optional |
| Delete | DELETE | `catalogBase/offerings/:id`      | —             |

**Implementation:**
1. **List:** `GET /offerings` (with `category_id` filter from dropdown). Cards: name, category, booking_type, duration. Tap → Detail.
2. **Create:** Load `GET /categories` for dropdown. Form: `category_id`, `name`, `booking_type` (TIME|TOKEN|SEAT), `duration_minutes`, `capacity`, `requires_resource`, etc. → `POST /offerings`. On success → go to Detail or List.
3. **Detail:** `GET /offerings/:id/detail`. Response includes `resources`, `variants`, `pricing_rules`, `availability_rules`. Use these to render the four sections. Each section has Add/Edit/Delete that call the APIs below.
4. **Edit:** `GET /offerings/:id` → form → `PUT /offerings/:id`.

**Create example:** `{"category_id":"...","name":"Haircut","booking_type":"TIME","duration_minutes":30,"is_active":true}`

---

### 2.5 From Offering Detail: Variants

**APIs:**

| Action | Method | Path                                  | Body (create)              |
|--------|--------|---------------------------------------|----------------------------|
| List   | GET    | `catalogBase/offerings/:oid/variants` | —                          |
| Create | POST   | `catalogBase/variants`                | `offering_id`, `name`; `metadata` |
| Get    | GET    | `catalogBase/variants/:id`            | —                          |
| Update | PUT    | `catalogBase/variants/:id`            | `name`, `metadata`         |
| Delete | DELETE | `catalogBase/variants/:id`            | —                          |

**Implementation:**
- **Detail:** Use `detail.variants` or `GET /offerings/:id/variants`. Show list; Add opens form with `offering_id` = current offering. Create: `POST /variants` with `{"offering_id":"...","name":"Premium"}`. Edit/Delete use `/variants/:id`.

---

### 2.6 From Offering Detail: Pricing rules

**APIs:**

| Action | Method | Path                                          | Body (create) |
|--------|--------|-----------------------------------------------|---------------|
| List   | GET    | `catalogBase/offerings/:oid/pricing-rules`    | —             |
| Create | POST   | `catalogBase/pricing-rules`                   | `offering_id`, `price`, `currency`, `rule_type`; `variant_id`, `resource_id` |
| Get    | GET    | `catalogBase/pricing-rules/:id`               | —             |
| Update | PUT    | `catalogBase/pricing-rules/:id`               | `variant_id`, `resource_id`, `price`, `currency`, `rule_type` |
| Delete | DELETE | `catalogBase/pricing-rules/:id`               | —             |

**Implementation:**
- **Detail:** Use `detail.pricing_rules` or `GET /offerings/:id/pricing-rules`. Add: form with `offering_id` prefilled, `price`, `currency`, `rule_type` (FLAT|TIME_BASED|CAPACITY). For `variant_id`/`resource_id` use `detail.variants` and `detail.resources` in dropdowns. Create: `POST /pricing-rules`.

**Create example:** `{"offering_id":"...","price":"25.00","currency":"USD","rule_type":"FLAT"}`

---

### 2.7 From Offering Detail: Availability rules

**APIs:**

| Action | Method | Path                                                | Body (create) |
|--------|--------|-----------------------------------------------------|---------------|
| List   | GET    | `catalogBase/offerings/:oid/availability-rules`     | —             |
| Create | POST   | `catalogBase/availability-rules`                    | `offering_id`, `day_of_week` (0–6); `start_time`, `end_time`, `max_bookings`, `slot_size_minutes` |
| Get    | GET    | `catalogBase/availability-rules/:id`                | —             |
| Update | PUT    | `catalogBase/availability-rules/:id`                | `day_of_week`, `start_time`, `end_time`, `max_bookings`, `slot_size_minutes` |
| Delete | DELETE | `catalogBase/availability-rules/:id`                | —             |

**Rule:** One rule per `(offering_id, day_of_week)`. 0=Sun … 6=Sat.

**Implementation:**
- **Detail:** Use `detail.availability_rules` or `GET /offerings/:id/availability-rules`. Add: `offering_id` prefilled, `day_of_week` dropdown — **only show days that don’t already have a rule**. `start_time`, `end_time` (HH:MM), `max_bookings`, `slot_size_minutes`. Create: `POST /availability-rules`.

**Create example:** `{"offering_id":"...","day_of_week":1,"start_time":"09:00","end_time":"17:00","slot_size_minutes":30}`

---

### 2.8 From Offering Detail: Assign resources

- **List assigned:** `detail.resources`.
- **Assign:** `POST /offerings/:id/resources` with `{"resource_ids":["uuid1","uuid2"]}`. Resource list from `GET /resources` (or cached). Multi-select, then submit.
- **Unassign:** `DELETE /offerings/:id/resources/:resource_id` per resource.

---

## 3. End-to-end: “Add new service” flow

```
1. Ensure Category exists
   → GET /categories → if empty, POST /categories {name, code}

2. (Optional) Ensure Resources exist (for assign later)
   → GET /resources → if needed, POST /resources {resource_type, name}

3. Create Offering
   → POST /offerings {category_id, name, booking_type, duration_minutes, ...}
   → response.id = offeringId

4. Open Offering Detail
   → GET /offerings/:offeringId/detail

5. On Detail, add (in any order):
   · Variants:    POST /variants {offering_id, name}
   · Pricing:     POST /pricing-rules {offering_id, price, currency, rule_type}
   · Availability: POST /availability-rules {offering_id, day_of_week, start_time, end_time, slot_size_minutes}
   · Resources:   POST /offerings/:id/resources {resource_ids: [...]}
```

---

## 4. Data flow and state

- **Categories:** Fetch once for nav/filters and for Offering form; invalidate after Create/Update/Delete.
- **Resources:** List for Resources screen and for Offering Detail “Assign”; invalidate after Create/Update/Delete.
- **Offerings:** List depends on `category_id` filter; invalidate after Create/Update/Delete.
- **Detail:** After any change in Variants, Pricing, Availability, or Resources (assign/unassign), either:
  - refetch `GET /offerings/:id/detail`, or
  - update local state from the response of the Create/Update/Delete/Assign/Unassign call.

---

## 5. API quick reference (paths under `catalogBase`)

| Entity            | List (by offering)              | Create            | Get        | Update     | Delete     |
|-------------------|----------------------------------|-------------------|------------|------------|------------|
| Categories        | `/categories`                    | `POST /categories`| `/:id`     | `PUT /:id` | `DELETE /:id` |
| Offerings         | `/offerings`                     | `POST /offerings` | `/:id`, `/:id/detail` | `PUT /:id` | `DELETE /:id` |
| Resources         | `/resources`                     | `POST /resources` | `/:id`     | `PUT /:id` | `DELETE /:id` |
| Assign resources  | (in `detail`)                    | `POST /offerings/:oid/resources` | — | —          | `DELETE /offerings/:oid/resources/:rid` |
| Variants          | `/offerings/:oid/variants`       | `POST /variants`  | `/variants/:id` | `PUT /variants/:id` | `DELETE /variants/:id` |
| Pricing           | `/offerings/:oid/pricing-rules`  | `POST /pricing-rules` | `/pricing-rules/:id` | `PUT /pricing-rules/:id` | `DELETE /pricing-rules/:id` |
| Availability      | `/offerings/:oid/availability-rules` | `POST /availability-rules` | `/availability-rules/:id` | `PUT /availability-rules/:id` | `DELETE /availability-rules/:id` |

Full request/response shapes: see **CATALOG_API_SIMPLE.md**.

---

## 6. Errors

| Status | `error`            | Action                          |
|--------|--------------------|---------------------------------|
| 400    | `validation_error` | Check required fields and types |
| 400    | `creation_failed`, `update_failed` | Show `message`; often invalid FK (e.g. wrong category, offering, variant) |
| 404    | `not_found`, `list_failed`, `delete_failed` | Resource missing or wrong tenant |

---

## 7. Flutter path helpers

```dart
String catalogBase(String tenantId) => '/api/v1/tenants/$tenantId/catalog';

// Categories
String categories(String t) => '${catalogBase(t)}/categories';
String category(String t, String id) => '${catalogBase(t)}/categories/$id';

// Offerings
String offerings(String t) => '${catalogBase(t)}/offerings';
String offering(String t, String id) => '${catalogBase(t)}/offerings/$id';
String offeringDetail(String t, String id) => '${catalogBase(t)}/offerings/$id/detail';

// Resources
String resources(String t) => '${catalogBase(t)}/resources';
String resource(String t, String id) => '${catalogBase(t)}/resources/$id';
String offeringResources(String t, String oid) => '${catalogBase(t)}/offerings/$oid/resources';
String offeringResource(String t, String oid, String rid) => '${catalogBase(t)}/offerings/$oid/resources/$rid';

// Variants
String variants(String t) => '${catalogBase(t)}/variants';
String variant(String t, String id) => '${catalogBase(t)}/variants/$id';
String offeringVariants(String t, String oid) => '${catalogBase(t)}/offerings/$oid/variants';

// Pricing
String pricingRules(String t) => '${catalogBase(t)}/pricing-rules';
String pricingRule(String t, String id) => '${catalogBase(t)}/pricing-rules/$id';
String offeringPricingRules(String t, String oid) => '${catalogBase(t)}/offerings/$oid/pricing-rules';

// Availability
String availabilityRules(String t) => '${catalogBase(t)}/availability-rules';
String availabilityRule(String t, String id) => '${catalogBase(t)}/availability-rules/$id';
String offeringAvailabilityRules(String t, String oid) => '${catalogBase(t)}/offerings/$oid/availability-rules';
```

---

**Roles:** ADMIN & SUPER_ADMIN = full CRUD. STAFF & CUSTOMER = read only (GET, List).  
**See also:** CATALOG_API_SIMPLE.md for request/response examples.
