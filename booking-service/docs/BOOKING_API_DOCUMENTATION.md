# Booking Service API

Base URL: `http://localhost:8000/api/v1` (via Kong) or `http://localhost:8084/api/v1` (direct)

All endpoints except `/health` require **JWT** in `Authorization: Bearer <token>`. Kong validates JWT and forwards `X-Tenant-ID`, `X-User-ID` to the service.

---

## Response format

**Success:**
```json
{
  "success": true,
  "data": { ... },
  "error": null
}
```

**Error:**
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
    "service": "booking-service"
  },
  "error": null
}
```

---

## Create booking

**POST** `/bookings`  
**Headers:** `Authorization: Bearer <jwt>`, `Content-Type: application/json`

**Request body (full JSON):**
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

| Field         | Type   | Required      | Rules                                      |
|---------------|--------|---------------|--------------------------------------------|
| service_id    | string | yes           | Valid UUID                                 |
| booking_type  | string | yes           | `TIME` \| `TOKEN` \| `SEAT`                |
| booking_date  | string | for TIME      | `YYYY-MM-DD`; required when booking_type=TIME |
| start_time    | string | for TIME      | `HH:MM` or `HH:MM:SS`; required when TIME  |
| end_time      | string | no            | `HH:MM` or `HH:MM:SS`                      |
| quantity      | int    | no            | default 1, min 1                           |

**Example: TIME (clinic/salon) — full body:**
```json
{
  "service_id": "660e8400-e29b-41d4-a716-446655440001",
  "booking_type": "TIME",
  "booking_date": "2025-01-25",
  "start_time": "14:00",
  "end_time": "14:30",
  "quantity": 1
}
```

**Example: TOKEN (queue) — minimal:**
```json
{
  "service_id": "770e8400-e29b-41d4-a716-446655440002",
  "booking_type": "TOKEN",
  "quantity": 2
}
```

**Example: SEAT (bus/class):**
```json
{
  "service_id": "880e8400-e29b-41d4-a716-446655440003",
  "booking_type": "SEAT",
  "booking_date": "2025-01-26",
  "quantity": 1
}
```

**Response 201**
```json
{
  "success": true,
  "data": {
    "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "tenant_id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
    "user_id": "9d8e7f6a-5b4c-3210-9876-543210fedcba",
    "service_id": "660e8400-e29b-41d4-a716-446655440001",
    "booking_type": "TIME",
    "booking_date": "2025-01-25",
    "start_time": "10:00",
    "end_time": "10:30",
    "quantity": 1,
    "status": "CREATED",
    "created_at": "2025-01-24T12:00:00Z",
    "updated_at": "2025-01-24T12:00:00Z"
  },
  "error": null
}
```

**Error 400 (examples):**
```json
{ "success": false, "data": null, "error": "service_id is required" }
{ "success": false, "data": null, "error": "invalid service_id" }
{ "success": false, "data": null, "error": "booking_type is required" }
{ "success": false, "data": null, "error": "booking_type must be TIME, TOKEN, or SEAT" }
{ "success": false, "data": null, "error": "booking_date is required for TIME bookings" }
{ "success": false, "data": null, "error": "start_time is required for TIME bookings" }
```

**Error 401:**
```json
{ "success": false, "data": null, "error": "Missing tenant or user context" }
```

---

## List bookings

**GET** `/bookings`  
**Headers:** `Authorization: Bearer <jwt>`

**Query:**

| Param  | Type | Default | Description        |
|--------|------|---------|--------------------|
| limit  | int  | 50      | 1–100              |
| offset | int  | 0       | Pagination offset  |

**Example:** `GET /bookings?limit=20&offset=0`

**Response 200**
```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
        "tenant_id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
        "user_id": "9d8e7f6a-5b4c-3210-9876-543210fedcba",
        "service_id": "660e8400-e29b-41d4-a716-446655440001",
        "booking_type": "TIME",
        "booking_date": "2025-01-25",
        "start_time": "10:00",
        "end_time": "10:30",
        "quantity": 1,
        "status": "CREATED",
        "created_at": "2025-01-24T12:00:00Z",
        "updated_at": "2025-01-24T12:00:00Z"
      },
      {
        "id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
        "tenant_id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
        "user_id": "9d8e7f6a-5b4c-3210-9876-543210fedcba",
        "service_id": "770e8400-e29b-41d4-a716-446655440002",
        "booking_type": "TOKEN",
        "booking_date": null,
        "start_time": null,
        "end_time": null,
        "quantity": 2,
        "status": "COMPLETED",
        "created_at": "2025-01-23T09:00:00Z",
        "updated_at": "2025-01-23T10:00:00Z"
      }
    ],
    "total": 42
  },
  "error": null
}
```

---

## Get booking by ID

**GET** `/bookings/:id`  
**Headers:** `Authorization: Bearer <jwt>`

**Example:** `GET /bookings/a1b2c3d4-e5f6-7890-abcd-ef1234567890`

**Response 200**
```json
{
  "success": true,
  "data": {
    "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "tenant_id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
    "user_id": "9d8e7f6a-5b4c-3210-9876-543210fedcba",
    "service_id": "660e8400-e29b-41d4-a716-446655440001",
    "booking_type": "TIME",
    "booking_date": "2025-01-25",
    "start_time": "10:00",
    "end_time": "10:30",
    "quantity": 1,
    "status": "CREATED",
    "created_at": "2025-01-24T12:00:00Z",
    "updated_at": "2025-01-24T12:00:00Z"
  },
  "error": null
}
```

**Response 404**
```json
{ "success": false, "data": null, "error": "booking not found" }
```

**Response 400**
```json
{ "success": false, "data": null, "error": "Invalid id" }
```

---

## Cancel booking

**PUT** `/bookings/:id/cancel`  
**Headers:** `Authorization: Bearer <jwt>`  
**Body:** none (or `{}`)

**Example:** `PUT /bookings/a1b2c3d4-e5f6-7890-abcd-ef1234567890/cancel`

**Response 200**
```json
{
  "success": true,
  "data": {
    "message": "booking cancelled"
  },
  "error": null
}
```

**Error 400:**
```json
{ "success": false, "data": null, "error": "can only cancel bookings with status CREATED or CONFIRMED" }
```

**Error 404:**
```json
{ "success": false, "data": null, "error": "booking not found" }
```

---

## Complete booking

**PUT** `/bookings/:id/complete`  
**Headers:** `Authorization: Bearer <jwt>`  
**Body:** none (or `{}`)

**Example:** `PUT /bookings/a1b2c3d4-e5f6-7890-abcd-ef1234567890/complete`

**Response 200**
```json
{
  "success": true,
  "data": {
    "message": "booking completed"
  },
  "error": null
}
```

**Error 400:**
```json
{ "success": false, "data": null, "error": "can only complete bookings with status CREATED or CONFIRMED" }
```

**Error 404:**
```json
{ "success": false, "data": null, "error": "booking not found" }
```

---

## Booking object (data shape)

| Field         | Type   | Description                              |
|---------------|--------|------------------------------------------|
| id            | string | UUID                                     |
| tenant_id     | string | UUID                                     |
| user_id       | string | UUID (who booked)                        |
| service_id    | string | UUID (from Catalog)                      |
| booking_type  | string | `TIME` \| `TOKEN` \| `SEAT`              |
| booking_date  | string | `YYYY-MM-DD` or null                     |
| start_time    | string | `HH:MM` / `HH:MM:SS` or null             |
| end_time      | string | `HH:MM` / `HH:MM:SS` or null             |
| quantity      | int    | Min 1                                    |
| status        | string | `CREATED` \| `CONFIRMED` \| `CANCELLED` \| `COMPLETED` |
| created_at    | string | ISO 8601                                 |
| updated_at    | string | ISO 8601                                 |

---

## Status lifecycle

```
CREATED → CONFIRMED → COMPLETED
            ↓
         CANCELLED
```

- **CREATED** — after POST /bookings  
- **CONFIRMED** — reserved for future /confirm  
- **COMPLETED** — after PUT /bookings/:id/complete (from CREATED or CONFIRMED)  
- **CANCELLED** — after PUT /bookings/:id/cancel (from CREATED or CONFIRMED)

---

## HTTP status codes

| Code | Meaning                    |
|------|----------------------------|
| 200  | OK                         |
| 201  | Created (POST /bookings)   |
| 400  | Bad request (validation)   |
| 401  | Unauthorized (no/invalid JWT or missing X-Tenant-ID / X-User-ID) |
| 404  | Not found                  |
| 500  | Internal server error      |

---

## cURL examples

**Create (TIME):**
```bash
curl -X POST "http://localhost:8000/api/v1/bookings" \
  -H "Authorization: Bearer YOUR_JWT" \
  -H "Content-Type: application/json" \
  -d '{
    "service_id": "660e8400-e29b-41d4-a716-446655440001",
    "booking_type": "TIME",
    "booking_date": "2025-01-25",
    "start_time": "10:00",
    "end_time": "10:30",
    "quantity": 1
  }'
```

**List:**
```bash
curl -X GET "http://localhost:8000/api/v1/bookings?limit=20&offset=0" \
  -H "Authorization: Bearer YOUR_JWT"
```

**Get by ID:**
```bash
curl -X GET "http://localhost:8000/api/v1/bookings/a1b2c3d4-e5f6-7890-abcd-ef1234567890" \
  -H "Authorization: Bearer YOUR_JWT"
```

**Cancel:**
```bash
curl -X PUT "http://localhost:8000/api/v1/bookings/a1b2c3d4-e5f6-7890-abcd-ef1234567890/cancel" \
  -H "Authorization: Bearer YOUR_JWT" \
  -H "Content-Type: application/json" \
  -d '{}'
```

**Complete:**
```bash
curl -X PUT "http://localhost:8000/api/v1/bookings/a1b2c3d4-e5f6-7890-abcd-ef1234567890/complete" \
  -H "Authorization: Bearer YOUR_JWT" \
  -H "Content-Type: application/json" \
  -d '{}'
```
