# Auth Service API Documentation

## Base URL
```
http://localhost:8000/api/v1  (via Kong Gateway)
http://localhost:8081/api/v1  (direct)
```

## Roles
| Role | Description |
|------|-------------|
| `SUPER_ADMIN` | Business owner - the product provider who owns the SaaS subscription |
| `ADMIN` | Department admin (e.g., sales admin, inventory admin) |
| `STAFF` | Regular staff member |
| `CUSTOMER` | End customer |

---

## 1. Health Check

### GET `/api/v1/health`

Check if auth service is running.

**Request:**
```
GET /api/v1/health
```

**Response (200 OK):**
```json
{
  "status": "healthy",
  "service": "auth-service"
}
```

---

## 2. Register (Public)

### POST `/api/v1/auth/register`

Register a new user account.

**Request:**
```
POST /api/v1/auth/register
Content-Type: application/json
```

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "SecurePass123!",
  "first_name": "John",
  "last_name": "Doe",
  "role": "SUPER_ADMIN",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Fields:**
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `email` | string | Yes | Valid email address |
| `password` | string | Yes | Minimum 8 characters |
| `first_name` | string | Yes | User's first name |
| `last_name` | string | Yes | User's last name |
| `role` | string | No | One of: `SUPER_ADMIN`, `ADMIN`, `STAFF`, `CUSTOMER`. Default: `CUSTOMER` (or `ADMIN` if new tenant) |
| `tenant_id` | UUID | No | If not provided, creates new tenant automatically |

**Success Response (201 Created):**
```json
{
  "success": true,
  "message": "Welcome, John Doe! You have successfully created your organization and been assigned the Administrator role. You now have full access to manage your organization.",
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000",
  "token_type": "Bearer",
  "expires_in": 900,
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440001",
    "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "role": "SUPER_ADMIN",
    "is_active": true
  }
}
```

**Error Response (400 Bad Request):**
```json
{
  "error": "validation_error",
  "message": "Key: 'RegisterRequest.Email' Error:Field validation for 'Email' failed on the 'email' tag"
}
```

```json
{
  "error": "registration_failed",
  "message": "user with email user@example.com already exists"
}
```

---

## 3. Login (Public)

### POST `/api/v1/auth/login`

Authenticate user and get tokens.

**Request:**
```
POST /api/v1/auth/login
Content-Type: application/json
```

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "SecurePass123!"
}
```

**Fields:**
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `email` | string | Yes | Valid email address |
| `password` | string | Yes | User's password |

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Welcome back, John Doe! You are logged in as Administrator of Organization 550e8400. You have full access to manage your organization.",
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000",
  "token_type": "Bearer",
  "expires_in": 900,
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440001",
    "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "role": "SUPER_ADMIN",
    "is_active": true
  }
}
```

**Error Response (401 Unauthorized):**
```json
{
  "error": "authentication_failed",
  "message": "invalid credentials"
}
```

```json
{
  "error": "authentication_failed",
  "message": "user account is inactive"
}
```

---

## 4. Refresh Token (Public)

### POST `/api/v1/auth/refresh`

Get new access token using refresh token.

**Request:**
```
POST /api/v1/auth/refresh
Content-Type: application/json
```

**Request Body:**
```json
{
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Fields:**
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `refresh_token` | string | Yes | Valid refresh token from login/register |

**Success Response (200 OK):**
```json
{
  "success": true,
  "message": "Welcome back, John Doe! You are logged in as Administrator of Organization 550e8400. You have full access to manage your organization.",
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "660e8400-e29b-41d4-a716-446655440000",
  "token_type": "Bearer",
  "expires_in": 900,
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440001",
    "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "role": "SUPER_ADMIN",
    "is_active": true
  }
}
```

**Error Response (401 Unauthorized):**
```json
{
  "error": "token_refresh_failed",
  "message": "invalid refresh token"
}
```

```json
{
  "error": "token_refresh_failed",
  "message": "session has been revoked"
}
```

```json
{
  "error": "token_refresh_failed",
  "message": "refresh token expired"
}
```

---

## 5. Logout (Protected)

### POST `/api/v1/auth/logout`

Logout user and invalidate session.

**Request:**
```
POST /api/v1/auth/logout
Authorization: Bearer <access_token>
```

**Headers:**
| Header | Required | Description |
|--------|----------|-------------|
| `Authorization` | Yes | Bearer token from login/register |

**Success Response (200 OK):**
```json
{
  "message": "logged out successfully"
}
```

**Error Response (401 Unauthorized):**
```json
{
  "error": "unauthorized",
  "message": "session not found"
}
```

---

## 6. Get Current User (Protected)

### GET `/api/v1/auth/me`

Get current authenticated user's profile.

**Request:**
```
GET /api/v1/auth/me
Authorization: Bearer <access_token>
```

**Headers:**
| Header | Required | Description |
|--------|----------|-------------|
| `Authorization` | Yes | Bearer token from login/register |

**Success Response (200 OK):**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440001",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "first_name": "John",
  "last_name": "Doe",
  "role": "SUPER_ADMIN",
  "is_active": true
}
```

**Error Response (401 Unauthorized):**
```json
{
  "error": "unauthorized",
  "message": "user not found"
}
```

---

## 7. Change Password (Protected)

### POST `/api/v1/auth/change-password`

Change current user's password.

**Request:**
```
POST /api/v1/auth/change-password
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Headers:**
| Header | Required | Description |
|--------|----------|-------------|
| `Authorization` | Yes | Bearer token from login/register |

**Request Body:**
```json
{
  "current_password": "OldSecurePass123!",
  "new_password": "NewSecurePass456!"
}
```

**Fields:**
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `current_password` | string | Yes | Current password |
| `new_password` | string | Yes | New password (minimum 8 characters) |

**Success Response (200 OK):**
```json
{
  "message": "password changed successfully"
}
```

**Note:** After password change, all sessions are revoked. User must login again.

**Error Response (400 Bad Request):**
```json
{
  "error": "change_password_failed",
  "message": "current password is incorrect"
}
```

---

## JWT Token Structure

The access token contains the following claims:

```json
{
  "sub": "550e8400-e29b-41d4-a716-446655440001",
  "email": "user@example.com",
  "role": "SUPER_ADMIN",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "session_id": "660e8400-e29b-41d4-a716-446655440002",
  "type": "access",
  "exp": 1706180000,
  "iat": 1706179100,
  "nbf": 1706179100,
  "iss": "booking-platform",
  "jti": "660e8400-e29b-41d4-a716-446655440002"
}
```

| Claim | Description |
|-------|-------------|
| `sub` | User ID |
| `email` | User's email |
| `role` | User's role (SUPER_ADMIN, ADMIN, STAFF, CUSTOMER) |
| `tenant_id` | Organization/Tenant ID |
| `session_id` | Current session ID |
| `type` | Token type (always "access") |
| `exp` | Expiration timestamp |
| `iat` | Issued at timestamp |
| `nbf` | Not before timestamp |
| `iss` | Issuer (booking-platform) |
| `jti` | JWT ID for blacklisting |

---

## Token Expiration

| Token Type | Expiration |
|------------|------------|
| Access Token | 15 minutes (900 seconds) |
| Refresh Token | 7 days |

---

## Flutter/Dart Implementation Examples

### 1. Register User

```dart
import 'dart:convert';
import 'package:http/http.dart' as http;

class AuthService {
  static const String baseUrl = 'http://localhost:8000/api/v1';
  
  // Register new user (creates new tenant if tenant_id not provided)
  Future<AuthResponse> register({
    required String email,
    required String password,
    required String firstName,
    required String lastName,
    String? role,
    String? tenantId,
  }) async {
    final body = {
      'email': email,
      'password': password,
      'first_name': firstName,
      'last_name': lastName,
    };
    
    if (role != null) body['role'] = role;
    if (tenantId != null) body['tenant_id'] = tenantId;
    
    final response = await http.post(
      Uri.parse('$baseUrl/auth/register'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode(body),
    );
    
    if (response.statusCode == 201) {
      return AuthResponse.fromJson(jsonDecode(response.body));
    } else {
      throw AuthException.fromJson(jsonDecode(response.body));
    }
  }
}
```

### 2. Login User

```dart
Future<AuthResponse> login({
  required String email,
  required String password,
}) async {
  final response = await http.post(
    Uri.parse('$baseUrl/auth/login'),
    headers: {'Content-Type': 'application/json'},
    body: jsonEncode({
      'email': email,
      'password': password,
    }),
  );
  
  if (response.statusCode == 200) {
    return AuthResponse.fromJson(jsonDecode(response.body));
  } else {
    throw AuthException.fromJson(jsonDecode(response.body));
  }
}
```

### 3. Refresh Token

```dart
Future<AuthResponse> refreshToken(String refreshToken) async {
  final response = await http.post(
    Uri.parse('$baseUrl/auth/refresh'),
    headers: {'Content-Type': 'application/json'},
    body: jsonEncode({
      'refresh_token': refreshToken,
    }),
  );
  
  if (response.statusCode == 200) {
    return AuthResponse.fromJson(jsonDecode(response.body));
  } else {
    throw AuthException.fromJson(jsonDecode(response.body));
  }
}
```

### 4. Get Current User

```dart
Future<UserResponse> getMe(String accessToken) async {
  final response = await http.get(
    Uri.parse('$baseUrl/auth/me'),
    headers: {
      'Content-Type': 'application/json',
      'Authorization': 'Bearer $accessToken',
    },
  );
  
  if (response.statusCode == 200) {
    return UserResponse.fromJson(jsonDecode(response.body));
  } else {
    throw AuthException.fromJson(jsonDecode(response.body));
  }
}
```

### 5. Logout

```dart
Future<void> logout(String accessToken) async {
  final response = await http.post(
    Uri.parse('$baseUrl/auth/logout'),
    headers: {
      'Content-Type': 'application/json',
      'Authorization': 'Bearer $accessToken',
    },
  );
  
  if (response.statusCode != 200) {
    throw AuthException.fromJson(jsonDecode(response.body));
  }
}
```

### 6. Change Password

```dart
Future<void> changePassword({
  required String accessToken,
  required String currentPassword,
  required String newPassword,
}) async {
  final response = await http.post(
    Uri.parse('$baseUrl/auth/change-password'),
    headers: {
      'Content-Type': 'application/json',
      'Authorization': 'Bearer $accessToken',
    },
    body: jsonEncode({
      'current_password': currentPassword,
      'new_password': newPassword,
    }),
  );
  
  if (response.statusCode != 200) {
    throw AuthException.fromJson(jsonDecode(response.body));
  }
}
```

---

## Dart Models

### AuthResponse

```dart
class AuthResponse {
  final bool success;
  final String message;
  final String accessToken;
  final String refreshToken;
  final String tokenType;
  final int expiresIn;
  final UserInfo user;

  AuthResponse({
    required this.success,
    required this.message,
    required this.accessToken,
    required this.refreshToken,
    required this.tokenType,
    required this.expiresIn,
    required this.user,
  });

  factory AuthResponse.fromJson(Map<String, dynamic> json) {
    return AuthResponse(
      success: json['success'] ?? false,
      message: json['message'] ?? '',
      accessToken: json['access_token'] ?? '',
      refreshToken: json['refresh_token'] ?? '',
      tokenType: json['token_type'] ?? 'Bearer',
      expiresIn: json['expires_in'] ?? 900,
      user: UserInfo.fromJson(json['user'] ?? {}),
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'success': success,
      'message': message,
      'access_token': accessToken,
      'refresh_token': refreshToken,
      'token_type': tokenType,
      'expires_in': expiresIn,
      'user': user.toJson(),
    };
  }
}
```

### UserInfo

```dart
class UserInfo {
  final String id;
  final String tenantId;
  final String email;
  final String firstName;
  final String lastName;
  final String role;
  final bool isActive;

  UserInfo({
    required this.id,
    required this.tenantId,
    required this.email,
    required this.firstName,
    required this.lastName,
    required this.role,
    required this.isActive,
  });

  factory UserInfo.fromJson(Map<String, dynamic> json) {
    return UserInfo(
      id: json['id'] ?? '',
      tenantId: json['tenant_id'] ?? '',
      email: json['email'] ?? '',
      firstName: json['first_name'] ?? '',
      lastName: json['last_name'] ?? '',
      role: json['role'] ?? 'CUSTOMER',
      isActive: json['is_active'] ?? false,
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'tenant_id': tenantId,
      'email': email,
      'first_name': firstName,
      'last_name': lastName,
      'role': role,
      'is_active': isActive,
    };
  }
  
  // Check role helpers
  bool get isSuperAdmin => role == 'SUPER_ADMIN';
  bool get isAdmin => role == 'ADMIN';
  bool get isStaff => role == 'STAFF';
  bool get isCustomer => role == 'CUSTOMER';
  
  // Check if user has admin privileges (SUPER_ADMIN or ADMIN)
  bool get hasAdminPrivileges => isSuperAdmin || isAdmin;
}
```

### UserResponse (for /me endpoint)

```dart
class UserResponse {
  final String id;
  final String tenantId;
  final String email;
  final String firstName;
  final String lastName;
  final String role;
  final bool isActive;

  UserResponse({
    required this.id,
    required this.tenantId,
    required this.email,
    required this.firstName,
    required this.lastName,
    required this.role,
    required this.isActive,
  });

  factory UserResponse.fromJson(Map<String, dynamic> json) {
    return UserResponse(
      id: json['id'] ?? '',
      tenantId: json['tenant_id'] ?? '',
      email: json['email'] ?? '',
      firstName: json['first_name'] ?? '',
      lastName: json['last_name'] ?? '',
      role: json['role'] ?? 'CUSTOMER',
      isActive: json['is_active'] ?? false,
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'tenant_id': tenantId,
      'email': email,
      'first_name': firstName,
      'last_name': lastName,
      'role': role,
      'is_active': isActive,
    };
  }
}
```

### AuthException

```dart
class AuthException implements Exception {
  final String error;
  final String message;

  AuthException({
    required this.error,
    required this.message,
  });

  factory AuthException.fromJson(Map<String, dynamic> json) {
    return AuthException(
      error: json['error'] ?? 'unknown_error',
      message: json['message'] ?? 'An unknown error occurred',
    );
  }

  @override
  String toString() => message;
}
```

### Role Constants

```dart
class UserRole {
  static const String superAdmin = 'SUPER_ADMIN';
  static const String admin = 'ADMIN';
  static const String staff = 'STAFF';
  static const String customer = 'CUSTOMER';
  
  static List<String> get all => [superAdmin, admin, staff, customer];
  
  static String getDisplayName(String role) {
    switch (role) {
      case superAdmin:
        return 'Business Owner';
      case admin:
        return 'Administrator';
      case staff:
        return 'Staff Member';
      case customer:
        return 'Customer';
      default:
        return 'Unknown';
    }
  }
}
```

---

## API Endpoints Summary

| Method | Endpoint | Auth Required | Description |
|--------|----------|---------------|-------------|
| GET | `/api/v1/health` | No | Health check |
| POST | `/api/v1/auth/register` | No | Register new user |
| POST | `/api/v1/auth/login` | No | Login user |
| POST | `/api/v1/auth/refresh` | No | Refresh access token |
| POST | `/api/v1/auth/logout` | Yes | Logout user |
| GET | `/api/v1/auth/me` | Yes | Get current user |
| POST | `/api/v1/auth/change-password` | Yes | Change password |

---

## Error Codes

| Error Code | HTTP Status | Description |
|------------|-------------|-------------|
| `validation_error` | 400 | Invalid request body |
| `registration_failed` | 400 | User registration failed |
| `authentication_failed` | 401 | Invalid credentials |
| `token_refresh_failed` | 401 | Invalid/expired refresh token |
| `unauthorized` | 401 | Missing or invalid auth token |
| `change_password_failed` | 400 | Password change failed |
| `logout_failed` | 500 | Logout operation failed |
| `get_me_failed` | 500 | Failed to get user profile |
