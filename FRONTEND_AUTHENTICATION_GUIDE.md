# 🚀 Frontend Authentication Guide

Complete guide for integrating with the SaaS Platform API from your Flutter, React, Vue, or any frontend application.

## 📋 Table of Contents

1. [Overview](#overview)
2. [Base Configuration](#base-configuration)
3. [Authentication Flow](#authentication-flow)
4. [Token Storage](#token-storage)
5. [Making Authenticated Requests](#making-authenticated-requests)
6. [API Endpoints Reference](#api-endpoints-reference)
7. [Error Handling](#error-handling)
8. [Token Refresh](#token-refresh)
9. [Complete Examples](#complete-examples)

---

## 🌐 Overview

The SaaS Platform uses **JWT (JSON Web Tokens)** for authentication. All protected endpoints require a valid JWT token in the `Authorization` header.

### Base URL
```
http://localhost:8002/api/v1
```

### CORS Configuration
✅ **Dual-Layer CORS Protection:**
   - **Kong API Gateway** (Primary): Handles CORS at the gateway level for all services
   - **Service-Level** (Fallback): Each service has its own CORS middleware for direct access scenarios

✅ CORS is enabled for all services, allowing requests from any origin (`*`).  
✅ Credentials (cookies/auth headers) are supported.  
✅ Preflight OPTIONS requests are handled automatically.  
✅ Supports localhost and 127.0.0.1 for development.  
✅ Production-ready with configurable origin whitelisting.

---

## ⚙️ Base Configuration

### Environment Variables
```json
{
  "API_BASE_URL": "http://localhost:8002/api/v1",
  "AUTH_ENDPOINT": "/auth",
  "TOKEN_STORAGE_KEY": "auth_tokens"
}
```

### Required Headers
```json
{
  "Content-Type": "application/json",
  "Authorization": "Bearer <access_token>"
}
```

---

## 🔐 Authentication Flow

### Step 1: Register a New User

**Endpoint:** `POST /api/v1/auth/register`

**Request:**
```json
{
  "email": "user@example.com",
  "password": "SecurePassword123!",
  "first_name": "John",
  "last_name": "Doe"
}
```

**Response (Success - 201):**
```json
{
  "success": true,
  "message": "User registered successfully",
  "user": {
    "id": "7ac45b69-b55a-4184-9163-f6bf2ac3eec9",
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "role": "USER",
    "is_active": true
  }
}
```

**Response (Error - 400):**
```json
{
  "error": "validation_error",
  "message": "Email already exists"
}
```

### Step 2: Login

**Endpoint:** `POST /api/v1/auth/login`

**Request:**
```json
{
  "email": "user@example.com",
  "password": "SecurePassword123!"
}
```

**Response (Success - 200):**
```json
{
  "success": true,
  "message": "Welcome back, John Doe! You are logged in as Administrator of Organization 61b6fb67. You have full access to manage your organization.",
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI3YWM0NWI2OS1iNTVhLTQxODQtOTE2My1mNmJmMmFjM2VlYzkiLCJlbWFpbCI6InVzZXJAZXhhbXBsZS5jb20iLCJyb2xlIjoiQURNSU4iLCJ0ZW5hbnRfaWQiOiI2MWI2ZmI2Ny00NzFkLTQwZWYtOTljYi0zZDJmYmUzM2M3NjkiLCJzZXNzaW9uX2lkIjoiMTYzN2I3N2QtNGZjMi00YjJjLTljZTQtZTgxNzNiMTMyOTAyIiwidHlwZSI6ImFjY2VzcyIsImlzcyI6ImJvb2tpbmctcGxhdGZvcm0iLCJleHAiOjE3Njg3MjE2MTIsIm5iZiI6MTc2ODcyMDcxMiwiaWF0IjoxNzY4NzIwNzEyLCJqdGkiOiIxNjM3Yjc3ZC00ZmMyLTRiMmMtOWNlNC1lODE3M2IxMzI5MDIifQ.jGgi8yzWZuJ-6m68XY84lBvl80G-mHCOtYaQ0pmDHHA",
  "refresh_token": "fd5c42f2-605a-4e40-9335-180bbadc423a",
  "token_type": "Bearer",
  "expires_in": 900,
  "user": {
    "id": "7ac45b69-b55a-4184-9163-f6bf2ac3eec9",
    "tenant_id": "61b6fb67-471d-40ef-99cb-3d2fbe33c769",
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "role": "ADMIN",
    "is_active": true
  }
}
```

**Response (Error - 401):**
```json
{
  "error": "unauthorized",
  "message": "Invalid email or password"
}
```

### Step 3: Store Tokens

**⚠️ IMPORTANT:** Store both `access_token` and `refresh_token` securely.

---

## 💾 Token Storage

### Security Best Practices

1. **Never store tokens in localStorage** (XSS vulnerable)
2. **Use secure storage:**
   - **Flutter:** `flutter_secure_storage` or `shared_preferences` with encryption
   - **React/Web:** `httpOnly` cookies (server-side) or `sessionStorage` (client-side)
   - **React Native:** `react-native-keychain` or `@react-native-async-storage/async-storage`

### Storage Structure

```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "fd5c42f2-605a-4e40-9335-180bbadc423a",
  "token_type": "Bearer",
  "expires_in": 900,
  "expires_at": 1768721612000,
  "user": {
    "id": "7ac45b69-b55a-4184-9163-f6bf2ac3eec9",
    "tenant_id": "61b6fb67-471d-40ef-99cb-3d2fbe33c769",
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "role": "ADMIN"
  }
}
```

### Flutter Example (Secure Storage)

```dart
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

class AuthService {
  final _storage = FlutterSecureStorage();
  
  Future<void> saveTokens(Map<String, dynamic> loginResponse) async {
    await _storage.write(key: 'access_token', value: loginResponse['access_token']);
    await _storage.write(key: 'refresh_token', value: loginResponse['refresh_token']);
    await _storage.write(key: 'user_id', value: loginResponse['user']['id']);
    await _storage.write(key: 'tenant_id', value: loginResponse['user']['tenant_id']);
    await _storage.write(key: 'user_role', value: loginResponse['user']['role']);
    
    // Calculate expiration timestamp
    final expiresAt = DateTime.now().add(Duration(seconds: loginResponse['expires_in']));
    await _storage.write(key: 'expires_at', value: expiresAt.millisecondsSinceEpoch.toString());
  }
  
  Future<String?> getAccessToken() async {
    return await _storage.read(key: 'access_token');
  }
  
  Future<bool> isTokenExpired() async {
    final expiresAtStr = await _storage.read(key: 'expires_at');
    if (expiresAtStr == null) return true;
    
    final expiresAt = DateTime.fromMillisecondsSinceEpoch(int.parse(expiresAtStr));
    return DateTime.now().isAfter(expiresAt);
  }
}
```

### React/JavaScript Example

```javascript
// Using sessionStorage (cleared on tab close)
class AuthService {
  saveTokens(loginResponse) {
    const expiresAt = Date.now() + (loginResponse.expires_in * 1000);
    
    sessionStorage.setItem('access_token', loginResponse.access_token);
    sessionStorage.setItem('refresh_token', loginResponse.refresh_token);
    sessionStorage.setItem('expires_at', expiresAt.toString());
    sessionStorage.setItem('user', JSON.stringify(loginResponse.user));
  }
  
  getAccessToken() {
    return sessionStorage.getItem('access_token');
  }
  
  isTokenExpired() {
    const expiresAt = sessionStorage.getItem('expires_at');
    if (!expiresAt) return true;
    
    return Date.now() >= parseInt(expiresAt);
  }
  
  clearTokens() {
    sessionStorage.removeItem('access_token');
    sessionStorage.removeItem('refresh_token');
    sessionStorage.removeItem('expires_at');
    sessionStorage.removeItem('user');
  }
}
```

---

## 📡 Making Authenticated Requests

### Request Interceptor Pattern

All protected endpoints require the `Authorization` header with the Bearer token.

### Flutter Example (Dio)

```dart
import 'package:dio/dio.dart';
import 'auth_service.dart';

class ApiClient {
  final Dio _dio = Dio();
  final AuthService _authService = AuthService();
  
  ApiClient() {
    _dio.options.baseUrl = 'http://localhost:8002/api/v1';
    _dio.options.headers['Content-Type'] = 'application/json';
    
    // Add interceptor for automatic token injection
    _dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (options, handler) async {
          final token = await _authService.getAccessToken();
          if (token != null) {
            options.headers['Authorization'] = 'Bearer $token';
          }
          handler.next(options);
        },
        onError: (error, handler) async {
          // Handle 401 - Token expired, try refresh
          if (error.response?.statusCode == 401) {
            final refreshed = await _authService.refreshToken();
            if (refreshed) {
              // Retry original request
              final opts = error.requestOptions;
              final token = await _authService.getAccessToken();
              opts.headers['Authorization'] = 'Bearer $token';
              final response = await _dio.request(
                opts.path,
                options: Options(method: opts.method),
                data: opts.data,
              );
              return handler.resolve(response);
            }
          }
          handler.next(error);
        },
      ),
    );
  }
  
  Future<Response> get(String path) => _dio.get(path);
  Future<Response> post(String path, dynamic data) => _dio.post(path, data: data);
  Future<Response> put(String path, dynamic data) => _dio.put(path, data: data);
  Future<Response> delete(String path) => _dio.delete(path);
}
```

### React/JavaScript Example (Axios)

```javascript
import axios from 'axios';
import { authService } from './authService';

const apiClient = axios.create({
  baseURL: 'http://localhost:8002/api/v1',
  headers: {
    'Content-Type': 'application/json',
  },
});

// Request interceptor - Add token to all requests
apiClient.interceptors.request.use(
  (config) => {
    const token = authService.getAccessToken();
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => Promise.reject(error)
);

// Response interceptor - Handle token refresh
apiClient.interceptors.response.use(
  (response) => response,
  async (error) => {
    const originalRequest = error.config;
    
    // If 401 and not already retrying
    if (error.response?.status === 401 && !originalRequest._retry) {
      originalRequest._retry = true;
      
      try {
        const refreshed = await authService.refreshToken();
        if (refreshed) {
          const token = authService.getAccessToken();
          originalRequest.headers.Authorization = `Bearer ${token}`;
          return apiClient(originalRequest);
        }
      } catch (refreshError) {
        authService.clearTokens();
        window.location.href = '/login';
        return Promise.reject(refreshError);
      }
    }
    
    return Promise.reject(error);
  }
);

export default apiClient;
```

---

## 📚 API Endpoints Reference

### 🔓 Public Endpoints (No Authentication)

#### 1. Register User
```json
{
  "method": "POST",
  "endpoint": "/api/v1/auth/register",
  "headers": {
    "Content-Type": "application/json"
  },
  "body": {
    "email": "user@example.com",
    "password": "SecurePassword123!",
    "first_name": "John",
    "last_name": "Doe"
  },
  "success_response": {
    "status": 201,
    "body": {
      "success": true,
      "message": "User registered successfully",
      "user": {
        "id": "uuid",
        "email": "user@example.com",
        "first_name": "John",
        "last_name": "Doe",
        "role": "USER",
        "is_active": true
      }
    }
  }
}
```

#### 2. Login
```json
{
  "method": "POST",
  "endpoint": "/api/v1/auth/login",
  "headers": {
    "Content-Type": "application/json"
  },
  "body": {
    "email": "user@example.com",
    "password": "SecurePassword123!"
  },
  "success_response": {
    "status": 200,
    "body": {
      "success": true,
      "message": "Welcome back, John Doe!",
      "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
      "refresh_token": "uuid",
      "token_type": "Bearer",
      "expires_in": 900,
      "user": {
        "id": "uuid",
        "tenant_id": "uuid",
        "email": "user@example.com",
        "first_name": "John",
        "last_name": "Doe",
        "role": "ADMIN",
        "is_active": true
      }
    }
  }
}
```

#### 3. Refresh Token
```json
{
  "method": "POST",
  "endpoint": "/api/v1/auth/refresh",
  "headers": {
    "Content-Type": "application/json"
  },
  "body": {
    "refresh_token": "fd5c42f2-605a-4e40-9335-180bbadc423a"
  },
  "success_response": {
    "status": 200,
    "body": {
      "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
      "refresh_token": "new-refresh-token-uuid",
      "token_type": "Bearer",
      "expires_in": 900
    }
  }
}
```

#### 4. Logout
```json
{
  "method": "POST",
  "endpoint": "/api/v1/auth/logout",
  "headers": {
    "Authorization": "Bearer <access_token>",
    "Content-Type": "application/json"
  },
  "body": {
    "refresh_token": "fd5c42f2-605a-4e40-9335-180bbadc423a"
  },
  "success_response": {
    "status": 200,
    "body": {
      "success": true,
      "message": "Logged out successfully"
    }
  }
}
```

#### 5. Get Current User Profile
```json
{
  "method": "GET",
  "endpoint": "/api/v1/auth/me",
  "headers": {
    "Authorization": "Bearer <access_token>"
  },
  "success_response": {
    "status": 200,
    "body": {
      "id": "uuid",
      "email": "user@example.com",
      "first_name": "John",
      "last_name": "Doe",
      "role": "ADMIN",
      "tenant_id": "uuid",
      "is_active": true
    }
  }
}
```

---

### 🔒 Protected Endpoints (Require Authentication)

All protected endpoints require:
```json
{
  "headers": {
    "Authorization": "Bearer <access_token>",
    "Content-Type": "application/json"
  }
}
```

#### Tenant Service Endpoints

##### 1. Create Tenant
```json
{
  "method": "POST",
  "endpoint": "/api/v1/tenants",
  "headers": {
    "Authorization": "Bearer <access_token>",
    "Content-Type": "application/json"
  },
  "body": {
    "name": "Downtown Medical Clinic",
    "type": "CLINIC",
    "owner_user_id": "7ac45b69-b55a-4184-9163-f6bf2ac3eec9",
    "timezone": "America/New_York"
  },
  "success_response": {
    "status": 201,
    "body": {
      "id": "uuid",
      "name": "Downtown Medical Clinic",
      "type": "CLINIC",
      "owner_user_id": "uuid",
      "status": "ACTIVE",
      "timezone": "America/New_York",
      "created_at": "2024-01-18T10:00:00Z",
      "updated_at": "2024-01-18T10:00:00Z"
    }
  }
}
```

##### 2. Get Tenant by ID
```json
{
  "method": "GET",
  "endpoint": "/api/v1/tenants/{tenant_id}",
  "headers": {
    "Authorization": "Bearer <access_token>"
  },
  "success_response": {
    "status": 200,
    "body": {
      "id": "uuid",
      "name": "Downtown Medical Clinic",
      "type": "CLINIC",
      "owner_user_id": "uuid",
      "status": "ACTIVE",
      "timezone": "America/New_York",
      "created_at": "2024-01-18T10:00:00Z",
      "updated_at": "2024-01-18T10:00:00Z"
    }
  }
}
```

##### 3. Update Tenant
```json
{
  "method": "PUT",
  "endpoint": "/api/v1/tenants/{tenant_id}",
  "headers": {
    "Authorization": "Bearer <access_token>",
    "Content-Type": "application/json"
  },
  "body": {
    "name": "Updated Clinic Name",
    "timezone": "America/Los_Angeles"
  },
  "success_response": {
    "status": 200,
    "body": {
      "id": "uuid",
      "name": "Updated Clinic Name",
      "type": "CLINIC",
      "timezone": "America/Los_Angeles",
      "updated_at": "2024-01-18T11:00:00Z"
    }
  }
}
```

##### 4. Delete Tenant
```json
{
  "method": "DELETE",
  "endpoint": "/api/v1/tenants/{tenant_id}",
  "headers": {
    "Authorization": "Bearer <access_token>"
  },
  "success_response": {
    "status": 200,
    "body": {
      "success": true,
      "message": "Tenant deleted successfully"
    }
  }
}
```

##### 5. Get Tenant Settings
```json
{
  "method": "GET",
  "endpoint": "/api/v1/tenants/{tenant_id}/settings",
  "headers": {
    "Authorization": "Bearer <access_token>"
  },
  "success_response": {
    "status": 200,
    "body": {
      "tenant_id": "uuid",
      "booking_advance_days": 30,
      "cancellation_hours": 24,
      "auto_confirm": true,
      "send_reminders": true,
      "reminder_hours_before": 2
    }
  }
}
```

##### 6. Update Tenant Settings
```json
{
  "method": "PUT",
  "endpoint": "/api/v1/tenants/{tenant_id}/settings",
  "headers": {
    "Authorization": "Bearer <access_token>",
    "Content-Type": "application/json"
  },
  "body": {
    "booking_advance_days": 60,
    "cancellation_hours": 48,
    "auto_confirm": false
  },
  "success_response": {
    "status": 200,
    "body": {
      "tenant_id": "uuid",
      "booking_advance_days": 60,
      "cancellation_hours": 48,
      "auto_confirm": false,
      "send_reminders": true,
      "reminder_hours_before": 2
    }
  }
}
```

##### 7. Get Working Hours
```json
{
  "method": "GET",
  "endpoint": "/api/v1/tenants/{tenant_id}/working-hours",
  "headers": {
    "Authorization": "Bearer <access_token>"
  },
  "success_response": {
    "status": 200,
    "body": [
      {
        "id": "uuid",
        "tenant_id": "uuid",
        "day_of_week": 1,
        "start_time": "09:00:00",
        "end_time": "17:00:00",
        "is_available": true
      }
    ]
  }
}
```

##### 8. Update Working Hours
```json
{
  "method": "PUT",
  "endpoint": "/api/v1/tenants/{tenant_id}/working-hours",
  "headers": {
    "Authorization": "Bearer <access_token>",
    "Content-Type": "application/json"
  },
  "body": {
    "working_hours": [
      {
        "day_of_week": 1,
        "start_time": "09:00:00",
        "end_time": "17:00:00",
        "is_available": true
      },
      {
        "day_of_week": 2,
        "start_time": "09:00:00",
        "end_time": "17:00:00",
        "is_available": true
      }
    ]
  },
  "success_response": {
    "status": 200,
    "body": {
      "success": true,
      "message": "Working hours updated successfully"
    }
  }
}
```

##### 9. Create Holiday
```json
{
  "method": "POST",
  "endpoint": "/api/v1/tenants/{tenant_id}/holidays",
  "headers": {
    "Authorization": "Bearer <access_token>",
    "Content-Type": "application/json"
  },
  "body": {
    "name": "New Year's Day",
    "date": "2024-01-01",
    "is_recurring": true
  },
  "success_response": {
    "status": 201,
    "body": {
      "id": "uuid",
      "tenant_id": "uuid",
      "name": "New Year's Day",
      "date": "2024-01-01",
      "is_recurring": true,
      "created_at": "2024-01-18T10:00:00Z"
    }
  }
}
```

##### 10. Get Holidays
```json
{
  "method": "GET",
  "endpoint": "/api/v1/tenants/{tenant_id}/holidays",
  "headers": {
    "Authorization": "Bearer <access_token>"
  },
  "success_response": {
    "status": 200,
    "body": [
      {
        "id": "uuid",
        "tenant_id": "uuid",
        "name": "New Year's Day",
        "date": "2024-01-01",
        "is_recurring": true
      }
    ]
  }
}
```

##### 11. Delete Holiday
```json
{
  "method": "DELETE",
  "endpoint": "/api/v1/tenants/{tenant_id}/holidays/{holiday_id}",
  "headers": {
    "Authorization": "Bearer <access_token>"
  },
  "success_response": {
    "status": 200,
    "body": {
      "success": true,
      "message": "Holiday deleted successfully"
    }
  }
}
```

##### 12. Create Staff Member
```json
{
  "method": "POST",
  "endpoint": "/api/v1/tenants/{tenant_id}/staff",
  "headers": {
    "Authorization": "Bearer <access_token>",
    "Content-Type": "application/json"
  },
  "body": {
    "user_id": "uuid",
    "role": "DOCTOR",
    "specialization": "Cardiology",
    "is_active": true
  },
  "success_response": {
    "status": 201,
    "body": {
      "id": "uuid",
      "tenant_id": "uuid",
      "user_id": "uuid",
      "role": "DOCTOR",
      "specialization": "Cardiology",
      "is_active": true,
      "created_at": "2024-01-18T10:00:00Z"
    }
  }
}
```

##### 13. Get Staff Members
```json
{
  "method": "GET",
  "endpoint": "/api/v1/tenants/{tenant_id}/staff",
  "headers": {
    "Authorization": "Bearer <access_token>"
  },
  "success_response": {
    "status": 200,
    "body": [
      {
        "id": "uuid",
        "tenant_id": "uuid",
        "user_id": "uuid",
        "role": "DOCTOR",
        "specialization": "Cardiology",
        "is_active": true
      }
    ]
  }
}
```

##### 14. Update Staff Member
```json
{
  "method": "PUT",
  "endpoint": "/api/v1/tenants/{tenant_id}/staff/{staff_id}",
  "headers": {
    "Authorization": "Bearer <access_token>",
    "Content-Type": "application/json"
  },
  "body": {
    "role": "NURSE",
    "specialization": "General",
    "is_active": false
  },
  "success_response": {
    "status": 200,
    "body": {
      "id": "uuid",
      "role": "NURSE",
      "specialization": "General",
      "is_active": false,
      "updated_at": "2024-01-18T11:00:00Z"
    }
  }
}
```

##### 15. Delete Staff Member
```json
{
  "method": "DELETE",
  "endpoint": "/api/v1/tenants/{tenant_id}/staff/{staff_id}",
  "headers": {
    "Authorization": "Bearer <access_token>"
  },
  "success_response": {
    "status": 200,
    "body": {
      "success": true,
      "message": "Staff member deleted successfully"
    }
  }
}
```

---

## ⚠️ Error Handling

### Common Error Responses

#### 400 Bad Request
```json
{
  "error": "validation_error",
  "message": "Invalid input data"
}
```

#### 401 Unauthorized
```json
{
  "error": "unauthorized",
  "message": "Invalid or expired token"
}
```

#### 403 Forbidden
```json
{
  "error": "access_denied",
  "message": "Insufficient permissions"
}
```

#### 404 Not Found
```json
{
  "error": "not_found",
  "message": "Resource not found"
}
```

#### 500 Internal Server Error
```json
{
  "error": "internal_error",
  "message": "An unexpected error occurred"
}
```

### Error Handling Example

```javascript
async function makeRequest(url, options = {}) {
  try {
    const response = await fetch(url, {
      ...options,
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${getAccessToken()}`,
        ...options.headers,
      },
    });
    
    if (!response.ok) {
      const error = await response.json();
      
      switch (response.status) {
        case 401:
          // Token expired - try refresh
          await refreshToken();
          return makeRequest(url, options); // Retry
          
        case 403:
          // Access denied
          throw new Error('You do not have permission to perform this action');
          
        case 404:
          throw new Error('Resource not found');
          
        case 500:
          throw new Error('Server error. Please try again later.');
          
        default:
          throw new Error(error.message || 'An error occurred');
      }
    }
    
    return await response.json();
  } catch (error) {
    console.error('Request failed:', error);
    throw error;
  }
}
```

---

## 🔄 Token Refresh

### When to Refresh

- **Access token expires:** 15 minutes (900 seconds)
- **Refresh token expires:** 7 days
- **Best practice:** Refresh access token 1-2 minutes before expiration

### Refresh Flow

```javascript
async function refreshToken() {
  const refreshToken = getRefreshToken();
  if (!refreshToken) {
    // Redirect to login
    return false;
  }
  
  try {
    const response = await fetch('http://localhost:8002/api/v1/auth/refresh', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        refresh_token: refreshToken,
      }),
    });
    
    if (response.ok) {
      const data = await response.json();
      saveTokens(data);
      return true;
    } else {
      // Refresh token expired - logout
      clearTokens();
      redirectToLogin();
      return false;
    }
  } catch (error) {
    console.error('Token refresh failed:', error);
    clearTokens();
    redirectToLogin();
    return false;
  }
}
```

### Automatic Token Refresh (Flutter Example)

```dart
class TokenRefreshInterceptor extends Interceptor {
  final AuthService _authService = AuthService();
  
  @override
  void onError(DioError err, ErrorInterceptorHandler handler) async {
    if (err.response?.statusCode == 401) {
      // Token expired, try refresh
      final refreshed = await _authService.refreshToken();
      if (refreshed) {
        // Retry original request
        final opts = err.requestOptions;
        final token = await _authService.getAccessToken();
        opts.headers['Authorization'] = 'Bearer $token';
        
        try {
          final response = await Dio().request(
            opts.path,
            options: Options(
              method: opts.method,
              headers: opts.headers,
            ),
            data: opts.data,
            queryParameters: opts.queryParameters,
          );
          handler.resolve(response);
          return;
        } catch (e) {
          handler.reject(err);
          return;
        }
      }
    }
    handler.next(err);
  }
}
```

---

## 📝 Complete Examples

### Flutter Complete Example

```dart
// main.dart
import 'package:flutter/material.dart';
import 'package:dio/dio.dart';
import 'auth_service.dart';
import 'api_client.dart';

void main() {
  runApp(MyApp());
}

class MyApp extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'SaaS Platform',
      home: LoginScreen(),
    );
  }
}

// Login Screen
class LoginScreen extends StatefulWidget {
  @override
  _LoginScreenState createState() => _LoginScreenState();
}

class _LoginScreenState extends State<LoginScreen> {
  final _emailController = TextEditingController();
  final _passwordController = TextEditingController();
  final _apiClient = ApiClient();
  final _authService = AuthService();
  
  Future<void> _login() async {
    try {
      final response = await _apiClient.post('/auth/login', {
        'email': _emailController.text,
        'password': _passwordController.text,
      });
      
      if (response.statusCode == 200) {
        await _authService.saveTokens(response.data);
        Navigator.pushReplacement(
          context,
          MaterialPageRoute(builder: (context) => HomeScreen()),
        );
      }
    } catch (e) {
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Login failed: ${e.toString()}')),
      );
    }
  }
  
  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: Text('Login')),
      body: Padding(
        padding: EdgeInsets.all(16.0),
        child: Column(
          children: [
            TextField(
              controller: _emailController,
              decoration: InputDecoration(labelText: 'Email'),
            ),
            TextField(
              controller: _passwordController,
              decoration: InputDecoration(labelText: 'Password'),
              obscureText: true,
            ),
            ElevatedButton(
              onPressed: _login,
              child: Text('Login'),
            ),
          ],
        ),
      ),
    );
  }
}

// Home Screen with API calls
class HomeScreen extends StatefulWidget {
  @override
  _HomeScreenState createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  final _apiClient = ApiClient();
  Map<String, dynamic>? _tenant;
  
  @override
  void initState() {
    super.initState();
    _loadTenant();
  }
  
  Future<void> _loadTenant() async {
    try {
      final authService = AuthService();
      final user = await authService.getUser();
      if (user != null && user['tenant_id'] != null) {
        final response = await _apiClient.get('/tenants/${user['tenant_id']}');
        setState(() {
          _tenant = response.data;
        });
      }
    } catch (e) {
      print('Error loading tenant: $e');
    }
  }
  
  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: Text('Home')),
      body: _tenant == null
          ? Center(child: CircularProgressIndicator())
          : Padding(
              padding: EdgeInsets.all(16.0),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text('Tenant: ${_tenant!['name']}', style: TextStyle(fontSize: 20)),
                  Text('Type: ${_tenant!['type']}'),
                  Text('Status: ${_tenant!['status']}'),
                ],
              ),
            ),
    );
  }
}
```

### React Complete Example

```javascript
// App.js
import React, { useState, useEffect } from 'react';
import axios from 'axios';
import { authService } from './services/authService';
import Login from './components/Login';
import Dashboard from './components/Dashboard';

function App() {
  const [isAuthenticated, setIsAuthenticated] = useState(false);
  const [loading, setLoading] = useState(true);
  
  useEffect(() => {
    checkAuth();
  }, []);
  
  const checkAuth = async () => {
    const token = authService.getAccessToken();
    if (token && !authService.isTokenExpired()) {
      setIsAuthenticated(true);
    }
    setLoading(false);
  };
  
  const handleLogin = async (email, password) => {
    try {
      const response = await axios.post('http://localhost:8002/api/v1/auth/login', {
        email,
        password,
      });
      
      authService.saveTokens(response.data);
      setIsAuthenticated(true);
    } catch (error) {
      throw error;
    }
  };
  
  const handleLogout = () => {
    authService.clearTokens();
    setIsAuthenticated(false);
  };
  
  if (loading) {
    return <div>Loading...</div>;
  }
  
  return (
    <div className="App">
      {isAuthenticated ? (
        <Dashboard onLogout={handleLogout} />
      ) : (
        <Login onLogin={handleLogin} />
      )}
    </div>
  );
}

export default App;

// components/Dashboard.js
import React, { useState, useEffect } from 'react';
import apiClient from '../services/apiClient';

function Dashboard({ onLogout }) {
  const [tenant, setTenant] = useState(null);
  const [loading, setLoading] = useState(true);
  
  useEffect(() => {
    loadTenant();
  }, []);
  
  const loadTenant = async () => {
    try {
      const user = JSON.parse(sessionStorage.getItem('user'));
      if (user && user.tenant_id) {
        const response = await apiClient.get(`/tenants/${user.tenant_id}`);
        setTenant(response.data);
      }
    } catch (error) {
      console.error('Error loading tenant:', error);
    } finally {
      setLoading(false);
    }
  };
  
  if (loading) {
    return <div>Loading...</div>;
  }
  
  return (
    <div>
      <h1>Dashboard</h1>
      {tenant && (
        <div>
          <h2>{tenant.name}</h2>
          <p>Type: {tenant.type}</p>
          <p>Status: {tenant.status}</p>
        </div>
      )}
      <button onClick={onLogout}>Logout</button>
    </div>
  );
}

export default Dashboard;
```

---

## 🎯 Quick Reference

### Base URL
```
http://localhost:8002/api/v1
```

### Token Format
```
Authorization: Bearer <access_token>
```

### Token Expiration
- **Access Token:** 15 minutes (900 seconds)
- **Refresh Token:** 7 days

### Required Headers
```json
{
  "Content-Type": "application/json",
  "Authorization": "Bearer <token>"
}
```

### CORS
✅ Enabled for all origins  
✅ Credentials supported  
✅ All HTTP methods allowed

---

## 📞 Support

For issues or questions:
1. Check error responses for detailed messages
2. Verify token is not expired
3. Ensure correct base URL and endpoint paths
4. Check network connectivity to `http://localhost:8002`

---

**Last Updated:** January 2024  
**API Version:** v1  
**Authentication:** JWT Bearer Token
