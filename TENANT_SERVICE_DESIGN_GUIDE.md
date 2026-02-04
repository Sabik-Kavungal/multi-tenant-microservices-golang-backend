## Tenant & Service UI Design Guide (Classic Theme)

This guide helps you build **Tenant** and **Service** screens in Flutter with the **same classic look** as your login screen (deep blue + warm gray + clean spacing).

### Classic Theme Tokens (use everywhere)

- **Primary**: `#1A237E` (Deep Blue)
- **Text (primary)**: `#212121` (Charcoal)
- **Text (secondary)**: `#616161` (Warm Gray)
- **Muted text**: `#9E9E9E`
- **Background**: `#FAFAFA` (Off-white)
- **Surface / Card**: `#FFFFFF`
- **Border**: `#E0E0E0`
- **Accent**: `#F9A825` (Soft Gold) (use very little)

### Typography (classic)

- **Screen title**: 20–22, weight 400–500, letterSpacing 0.2
- **Section title**: 16–18, weight 500
- **Body**: 14, weight 400
- **Caption**: 12–13, italic or light, color muted

### Spacing & Layout

- **Screen padding**: 24 (mobile), 32–40 (web/desktop)
- **Field spacing**: 16
- **Section spacing**: 24–32
- **Card padding**: 20–24
- **Corner radius**: 8 (cards), 4 (inputs/buttons)
- **Shadow**: subtle (opacity 0.08–0.12, blur 16–24)

---

## Tenant Module (screens + API mapping)

All tenant APIs are in `tenant-service/routes/routes.go`:

- `POST /api/v1/tenants` (create tenant)
- `GET /api/v1/tenants/:id` (tenant details)
- `PUT /api/v1/tenants/:id` (update tenant) **ADMIN**
- `DELETE /api/v1/tenants/:id` (delete tenant) **ADMIN**
- `GET /api/v1/tenants/:id/settings` (settings)
- `PUT /api/v1/tenants/:id/settings` **ADMIN**
- `GET /api/v1/tenants/:id/hours`
- `PUT /api/v1/tenants/:id/hours`
- `POST /api/v1/tenants/:id/holidays`
- `GET /api/v1/tenants/:id/holidays`
- `DELETE /api/v1/tenants/:id/holidays/:holiday_id`
- `POST /api/v1/tenants/:id/staff`
- `GET /api/v1/tenants/:id/staff`
- `PUT /api/v1/tenants/:id/staff/:staff_id` **ADMIN**
- `DELETE /api/v1/tenants/:id/staff/:staff_id` **ADMIN**

### Screen 1: Tenant Create

- **Route**: `POST /api/v1/tenants`
- **When**: first time user creates organization
- **Layout**: centered card (same as login)
- **Fields** (suggested):
  - Tenant/Business Name (required)
  - Timezone (dropdown)
  - Address (optional)
  - Phone (optional)
- **Primary CTA**: “Create Tenant”
- **Classic UI**:
  - Card with title + short italic subtitle (muted)
  - Inputs: outline border, radius 4
  - Button: deep blue, full width

### Screen 2: Tenant Dashboard (overview)

- **Route(s)**: `GET /api/v1/tenants/:id`
- **Goal**: show tenant name + quick actions
- **Top area**:
  - Title: Tenant Name
  - Subtitle: “Manage settings, hours, holidays, staff”
- **Cards grid** (classic):
  - Settings
  - Working Hours
  - Holidays
  - Staff

### Screen 3: Tenant Settings

- **Read**: `GET /api/v1/tenants/:id/settings`
- **Update**: `PUT /api/v1/tenants/:id/settings` (Admin)
- **UI structure**:
  - Section card: “General”
  - Section card: “Booking Rules”
  - Section card: “Notifications”
- **Save button**:
  - Primary button pinned bottom (mobile) or top-right (web)
- **Admin-only**:
  - If not admin: show read-only fields + muted note “Admin permission required”

### Screen 4: Working Hours

- **Read**: `GET /api/v1/tenants/:id/hours`
- **Update**: `PUT /api/v1/tenants/:id/hours`
- **UI**:
  - 7 rows (Mon–Sun)
  - Toggle open/closed
  - Start time / End time pickers
  - Save CTA

### Screen 5: Holidays

- **List**: `GET /api/v1/tenants/:id/holidays`
- **Add**: `POST /api/v1/tenants/:id/holidays`
- **Delete**: `DELETE /api/v1/tenants/:id/holidays/:holiday_id`
- **UI**:
  - List inside card (date + label)
  - “Add Holiday” button opens modal bottom-sheet (mobile) / dialog (web)
  - Delete uses subtle icon + confirm dialog

### Screen 6: Staff Management

- **List**: `GET /api/v1/tenants/:id/staff`
- **Add**: `POST /api/v1/tenants/:id/staff`
- **Update**: `PUT /api/v1/tenants/:id/staff/:staff_id` (Admin)
- **Delete**: `DELETE /api/v1/tenants/:id/staff/:staff_id` (Admin)
- **UI**:
  - Table style (web) / list tiles (mobile)
  - Avatar circle with initials
  - Role badge (ADMIN/STAFF/CUSTOMER)
  - “Invite Staff” (primary) + edit/delete (secondary)

---

## Service Module (what “Service” screen should include)

In your repo, `catalog-service/routes/routes.go` currently has **no catalog endpoints** (“TODO: Add catalog routes”).  
So this part is a **UI plan** you can implement now, and later connect to the catalog APIs when you add them.

### Screen A: Service List (Catalog)

- **Purpose**: show your services/products
- **UI**:
  - Search bar (minimal, border `#E0E0E0`)
  - Card list:
    - Service name (title)
    - Price (right aligned, warm gray)
    - Duration badge (muted pill)
  - Primary CTA: “Add Service”

### Screen B: Service Create / Edit

- **Fields**:
  - Service name (required)
  - Price (required)
  - Duration minutes (required)
  - Description (optional)
  - Active toggle
- **Buttons**:
  - Primary: Save
  - Secondary: Cancel
  - Danger: Delete (edit screen only)

---

## Reusable Flutter Widgets (recommended)

Build once and reuse on all Tenant/Service screens:

- `ClassicScaffold`: background `#FAFAFA`, classic appbar
- `ClassicCard`: radius 8, subtle shadow, padding 24
- `ClassicTextField`: outline border, radius 4, consistent padding
- `PrimaryButton`: deep blue, full width, height 48
- `SecondaryButton`: outlined deep blue
- `SectionHeader`: title + optional caption
- `RoleBadge`: small pill with role color

---

## UX rules (keep it classic)

- Avoid gradients and heavy shadows.
- Prefer **cards + whitespace** over many borders.
- Use accent gold only for small highlights (badges/icons), not large backgrounds.
- Keep animations subtle (150–250ms).

