# Customer Role API Documentation

## Overview

This documentation covers all APIs available for **CUSTOMER** role users in the SaaS booking platform. Customers are end-users who can browse businesses, make bookings, and manage their own profiles.

**Base URL:** `http://your-domain:8000/api/v1`

**Authentication:** Most endpoints require a valid JWT token in the `Authorization` header.

```
Authorization: Bearer <your_jwt_token>
```

---

## Table of Contents

1. [Customer Registration & Authentication](#1-customer-registration--authentication)
   - [Register as Customer](#11-register-as-customer)
   - [Login](#12-login)
   - [Refresh Token](#13-refresh-token)
   - [Logout](#14-logout)
   - [Get Current User Profile](#15-get-current-user-profile)

2. [Customer Profile Management](#2-customer-profile-management)
   - [Update Profile](#21-update-profile)
   - [Change Password](#22-change-password)
   - [View Profile](#23-view-profile)

3. [Customer Booking Operations](#3-customer-booking-operations)
   - [Browse Tenants/Businesses](#31-browse-tenantsbusinesses)
   - [View Tenant Details](#32-view-tenant-details)
   - [View Tenant Working Hours](#33-view-tenant-working-hours)
   - [View Tenant Holidays](#34-view-tenant-holidays)
   - [Create Booking](#35-create-booking)
   - [View My Bookings](#36-view-my-bookings)
   - [Cancel Booking](#37-cancel-booking)
   - [Update Booking](#38-update-booking)

4. [Error Responses](#4-error-responses)
5. [Frontend Integration Examples](#5-frontend-integration-examples)

---

## 1. Customer Registration & Authentication

### 1.1 Register as Customer

### POST `/api/v1/auth/register`

**What it does:** Registers a new CUSTOMER user. This is a public endpoint - anyone can register as a customer.

**Authentication:** Not required

**Request Body:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `email` | string | Yes | Customer's email address (must be unique) |
| `password` | string | Yes | Password (minimum 8 characters) |
| `first_name` | string | Yes | Customer's first name |
| `last_name` | string | Yes | Customer's last name |

**Request:**
```json
POST /api/v1/auth/register
Content-Type: application/json

{
  "email": "customer@example.com",
  "password": "SecurePass123",
  "first_name": "Jane",
  "last_name": "Smith"
}
```

**Response (201 Created):**
```json
{
  "success": true,
  "message": "User registered successfully",
  "user": {
    "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "tenant_id": "00000000-0000-0000-0000-000000000000",
    "email": "customer@example.com",
    "first_name": "Jane",
    "last_name": "Smith",
    "role": "CUSTOMER",
    "is_active": true,
    "created_at": "2026-01-23T10:30:00Z",
    "updated_at": "2026-01-23T10:30:00Z"
  },
  "tokens": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_in": 900
  }
}
```

**Important Notes:**
- Role is automatically set to `CUSTOMER` (cannot be changed)
- `tenant_id` is `NULL` initially - customers don't belong to a tenant
- Customers get linked to tenants when making bookings
- Email must be unique across the system

**Error Responses:**

**400 Bad Request - Email Already Exists:**
```json
{
  "error": "registration_failed",
  "message": "user with email customer@example.com already exists"
}
```

**400 Bad Request - Validation Error:**
```json
{
  "error": "validation_error",
  "message": "Key: 'RegisterRequest.Password' Error:Field validation for 'Password' failed on the 'min' tag"
}
```

---

### 1.2 Login

### POST `/api/v1/auth/login`

**What it does:** Authenticates a customer and returns JWT tokens.

**Authentication:** Not required

**Request Body:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `email` | string | Yes | Customer's email address |
| `password` | string | Yes | Customer's password |

**Request:**
```json
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "customer@example.com",
  "password": "SecurePass123"
}
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Login successful",
  "user": {
    "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "tenant_id": "00000000-0000-0000-0000-000000000000",
    "email": "customer@example.com",
    "first_name": "Jane",
    "last_name": "Smith",
    "role": "CUSTOMER",
    "is_active": true,
    "created_at": "2026-01-23T10:30:00Z",
    "updated_at": "2026-01-23T10:30:00Z"
  },
  "tokens": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_in": 900
  }
}
```

**Error Responses:**

**401 Unauthorized - Invalid Credentials:**
```json
{
  "error": "authentication_failed",
  "message": "invalid email or password"
}
```

---

### 1.3 Refresh Token

### POST `/api/v1/auth/refresh`

**What it does:** Refreshes an expired access token using a valid refresh token.

**Authentication:** Not required (uses refresh token in body)

**Request Body:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `refresh_token` | string | Yes | Valid refresh token |

**Request:**
```json
POST /api/v1/auth/refresh
Content-Type: application/json

{
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response (200 OK):**
```json
{
  "success": true,
  "tokens": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_in": 900
  }
}
```

---

### 1.4 Logout

### POST `/api/v1/auth/logout`

**What it does:** Logs out the customer and invalidates their tokens.

**Authentication:** Required (JWT token)

**Request:**
```
POST /api/v1/auth/logout
Authorization: Bearer <access_token>
```

**Response (200 OK):**
```json
{
  "message": "logged out successfully"
}
```

---

### 1.5 Get Current User Profile

### GET `/api/v1/auth/me`

**What it does:** Returns the currently authenticated customer's profile information.

**Authentication:** Required (JWT token)

**Request:**
```
GET /api/v1/auth/me
Authorization: Bearer <access_token>
```

**Response (200 OK):**
```json
{
  "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "tenant_id": "00000000-0000-0000-0000-000000000000",
  "email": "customer@example.com",
  "first_name": "Jane",
  "last_name": "Smith",
  "role": "CUSTOMER",
  "is_active": true,
  "created_at": "2026-01-23T10:30:00Z",
  "updated_at": "2026-01-23T10:30:00Z"
}
```

**Note:** `tenant_id` will be `NULL` (empty UUID) for customers unless they've been linked to a tenant through bookings.

---

## 2. Customer Profile Management

### 2.1 Update Profile

### PUT `/api/v1/auth/me`

**What it does:** Updates the customer's profile information (name, email).

**Authentication:** Required (JWT token)

**Who can use:** CUSTOMER role only (can only update their own profile)

**Request Body (all fields optional):**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `first_name` | string | No | New first name |
| `last_name` | string | No | New last name |
| `email` | string | No | New email address (must be unique) |

**Request:**
```json
PUT /api/v1/auth/me
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "first_name": "Jane",
  "last_name": "Doe",
  "email": "newemail@example.com"
}
```

**Response (200 OK):**
```json
{
  "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "tenant_id": "00000000-0000-0000-0000-000000000000",
  "email": "newemail@example.com",
  "first_name": "Jane",
  "last_name": "Doe",
  "role": "CUSTOMER",
  "is_active": true,
  "created_at": "2026-01-23T10:30:00Z",
  "updated_at": "2026-01-23T11:00:00Z"
}
```

**Note:** This endpoint is currently not implemented but should be added. Customers can use `/api/v1/auth/me` to view their profile.

---

### 2.2 Change Password

### POST `/api/v1/auth/change-password`

**What it does:** Changes the customer's password.

**Authentication:** Required (JWT token)

**Request Body:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `current_password` | string | Yes | Current password |
| `new_password` | string | Yes | New password (minimum 8 characters) |

**Request:**
```json
POST /api/v1/auth/change-password
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "current_password": "OldPassword123",
  "new_password": "NewSecurePass456"
}
```

**Response (200 OK):**
```json
{
  "message": "password changed successfully"
}
```

**Error Responses:**

**400 Bad Request - Invalid Current Password:**
```json
{
  "error": "change_password_failed",
  "message": "current password is incorrect"
}
```

---

### 2.3 View Profile

### GET `/api/v1/auth/me`

**What it does:** Returns the customer's complete profile information.

**Authentication:** Required (JWT token)

**Request:**
```
GET /api/v1/auth/me
Authorization: Bearer <access_token>
```

**Response (200 OK):**
```json
{
  "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "tenant_id": "00000000-0000-0000-0000-000000000000",
  "email": "customer@example.com",
  "first_name": "Jane",
  "last_name": "Smith",
  "role": "CUSTOMER",
  "is_active": true,
  "created_at": "2026-01-23T10:30:00Z",
  "updated_at": "2026-01-23T10:30:00Z"
}
```

---

## 3. Customer Booking Operations

### 3.1 Browse Tenants/Businesses

### GET `/api/v1/tenants`

**What it does:** Lists all available tenants (businesses) that customers can browse and book from.

**Authentication:** Required (JWT token)

**Who can use:** CUSTOMER role (and other roles)

**Query Parameters:**

| Parameter | Type | Required | Default | Description |
|-----------|------|----------|---------|-------------|
| `page` | number | No | 1 | Page number |
| `page_size` | number | No | 20 | Items per page (max: 100) |
| `type` | string | No | - | Filter by business type: `CLINIC`, `RESTAURANT`, `SALON`, `OTHER` |
| `status` | string | No | - | Filter by status: `ACTIVE`, `SUSPENDED` |

**Request:**
```
GET /api/v1/tenants?page=1&page_size=20&type=CLINIC&status=ACTIVE
Authorization: Bearer <access_token>
```

**Response (200 OK):**
```json
{
  "tenants": [
    {
      "id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
      "name": "City Clinic",
      "type": "CLINIC",
      "owner_user_id": "550e8400-e29b-41d4-a716-446655440000",
      "status": "ACTIVE",
      "timezone": "Asia/Kolkata",
      "created_at": "2026-01-15T10:30:00Z",
      "updated_at": "2026-01-15T10:30:00Z"
    },
    {
      "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
      "name": "Downtown Restaurant",
      "type": "RESTAURANT",
      "owner_user_id": "660e8400-e29b-41d4-a716-446655440001",
      "status": "ACTIVE",
      "timezone": "America/New_York",
      "created_at": "2026-01-10T08:00:00Z",
      "updated_at": "2026-01-10T08:00:00Z"
    }
  ],
  "total": 156,
  "page": 1,
  "page_size": 20,
  "total_pages": 8
}
```

**Note:** This endpoint is currently SUPER_ADMIN only. It should be modified to allow CUSTOMER access for browsing.

---

### 3.2 View Tenant Details

### GET `/api/v1/tenants/:id`

**What it does:** Retrieves detailed information about a specific tenant (business).

**Authentication:** Required (JWT token)

**Who can use:** CUSTOMER role (and other roles)

**Request:**
```
GET /api/v1/tenants/d290f1ee-6c54-4b01-90e6-d701748f0851
Authorization: Bearer <access_token>
```

**Response (200 OK):**
```json
{
  "id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "name": "City Clinic",
  "type": "CLINIC",
  "owner_user_id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "ACTIVE",
  "timezone": "Asia/Kolkata",
  "created_at": "2026-01-15T10:30:00Z",
  "updated_at": "2026-01-15T10:30:00Z"
}
```

**Error Responses:**

**404 Not Found:**
```json
{
  "error": "not_found",
  "message": "tenant not found"
}
```

---

### 3.3 View Tenant Working Hours

### GET `/api/v1/tenants/:id/hours`

**What it does:** Retrieves the working hours for a tenant. Customers use this to see when a business is open before making bookings.

**Authentication:** Required (JWT token)

**Who can use:** CUSTOMER role (and other roles)

**Request:**
```
GET /api/v1/tenants/d290f1ee-6c54-4b01-90e6-d701748f0851/hours
Authorization: Bearer <access_token>
```

**Response (200 OK):**
```json
[
  {
    "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 0,
    "open_time": null,
    "close_time": null,
    "is_closed": true
  },
  {
    "id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 1,
    "open_time": "09:00",
    "close_time": "18:00",
    "is_closed": false
  },
  {
    "id": "c3d4e5f6-a7b8-9012-cdef-123456789012",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 2,
    "open_time": "09:00",
    "close_time": "18:00",
    "is_closed": false
  }
]
```

**Day of Week Mapping:**
- `0` = Sunday
- `1` = Monday
- `2` = Tuesday
- `3` = Wednesday
- `4` = Thursday
- `5` = Friday
- `6` = Saturday

---

### 3.4 View Tenant Holidays

### GET `/api/v1/tenants/:id/holidays`

**What it does:** Retrieves all holidays/closures for a tenant. Customers use this to see when a business is closed.

**Authentication:** Required (JWT token)

**Who can use:** CUSTOMER role (and other roles)

**Request:**
```
GET /api/v1/tenants/d290f1ee-6c54-4b01-90e6-d701748f0851/holidays
Authorization: Bearer <access_token>
```

**Response (200 OK):**
```json
[
  {
    "id": "h1234567-89ab-cdef-0123-456789abcdef",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "holiday_date": "2026-12-25T00:00:00Z",
    "reason": "Christmas Day"
  },
  {
    "id": "h2345678-9abc-def0-1234-56789abcdef0",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "holiday_date": "2026-01-01T00:00:00Z",
    "reason": "New Year"
  }
]
```

---

### 3.5 Create Booking

### POST `/api/v1/bookings`

**What it does:** Creates a new booking for the customer at a tenant.

**Authentication:** Required (JWT token)

**Who can use:** CUSTOMER role only

**Request Body:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `tenant_id` | string (UUID) | Yes | ID of the tenant/business |
| `service_id` | string (UUID) | Yes | ID of the service being booked |
| `booking_date` | string | Yes | Date in YYYY-MM-DD format |
| `booking_time` | string | Yes | Time in HH:MM format (24-hour) |
| `duration_minutes` | number | Yes | Duration of the booking in minutes |
| `notes` | string | No | Additional notes or special requests |

**Request:**
```json
POST /api/v1/bookings
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "service_id": "s1234567-89ab-cdef-0123-456789abcdef",
  "booking_date": "2026-01-25",
  "booking_time": "14:00",
  "duration_minutes": 60,
  "notes": "Please confirm availability"
}
```

**Response (201 Created):**
```json
{
  "id": "b1234567-89ab-cdef-0123-456789abcdef",
  "customer_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "service_id": "s1234567-89ab-cdef-0123-456789abcdef",
  "booking_date": "2026-01-25",
  "booking_time": "14:00",
  "duration_minutes": 60,
  "status": "CONFIRMED",
  "notes": "Please confirm availability",
  "created_at": "2026-01-23T10:30:00Z",
  "updated_at": "2026-01-23T10:30:00Z"
}
```

**Note:** This endpoint is part of the booking-service which is currently a skeleton. It needs to be implemented.

**Error Responses:**

**400 Bad Request - Outside Working Hours:**
```json
{
  "error": "booking_failed",
  "message": "booking time is outside business working hours"
}
```

**400 Bad Request - Holiday:**
```json
{
  "error": "booking_failed",
  "message": "business is closed on this date (holiday)"
}
```

**400 Bad Request - Fully Booked:**
```json
{
  "error": "booking_failed",
  "message": "no available slots at this time"
}
```

---

### 3.6 View My Bookings

### GET `/api/v1/bookings`

**What it does:** Retrieves all bookings for the authenticated customer.

**Authentication:** Required (JWT token)

**Who can use:** CUSTOMER role only

**Query Parameters:**

| Parameter | Type | Required | Default | Description |
|-----------|------|----------|---------|-------------|
| `status` | string | No | - | Filter by status: `CONFIRMED`, `CANCELLED`, `COMPLETED` |
| `tenant_id` | string (UUID) | No | - | Filter by tenant/business |
| `page` | number | No | 1 | Page number |
| `page_size` | number | No | 20 | Items per page |

**Request:**
```
GET /api/v1/bookings?status=CONFIRMED&page=1&page_size=20
Authorization: Bearer <access_token>
```

**Response (200 OK):**
```json
{
  "bookings": [
    {
      "id": "b1234567-89ab-cdef-0123-456789abcdef",
      "customer_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
      "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
      "tenant_name": "City Clinic",
      "service_id": "s1234567-89ab-cdef-0123-456789abcdef",
      "service_name": "General Consultation",
      "booking_date": "2026-01-25",
      "booking_time": "14:00",
      "duration_minutes": 60,
      "status": "CONFIRMED",
      "notes": "Please confirm availability",
      "created_at": "2026-01-23T10:30:00Z",
      "updated_at": "2026-01-23T10:30:00Z"
    },
    {
      "id": "b2345678-9abc-def0-1234-56789abcdef0",
      "customer_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
      "tenant_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
      "tenant_name": "Downtown Restaurant",
      "service_id": "s2345678-9abc-def0-1234-56789abcdef0",
      "service_name": "Dinner Reservation",
      "booking_date": "2026-01-26",
      "booking_time": "19:00",
      "duration_minutes": 120,
      "status": "CONFIRMED",
      "notes": null,
      "created_at": "2026-01-22T15:00:00Z",
      "updated_at": "2026-01-22T15:00:00Z"
    }
  ],
  "total": 2,
  "page": 1,
  "page_size": 20,
  "total_pages": 1
}
```

**Note:** This endpoint is part of the booking-service which is currently a skeleton. It needs to be implemented.

---

### 3.7 Cancel Booking

### DELETE `/api/v1/bookings/:id`

**What it does:** Cancels a booking. Customers can only cancel their own bookings.

**Authentication:** Required (JWT token)

**Who can use:** CUSTOMER role only (can only cancel own bookings)

**Request:**
```
DELETE /api/v1/bookings/b1234567-89ab-cdef-0123-456789abcdef
Authorization: Bearer <access_token>
```

**Response (200 OK):**
```json
{
  "message": "booking cancelled successfully"
}
```

**Error Responses:**

**403 Forbidden - Not Owner:**
```json
{
  "error": "forbidden",
  "message": "you can only cancel your own bookings"
}
```

**400 Bad Request - Too Late:**
```json
{
  "error": "cancellation_failed",
  "message": "cancellation window has passed"
}
```

**Note:** This endpoint is part of the booking-service which is currently a skeleton. It needs to be implemented.

---

### 3.8 Update Booking

### PUT `/api/v1/bookings/:id`

**What it does:** Updates a booking (change time, date, or notes). Customers can only update their own bookings.

**Authentication:** Required (JWT token)

**Who can use:** CUSTOMER role only (can only update own bookings)

**Request Body (all fields optional):**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `booking_date` | string | No | New date in YYYY-MM-DD format |
| `booking_time` | string | No | New time in HH:MM format |
| `notes` | string | No | Updated notes |

**Request:**
```json
PUT /api/v1/bookings/b1234567-89ab-cdef-0123-456789abcdef
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "booking_date": "2026-01-26",
  "booking_time": "15:00",
  "notes": "Updated notes"
}
```

**Response (200 OK):**
```json
{
  "id": "b1234567-89ab-cdef-0123-456789abcdef",
  "customer_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "service_id": "s1234567-89ab-cdef-0123-456789abcdef",
  "booking_date": "2026-01-26",
  "booking_time": "15:00",
  "duration_minutes": 60,
  "status": "CONFIRMED",
  "notes": "Updated notes",
  "updated_at": "2026-01-23T11:00:00Z"
}
```

**Note:** This endpoint is part of the booking-service which is currently a skeleton. It needs to be implemented.

---

## 4. Error Responses

All API endpoints return consistent error responses:

### Error Response Format
```json
{
  "error": "error_code",
  "message": "Human readable error message"
}
```

### Common Error Codes

| HTTP Status | Error Code | Description |
|-------------|------------|-------------|
| 400 | `validation_error` | Invalid request body or parameters |
| 400 | `registration_failed` | Registration failed (email exists, validation error) |
| 400 | `authentication_failed` | Invalid email or password |
| 400 | `change_password_failed` | Password change failed (wrong current password) |
| 400 | `booking_failed` | Booking creation/update failed |
| 401 | `unauthorized` | Missing or invalid JWT token |
| 403 | `forbidden` | User doesn't have permission |
| 404 | `not_found` | Resource not found |
| 500 | `internal_error` | Server error |

---

## 5. Frontend Integration Examples

### Complete React Hook Example

```typescript
// hooks/useCustomer.ts
import { useState, useCallback } from 'react';

const API_BASE = 'http://localhost:8000/api/v1';

const getAuthHeaders = () => ({
  'Authorization': `Bearer ${localStorage.getItem('token')}`,
  'Content-Type': 'application/json',
});

export const useCustomer = () => {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const apiCall = useCallback(async <T>(
    url: string,
    options?: RequestInit
  ): Promise<T> => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await fetch(`${API_BASE}${url}`, {
        ...options,
        headers: {
          ...getAuthHeaders(),
          ...options?.headers,
        },
      });

      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.message || 'API call failed');
      }

      return response.json();
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Unknown error';
      setError(message);
      throw err;
    } finally {
      setLoading(false);
    }
  }, []);

  // Authentication
  const register = useCallback((data: RegisterRequest) => 
    apiCall<AuthResponse>('/auth/register', {
      method: 'POST',
      body: JSON.stringify(data),
    }), [apiCall]);

  const login = useCallback((data: LoginRequest) => 
    apiCall<AuthResponse>('/auth/login', {
      method: 'POST',
      body: JSON.stringify(data),
    }), [apiCall]);

  const logout = useCallback(() => 
    apiCall<{ message: string }>('/auth/logout', {
      method: 'POST',
    }), [apiCall]);

  const getProfile = useCallback(() => 
    apiCall<User>('/auth/me'), [apiCall]);

  const changePassword = useCallback((data: ChangePasswordRequest) => 
    apiCall<{ message: string }>('/auth/change-password', {
      method: 'POST',
      body: JSON.stringify(data),
    }), [apiCall]);

  // Tenant/Business Browsing
  const browseTenants = useCallback((params?: BrowseTenantsParams) => {
    const queryParams = new URLSearchParams();
    if (params?.page) queryParams.append('page', params.page.toString());
    if (params?.page_size) queryParams.append('page_size', params.page_size.toString());
    if (params?.type) queryParams.append('type', params.type);
    if (params?.status) queryParams.append('status', params.status);
    
    return apiCall<TenantListResponse>(`/tenants?${queryParams}`);
  }, [apiCall]);

  const getTenant = useCallback((id: string) => 
    apiCall<TenantResponse>(`/tenants/${id}`), [apiCall]);

  const getTenantHours = useCallback((id: string) => 
    apiCall<WorkingHours[]>(`/tenants/${id}/hours`), [apiCall]);

  const getTenantHolidays = useCallback((id: string) => 
    apiCall<Holiday[]>(`/tenants/${id}/holidays`), [apiCall]);

  // Bookings
  const createBooking = useCallback((data: CreateBookingRequest) => 
    apiCall<BookingResponse>('/bookings', {
      method: 'POST',
      body: JSON.stringify(data),
    }), [apiCall]);

  const getMyBookings = useCallback((params?: GetBookingsParams) => {
    const queryParams = new URLSearchParams();
    if (params?.status) queryParams.append('status', params.status);
    if (params?.tenant_id) queryParams.append('tenant_id', params.tenant_id);
    if (params?.page) queryParams.append('page', params.page.toString());
    if (params?.page_size) queryParams.append('page_size', params.page_size.toString());
    
    return apiCall<BookingListResponse>(`/bookings?${queryParams}`);
  }, [apiCall]);

  const cancelBooking = useCallback((id: string) => 
    apiCall<{ message: string }>(`/bookings/${id}`, {
      method: 'DELETE',
    }), [apiCall]);

  const updateBooking = useCallback((id: string, data: UpdateBookingRequest) => 
    apiCall<BookingResponse>(`/bookings/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }), [apiCall]);

  return {
    loading,
    error,
    // Auth
    register,
    login,
    logout,
    getProfile,
    changePassword,
    // Tenants
    browseTenants,
    getTenant,
    getTenantHours,
    getTenantHolidays,
    // Bookings
    createBooking,
    getMyBookings,
    cancelBooking,
    updateBooking,
  };
};
```

### TypeScript Interfaces

```typescript
// types/customer.ts

// Authentication
export interface RegisterRequest {
  email: string;
  password: string;
  first_name: string;
  last_name: string;
}

export interface LoginRequest {
  email: string;
  password: string;
}

export interface AuthResponse {
  success: boolean;
  message: string;
  user: User;
  tokens: {
    access_token: string;
    refresh_token: string;
    expires_in: number;
  };
}

export interface User {
  id: string;
  tenant_id: string;
  email: string;
  first_name: string;
  last_name: string;
  role: 'CUSTOMER' | 'ADMIN' | 'STAFF' | 'SUPER_ADMIN';
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface ChangePasswordRequest {
  current_password: string;
  new_password: string;
}

// Tenants
export interface BrowseTenantsParams {
  page?: number;
  page_size?: number;
  type?: 'CLINIC' | 'RESTAURANT' | 'SALON' | 'OTHER';
  status?: 'ACTIVE' | 'SUSPENDED';
}

export interface TenantResponse {
  id: string;
  name: string;
  type: string;
  owner_user_id: string;
  status: string;
  timezone: string;
  created_at: string;
  updated_at: string;
}

export interface TenantListResponse {
  tenants: TenantResponse[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

export interface WorkingHours {
  id: string;
  tenant_id: string;
  day_of_week: number;
  open_time: string | null;
  close_time: string | null;
  is_closed: boolean;
}

export interface Holiday {
  id: string;
  tenant_id: string;
  holiday_date: string;
  reason: string;
}

// Bookings
export interface CreateBookingRequest {
  tenant_id: string;
  service_id: string;
  booking_date: string; // YYYY-MM-DD
  booking_time: string; // HH:MM
  duration_minutes: number;
  notes?: string;
}

export interface UpdateBookingRequest {
  booking_date?: string;
  booking_time?: string;
  notes?: string;
}

export interface BookingResponse {
  id: string;
  customer_id: string;
  tenant_id: string;
  tenant_name?: string;
  service_id: string;
  service_name?: string;
  booking_date: string;
  booking_time: string;
  duration_minutes: number;
  status: 'CONFIRMED' | 'CANCELLED' | 'COMPLETED';
  notes: string | null;
  created_at: string;
  updated_at: string;
}

export interface GetBookingsParams {
  status?: 'CONFIRMED' | 'CANCELLED' | 'COMPLETED';
  tenant_id?: string;
  page?: number;
  page_size?: number;
}

export interface BookingListResponse {
  bookings: BookingResponse[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

export interface ErrorResponse {
  error: string;
  message: string;
}
```

### Flutter/Dart Example

```dart
// services/customer_service.dart
import 'dart:convert';
import 'package:http/http.dart' as http;

class CustomerService {
  final String baseUrl;
  final String? token;

  CustomerService({required this.baseUrl, this.token});

  Map<String, String> get _headers => {
    'Content-Type': 'application/json',
    if (token != null) 'Authorization': 'Bearer $token',
  };

  // Authentication
  Future<AuthResponse> register({
    required String email,
    required String password,
    required String firstName,
    required String lastName,
  }) async {
    final response = await http.post(
      Uri.parse('$baseUrl/api/v1/auth/register'),
      headers: {'Content-Type': 'application/json'},
      body: json.encode({
        'email': email,
        'password': password,
        'first_name': firstName,
        'last_name': lastName,
      }),
    );

    if (response.statusCode != 201) {
      throw Exception('Registration failed: ${response.body}');
    }

    return AuthResponse.fromJson(json.decode(response.body));
  }

  Future<AuthResponse> login({
    required String email,
    required String password,
  }) async {
    final response = await http.post(
      Uri.parse('$baseUrl/api/v1/auth/login'),
      headers: {'Content-Type': 'application/json'},
      body: json.encode({
        'email': email,
        'password': password,
      }),
    );

    if (response.statusCode != 200) {
      throw Exception('Login failed: ${response.body}');
    }

    return AuthResponse.fromJson(json.decode(response.body));
  }

  Future<void> logout() async {
    final response = await http.post(
      Uri.parse('$baseUrl/api/v1/auth/logout'),
      headers: _headers,
    );

    if (response.statusCode != 200) {
      throw Exception('Logout failed: ${response.body}');
    }
  }

  Future<User> getProfile() async {
    final response = await http.get(
      Uri.parse('$baseUrl/api/v1/auth/me'),
      headers: _headers,
    );

    if (response.statusCode != 200) {
      throw Exception('Failed to get profile: ${response.body}');
    }

    return User.fromJson(json.decode(response.body));
  }

  Future<void> changePassword({
    required String currentPassword,
    required String newPassword,
  }) async {
    final response = await http.post(
      Uri.parse('$baseUrl/api/v1/auth/change-password'),
      headers: _headers,
      body: json.encode({
        'current_password': currentPassword,
        'new_password': newPassword,
      }),
    );

    if (response.statusCode != 200) {
      throw Exception('Password change failed: ${response.body}');
    }
  }

  // Browse Tenants
  Future<TenantListResponse> browseTenants({
    int page = 1,
    int pageSize = 20,
    String? type,
    String? status,
  }) async {
    final queryParams = <String, String>{
      'page': page.toString(),
      'page_size': pageSize.toString(),
    };
    if (type != null) queryParams['type'] = type;
    if (status != null) queryParams['status'] = status;

    final uri = Uri.parse('$baseUrl/api/v1/tenants').replace(
      queryParameters: queryParams,
    );

    final response = await http.get(uri, headers: _headers);

    if (response.statusCode != 200) {
      throw Exception('Failed to browse tenants: ${response.body}');
    }

    return TenantListResponse.fromJson(json.decode(response.body));
  }

  Future<Tenant> getTenant(String tenantId) async {
    final response = await http.get(
      Uri.parse('$baseUrl/api/v1/tenants/$tenantId'),
      headers: _headers,
    );

    if (response.statusCode != 200) {
      throw Exception('Failed to get tenant: ${response.body}');
    }

    return Tenant.fromJson(json.decode(response.body));
  }

  Future<List<WorkingHours>> getTenantHours(String tenantId) async {
    final response = await http.get(
      Uri.parse('$baseUrl/api/v1/tenants/$tenantId/hours'),
      headers: _headers,
    );

    if (response.statusCode != 200) {
      throw Exception('Failed to get working hours: ${response.body}');
    }

    final List<dynamic> data = json.decode(response.body);
    return data.map((json) => WorkingHours.fromJson(json)).toList();
  }

  Future<List<Holiday>> getTenantHolidays(String tenantId) async {
    final response = await http.get(
      Uri.parse('$baseUrl/api/v1/tenants/$tenantId/holidays'),
      headers: _headers,
    );

    if (response.statusCode != 200) {
      throw Exception('Failed to get holidays: ${response.body}');
    }

    final List<dynamic> data = json.decode(response.body);
    return data.map((json) => Holiday.fromJson(json)).toList();
  }

  // Bookings
  Future<Booking> createBooking({
    required String tenantId,
    required String serviceId,
    required String bookingDate,
    required String bookingTime,
    required int durationMinutes,
    String? notes,
  }) async {
    final response = await http.post(
      Uri.parse('$baseUrl/api/v1/bookings'),
      headers: _headers,
      body: json.encode({
        'tenant_id': tenantId,
        'service_id': serviceId,
        'booking_date': bookingDate,
        'booking_time': bookingTime,
        'duration_minutes': durationMinutes,
        if (notes != null) 'notes': notes,
      }),
    );

    if (response.statusCode != 201) {
      throw Exception('Failed to create booking: ${response.body}');
    }

    return Booking.fromJson(json.decode(response.body));
  }

  Future<BookingListResponse> getMyBookings({
    String? status,
    String? tenantId,
    int page = 1,
    int pageSize = 20,
  }) async {
    final queryParams = <String, String>{
      'page': page.toString(),
      'page_size': pageSize.toString(),
    };
    if (status != null) queryParams['status'] = status;
    if (tenantId != null) queryParams['tenant_id'] = tenantId;

    final uri = Uri.parse('$baseUrl/api/v1/bookings').replace(
      queryParameters: queryParams,
    );

    final response = await http.get(uri, headers: _headers);

    if (response.statusCode != 200) {
      throw Exception('Failed to get bookings: ${response.body}');
    }

    return BookingListResponse.fromJson(json.decode(response.body));
  }

  Future<void> cancelBooking(String bookingId) async {
    final response = await http.delete(
      Uri.parse('$baseUrl/api/v1/bookings/$bookingId'),
      headers: _headers,
    );

    if (response.statusCode != 200) {
      throw Exception('Failed to cancel booking: ${response.body}');
    }
  }

  Future<Booking> updateBooking({
    required String bookingId,
    String? bookingDate,
    String? bookingTime,
    String? notes,
  }) async {
    final body = <String, dynamic>{};
    if (bookingDate != null) body['booking_date'] = bookingDate;
    if (bookingTime != null) body['booking_time'] = bookingTime;
    if (notes != null) body['notes'] = notes;

    final response = await http.put(
      Uri.parse('$baseUrl/api/v1/bookings/$bookingId'),
      headers: _headers,
      body: json.encode(body),
    );

    if (response.statusCode != 200) {
      throw Exception('Failed to update booking: ${response.body}');
    }

    return Booking.fromJson(json.decode(response.body));
  }
}
```

---

## Quick Reference Table

### Customer Authentication APIs

| Endpoint | Method | Auth | Description |
|----------|--------|------|-------------|
| `/api/v1/auth/register` | POST | No | Register as customer (public) |
| `/api/v1/auth/login` | POST | No | Login |
| `/api/v1/auth/refresh` | POST | No | Refresh token |
| `/api/v1/auth/logout` | POST | Yes | Logout |
| `/api/v1/auth/me` | GET | Yes | Get current profile |
| `/api/v1/auth/change-password` | POST | Yes | Change password |

### Customer Tenant/Business APIs

| Endpoint | Method | Auth | Description |
|----------|--------|------|-------------|
| `/api/v1/tenants` | GET | Yes | Browse all tenants/businesses |
| `/api/v1/tenants/:id` | GET | Yes | Get tenant details |
| `/api/v1/tenants/:id/hours` | GET | Yes | Get working hours |
| `/api/v1/tenants/:id/holidays` | GET | Yes | Get holidays/closures |

### Customer Booking APIs

| Endpoint | Method | Auth | Description |
|----------|--------|------|-------------|
| `/api/v1/bookings` | POST | Yes | Create booking |
| `/api/v1/bookings` | GET | Yes | Get my bookings |
| `/api/v1/bookings/:id` | PUT | Yes | Update booking |
| `/api/v1/bookings/:id` | DELETE | Yes | Cancel booking |

---

## Implementation Status

### ✅ Implemented
- Customer registration (`POST /api/v1/auth/register`)
- Customer login (`POST /api/v1/auth/login`)
- Token refresh (`POST /api/v1/auth/refresh`)
- Logout (`POST /api/v1/auth/logout`)
- Get profile (`GET /api/v1/auth/me`)
- Change password (`POST /api/v1/auth/change-password`)
- View tenant details (`GET /api/v1/tenants/:id`)
- View working hours (`GET /api/v1/tenants/:id/hours`)
- View holidays (`GET /api/v1/tenants/:id/holidays`)

### 🔨 Needs Implementation
- Update profile (`PUT /api/v1/auth/me`) - Should allow customers to update name/email
- Browse tenants (`GET /api/v1/tenants`) - Currently SUPER_ADMIN only, should allow CUSTOMER access
- Create booking (`POST /api/v1/bookings`) - Booking service needs implementation
- Get my bookings (`GET /api/v1/bookings`) - Booking service needs implementation
- Update booking (`PUT /api/v1/bookings/:id`) - Booking service needs implementation
- Cancel booking (`DELETE /api/v1/bookings/:id`) - Booking service needs implementation

---

## Notes

1. **Customer Role:** Customers have `role: "CUSTOMER"` and `tenant_id: NULL` initially. They don't belong to any tenant until they make bookings.

2. **Tenant Access:** Customers can view tenant information (details, hours, holidays) but cannot modify them. Only ADMIN/STAFF can modify tenant settings.

3. **Booking Service:** The booking service is currently a skeleton. All booking-related endpoints need to be implemented in the `booking-service`.

4. **Authentication:** All protected endpoints require a valid JWT token in the `Authorization` header.

5. **Error Handling:** All endpoints return consistent error responses with `error` and `message` fields.

---

**Last Updated:** January 23, 2026
