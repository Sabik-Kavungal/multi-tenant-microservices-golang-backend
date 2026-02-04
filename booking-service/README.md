# Booking Service

Production-grade **Booking microservice** for the multi-tenant Smart Service Booking Platform (clinic, salon, car service, bus booking, etc.). Handles **creating bookings**, **lifecycle management**, and **tenant isolation**. No payment, queue, notifications, or AI. Same layout and patterns as catalog-service; no external client.

---

## Tech Stack

- **Language:** Go (Golang)
- **Architecture:** Clean Architecture (handler → service → repository; matches catalog-service)
- **API:** REST
- **Auth:** Kong API Gateway (JWT validated; `X-Tenant-ID`, `X-User-ID` forwarded)
- **Database:** PostgreSQL (`booking` schema, `booking.bookings` table)
- **Container:** Docker

---

## Booking Lifecycle

```
CREATED → CONFIRMED → COMPLETED
            ↓
         CANCELLED
```

- **CREATED** – initial state on create
- **CONFIRMED** – (reserved for future /confirm endpoint)
- **COMPLETED** – via `PUT /bookings/:id/complete`
- **CANCELLED** – via `PUT /bookings/:id/cancel`

Cancel and Complete are allowed only from `CREATED` or `CONFIRMED`.

---

## Booking Types

| Type   | Use case        | From request; TIME needs `booking_date` + `start_time` |
|--------|-----------------|--------------------------------------------------------|
| TIME   | Clinic, salon   | `booking_date`, `start_time`, `end_time`               |
| TOKEN  | Queue-based     | Optional time fields; queue elsewhere                  |
| SEAT   | Bus, class      | Optional time fields; capacity elsewhere               |

---

## API Endpoints

All under `/api/v1`. Booking routes require **JWT** (Kong) and headers **`X-Tenant-ID`**, **`X-User-ID`**.

| Method | Path                      | Description                    |
|--------|---------------------------|--------------------------------|
| GET    | `/health`                 | Health check (no auth)         |
| POST   | `/bookings`               | Create booking                 |
| GET    | `/bookings`               | List bookings (tenant-scoped)  |
| GET    | `/bookings/:id`           | Get booking by ID              |
| PUT    | `/bookings/:id/cancel`    | Cancel booking                 |
| PUT    | `/bookings/:id/complete`  | Mark booking completed         |

### Create booking (POST /bookings)

**Body:**

```json
{
  "service_id": "uuid (required)",
  "booking_type": "TIME | TOKEN | SEAT (required)",
  "booking_date": "2006-01-02 (required for TIME)",
  "start_time": "HH:MM or HH:MM:SS (required for TIME)",
  "end_time": "HH:MM or HH:MM:SS (optional)",
  "quantity": 1
}
```

- `service_id` and `booking_type` are required. `booking_type` must be TIME, TOKEN, or SEAT.
- For **TIME**: `booking_date` and `start_time` are required.
- For **TOKEN** / **SEAT**: time fields are optional.

### List (GET /bookings)

Query: `limit` (default 50, max 100), `offset` (default 0).

Response: `{ "success": true, "data": { "items": [...], "total": N }, "error": null }`

---

## Security and Behaviour

- **Tenant ID** and **User ID** from request headers (set by Kong from JWT). No cross-tenant access.
- One service = one DB schema: `booking.bookings`.

---

## Folder Structure (matches catalog-service; no client)

```
booking-service/
├── main.go
├── config/
│   └── config.go           # Load: PORT, DATABASE_URL
├── internal/
│   ├── dto/
│   │   ├── response.go     # Success, Fail (ApiResponse)
│   │   └── booking_dto.go  # CreateBookingRequest, BookingResponse, BookingToResponse
│   ├── model/
│   │   └── booking.go
│   ├── repository/
│   │   ├── db.go           # NewPostgresDB
│   │   └── booking_repository.go
│   ├── service/booking_service.go
│   ├── handler/booking_handler.go
│   └── middleware/tenant_middleware.go
├── routes/routes.go
├── migrations/001_create_bookings.sql
├── docs/
│   ├── BOOKING_API_DOCUMENTATION.md   # Full request/response JSON, cURL
│   └── BOOKING_UI_CONCEPT.md          # UI screens, flows, API mapping
├── Dockerfile
└── README.md
```

---

## Environment

| Variable       | Description                  | Default                  |
|----------------|------------------------------|--------------------------|
| `PORT`         | HTTP port                    | `8084`                   |
| `DATABASE_URL` | PostgreSQL connection string | required                 |
| `ENVIRONMENT`  | `development` / `production` | `development`            |

---

## Run locally (Docker)

From repo root:

```bash
docker compose up -d postgres
docker compose up -d booking-service
```

Migration `003_booking_schema.sql` is applied when Postgres is first initialized. For an **existing** DB, run `booking-service/migrations/001_create_bookings.sql` manually.

---

## Kong

Booking is exposed via Kong at `/api/v1/bookings` with JWT and a pre-function that sets `X-User-ID` and `X-Tenant-ID`. The service trusts these headers when `TenantContextMiddleware` is applied.

---

## Design Notes

- **Repository:** DB only. All queries are tenant-scoped. Same pattern as catalog-service.
- **Service:** Business rules only (booking_type validation, TIME rules). Uses `ErrBadRequest` and `ErrNotFound` for HTTP mapping.
- **Handler:** HTTP only; reads tenant/user from context set by middleware.
