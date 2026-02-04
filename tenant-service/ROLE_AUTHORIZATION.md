# Role-Based Authorization for Tenant Service

## Who Can Perform Each Action

### ✅ **Create Tenant** - **ANY AUTHENTICATED USER**

**Endpoint:** `POST /v1/tenants`

**Who Can Use:**
- ✅ **ADMIN** - Can create tenants
- ✅ **STAFF** - Can create tenants  
- ✅ **CUSTOMER** - Can create tenants

**Note:** Any authenticated user (with a valid JWT token) can create a tenant. This allows:
- New users to create their own organization when registering
- Existing users to create additional organizations/businesses
- System administrators to create tenants for clients

**Route:** No `AdminOnlyMiddleware` - only requires authentication via JWT

---

### ✅ **View Tenant** - **ANY AUTHENTICATED USER (Same Tenant)**

**Endpoint:** `GET /v1/tenants/{id}`

**Who Can Use:**
- ✅ **ADMIN** - Can view own tenant
- ✅ **STAFF** - Can view own tenant
- ✅ **CUSTOMER** - Can view own tenant

**Restriction:** Must be a member of the tenant (tenant isolation enforced)

---

### 🔒 **Update Tenant** - **ADMIN ONLY**

**Endpoint:** `PUT /v1/tenants/{id}`

**Who Can Use:**
- ✅ **ADMIN** - Can update tenant details
- ❌ **STAFF** - Cannot update tenant
- ❌ **CUSTOMER** - Cannot update tenant

**Route:** Uses `AdminOnlyMiddleware`

---

### 🔒 **Delete Tenant** - **ADMIN ONLY**

**Endpoint:** `DELETE /v1/tenants/{id}`

**Who Can Use:**
- ✅ **ADMIN** - Can delete tenant (soft delete)
- ❌ **STAFF** - Cannot delete tenant
- ❌ **CUSTOMER** - Cannot delete tenant

**Additional Check:** Must be the tenant owner OR an ADMIN staff member

**Route:** Uses `AdminOnlyMiddleware`

---

### ✅ **View Settings** - **ANY AUTHENTICATED USER (Same Tenant)**

**Endpoint:** `GET /v1/tenants/{id}/settings`

**Who Can Use:**
- ✅ **ADMIN** - Can view settings
- ✅ **STAFF** - Can view settings
- ✅ **CUSTOMER** - Can view settings

**Restriction:** Must be a member of the tenant

---

### 🔒 **Update Settings** - **ADMIN ONLY**

**Endpoint:** `PUT /v1/tenants/{id}/settings`

**Who Can Use:**
- ✅ **ADMIN** - Can update tenant settings
- ❌ **STAFF** - Cannot update settings
- ❌ **CUSTOMER** - Cannot update settings

**Route:** Uses `AdminOnlyMiddleware`

---

### ✅ **View/Update Working Hours** - **ANY AUTHENTICATED USER (Same Tenant)**

**Endpoints:**
- `GET /v1/tenants/{id}/hours`
- `PUT /v1/tenants/{id}/hours`

**Who Can Use:**
- ✅ **ADMIN** - Can view/update working hours
- ✅ **STAFF** - Can view/update working hours
- ✅ **CUSTOMER** - Can view/update working hours

**Restriction:** Must be a member of the tenant

---

### ✅ **Manage Holidays** - **ANY AUTHENTICATED USER (Same Tenant)**

**Endpoints:**
- `POST /v1/tenants/{id}/holidays` (Create)
- `GET /v1/tenants/{id}/holidays` (View)
- `DELETE /v1/tenants/{id}/holidays/{holiday_id}` (Delete)

**Who Can Use:**
- ✅ **ADMIN** - Full access
- ✅ **STAFF** - Full access
- ✅ **CUSTOMER** - Full access

**Restriction:** Must be a member of the tenant

---

### ✅ **View Staff** - **ANY AUTHENTICATED USER (Same Tenant)**

**Endpoint:** `GET /v1/tenants/{id}/staff`

**Who Can Use:**
- ✅ **ADMIN** - Can view staff list
- ✅ **STAFF** - Can view staff list
- ✅ **CUSTOMER** - Can view staff list

---

### ✅ **Add Staff** - **ANY AUTHENTICATED USER (Same Tenant)**

**Endpoint:** `POST /v1/tenants/{id}/staff`

**Who Can Use:**
- ✅ **ADMIN** - Can add staff
- ✅ **STAFF** - Can add staff
- ✅ **CUSTOMER** - Can add staff

**Note:** When a tenant is created, the owner is automatically added as ADMIN staff.

---

### 🔒 **Update Staff** - **ADMIN ONLY**

**Endpoint:** `PUT /v1/tenants/{id}/staff/{staff_id}`

**Who Can Use:**
- ✅ **ADMIN** - Can update staff (change role, activate/deactivate)
- ❌ **STAFF** - Cannot update staff
- ❌ **CUSTOMER** - Cannot update staff

**Route:** Uses `AdminOnlyMiddleware`

---

### 🔒 **Remove Staff** - **ADMIN ONLY**

**Endpoint:** `DELETE /v1/tenants/{id}/staff/{staff_id}`

**Who Can Use:**
- ✅ **ADMIN** - Can remove staff
- ❌ **STAFF** - Cannot remove staff
- ❌ **CUSTOMER** - Cannot remove staff

**Route:** Uses `AdminOnlyMiddleware`

---

## Summary Table

| Action | ADMIN | STAFF | CUSTOMER |
|--------|:-----:|:-----:|:--------:|
| **Create Tenant** | ✅ | ✅ | ✅ |
| **View Tenant** | ✅ | ✅ | ✅ |
| **Update Tenant** | ✅ | ❌ | ❌ |
| **Delete Tenant** | ✅ | ❌ | ❌ |
| **View Settings** | ✅ | ✅ | ✅ |
| **Update Settings** | ✅ | ❌ | ❌ |
| **View/Update Working Hours** | ✅ | ✅ | ✅ |
| **Manage Holidays** | ✅ | ✅ | ✅ |
| **View Staff** | ✅ | ✅ | ✅ |
| **Add Staff** | ✅ | ✅ | ✅ |
| **Update Staff** | ✅ | ❌ | ❌ |
| **Remove Staff** | ✅ | ❌ | ❌ |

## Key Points

1. **Tenant Creation:** Any authenticated user can create a tenant (no role restriction)
2. **Tenant Modification:** Only ADMIN can update/delete tenant or settings
3. **Staff Management:** Anyone can add staff, but only ADMIN can modify/remove staff
4. **Tenant Isolation:** All actions require membership in the tenant (enforced by middleware)

## Security Notes

- **Tenant Isolation:** Users can only access tenants they belong to (via `TenantAuthMiddleware`)
- **JWT Validation:** All endpoints require valid JWT token (validated by Kong API Gateway)
- **Role Extraction:** User role is extracted from JWT token claims
- **Owner Protection:** Only tenant owner or ADMIN staff can delete a tenant
