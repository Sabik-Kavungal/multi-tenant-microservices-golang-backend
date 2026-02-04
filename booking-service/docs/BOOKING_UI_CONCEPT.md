# Booking UI Concept

Concept for a **Booking** UI (web/mobile) that consumes the Booking API. Describes screens, flows, and how each API is used. **No frontend code** — structure and UX only.

---

## Prerequisites

- User is **logged in** (JWT from Auth). Kong forwards `X-Tenant-ID`, `X-User-ID`.
- **Catalog** provides services (and optionally categories). UI calls Catalog to get `service_id` and `booking_type` for the service the user selects.
- **Booking** API is called with that `service_id`, `booking_type`, and (for TIME) date/time.

---

## 1. Screen: Bookings list

**Purpose:** Show the user’s bookings for the tenant.

**API:** `GET /bookings?limit=20&offset=0`

**UI:**
- Table or cards: one row/card per booking.
- Columns/cells: **Service** (from Catalog by `service_id`), **Type** (TIME/TOKEN/SEAT), **Date**, **Time** (if TIME), **Quantity**, **Status** (CREATED, CONFIRMED, CANCELLED, COMPLETED).
- **Status chip/badge:** e.g. green=COMPLETED, grey=CANCELLED, blue=CREATED/CONFIRMED.
- **Actions per row:**
  - **View** → open detail (GET /bookings/:id).
  - **Cancel** (only if CREATED or CONFIRMED) → PUT /bookings/:id/cancel.
  - **Complete** (only if CREATED or CONFIRMED) → PUT /bookings/:id/complete.
- **Pagination:** `limit`/`offset` from `total` in `data`.
- **Filter (client-side or future API):** by `status`, `booking_type`, date range (use `data.items`).

**Data usage:**
- `data.items` → list.
- `data.total` → pagination and “X bookings” label.

---

## 2. Screen: Booking detail

**Purpose:** Show one booking.

**API:** `GET /bookings/:id`

**UI:**
- Header: ID (short) or “Booking #…”, status.
- Block: **Service** (resolve `service_id` via Catalog), **Type**, **Date**, **Start/End time**, **Quantity**, **Created/Updated**.
- Buttons:
  - **Cancel** (if CREATED or CONFIRMED) → `PUT /bookings/:id/cancel`, then refresh or go back to list.
  - **Complete** (if CREATED or CONFIRMED) → `PUT /bookings/:id/complete`, then refresh or go back.

**Data usage:**
- `data` = one booking object; map fields to labels.

---

## 3. Screen: Create booking (form)

**Purpose:** Create a new booking.

**APIs:**
- **Catalog:** `GET /services` (and optionally `GET /categories`) to build a **Service** dropdown. Each option: `id` → `service_id`, and `booking_type` (TIME/TOKEN/SEAT).
- **Booking:** `POST /bookings` with the JSON body below.

**Form fields:**

| Field         | Control          | Required              | When shown / rules                    |
|---------------|------------------|------------------------|---------------------------------------|
| Service       | Dropdown         | yes                    | Options from Catalog; store `service_id`, `booking_type`. |
| Booking type  | Read-only/badge  | —                      | Reflects selected service’s `booking_type`. |
| Date          | Date picker      | if type=TIME           | `YYYY-MM-DD` → `booking_date`.        |
| Start time    | Time picker      | if type=TIME           | `HH:MM` → `start_time`.               |
| End time      | Time picker      | no                     | `HH:MM` → `end_time`.                 |
| Quantity      | Number, min 1    | no (default 1)         | → `quantity`.                         |

**Behavior:**
- On **Service** change: set `booking_type`; if TIME, require Date + Start time; if TOKEN/SEAT, clear or hide date/time (or make optional).
- **Submit** → build JSON and `POST /bookings`.

**Full JSON to send (TIME example):**
```json
{
  "service_id": "<from Catalog service.id>",
  "booking_type": "TIME",
  "booking_date": "2025-01-25",
  "start_time": "10:00",
  "end_time": "10:30",
  "quantity": 1
}
```

**TOKEN (minimal):**
```json
{
  "service_id": "<id>",
  "booking_type": "TOKEN",
  "quantity": 2
}
```

**On success (201):** show `data` (e.g. “Booked: …” with `data.id`, `data.status`), then navigate to detail or list.  
**On 400:** show `error` under the form or near the invalid field.

---

## 4. Flows (high level)

```
┌─────────────────┐     GET /bookings      ┌──────────────────┐
│  Bookings list  │ ◄───────────────────── │  Booking API     │
└────────┬────────┘                        └────────┬─────────┘
         │                                          │
         │ View                                     │ GET /bookings/:id
         ▼                                          │
┌─────────────────┐     GET /bookings/:id  ─────────┤
│ Booking detail  │ ◄─────────────────────          │
└────────┬────────┘                                 │
         │ Cancel / Complete                        │ PUT /bookings/:id/cancel
         │                                          │ PUT /bookings/:id/complete
         └──────────────────────────────────────────┘

┌─────────────────┐     Catalog: GET /services     ┌──────────────────┐
│ Create booking  │ ◄───────────────────────────── │  Catalog API     │
│     (form)      │                                └──────────────────┘
└────────┬────────┘
         │ POST /bookings (body: service_id, booking_type, …)
         ▼
┌─────────────────┐
│  Booking API    │
└─────────────────┘
```

---

## 5. Navigation concept

- **Bookings** (main): list (GET /bookings).
- **New booking**: form; on success → detail or list.
- **Booking detail**: from list “View” or after create; uses GET /bookings/:id, PUT cancel/complete.

---

## 6. Errors and loading

- **401:** Redirect to login (get new JWT).
- **404:** “Booking not found” (and link back to list).
- **400:** Show `error` (e.g. “booking_date is required for TIME bookings”, “can only cancel bookings with status CREATED or CONFIRMED”).
- **500:** Generic “Something went wrong” and retry.
- Use loading states for GET/POST/PUT; disable buttons during Cancel/Complete.

---

## 7. Role-specific behavior (optional)

- **Customer:** List only own bookings (API is already user-scoped via `X-User-ID`). Create, View, Cancel. Complete only if your product allows it for customers.
- **Staff/Admin:** List all tenant bookings (would require a different or extended API, e.g. `?user_id=` or admin scope). Cancel, Complete on behalf of users.

Today’s Booking API is user-scoped (JWT `sub` → `X-User-ID`), so the list is “my bookings”. An admin “all bookings” would need an extra endpoint or `user_id` filter.

---

## 8. Summary: API ↔ UI

| Screen / action   | API                          | Body / query                         |
|-------------------|------------------------------|--------------------------------------|
| List              | GET /bookings                | `limit`, `offset`                    |
| Detail            | GET /bookings/:id            | —                                    |
| Create            | POST /bookings               | `service_id`, `booking_type`, (TIME: `booking_date`, `start_time`), `end_time?`, `quantity?` |
| Cancel            | PUT /bookings/:id/cancel     | `{}` or none                         |
| Complete          | PUT /bookings/:id/complete   | `{}` or none                         |
| Service options   | Catalog GET /services        | —                                    |

All Booking requests: `Authorization: Bearer <jwt>`, `Content-Type: application/json` where there is a body.
