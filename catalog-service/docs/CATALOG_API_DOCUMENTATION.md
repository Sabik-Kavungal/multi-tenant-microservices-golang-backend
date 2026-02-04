# Catalog Service API

Base URL: `http://localhost:8083/api/v1` (or your gateway URL)

All endpoints except `/health` require the **X-Tenant-ID** header (UUID from JWT, set by Kong).

---

## Response format

```json
{
  "success": true,
  "data": { ... },
  "error": null
}
```

Error:

```json
{
  "success": false,
  "data": null,
  "error": "Human-readable message"
}
```

---

## Health

**GET** `/health` — no auth

**Response 200**
```json
{
  "success": true,
  "data": {
    "status": "healthy",
    "service": "catalog-service"
  },
  "error": null
}
```

---

## Categories

### Create category

**POST** `/categories`  
**Headers:** `X-Tenant-ID: <uuid>`, `Content-Type: application/json`

**JSON body**
```json
{
  "name": "Consultation",
  "is_active": true
}
```

| Field      | Type   | Required | Rules              |
|-----------|--------|----------|--------------------|
| name      | string | yes      | 1–100 chars        |
| is_active | bool   | no       | default: true      |

**Response 201**
```json
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "tenant_id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
    "name": "Consultation",
    "is_active": true,
    "created_at": "2025-01-24T10:00:00Z"
  },
  "error": null
}
```

---

### List categories

**GET** `/categories`  
**Headers:** `X-Tenant-ID: <uuid>`  
**Query:** `is_active` (optional) — `true` | `false`

**Response 200**
```json
{
  "success": true,
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "tenant_id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
      "name": "Consultation",
      "is_active": true,
      "created_at": "2025-01-24T10:00:00Z"
    }
  ],
  "error": null
}
```

---

### Update category

**PUT** `/categories/:id`  
**Headers:** `X-Tenant-ID: <uuid>`, `Content-Type: application/json`

**JSON body** (all optional)
```json
{
  "name": "Consultations",
  "is_active": false
}
```

| Field      | Type   | Required | Rules              |
|-----------|--------|----------|--------------------|
| name      | string | no       | 1–100 chars        |
| is_active | bool   | no       |                    |

**Response 200** — same shape as Create `data`.

---

### Delete category

**DELETE** `/categories/:id`  
**Headers:** `X-Tenant-ID: <uuid>`

Fails if the category has any services. Soft delete (sets `is_active = false`).

**Response 200**
```json
{
  "success": true,
  "data": { "message": "category deleted" },
  "error": null
}
```

---

## Services

### Create service

**POST** `/services`  
**Headers:** `X-Tenant-ID: <uuid>`, `Content-Type: application/json`

**JSON body**
```json
{
  "category_id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "General Check-up",
  "description": "30 min appointment",
  "booking_type": "TIME",
  "duration_minutes": 30,
  "capacity": null,
  "price": 50.00,
  "is_active": true
}
```

| Field             | Type   | Required | Rules                                      |
|------------------|--------|----------|--------------------------------------------|
| category_id      | uuid   | yes      | must exist and belong to tenant            |
| name             | string | yes      | 1–150 chars                                |
| description      | string | no       |                                            |
| booking_type     | string | yes      | `TIME` \| `TOKEN` \| `SEAT`                |
| duration_minutes | int    | cond.    | required and > 0 when `booking_type=TIME`  |
| capacity         | int    | cond.    | required and > 0 when `TOKEN` or `SEAT`    |
| price            | number | yes      | ≥ 0                                        |
| is_active        | bool   | no       | default: true                              |

**Example: TOKEN**
```json
{
  "category_id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Queue Ticket",
  "booking_type": "TOKEN",
  "capacity": 100,
  "price": 5.00
}
```

**Example: SEAT**
```json
{
  "category_id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Seat A1",
  "booking_type": "SEAT",
  "capacity": 1,
  "price": 25.00
}
```

**Response 201**
```json
{
  "success": true,
  "data": {
    "id": "660e8400-e29b-41d4-a716-446655440001",
    "tenant_id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
    "category_id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "General Check-up",
    "description": "30 min appointment",
    "booking_type": "TIME",
    "duration_minutes": 30,
    "capacity": null,
    "price": 50.00,
    "is_active": true,
    "created_at": "2025-01-24T10:00:00Z"
  },
  "error": null
}
```

---

### List services

**GET** `/services`  
**Headers:** `X-Tenant-ID: <uuid>`  
**Query:** `category_id` (uuid, optional), `is_active` (optional) — `true` | `false`

**Response 200**
```json
{
  "success": true,
  "data": [
    {
      "id": "660e8400-e29b-41d4-a716-446655440001",
      "tenant_id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
      "category_id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "General Check-up",
      "description": "30 min appointment",
      "booking_type": "TIME",
      "duration_minutes": 30,
      "capacity": null,
      "price": 50.00,
      "is_active": true,
      "created_at": "2025-01-24T10:00:00Z"
    }
  ],
  "error": null
}
```

---

### Get service

**GET** `/services/:id`  
**Headers:** `X-Tenant-ID: <uuid>`

**Response 200** — same `data` shape as in Create/List.

---

### Update service

**PUT** `/services/:id`  
**Headers:** `X-Tenant-ID: <uuid>`, `Content-Type: application/json`

**JSON body** (all optional)
```json
{
  "category_id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "General Check-up (Extended)",
  "description": "45 min",
  "booking_type": "TIME",
  "duration_minutes": 45,
  "capacity": null,
  "price": 75.00,
  "is_active": true
}
```

Same validation as Create for `booking_type`, `duration_minutes`, `capacity`, `price`.

**Response 200** — same `data` shape as Create.

---

### Delete service

**DELETE** `/services/:id`  
**Headers:** `X-Tenant-ID: <uuid>`

Soft delete (sets `is_active = false`).

**Response 200**
```json
{
  "success": true,
  "data": { "message": "service deleted" },
  "error": null
}
```

---

## HTTP status codes

| Code | Meaning                         |
|------|---------------------------------|
| 200  | OK                              |
| 201  | Created                         |
| 400  | Bad request (validation)        |
| 401  | Unauthorized (missing/invalid X-Tenant-ID) |
| 404  | Not found                       |
| 500  | Internal server error           |

---

## cURL examples

**Create category**
```bash
curl -X POST "http://localhost:8083/api/v1/categories" \
  -H "X-Tenant-ID: 7c9e6679-7425-40de-944b-e07fc1f90ae7" \
  -H "Content-Type: application/json" \
  -d '{"name":"Consultation","is_active":true}'
```

**Create service (TIME)**
```bash
curl -X POST "http://localhost:8083/api/v1/services" \
  -H "X-Tenant-ID: 7c9e6679-7425-40de-944b-e07fc1f90ae7" \
  -H "Content-Type: application/json" \
  -d '{"category_id":"550e8400-e29b-41d4-a716-446655440000","name":"General Check-up","booking_type":"TIME","duration_minutes":30,"price":50}'
```
