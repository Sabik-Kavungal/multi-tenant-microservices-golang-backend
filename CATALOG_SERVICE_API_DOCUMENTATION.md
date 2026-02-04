# Catalog Service API Documentation

Complete API documentation for the Catalog Service, organized by user roles for easy frontend integration.

---

## Table of Contents

1. [Overview](#overview)
2. [Base URL & Authentication](#base-url--authentication)
3. [API by Role](#api-by-role)
   - [SUPER_ADMIN](#super_admin)
   - [ADMIN](#admin)
   - [STAFF](#staff)
   - [CUSTOMER](#customer)
4. [Complete API Reference](#complete-api-reference)
5. [Data Models](#data-models)
6. [Error Responses](#error-responses)

---

## Overview

The Catalog Service manages:
- **Categories** - Organize offerings into groups
- **Offerings** - Core bookable items (services/products)
- **Resources** - People, vehicles, rooms, etc. that can be assigned to offerings
- **Variants** - Different versions/options of an offering
- **Pricing Rules** - Pricing configurations for offerings
- **Availability Rules** - Time-based availability configurations

**Base Path:** `/api/v1/tenants/:id/catalog`

**Note:** All endpoints require tenant ID in the URL path (`:id`)

---

## Base URL & Authentication

**Base URL:** `http://localhost:8000` (via Kong Gateway) or `http://localhost:8083` (direct)

**Authentication:** All endpoints require JWT token in Authorization header:
```
Authorization: Bearer <token>
```

**Headers (set by Kong Gateway):**
- `X-Tenant-ID`: Tenant UUID from JWT
- `X-User-ID`: User UUID from JWT
- `X-User-Role`: User role (SUPER_ADMIN, ADMIN, STAFF, CUSTOMER)

---

## API by Role

### SUPER_ADMIN

**Access:** All endpoints across all tenants

| Endpoint | Method | Description |
|----------|--------|-------------|
| All endpoints | All | Full access to all tenants' catalogs |

---

### ADMIN

**Access:** Full CRUD within their tenant

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/categories` | POST | Create category |
| `/categories` | GET | List categories |
| `/categories/:category_id` | GET | Get category |
| `/categories/:category_id` | PUT | Update category |
| `/categories/:category_id` | DELETE | Delete category |
| `/offerings` | POST | Create offering |
| `/offerings` | GET | List offerings |
| `/offerings/:offering_id` | GET | Get offering |
| `/offerings/:offering_id/detail` | GET | Get offering with details |
| `/offerings/:offering_id` | PUT | Update offering |
| `/offerings/:offering_id` | DELETE | Delete offering |
| `/resources` | POST | Create resource |
| `/resources` | GET | List resources |
| `/resources/:resource_id` | GET | Get resource |
| `/resources/:resource_id` | PUT | Update resource |
| `/resources/:resource_id` | DELETE | Delete resource |
| `/offerings/:offering_id/resources` | POST | Assign resources to offering |
| `/offerings/:offering_id/resources/:resource_id` | DELETE | Unassign resource from offering |
| `/variants` | POST | Create variant |
| `/offerings/:offering_id/variants` | GET | List variants |
| `/variants/:variant_id` | GET | Get variant |
| `/variants/:variant_id` | PUT | Update variant |
| `/variants/:variant_id` | DELETE | Delete variant |
| `/pricing-rules` | POST | Create pricing rule |
| `/offerings/:offering_id/pricing-rules` | GET | List pricing rules |
| `/pricing-rules/:rule_id` | GET | Get pricing rule |
| `/pricing-rules/:rule_id` | PUT | Update pricing rule |
| `/pricing-rules/:rule_id` | DELETE | Delete pricing rule |
| `/availability-rules` | POST | Create availability rule |
| `/offerings/:offering_id/availability-rules` | GET | List availability rules |
| `/availability-rules/:rule_id` | GET | Get availability rule |
| `/availability-rules/:rule_id` | PUT | Update availability rule |
| `/availability-rules/:rule_id` | DELETE | Delete availability rule |

---

### STAFF

**Access:** Read-only within their tenant

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/categories` | GET | List categories |
| `/categories/:category_id` | GET | Get category |
| `/offerings` | GET | List offerings |
| `/offerings/:offering_id` | GET | Get offering |
| `/offerings/:offering_id/detail` | GET | Get offering with details |
| `/resources` | GET | List resources |
| `/resources/:resource_id` | GET | Get resource |
| `/offerings/:offering_id/variants` | GET | List variants |
| `/variants/:variant_id` | GET | Get variant |
| `/offerings/:offering_id/pricing-rules` | GET | List pricing rules |
| `/pricing-rules/:rule_id` | GET | Get pricing rule |
| `/offerings/:offering_id/availability-rules` | GET | List availability rules |
| `/availability-rules/:rule_id` | GET | Get availability rule |

---

### CUSTOMER

**Access:** Read-only within their tenant

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/categories` | GET | List categories |
| `/categories/:category_id` | GET | Get category |
| `/offerings` | GET | List offerings |
| `/offerings/:offering_id` | GET | Get offering |
| `/offerings/:offering_id/detail` | GET | Get offering with details |
| `/resources` | GET | List resources |
| `/resources/:resource_id` | GET | Get resource |
| `/offerings/:offering_id/variants` | GET | List variants |
| `/variants/:variant_id` | GET | Get variant |
| `/offerings/:offering_id/pricing-rules` | GET | List pricing rules |
| `/pricing-rules/:rule_id` | GET | Get pricing rule |
| `/offerings/:offering_id/availability-rules` | GET | List availability rules |
| `/availability-rules/:rule_id` | GET | Get availability rule |

---

## Complete API Reference

### 1. Categories

#### 1.1 Create Category
**ADMIN, SUPER_ADMIN**

**Request:**
```http
POST /api/v1/tenants/:id/catalog/categories
Authorization: Bearer <token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "name": "Hair Services",
  "code": "HAIR",
  "icon": "scissors",
  "color": "#FF5733",
  "sort_order": 1,
  "is_active": true
}
```

**Response (201 Created):**
```json
{
  "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Hair Services",
  "code": "HAIR",
  "icon": "scissors",
  "color": "#FF5733",
  "sort_order": 1,
  "is_active": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

---

#### 1.2 List Categories
**ALL ROLES**

**Request:**
```http
GET /api/v1/tenants/:id/catalog/categories?page=1&page_size=20&is_active=true
Authorization: Bearer <token>
```

**Query Parameters:**
- `page` (optional): Page number (default: 1)
- `page_size` (optional): Items per page (default: 20, max: 100)
- `is_active` (optional): Filter by active status (true/false)

**Response (200 OK):**
```json
{
  "categories": [
    {
      "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
      "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "Hair Services",
      "code": "HAIR",
      "icon": "scissors",
      "color": "#FF5733",
      "sort_order": 1,
      "is_active": true,
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 20,
  "total_pages": 1
}
```

---

#### 1.3 Get Category
**ALL ROLES**

**Request:**
```http
GET /api/v1/tenants/:id/catalog/categories/:category_id
Authorization: Bearer <token>
```

**Response (200 OK):**
```json
{
  "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Hair Services",
  "code": "HAIR",
  "icon": "scissors",
  "color": "#FF5733",
  "sort_order": 1,
  "is_active": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

---

#### 1.4 Update Category
**ADMIN, SUPER_ADMIN**

**Request:**
```http
PUT /api/v1/tenants/:id/catalog/categories/:category_id
Authorization: Bearer <token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "name": "Hair & Styling Services",
  "color": "#FF7733",
  "is_active": true
}
```

**Response (200 OK):**
```json
{
  "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Hair & Styling Services",
  "code": "HAIR",
  "icon": "scissors",
  "color": "#FF7733",
  "sort_order": 1,
  "is_active": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T11:00:00Z"
}
```

---

#### 1.5 Delete Category
**ADMIN, SUPER_ADMIN**

**Request:**
```http
DELETE /api/v1/tenants/:id/catalog/categories/:category_id
Authorization: Bearer <token>
```

**Response (200 OK):**
```json
{
  "message": "category deleted successfully"
}
```

---

### 2. Offerings

#### 2.1 Create Offering
**ADMIN, SUPER_ADMIN**

**Request:**
```http
POST /api/v1/tenants/:id/catalog/offerings
Authorization: Bearer <token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "category_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "name": "Haircut",
  "description": "Professional haircut service",
  "booking_type": "TIME",
  "duration_minutes": 30,
  "capacity": 1,
  "requires_resource": true,
  "metadata": {
    "difficulty": "easy",
    "tools": ["scissors", "comb"]
  },
  "is_active": true
}
```

**Response (201 Created):**
```json
{
  "id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "category_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "name": "Haircut",
  "description": "Professional haircut service",
  "booking_type": "TIME",
  "duration_minutes": 30,
  "capacity": 1,
  "requires_resource": true,
  "metadata": {
    "difficulty": "easy",
    "tools": ["scissors", "comb"]
  },
  "is_active": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

---

#### 2.2 List Offerings
**ALL ROLES**

**Request:**
```http
GET /api/v1/tenants/:id/catalog/offerings?page=1&page_size=20&category_id=xxx&is_active=true
Authorization: Bearer <token>
```

**Query Parameters:**
- `page` (optional): Page number (default: 1)
- `page_size` (optional): Items per page (default: 20, max: 100)
- `category_id` (optional): Filter by category UUID
- `is_active` (optional): Filter by active status (true/false)

**Response (200 OK):**
```json
{
  "offerings": [
    {
      "id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
      "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
      "category_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
      "name": "Haircut",
      "description": "Professional haircut service",
      "booking_type": "TIME",
      "duration_minutes": 30,
      "capacity": 1,
      "requires_resource": true,
      "metadata": {},
      "is_active": true,
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 20,
  "total_pages": 1
}
```

---

#### 2.3 Get Offering
**ALL ROLES**

**Request:**
```http
GET /api/v1/tenants/:id/catalog/offerings/:offering_id
Authorization: Bearer <token>
```

**Response (200 OK):**
```json
{
  "id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "category_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "name": "Haircut",
  "description": "Professional haircut service",
  "booking_type": "TIME",
  "duration_minutes": 30,
  "capacity": 1,
  "requires_resource": true,
  "metadata": {},
  "is_active": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

---

#### 2.4 Get Offering Detail
**ALL ROLES**

**Request:**
```http
GET /api/v1/tenants/:id/catalog/offerings/:offering_id/detail
Authorization: Bearer <token>
```

**Response (200 OK):**
```json
{
  "id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "category_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "name": "Haircut",
  "description": "Professional haircut service",
  "booking_type": "TIME",
  "duration_minutes": 30,
  "capacity": 1,
  "requires_resource": true,
  "metadata": {},
  "is_active": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z",
  "category": {
    "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Hair Services",
    "code": "HAIR",
    "icon": "scissors",
    "color": "#FF5733",
    "sort_order": 1,
    "is_active": true,
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  },
  "resources": [
    {
      "id": "c3d4e5f6-a7b8-9012-cdef-123456789012",
      "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
      "resource_type": "PERSON",
      "name": "John Doe",
      "metadata": {},
      "is_active": true,
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ],
  "variants": [
    {
      "id": "d4e5f6a7-b8c9-0123-def4-234567890123",
      "offering_id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
      "name": "Standard",
      "metadata": {},
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ],
  "pricing_rules": [
    {
      "id": "e5f6a7b8-c9d0-1234-ef45-345678901234",
      "offering_id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
      "variant_id": "d4e5f6a7-b8c9-0123-def4-234567890123",
      "resource_id": null,
      "price": "25.00",
      "currency": "USD",
      "rule_type": "FLAT",
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ],
  "availability_rules": [
    {
      "id": "f6a7b8c9-d0e1-2345-f456-456789012345",
      "offering_id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
      "day_of_week": 1,
      "start_time": "09:00:00",
      "end_time": "17:00:00",
      "max_bookings": 10,
      "slot_size_minutes": 30,
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ]
}
```

---

#### 2.5 Update Offering
**ADMIN, SUPER_ADMIN**

**Request:**
```http
PUT /api/v1/tenants/:id/catalog/offerings/:offering_id
Authorization: Bearer <token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "name": "Premium Haircut",
  "duration_minutes": 45,
  "is_active": true
}
```

**Response (200 OK):**
```json
{
  "id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "category_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "name": "Premium Haircut",
  "description": "Professional haircut service",
  "booking_type": "TIME",
  "duration_minutes": 45,
  "capacity": 1,
  "requires_resource": true,
  "metadata": {},
  "is_active": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T11:00:00Z"
}
```

---

#### 2.6 Delete Offering
**ADMIN, SUPER_ADMIN**

**Request:**
```http
DELETE /api/v1/tenants/:id/catalog/offerings/:offering_id
Authorization: Bearer <token>
```

**Response (200 OK):**
```json
{
  "message": "offering deleted successfully"
}
```

---

### 3. Resources

#### 3.1 Create Resource
**ADMIN, SUPER_ADMIN**

**Request:**
```http
POST /api/v1/tenants/:id/catalog/resources
Authorization: Bearer <token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "resource_type": "PERSON",
  "name": "John Doe",
  "metadata": {
    "specialization": "Hair Styling",
    "experience_years": 5
  },
  "is_active": true
}
```

**Response (201 Created):**
```json
{
  "id": "c3d4e5f6-a7b8-9012-cdef-123456789012",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "resource_type": "PERSON",
  "name": "John Doe",
  "metadata": {
    "specialization": "Hair Styling",
    "experience_years": 5
  },
  "is_active": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

---

#### 3.2 List Resources
**ALL ROLES**

**Request:**
```http
GET /api/v1/tenants/:id/catalog/resources?page=1&page_size=20&resource_type=PERSON&is_active=true
Authorization: Bearer <token>
```

**Query Parameters:**
- `page` (optional): Page number (default: 1)
- `page_size` (optional): Items per page (default: 20, max: 100)
- `resource_type` (optional): Filter by type (PERSON, VEHICLE, ROOM)
- `is_active` (optional): Filter by active status (true/false)

**Response (200 OK):**
```json
{
  "resources": [
    {
      "id": "c3d4e5f6-a7b8-9012-cdef-123456789012",
      "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
      "resource_type": "PERSON",
      "name": "John Doe",
      "metadata": {},
      "is_active": true,
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 20,
  "total_pages": 1
}
```

---

#### 3.3 Get Resource
**ALL ROLES**

**Request:**
```http
GET /api/v1/tenants/:id/catalog/resources/:resource_id
Authorization: Bearer <token>
```

**Response (200 OK):**
```json
{
  "id": "c3d4e5f6-a7b8-9012-cdef-123456789012",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "resource_type": "PERSON",
  "name": "John Doe",
  "metadata": {},
  "is_active": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

---

#### 3.4 Update Resource
**ADMIN, SUPER_ADMIN**

**Request:**
```http
PUT /api/v1/tenants/:id/catalog/resources/:resource_id
Authorization: Bearer <token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "name": "John Doe Jr.",
  "is_active": true
}
```

**Response (200 OK):**
```json
{
  "id": "c3d4e5f6-a7b8-9012-cdef-123456789012",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "resource_type": "PERSON",
  "name": "John Doe Jr.",
  "metadata": {},
  "is_active": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T11:00:00Z"
}
```

---

#### 3.5 Delete Resource
**ADMIN, SUPER_ADMIN**

**Request:**
```http
DELETE /api/v1/tenants/:id/catalog/resources/:resource_id
Authorization: Bearer <token>
```

**Response (200 OK):**
```json
{
  "message": "resource deleted successfully"
}
```

---

#### 3.6 Assign Resources to Offering
**ADMIN, SUPER_ADMIN**

**Request:**
```http
POST /api/v1/tenants/:id/catalog/offerings/:offering_id/resources
Authorization: Bearer <token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "resource_ids": [
    "c3d4e5f6-a7b8-9012-cdef-123456789012",
    "d4e5f6a7-b8c9-0123-def4-234567890123"
  ]
}
```

**Response (200 OK):**
```json
{
  "message": "resources assigned successfully"
}
```

---

#### 3.7 Unassign Resource from Offering
**ADMIN, SUPER_ADMIN**

**Request:**
```http
DELETE /api/v1/tenants/:id/catalog/offerings/:offering_id/resources/:resource_id
Authorization: Bearer <token>
```

**Response (200 OK):**
```json
{
  "message": "resource unassigned successfully"
}
```

---

### 4. Variants

#### 4.1 Create Variant
**ADMIN, SUPER_ADMIN**

**Request:**
```http
POST /api/v1/tenants/:id/catalog/variants
Authorization: Bearer <token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "offering_id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
  "name": "Premium Package",
  "metadata": {
    "includes": ["wash", "cut", "style"]
  }
}
```

**Response (201 Created):**
```json
{
  "id": "d4e5f6a7-b8c9-0123-def4-234567890123",
  "offering_id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
  "name": "Premium Package",
  "metadata": {
    "includes": ["wash", "cut", "style"]
  },
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

---

#### 4.2 List Variants
**ALL ROLES**

**Request:**
```http
GET /api/v1/tenants/:id/catalog/offerings/:offering_id/variants
Authorization: Bearer <token>
```

**Response (200 OK):**
```json
{
  "variants": [
    {
      "id": "d4e5f6a7-b8c9-0123-def4-234567890123",
      "offering_id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
      "name": "Premium Package",
      "metadata": {},
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ]
}
```

---

#### 4.3 Get Variant
**ALL ROLES**

**Request:**
```http
GET /api/v1/tenants/:id/catalog/variants/:variant_id
Authorization: Bearer <token>
```

**Response (200 OK):**
```json
{
  "id": "d4e5f6a7-b8c9-0123-def4-234567890123",
  "offering_id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
  "name": "Premium Package",
  "metadata": {},
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

---

#### 4.4 Update Variant
**ADMIN, SUPER_ADMIN**

**Request:**
```http
PUT /api/v1/tenants/:id/catalog/variants/:variant_id
Authorization: Bearer <token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "name": "Deluxe Package",
  "metadata": {
    "includes": ["wash", "cut", "style", "treatment"]
  }
}
```

**Response (200 OK):**
```json
{
  "id": "d4e5f6a7-b8c9-0123-def4-234567890123",
  "offering_id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
  "name": "Deluxe Package",
  "metadata": {
    "includes": ["wash", "cut", "style", "treatment"]
  },
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T11:00:00Z"
}
```

---

#### 4.5 Delete Variant
**ADMIN, SUPER_ADMIN**

**Request:**
```http
DELETE /api/v1/tenants/:id/catalog/variants/:variant_id
Authorization: Bearer <token>
```

**Response (200 OK):**
```json
{
  "message": "variant deleted successfully"
}
```

---

### 5. Pricing Rules

#### 5.1 Create Pricing Rule
**ADMIN, SUPER_ADMIN**

**Request:**
```http
POST /api/v1/tenants/:id/catalog/pricing-rules
Authorization: Bearer <token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "offering_id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
  "variant_id": "d4e5f6a7-b8c9-0123-def4-234567890123",
  "resource_id": null,
  "price": "35.00",
  "currency": "USD",
  "rule_type": "FLAT"
}
```

**Response (201 Created):**
```json
{
  "id": "e5f6a7b8-c9d0-1234-ef45-345678901234",
  "offering_id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
  "variant_id": "d4e5f6a7-b8c9-0123-def4-234567890123",
  "resource_id": null,
  "price": "35.00",
  "currency": "USD",
  "rule_type": "FLAT",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

---

#### 5.2 List Pricing Rules
**ALL ROLES**

**Request:**
```http
GET /api/v1/tenants/:id/catalog/offerings/:offering_id/pricing-rules
Authorization: Bearer <token>
```

**Response (200 OK):**
```json
{
  "pricing_rules": [
    {
      "id": "e5f6a7b8-c9d0-1234-ef45-345678901234",
      "offering_id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
      "variant_id": "d4e5f6a7-b8c9-0123-def4-234567890123",
      "resource_id": null,
      "price": "35.00",
      "currency": "USD",
      "rule_type": "FLAT",
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ]
}
```

---

#### 5.3 Get Pricing Rule
**ALL ROLES**

**Request:**
```http
GET /api/v1/tenants/:id/catalog/pricing-rules/:rule_id
Authorization: Bearer <token>
```

**Response (200 OK):**
```json
{
  "id": "e5f6a7b8-c9d0-1234-ef45-345678901234",
  "offering_id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
  "variant_id": "d4e5f6a7-b8c9-0123-def4-234567890123",
  "resource_id": null,
  "price": "35.00",
  "currency": "USD",
  "rule_type": "FLAT",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

---

#### 5.4 Update Pricing Rule
**ADMIN, SUPER_ADMIN**

**Request:**
```http
PUT /api/v1/tenants/:id/catalog/pricing-rules/:rule_id
Authorization: Bearer <token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "price": "40.00",
  "rule_type": "TIME_BASED"
}
```

**Response (200 OK):**
```json
{
  "id": "e5f6a7b8-c9d0-1234-ef45-345678901234",
  "offering_id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
  "variant_id": "d4e5f6a7-b8c9-0123-def4-234567890123",
  "resource_id": null,
  "price": "40.00",
  "currency": "USD",
  "rule_type": "TIME_BASED",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T11:00:00Z"
}
```

---

#### 5.5 Delete Pricing Rule
**ADMIN, SUPER_ADMIN**

**Request:**
```http
DELETE /api/v1/tenants/:id/catalog/pricing-rules/:rule_id
Authorization: Bearer <token>
```

**Response (200 OK):**
```json
{
  "message": "pricing rule deleted successfully"
}
```

---

### 6. Availability Rules

#### 6.1 Create Availability Rule
**ADMIN, SUPER_ADMIN**

**Request:**
```http
POST /api/v1/tenants/:id/catalog/availability-rules
Authorization: Bearer <token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "offering_id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
  "day_of_week": 1,
  "start_time": "09:00:00",
  "end_time": "17:00:00",
  "max_bookings": 10,
  "slot_size_minutes": 30
}
```

**Response (201 Created):**
```json
{
  "id": "f6a7b8c9-d0e1-2345-f456-456789012345",
  "offering_id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
  "day_of_week": 1,
  "start_time": "09:00:00",
  "end_time": "17:00:00",
  "max_bookings": 10,
  "slot_size_minutes": 30,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

---

#### 6.2 List Availability Rules
**ALL ROLES**

**Request:**
```http
GET /api/v1/tenants/:id/catalog/offerings/:offering_id/availability-rules
Authorization: Bearer <token>
```

**Response (200 OK):**
```json
{
  "availability_rules": [
    {
      "id": "f6a7b8c9-d0e1-2345-f456-456789012345",
      "offering_id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
      "day_of_week": 1,
      "start_time": "09:00:00",
      "end_time": "17:00:00",
      "max_bookings": 10,
      "slot_size_minutes": 30,
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ]
}
```

---

#### 6.3 Get Availability Rule
**ALL ROLES**

**Request:**
```http
GET /api/v1/tenants/:id/catalog/availability-rules/:rule_id
Authorization: Bearer <token>
```

**Response (200 OK):**
```json
{
  "id": "f6a7b8c9-d0e1-2345-f456-456789012345",
  "offering_id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
  "day_of_week": 1,
  "start_time": "09:00:00",
  "end_time": "17:00:00",
  "max_bookings": 10,
  "slot_size_minutes": 30,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

---

#### 6.4 Update Availability Rule
**ADMIN, SUPER_ADMIN**

**Request:**
```http
PUT /api/v1/tenants/:id/catalog/availability-rules/:rule_id
Authorization: Bearer <token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "start_time": "08:00:00",
  "end_time": "18:00:00",
  "max_bookings": 15
}
```

**Response (200 OK):**
```json
{
  "id": "f6a7b8c9-d0e1-2345-f456-456789012345",
  "offering_id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
  "day_of_week": 1,
  "start_time": "08:00:00",
  "end_time": "18:00:00",
  "max_bookings": 15,
  "slot_size_minutes": 30,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T11:00:00Z"
}
```

---

#### 6.5 Delete Availability Rule
**ADMIN, SUPER_ADMIN**

**Request:**
```http
DELETE /api/v1/tenants/:id/catalog/availability-rules/:rule_id
Authorization: Bearer <token>
```

**Response (200 OK):**
```json
{
  "message": "availability rule deleted successfully"
}
```

---

## Data Models

### Category
```json
{
  "id": "uuid",
  "tenant_id": "uuid",
  "name": "string (required, 1-255 chars)",
  "code": "string (required, 1-100 chars, unique per tenant)",
  "icon": "string (optional)",
  "color": "string (optional)",
  "sort_order": "integer (optional)",
  "is_active": "boolean (optional, default: true)",
  "created_at": "ISO8601 datetime",
  "updated_at": "ISO8601 datetime"
}
```

### Offering
```json
{
  "id": "uuid",
  "tenant_id": "uuid",
  "category_id": "uuid (required)",
  "name": "string (required, 1-255 chars)",
  "description": "string (optional)",
  "booking_type": "enum: TIME | TOKEN | SEAT (required)",
  "duration_minutes": "integer (optional, min: 1)",
  "capacity": "integer (optional, min: 1)",
  "requires_resource": "boolean (optional, default: false)",
  "metadata": "object (optional)",
  "is_active": "boolean (optional, default: true)",
  "created_at": "ISO8601 datetime",
  "updated_at": "ISO8601 datetime"
}
```

### Resource
```json
{
  "id": "uuid",
  "tenant_id": "uuid",
  "resource_type": "enum: PERSON | VEHICLE | ROOM (required)",
  "name": "string (required, 1-255 chars)",
  "metadata": "object (optional)",
  "is_active": "boolean (optional, default: true)",
  "created_at": "ISO8601 datetime",
  "updated_at": "ISO8601 datetime"
}
```

### Variant
```json
{
  "id": "uuid",
  "offering_id": "uuid (required)",
  "name": "string (required, 1-255 chars)",
  "metadata": "object (optional)",
  "created_at": "ISO8601 datetime",
  "updated_at": "ISO8601 datetime"
}
```

### Pricing Rule
```json
{
  "id": "uuid",
  "offering_id": "uuid (required)",
  "variant_id": "uuid (optional)",
  "resource_id": "uuid (optional)",
  "price": "string (required, decimal)",
  "currency": "string (required, 3 chars, ISO code)",
  "rule_type": "enum: FLAT | TIME_BASED | CAPACITY (required)",
  "created_at": "ISO8601 datetime",
  "updated_at": "ISO8601 datetime"
}
```

### Availability Rule
```json
{
  "id": "uuid",
  "offering_id": "uuid (required)",
  "day_of_week": "integer (required, 0-6, 0=Sunday)",
  "start_time": "string (optional, HH:MM:SS)",
  "end_time": "string (optional, HH:MM:SS)",
  "max_bookings": "integer (optional, min: 1)",
  "slot_size_minutes": "integer (optional, min: 1)",
  "created_at": "ISO8601 datetime",
  "updated_at": "ISO8601 datetime"
}
```

---

## Error Responses

### Standard Error Format
```json
{
  "error": "error_code",
  "message": "Human readable error message"
}
```

### Common Error Codes

| Status Code | Error Code | Description |
|-------------|------------|-------------|
| 400 | `validation_error` | Request validation failed |
| 400 | `invalid_tenant_id` | Invalid tenant ID format |
| 400 | `creation_failed` | Failed to create resource |
| 400 | `update_failed` | Failed to update resource |
| 400 | `assignment_failed` | Failed to assign resources |
| 401 | `unauthorized` | Missing or invalid authentication |
| 403 | `access_denied` | Tenant isolation violation |
| 403 | `admin_only` | Endpoint requires ADMIN or SUPER_ADMIN role |
| 404 | `not_found` | Resource not found |
| 404 | `delete_failed` | Failed to delete (resource not found) |
| 409 | `creation_failed` | Category code already exists |
| 500 | `list_failed` | Failed to list resources |
| 500 | `internal_error` | Internal server error |

### Example Error Responses

**Validation Error (400):**
```json
{
  "error": "validation_error",
  "message": "Key: 'CreateOfferingRequest.Name' Error:Field validation for 'Name' failed on the 'required' tag"
}
```

**Not Found (404):**
```json
{
  "error": "not_found",
  "message": "offering not found"
}
```

**Admin Only (403):**
```json
{
  "error": "admin_only"
}
```

**Access Denied (403):**
```json
{
  "error": "access_denied"
}
```

---

## Quick Reference

### Endpoint Summary by Role

**SUPER_ADMIN:** All endpoints across all tenants

**ADMIN:** Full CRUD within tenant
- ✅ Create/Read/Update/Delete Categories
- ✅ Create/Read/Update/Delete Offerings
- ✅ Create/Read/Update/Delete Resources
- ✅ Assign/Unassign Resources to Offerings
- ✅ Create/Read/Update/Delete Variants
- ✅ Create/Read/Update/Delete Pricing Rules
- ✅ Create/Read/Update/Delete Availability Rules

**STAFF:** Read-only within tenant
- ✅ Read Categories
- ✅ Read Offerings
- ✅ Read Resources
- ✅ Read Variants
- ✅ Read Pricing Rules
- ✅ Read Availability Rules

**CUSTOMER:** Read-only within tenant
- ✅ Read Categories
- ✅ Read Offerings
- ✅ Read Resources
- ✅ Read Variants
- ✅ Read Pricing Rules
- ✅ Read Availability Rules

---

## Notes

1. **Tenant Isolation:** All endpoints require tenant ID in URL path. Users can only access their tenant's data (except SUPER_ADMIN).

2. **Pagination:** List endpoints support pagination with `page` and `page_size` query parameters.

3. **Metadata:** Metadata fields accept any JSON object for flexible custom data storage.

4. **Booking Types:**
   - `TIME`: Time-based bookings (e.g., appointments)
   - `TOKEN`: Token/queue-based bookings
   - `SEAT`: Seat-based bookings

5. **Resource Types:**
   - `PERSON`: Staff members, service providers
   - `VEHICLE`: Vehicles, equipment
   - `ROOM`: Rooms, spaces, locations

6. **Pricing Rule Types:**
   - `FLAT`: Fixed price
   - `TIME_BASED`: Price varies by time
   - `CAPACITY`: Price varies by capacity

7. **Day of Week:** Availability rules use 0-6 (0 = Sunday, 6 = Saturday)

8. **Currency:** Use ISO 4217 3-letter currency codes (USD, EUR, GBP, etc.)

---

## Health Check

**Endpoint:** `GET /api/v1/health`

**Response:**
```json
{
  "status": "healthy",
  "service": "catalog-service"
}
```

---

**Last Updated:** 2024-01-15
