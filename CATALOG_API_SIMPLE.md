# Catalog API – Simple Reference

**Base:** `GET/POST/PUT/DELETE /api/v1/tenants/:id/catalog/...`  
**Auth:** `Authorization: Bearer <token>`

**Roles:** ADMIN & SUPER_ADMIN = full CRUD. STAFF & CUSTOMER = read only (GET, List).

---

## 1. Categories

| Method | Path | Body (create/update) |
|--------|------|----------------------|
| POST | `/categories` | `name`, `code` (required); `icon`, `color`, `sort_order`, `is_active` |
| GET | `/categories` | — |
| GET | `/categories/:category_id` | — |
| PUT | `/categories/:category_id` | same as create, all optional |
| DELETE | `/categories/:category_id` | — |

**Create example:** `{"name":"Hair","code":"HAIR","is_active":true}`

---

## 2. Offerings (main service)

| Method | Path | Body (create/update) |
|--------|------|----------------------|
| POST | `/offerings` | `category_id`, `name`, `booking_type` (TIME\|TOKEN\|SEAT); `description`, `duration_minutes`, `capacity`, `requires_resource`, `metadata`, `is_active` |
| GET | `/offerings` | Query: `page`, `page_size`, `category_id`, `is_active` |
| GET | `/offerings/:offering_id` | — |
| GET | `/offerings/:offering_id/detail` | — (includes resources, variants, pricing, availability) |
| PUT | `/offerings/:offering_id` | same as create, all optional |
| DELETE | `/offerings/:offering_id` | — |

**Create example:** `{"category_id":"...","name":"Haircut","booking_type":"TIME","duration_minutes":30,"is_active":true}`

---

## 3. Resources

| Method | Path | Body (create/update) |
|--------|------|----------------------|
| POST | `/resources` | `resource_type` (PERSON\|VEHICLE\|ROOM), `name`; `metadata`, `is_active` |
| GET | `/resources` | Query: `page`, `page_size`, `resource_type`, `is_active` |
| GET | `/resources/:resource_id` | — |
| PUT | `/resources/:resource_id` | same, all optional |
| DELETE | `/resources/:resource_id` | — |
| POST | `/offerings/:offering_id/resources` | `{"resource_ids":["uuid",...]}` |
| DELETE | `/offerings/:offering_id/resources/:resource_id` | — |

**Create example:** `{"resource_type":"PERSON","name":"Dr. Jane","is_active":true}`

---

## 4. Variants

| Method | Path | Body (create/update) |
|--------|------|----------------------|
| POST | `/variants` | `offering_id`, `name`; `metadata` |
| GET | `/offerings/:offering_id/variants` | — |
| GET | `/variants/:variant_id` | — |
| PUT | `/variants/:variant_id` | `name`, `metadata` |
| DELETE | `/variants/:variant_id` | — |

**Create example:** `{"offering_id":"...","name":"Premium"}`

---

## 5. Pricing rules

| Method | Path | Body (create/update) |
|--------|------|----------------------|
| POST | `/pricing-rules` | `offering_id`, `price`, `currency`, `rule_type` (FLAT\|TIME_BASED\|CAPACITY); `variant_id`, `resource_id` |
| GET | `/offerings/:offering_id/pricing-rules` | — |
| GET | `/pricing-rules/:rule_id` | — |
| PUT | `/pricing-rules/:rule_id` | `variant_id`, `resource_id`, `price`, `currency`, `rule_type` |
| DELETE | `/pricing-rules/:rule_id` | — |

**Create example:** `{"offering_id":"...","price":"25.00","currency":"USD","rule_type":"FLAT"}`

---

## 6. Availability rules

| Method | Path | Body (create/update) |
|--------|------|----------------------|
| POST | `/availability-rules` | `offering_id`, `day_of_week` (0–6); `start_time`, `end_time`, `max_bookings`, `slot_size_minutes` |
| GET | `/offerings/:offering_id/availability-rules` | — |
| GET | `/availability-rules/:rule_id` | — |
| PUT | `/availability-rules/:rule_id` | `day_of_week`, `start_time`, `end_time`, `max_bookings`, `slot_size_minutes` |
| DELETE | `/availability-rules/:rule_id` | — |

**Note:** One rule per `(offering_id, day_of_week)`. `day_of_week`: 0=Sun … 6=Sat.

**Create example:** `{"offering_id":"...","day_of_week":1,"start_time":"09:00","end_time":"17:00","slot_size_minutes":30}`

---

## 7. UI (short)

- **Categories:** List (cards) → Create/Edit form (name, code, icon, color).
- **Offerings:** List (filter by category) → Create/Edit form (category, name, booking_type, duration, capacity, requires_resource) → **Detail** (resources, variants, pricing, availability).
- **Resources:** List (filter by type) → Create/Edit form (type, name). Assign from offering detail.
- **Variants, Pricing, Availability:** Manage from **offering detail**; each has List + Add/Edit/Delete.

---

## 8. Errors (common)

| Status | `error` | When |
|--------|---------|------|
| 400 | `validation_error` | Bad body or params |
| 400 | `creation_failed`, `update_failed` | Create/update failed (see `message`) |
| 404 | `not_found`, `list_failed`, `delete_failed` | Resource missing or wrong tenant |

---

## 9. Flutter paths (short)

```
catalogBase(tenantId) = /api/v1/tenants/$tenantId/catalog

categories     → /categories
category(id)   → /categories/$id
offerings      → /offerings
offering(id)   → /offerings/$id
offeringDetail(id) → /offerings/$id/detail
resources      → /resources
resource(id)   → /resources/$id
offeringResources(offeringId) → /offerings/$offeringId/resources
variants       → /variants
variant(id)    → /variants/$id
offeringVariants(offeringId)  → /offerings/$offeringId/variants
pricingRules   → /pricing-rules
pricingRule(id)→ /pricing-rules/$id
offeringPricingRules(offeringId) → /offerings/$offeringId/pricing-rules
availabilityRules   → /availability-rules
availabilityRule(id)→ /availability-rules/$id
offeringAvailabilityRules(offeringId) → /offerings/$offeringId/availability-rules
```
