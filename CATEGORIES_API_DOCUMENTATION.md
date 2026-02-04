# Categories API Documentation

Complete API documentation for Categories with full JSON examples and UI concepts for frontend integration.

---

## Overview

Categories API allows you to organize offerings (services/products) into groups. Categories support icons, colors, and custom sorting for better organization and visual presentation.

**Base Path:** `/api/v1/tenants/:id/catalog/categories`

**Roles:**
- **ADMIN, SUPER_ADMIN**: Full CRUD (Create, Read, Update, Delete)
- **STAFF, CUSTOMER**: Read-only (List, Get)

---

## Base URL & Authentication

**Base URL:** `http://localhost:8000` (via Kong Gateway) or `http://localhost:8083` (direct)

**Authentication:** All endpoints require JWT token:
```
Authorization: Bearer <token>
```

**Headers (set by Kong Gateway):**
- `X-Tenant-ID`: Tenant UUID from JWT
- `X-User-ID`: User UUID from JWT
- `X-User-Role`: User role (SUPER_ADMIN, ADMIN, STAFF, CUSTOMER)

---

## API Endpoints

### 1. Create Category
**ADMIN, SUPER_ADMIN**

**Endpoint:**
```http
POST /api/v1/tenants/:id/catalog/categories
```

**Request Headers:**
```json
{
  "Authorization": "Bearer <token>",
  "Content-Type": "application/json"
}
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

**Field Descriptions:**

| Field | Type | Required | Description | Example |
|-------|------|----------|-------------|---------|
| `name` | string | Yes | Category name (1-255 chars) | "Hair Services" |
| `code` | string | Yes | Unique code per tenant (1-100 chars) | "HAIR" |
| `icon` | string | No | Icon identifier/name | "scissors", "spa", "restaurant" |
| `color` | string | No | Hex color code | "#FF5733", "#33FF57" |
| `sort_order` | integer | No | Display order (lower = first) | 1, 2, 3 |
| `is_active` | boolean | No | Active status (default: true) | true, false |

**Success Response (201 Created):**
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

**Error Responses:**

**400 Bad Request - Validation Error:**
```json
{
  "error": "validation_error",
  "message": "Key: 'CreateCategoryRequest.Name' Error:Field validation for 'Name' failed on the 'required' tag"
}
```

**409 Conflict - Code Already Exists:**
```json
{
  "error": "creation_failed",
  "message": "category code already exists"
}
```

---

### 2. List Categories
**ALL ROLES** (ADMIN, SUPER_ADMIN, STAFF, CUSTOMER)

**Endpoint:**
```http
GET /api/v1/tenants/:id/catalog/categories
```

**Query Parameters:**

| Parameter | Type | Required | Description | Example |
|-----------|------|----------|-------------|---------|
| `page` | integer | No | Page number (default: 1) | 1, 2, 3 |
| `page_size` | integer | No | Items per page (default: 20, max: 100) | 20, 50, 100 |
| `is_active` | boolean | No | Filter by active status | true, false |

**Request Example:**
```http
GET /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/categories?page=1&page_size=20&is_active=true
Authorization: Bearer <token>
```

**Success Response (200 OK):**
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
    },
    {
      "id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
      "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "Spa Services",
      "code": "SPA",
      "icon": "spa",
      "color": "#33FF57",
      "sort_order": 2,
      "is_active": true,
      "created_at": "2024-01-15T11:00:00Z",
      "updated_at": "2024-01-15T11:00:00Z"
    }
  ],
  "total": 2,
  "page": 1,
  "page_size": 20,
  "total_pages": 1
}
```

**Response Fields:**

| Field | Type | Description |
|-------|------|-------------|
| `categories` | array | Array of category objects |
| `total` | integer | Total number of categories |
| `page` | integer | Current page number |
| `page_size` | integer | Items per page |
| `total_pages` | integer | Total number of pages |

---

### 3. Get Category
**ALL ROLES** (ADMIN, SUPER_ADMIN, STAFF, CUSTOMER)

**Endpoint:**
```http
GET /api/v1/tenants/:id/catalog/categories/:category_id
```

**Request Example:**
```http
GET /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/categories/a1b2c3d4-e5f6-7890-abcd-ef1234567890
Authorization: Bearer <token>
```

**Success Response (200 OK):**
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

**Error Response (404 Not Found):**
```json
{
  "error": "not_found",
  "message": "category not found"
}
```

---

### 4. Update Category
**ADMIN, SUPER_ADMIN**

**Endpoint:**
```http
PUT /api/v1/tenants/:id/catalog/categories/:category_id
```

**Request Headers:**
```json
{
  "Authorization": "Bearer <token>",
  "Content-Type": "application/json"
}
```

**Request Body (all fields optional):**
```json
{
  "name": "Hair & Styling Services",
  "code": "HAIR_STYLE",
  "icon": "scissors",
  "color": "#FF7733",
  "sort_order": 1,
  "is_active": true
}
```

**Success Response (200 OK):**
```json
{
  "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Hair & Styling Services",
  "code": "HAIR_STYLE",
  "icon": "scissors",
  "color": "#FF7733",
  "sort_order": 1,
  "is_active": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T11:00:00Z"
}
```

**Error Responses:**

**400 Bad Request - Validation Error:**
```json
{
  "error": "validation_error",
  "message": "Key: 'UpdateCategoryRequest.Name' Error:Field validation for 'Name' failed on the 'min' tag"
}
```

**404 Not Found:**
```json
{
  "error": "update_failed",
  "message": "category not found"
}
```

**409 Conflict - Code Already Exists:**
```json
{
  "error": "update_failed",
  "message": "category code already exists"
}
```

---

### 5. Delete Category
**ADMIN, SUPER_ADMIN**

**Endpoint:**
```http
DELETE /api/v1/tenants/:id/catalog/categories/:category_id
```

**Request Example:**
```http
DELETE /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/categories/a1b2c3d4-e5f6-7890-abcd-ef1234567890
Authorization: Bearer <token>
```

**Success Response (200 OK):**
```json
{
  "message": "category deleted successfully"
}
```

**Error Responses:**

**400 Bad Request - Category Has Offerings:**
```json
{
  "error": "delete_failed",
  "message": "cannot delete category with existing offerings"
}
```

**404 Not Found:**
```json
{
  "error": "delete_failed",
  "message": "category not found"
}
```

---

## Complete JSON Examples

### Example 1: Create Category - Full Request
```json
POST /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/categories

{
  "name": "Restaurant Menu",
  "code": "REST_MENU",
  "icon": "restaurant",
  "color": "#4CAF50",
  "sort_order": 3,
  "is_active": true
}
```

**Response:**
```json
{
  "id": "c3d4e5f6-a7b8-9012-cdef-123456789012",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Restaurant Menu",
  "code": "REST_MENU",
  "icon": "restaurant",
  "color": "#4CAF50",
  "sort_order": 3,
  "is_active": true,
  "created_at": "2024-01-15T12:00:00Z",
  "updated_at": "2024-01-15T12:00:00Z"
}
```

---

### Example 2: List Categories - With Filters
```json
GET /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/categories?page=1&page_size=10&is_active=true
```

**Response:**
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
    },
    {
      "id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
      "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "Spa Services",
      "code": "SPA",
      "icon": "spa",
      "color": "#33FF57",
      "sort_order": 2,
      "is_active": true,
      "created_at": "2024-01-15T11:00:00Z",
      "updated_at": "2024-01-15T11:00:00Z"
    }
  ],
  "total": 2,
  "page": 1,
  "page_size": 10,
  "total_pages": 1
}
```

---

### Example 3: Update Category - Partial Update
```json
PUT /api/v1/tenants/550e8400-e29b-41d4-a716-446655440000/catalog/categories/a1b2c3d4-e5f6-7890-abcd-ef1234567890

{
  "name": "Premium Hair Services",
  "color": "#FF8800"
}
```

**Response:**
```json
{
  "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Premium Hair Services",
  "code": "HAIR",
  "icon": "scissors",
  "color": "#FF8800",
  "sort_order": 1,
  "is_active": true,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T13:00:00Z"
}
```

---

## UI Concepts & Design

### 1. Category List View

**Layout:**
```
┌─────────────────────────────────────────────────────────┐
│  Categories                                    [+ New]  │
├─────────────────────────────────────────────────────────┤
│                                                          │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  │
│  │  ✂️ Hair      │  │  💆 Spa      │  │  🍽️ Restaurant│  │
│  │  Services    │  │  Services   │  │  Menu       │  │
│  │  #FF5733     │  │  #33FF57    │  │  #4CAF50    │  │
│  │  [Edit] [Del]│  │  [Edit] [Del]│  │  [Edit] [Del]│  │
│  └──────────────┘  └──────────────┘  └──────────────┘  │
│                                                          │
│  ┌──────────────┐  ┌──────────────┐                    │
│  │  🚗 Vehicle  │  │  🏥 Medical  │                    │
│  │  Services    │  │  Services   │                    │
│  │  #2196F3     │  │  #F44336     │                    │
│  │  [Edit] [Del]│  │  [Edit] [Del]│                    │
│  └──────────────┘  └──────────────┘                    │
│                                                          │
│  Page 1 of 1  [< Prev] [Next >]                         │
└─────────────────────────────────────────────────────────┘
```

**Features:**
- Grid/List view toggle
- Color-coded category cards
- Icon display
- Quick actions (Edit/Delete) for ADMIN
- Pagination controls
- Filter by active/inactive status
- Sort by sort_order

---

### 2. Create/Edit Category Form

**Layout:**
```
┌─────────────────────────────────────────────────────────┐
│  Create Category                              [Cancel]   │
├─────────────────────────────────────────────────────────┤
│                                                          │
│  Category Name *                                         │
│  ┌──────────────────────────────────────────────────┐  │
│  │ Hair Services                                    │  │
│  └──────────────────────────────────────────────────┘  │
│                                                          │
│  Category Code *                                         │
│  ┌──────────────────────────────────────────────────┐  │
│  │ HAIR                                            │  │
│  └──────────────────────────────────────────────────┘  │
│  (Unique identifier for this category)                  │
│                                                          │
│  Icon                                                   │
│  ┌──────────────────────────────────────────────────┐  │
│  │ [scissors ▼]                                    │  │
│  └──────────────────────────────────────────────────┘  │
│  (scissors, spa, restaurant, car, medical, etc.)       │
│                                                          │
│  Color                                                   │
│  ┌──────────────────────────────────────────────────┐  │
│  │ [#FF5733] [Color Picker]                        │  │
│  └──────────────────────────────────────────────────┘  │
│                                                          │
│  Sort Order                                              │
│  ┌──────────────────────────────────────────────────┐  │
│  │ 1                                                │  │
│  └──────────────────────────────────────────────────┘  │
│  (Lower numbers appear first)                          │
│                                                          │
│  ☑ Active                                               │
│                                                          │
│                    [Cancel]  [Create Category]          │
└─────────────────────────────────────────────────────────┘
```

**Form Fields:**
- **Name**: Text input (required, 1-255 chars)
- **Code**: Text input (required, 1-100 chars, uppercase, unique)
- **Icon**: Dropdown/Icon picker (optional)
- **Color**: Color picker + hex input (optional)
- **Sort Order**: Number input (optional, default: 0)
- **Active**: Toggle/Checkbox (optional, default: true)

---

### 3. Category Card Component

**Design:**
```
┌─────────────────────────────┐
│  [Icon]  Category Name       │
│          Code: HAIR          │
│  ─────────────────────────   │
│  Color: #FF5733              │
│  Sort: 1                     │
│  Status: ✓ Active            │
│                              │
│  [Edit]  [Delete]            │
└─────────────────────────────┘
```

**Visual Elements:**
- Icon badge with category color background
- Category name (bold, large)
- Code (small, gray)
- Color swatch
- Active/Inactive badge
- Action buttons (ADMIN only)

---

### 4. Category Selection Dropdown

**Layout:**
```
┌──────────────────────────────────┐
│ Select Category          [▼]     │
├──────────────────────────────────┤
│  ✂️ Hair Services                │
│  💆 Spa Services                 │
│  🍽️ Restaurant Menu              │
│  🚗 Vehicle Services             │
│  🏥 Medical Services              │
└──────────────────────────────────┘
```

**Features:**
- Icon + Name display
- Color indicator
- Search/filter capability
- Grouped by active/inactive (optional)

---

## Frontend Integration Guide

### Flutter/Dart Example

```dart
class CategoryService {
  final String baseUrl;
  final String? token;

  CategoryService({required this.baseUrl, this.token});

  // List categories
  Future<CategoryListResponse> listCategories({
    required String tenantId,
    int page = 1,
    int pageSize = 20,
    bool? isActive,
  }) async {
    final url = Uri.parse('$baseUrl/api/v1/tenants/$tenantId/catalog/categories')
        .replace(queryParameters: {
      'page': page.toString(),
      'page_size': pageSize.toString(),
      if (isActive != null) 'is_active': isActive.toString(),
    });

    final response = await http.get(
      url,
      headers: {
        if (token != null) 'Authorization': 'Bearer $token',
      },
    );

    if (response.statusCode == 200) {
      return CategoryListResponse.fromJson(jsonDecode(response.body));
    } else {
      throw Exception('Failed to load categories');
    }
  }

  // Get single category
  Future<CategoryResponse> getCategory({
    required String tenantId,
    required String categoryId,
  }) async {
    final url = Uri.parse(
      '$baseUrl/api/v1/tenants/$tenantId/catalog/categories/$categoryId',
    );

    final response = await http.get(
      url,
      headers: {
        if (token != null) 'Authorization': 'Bearer $token',
      },
    );

    if (response.statusCode == 200) {
      return CategoryResponse.fromJson(jsonDecode(response.body));
    } else {
      throw Exception('Failed to load category');
    }
  }

  // Create category (ADMIN only)
  Future<CategoryResponse> createCategory({
    required String tenantId,
    required CreateCategoryRequest request,
  }) async {
    final url = Uri.parse(
      '$baseUrl/api/v1/tenants/$tenantId/catalog/categories',
    );

    final response = await http.post(
      url,
      headers: {
        'Content-Type': 'application/json',
        if (token != null) 'Authorization': 'Bearer $token',
      },
      body: jsonEncode(request.toJson()),
    );

    if (response.statusCode == 201) {
      return CategoryResponse.fromJson(jsonDecode(response.body));
    } else {
      final error = jsonDecode(response.body);
      throw Exception(error['message'] ?? 'Failed to create category');
    }
  }

  // Update category (ADMIN only)
  Future<CategoryResponse> updateCategory({
    required String tenantId,
    required String categoryId,
    required UpdateCategoryRequest request,
  }) async {
    final url = Uri.parse(
      '$baseUrl/api/v1/tenants/$tenantId/catalog/categories/$categoryId',
    );

    final response = await http.put(
      url,
      headers: {
        'Content-Type': 'application/json',
        if (token != null) 'Authorization': 'Bearer $token',
      },
      body: jsonEncode(request.toJson()),
    );

    if (response.statusCode == 200) {
      return CategoryResponse.fromJson(jsonDecode(response.body));
    } else {
      final error = jsonDecode(response.body);
      throw Exception(error['message'] ?? 'Failed to update category');
    }
  }

  // Delete category (ADMIN only)
  Future<void> deleteCategory({
    required String tenantId,
    required String categoryId,
  }) async {
    final url = Uri.parse(
      '$baseUrl/api/v1/tenants/$tenantId/catalog/categories/$categoryId',
    );

    final response = await http.delete(
      url,
      headers: {
        if (token != null) 'Authorization': 'Bearer $token',
      },
    );

    if (response.statusCode != 200) {
      final error = jsonDecode(response.body);
      throw Exception(error['message'] ?? 'Failed to delete category');
    }
  }
}

// Models
class CategoryResponse {
  final String id;
  final String tenantId;
  final String name;
  final String code;
  final String? icon;
  final String? color;
  final int sortOrder;
  final bool isActive;
  final DateTime createdAt;
  final DateTime updatedAt;

  CategoryResponse({
    required this.id,
    required this.tenantId,
    required this.name,
    required this.code,
    this.icon,
    this.color,
    required this.sortOrder,
    required this.isActive,
    required this.createdAt,
    required this.updatedAt,
  });

  factory CategoryResponse.fromJson(Map<String, dynamic> json) {
    return CategoryResponse(
      id: json['id'],
      tenantId: json['tenant_id'],
      name: json['name'],
      code: json['code'],
      icon: json['icon'],
      color: json['color'],
      sortOrder: json['sort_order'],
      isActive: json['is_active'],
      createdAt: DateTime.parse(json['created_at']),
      updatedAt: DateTime.parse(json['updated_at']),
    );
  }
}

class CategoryListResponse {
  final List<CategoryResponse> categories;
  final int total;
  final int page;
  final int pageSize;
  final int totalPages;

  CategoryListResponse({
    required this.categories,
    required this.total,
    required this.page,
    required this.pageSize,
    required this.totalPages,
  });

  factory CategoryListResponse.fromJson(Map<String, dynamic> json) {
    return CategoryListResponse(
      categories: (json['categories'] as List)
          .map((c) => CategoryResponse.fromJson(c))
          .toList(),
      total: json['total'],
      page: json['page'],
      pageSize: json['page_size'],
      totalPages: json['total_pages'],
    );
  }
}

class CreateCategoryRequest {
  final String name;
  final String code;
  final String? icon;
  final String? color;
  final int? sortOrder;
  final bool? isActive;

  CreateCategoryRequest({
    required this.name,
    required this.code,
    this.icon,
    this.color,
    this.sortOrder,
    this.isActive,
  });

  Map<String, dynamic> toJson() {
    return {
      'name': name,
      'code': code,
      if (icon != null) 'icon': icon,
      if (color != null) 'color': color,
      if (sortOrder != null) 'sort_order': sortOrder,
      if (isActive != null) 'is_active': isActive,
    };
  }
}

class UpdateCategoryRequest {
  final String? name;
  final String? code;
  final String? icon;
  final String? color;
  final int? sortOrder;
  final bool? isActive;

  UpdateCategoryRequest({
    this.name,
    this.code,
    this.icon,
    this.color,
    this.sortOrder,
    this.isActive,
  });

  Map<String, dynamic> toJson() {
    return {
      if (name != null) 'name': name,
      if (code != null) 'code': code,
      if (icon != null) 'icon': icon,
      if (color != null) 'color': color,
      if (sortOrder != null) 'sort_order': sortOrder,
      if (isActive != null) 'is_active': isActive,
    };
  }
}
```

---

### React/TypeScript Example

```typescript
interface Category {
  id: string;
  tenant_id: string;
  name: string;
  code: string;
  icon?: string;
  color?: string;
  sort_order: number;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

interface CategoryListResponse {
  categories: Category[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

interface CreateCategoryRequest {
  name: string;
  code: string;
  icon?: string;
  color?: string;
  sort_order?: number;
  is_active?: boolean;
}

interface UpdateCategoryRequest {
  name?: string;
  code?: string;
  icon?: string;
  color?: string;
  sort_order?: number;
  is_active?: boolean;
}

class CategoryService {
  private baseUrl: string;
  private token?: string;

  constructor(baseUrl: string, token?: string) {
    this.baseUrl = baseUrl;
    this.token = token;
  }

  async listCategories(
    tenantId: string,
    page: number = 1,
    pageSize: number = 20,
    isActive?: boolean
  ): Promise<CategoryListResponse> {
    const params = new URLSearchParams({
      page: page.toString(),
      page_size: pageSize.toString(),
    });
    if (isActive !== undefined) {
      params.append('is_active', isActive.toString());
    }

    const response = await fetch(
      `${this.baseUrl}/api/v1/tenants/${tenantId}/catalog/categories?${params}`,
      {
        headers: {
          ...(this.token && { Authorization: `Bearer ${this.token}` }),
        },
      }
    );

    if (!response.ok) {
      throw new Error('Failed to load categories');
    }

    return response.json();
  }

  async getCategory(
    tenantId: string,
    categoryId: string
  ): Promise<Category> {
    const response = await fetch(
      `${this.baseUrl}/api/v1/tenants/${tenantId}/catalog/categories/${categoryId}`,
      {
        headers: {
          ...(this.token && { Authorization: `Bearer ${this.token}` }),
        },
      }
    );

    if (!response.ok) {
      throw new Error('Failed to load category');
    }

    return response.json();
  }

  async createCategory(
    tenantId: string,
    request: CreateCategoryRequest
  ): Promise<Category> {
    const response = await fetch(
      `${this.baseUrl}/api/v1/tenants/${tenantId}/catalog/categories`,
      {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          ...(this.token && { Authorization: `Bearer ${this.token}` }),
        },
        body: JSON.stringify(request),
      }
    );

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.message || 'Failed to create category');
    }

    return response.json();
  }

  async updateCategory(
    tenantId: string,
    categoryId: string,
    request: UpdateCategoryRequest
  ): Promise<Category> {
    const response = await fetch(
      `${this.baseUrl}/api/v1/tenants/${tenantId}/catalog/categories/${categoryId}`,
      {
        method: 'PUT',
        headers: {
          'Content-Type': 'application/json',
          ...(this.token && { Authorization: `Bearer ${this.token}` }),
        },
        body: JSON.stringify(request),
      }
    );

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.message || 'Failed to update category');
    }

    return response.json();
  }

  async deleteCategory(
    tenantId: string,
    categoryId: string
  ): Promise<void> {
    const response = await fetch(
      `${this.baseUrl}/api/v1/tenants/${tenantId}/catalog/categories/${categoryId}`,
      {
        method: 'DELETE',
        headers: {
          ...(this.token && { Authorization: `Bearer ${this.token}` }),
        },
      }
    );

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.message || 'Failed to delete category');
    }
  }
}
```

---

## Error Handling

### Common Error Codes

| Status | Error Code | Description | Solution |
|--------|------------|-------------|----------|
| 400 | `validation_error` | Invalid request data | Check field validation rules |
| 400 | `invalid_tenant_id` | Invalid tenant UUID | Verify tenant ID format |
| 400 | `delete_failed` | Cannot delete (has offerings) | Remove offerings first |
| 401 | `unauthorized` | Missing/invalid token | Check authentication |
| 403 | `admin_only` | Requires ADMIN role | Verify user permissions |
| 404 | `not_found` | Category not found | Verify category ID |
| 409 | `creation_failed` | Code already exists | Use unique code |

---

## Best Practices

1. **Code Uniqueness**: Category codes must be unique per tenant. Use uppercase, short codes (e.g., "HAIR", "SPA").

2. **Sort Order**: Use sort_order to control display order. Lower numbers appear first.

3. **Icons**: Use consistent icon naming (e.g., Material Icons, Font Awesome names).

4. **Colors**: Use hex color codes for consistency. Consider accessibility (contrast ratios).

5. **Pagination**: Always implement pagination for list endpoints to handle large datasets.

6. **Error Handling**: Always check response status codes and handle errors gracefully.

7. **Loading States**: Show loading indicators during API calls.

8. **Validation**: Validate form inputs before submitting to API.

---

## Summary

**Endpoints:**
- `POST /categories` - Create (ADMIN, SUPER_ADMIN)
- `GET /categories` - List (ALL ROLES)
- `GET /categories/:id` - Get (ALL ROLES)
- `PUT /categories/:id` - Update (ADMIN, SUPER_ADMIN)
- `DELETE /categories/:id` - Delete (ADMIN, SUPER_ADMIN)

**Key Features:**
- ✅ Full CRUD operations
- ✅ Pagination support
- ✅ Filter by active status
- ✅ Icon and color customization
- ✅ Custom sort order
- ✅ Role-based access control
- ✅ Tenant isolation

---

**Last Updated:** 2024-01-15
