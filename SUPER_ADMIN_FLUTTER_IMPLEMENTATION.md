# SUPER_ADMIN Feature - Flutter Implementation Guide

## Overview

This document covers the complete flow for **SUPER_ADMIN** to:
1. Create ADMIN users (business owners)
2. Create Tenants (businesses)
3. Assign Tenant to User

---

## API Endpoints Summary

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/v1/auth/users` | GET | List users (for dropdown) |
| `/api/v1/auth/users` | POST | Create new user |
| `/api/v1/tenants` | GET | List all tenants |
| `/api/v1/tenants` | POST | Create new tenant |
| `/api/v1/auth/users/tenant` | PUT | Assign tenant to user |

---

## Complete Flow Diagram

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    SUPER_ADMIN COMPLETE WORKFLOW                         │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  ┌─────────────┐     ┌─────────────┐     ┌─────────────────┐           │
│  │   Step 1    │     │   Step 2    │     │     Step 3      │           │
│  │ Create User │ ──▶ │Create Tenant│ ──▶ │ Assign Tenant   │           │
│  │   (ADMIN)   │     │             │     │   to User       │           │
│  └─────────────┘     └─────────────┘     └─────────────────┘           │
│        │                   │                     │                      │
│        ▼                   ▼                     ▼                      │
│   Returns:            Returns:              Returns:                    │
│   user.id             tenant.id             success: true               │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## API 1: List Users (For Dropdown)

### GET `/api/v1/auth/users`

Get list of users to show in dropdown when creating tenant.

**Query Parameters:**

| Parameter | Type | Description |
|-----------|------|-------------|
| `role` | string | Filter by role: `ADMIN`, `STAFF`, `CUSTOMER` |
| `without_tenant` | boolean | If `true`, only users without tenant |

**Request:**
```
GET /api/v1/auth/users?role=ADMIN&without_tenant=true
Authorization: Bearer <SUPER_ADMIN_TOKEN>
```

**Response:**
```json
{
  "users": [
    {
      "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
      "tenant_id": "00000000-0000-0000-0000-000000000000",
      "email": "john@business.com",
      "first_name": "John",
      "last_name": "Doe",
      "role": "ADMIN",
      "is_active": true
    }
  ],
  "total": 1
}
```

---

## API 2: Create User

### POST `/api/v1/auth/users`

Create a new user (ADMIN/STAFF/CUSTOMER).

**Request:**
```
POST /api/v1/auth/users
Authorization: Bearer <SUPER_ADMIN_TOKEN>
Content-Type: application/json
```

**Body:**
```json
{
  "email": "owner@business.com",
  "password": "SecurePass123",
  "first_name": "John",
  "last_name": "Doe",
  "role": "ADMIN"
}
```

**Response (201):**
```json
{
  "success": true,
  "message": "User John Doe created successfully",
  "user": {
    "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "tenant_id": "00000000-0000-0000-0000-000000000000",
    "email": "owner@business.com",
    "first_name": "John",
    "last_name": "Doe",
    "role": "ADMIN",
    "is_active": true
  }
}
```

---

## API 3: List Tenants

### GET `/api/v1/tenants`

Get list of all tenants (SUPER_ADMIN only).

**Query Parameters:**

| Parameter | Type | Description |
|-----------|------|-------------|
| `page` | number | Page number (default: 1) |
| `page_size` | number | Items per page (default: 20) |
| `status` | string | Filter: `ACTIVE`, `SUSPENDED` |

**Request:**
```
GET /api/v1/tenants?page=1&page_size=20
Authorization: Bearer <SUPER_ADMIN_TOKEN>
```

**Response:**
```json
{
  "tenants": [
    {
      "id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
      "name": "John's Clinic",
      "type": "CLINIC",
      "owner_user_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
      "status": "ACTIVE",
      "timezone": "Asia/Kolkata",
      "created_at": "2026-01-20T10:30:00Z",
      "updated_at": "2026-01-20T10:30:00Z"
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 20,
  "total_pages": 1
}
```

---

## API 4: Create Tenant

### POST `/api/v1/tenants`

Create a new business/tenant.

**Request:**
```
POST /api/v1/tenants
Authorization: Bearer <SUPER_ADMIN_TOKEN>
Content-Type: application/json
```

**Body:**
```json
{
  "name": "John's Clinic",
  "type": "CLINIC",
  "owner_user_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "timezone": "Asia/Kolkata"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `name` | string | Yes | Business name |
| `type` | string | Yes | `CLINIC`, `RESTAURANT`, `SALON`, `OTHER` |
| `owner_user_id` | string | Yes | User ID from Step 1 |
| `timezone` | string | Yes | e.g., `Asia/Kolkata` |

**Response (201):**
```json
{
  "id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "name": "John's Clinic",
  "type": "CLINIC",
  "owner_user_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "status": "ACTIVE",
  "timezone": "Asia/Kolkata",
  "created_at": "2026-01-20T10:30:00Z",
  "updated_at": "2026-01-20T10:30:00Z"
}
```

---

## API 5: Assign Tenant to User

### PUT `/api/v1/auth/users/tenant`

Link a user to a tenant (update user's tenant_id).

**Request:**
```
PUT /api/v1/auth/users/tenant
Authorization: Bearer <SUPER_ADMIN_TOKEN>
Content-Type: application/json
```

**Body:**
```json
{
  "user_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851"
}
```

**Response (200):**
```json
{
  "success": true,
  "message": "User's tenant updated successfully"
}
```

---

# Flutter Implementation

## 1. Models

### user_model.dart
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
      role: json['role'] ?? '',
      isActive: json['is_active'] ?? false,
    );
  }

  // Check if user has no tenant assigned
  bool get hasNoTenant => 
      tenantId.isEmpty || tenantId == '00000000-0000-0000-0000-000000000000';

  // Display name for dropdown
  String get displayName => '$firstName $lastName ($email)';
}

class ListUsersResponse {
  final List<UserInfo> users;
  final int total;

  ListUsersResponse({required this.users, required this.total});

  factory ListUsersResponse.fromJson(Map<String, dynamic> json) {
    return ListUsersResponse(
      users: (json['users'] as List? ?? [])
          .map((u) => UserInfo.fromJson(u))
          .toList(),
      total: json['total'] ?? 0,
    );
  }
}

class CreateUserRequest {
  final String email;
  final String password;
  final String firstName;
  final String lastName;
  final String role;

  CreateUserRequest({
    required this.email,
    required this.password,
    required this.firstName,
    required this.lastName,
    required this.role,
  });

  Map<String, dynamic> toJson() => {
    'email': email,
    'password': password,
    'first_name': firstName,
    'last_name': lastName,
    'role': role,
  };
}

class CreateUserResponse {
  final bool success;
  final String message;
  final UserInfo? user;

  CreateUserResponse({
    required this.success,
    required this.message,
    this.user,
  });

  factory CreateUserResponse.fromJson(Map<String, dynamic> json) {
    return CreateUserResponse(
      success: json['success'] ?? false,
      message: json['message'] ?? '',
      user: json['user'] != null ? UserInfo.fromJson(json['user']) : null,
    );
  }
}
```

### tenant_model.dart
```dart
class TenantInfo {
  final String id;
  final String name;
  final String type;
  final String ownerUserId;
  final String status;
  final String timezone;
  final DateTime createdAt;
  final DateTime updatedAt;

  TenantInfo({
    required this.id,
    required this.name,
    required this.type,
    required this.ownerUserId,
    required this.status,
    required this.timezone,
    required this.createdAt,
    required this.updatedAt,
  });

  factory TenantInfo.fromJson(Map<String, dynamic> json) {
    return TenantInfo(
      id: json['id'] ?? '',
      name: json['name'] ?? '',
      type: json['type'] ?? '',
      ownerUserId: json['owner_user_id'] ?? '',
      status: json['status'] ?? '',
      timezone: json['timezone'] ?? '',
      createdAt: DateTime.parse(json['created_at'] ?? DateTime.now().toIso8601String()),
      updatedAt: DateTime.parse(json['updated_at'] ?? DateTime.now().toIso8601String()),
    );
  }
}

class ListTenantsResponse {
  final List<TenantInfo> tenants;
  final int total;
  final int page;
  final int pageSize;
  final int totalPages;

  ListTenantsResponse({
    required this.tenants,
    required this.total,
    required this.page,
    required this.pageSize,
    required this.totalPages,
  });

  factory ListTenantsResponse.fromJson(Map<String, dynamic> json) {
    return ListTenantsResponse(
      tenants: (json['tenants'] as List? ?? [])
          .map((t) => TenantInfo.fromJson(t))
          .toList(),
      total: json['total'] ?? 0,
      page: json['page'] ?? 1,
      pageSize: json['page_size'] ?? 20,
      totalPages: json['total_pages'] ?? 1,
    );
  }
}

class CreateTenantRequest {
  final String name;
  final String type;
  final String ownerUserId;
  final String timezone;

  CreateTenantRequest({
    required this.name,
    required this.type,
    required this.ownerUserId,
    required this.timezone,
  });

  Map<String, dynamic> toJson() => {
    'name': name,
    'type': type,
    'owner_user_id': ownerUserId,
    'timezone': timezone,
  };
}
```

---

## 2. API Service

### super_admin_service.dart
```dart
import 'dart:convert';
import 'package:http/http.dart' as http;

class SuperAdminService {
  final String baseUrl;
  final String token;

  SuperAdminService({required this.baseUrl, required this.token});

  Map<String, String> get _headers => {
    'Content-Type': 'application/json',
    'Authorization': 'Bearer $token',
  };

  // =====================================================
  // USER MANAGEMENT
  // =====================================================

  /// Get list of users (for dropdown)
  /// [role] - Filter by role: ADMIN, STAFF, CUSTOMER
  /// [withoutTenant] - If true, only show users without tenant
  Future<ListUsersResponse> getUsers({
    String? role,
    bool withoutTenant = false,
  }) async {
    final queryParams = <String, String>{};
    if (role != null) queryParams['role'] = role;
    if (withoutTenant) queryParams['without_tenant'] = 'true';

    final uri = Uri.parse('$baseUrl/api/v1/auth/users')
        .replace(queryParameters: queryParams.isNotEmpty ? queryParams : null);

    final response = await http.get(uri, headers: _headers);

    if (response.statusCode == 200) {
      return ListUsersResponse.fromJson(json.decode(response.body));
    } else {
      throw _handleError(response);
    }
  }

  /// Get ADMIN users without tenant (for Create Tenant dropdown)
  Future<List<UserInfo>> getAdminUsersWithoutTenant() async {
    final response = await getUsers(role: 'ADMIN', withoutTenant: true);
    return response.users;
  }

  /// Create a new user
  Future<CreateUserResponse> createUser(CreateUserRequest request) async {
    final response = await http.post(
      Uri.parse('$baseUrl/api/v1/auth/users'),
      headers: _headers,
      body: json.encode(request.toJson()),
    );

    if (response.statusCode == 201) {
      return CreateUserResponse.fromJson(json.decode(response.body));
    } else {
      throw _handleError(response);
    }
  }

  /// Update user's tenant_id
  Future<void> assignTenantToUser({
    required String userId,
    required String tenantId,
  }) async {
    final response = await http.put(
      Uri.parse('$baseUrl/api/v1/auth/users/tenant'),
      headers: _headers,
      body: json.encode({
        'user_id': userId,
        'tenant_id': tenantId,
      }),
    );

    if (response.statusCode != 200) {
      throw _handleError(response);
    }
  }

  // =====================================================
  // TENANT MANAGEMENT
  // =====================================================

  /// Get list of all tenants
  Future<ListTenantsResponse> getTenants({
    int page = 1,
    int pageSize = 20,
    String? status,
  }) async {
    final queryParams = <String, String>{
      'page': page.toString(),
      'page_size': pageSize.toString(),
    };
    if (status != null) queryParams['status'] = status;

    final uri = Uri.parse('$baseUrl/api/v1/tenants')
        .replace(queryParameters: queryParams);

    final response = await http.get(uri, headers: _headers);

    if (response.statusCode == 200) {
      return ListTenantsResponse.fromJson(json.decode(response.body));
    } else {
      throw _handleError(response);
    }
  }

  /// Create a new tenant
  Future<TenantInfo> createTenant(CreateTenantRequest request) async {
    final response = await http.post(
      Uri.parse('$baseUrl/api/v1/tenants'),
      headers: _headers,
      body: json.encode(request.toJson()),
    );

    if (response.statusCode == 201) {
      return TenantInfo.fromJson(json.decode(response.body));
    } else {
      throw _handleError(response);
    }
  }

  // =====================================================
  // COMPLETE ONBOARDING FLOW
  // =====================================================

  /// Complete flow: Create User → Create Tenant → Assign Tenant
  Future<OnboardingResult> onboardNewBusiness({
    required String ownerEmail,
    required String ownerPassword,
    required String ownerFirstName,
    required String ownerLastName,
    required String businessName,
    required String businessType,
    required String timezone,
  }) async {
    // Step 1: Create ADMIN user
    final userResponse = await createUser(CreateUserRequest(
      email: ownerEmail,
      password: ownerPassword,
      firstName: ownerFirstName,
      lastName: ownerLastName,
      role: 'ADMIN',
    ));

    if (userResponse.user == null) {
      throw Exception('Failed to create user');
    }

    final userId = userResponse.user!.id;

    // Step 2: Create Tenant
    final tenant = await createTenant(CreateTenantRequest(
      name: businessName,
      type: businessType,
      ownerUserId: userId,
      timezone: timezone,
    ));

    // Step 3: Assign Tenant to User
    await assignTenantToUser(userId: userId, tenantId: tenant.id);

    return OnboardingResult(
      user: userResponse.user!,
      tenant: tenant,
    );
  }

  // Error handling
  Exception _handleError(http.Response response) {
    try {
      final body = json.decode(response.body);
      return Exception(body['message'] ?? 'Request failed: ${response.statusCode}');
    } catch (_) {
      return Exception('Request failed: ${response.statusCode}');
    }
  }
}

class OnboardingResult {
  final UserInfo user;
  final TenantInfo tenant;

  OnboardingResult({required this.user, required this.tenant});
}
```

---

## 3. UI Screens

### create_user_screen.dart
```dart
import 'package:flutter/material.dart';

class CreateUserScreen extends StatefulWidget {
  final SuperAdminService service;

  const CreateUserScreen({Key? key, required this.service}) : super(key: key);

  @override
  State<CreateUserScreen> createState() => _CreateUserScreenState();
}

class _CreateUserScreenState extends State<CreateUserScreen> {
  final _formKey = GlobalKey<FormState>();
  final _emailController = TextEditingController();
  final _passwordController = TextEditingController();
  final _firstNameController = TextEditingController();
  final _lastNameController = TextEditingController();
  
  String _selectedRole = 'ADMIN';
  bool _isLoading = false;

  final List<String> _roles = ['ADMIN', 'STAFF', 'CUSTOMER'];

  Future<void> _createUser() async {
    if (!_formKey.currentState!.validate()) return;

    setState(() => _isLoading = true);

    try {
      final response = await widget.service.createUser(CreateUserRequest(
        email: _emailController.text.trim(),
        password: _passwordController.text,
        firstName: _firstNameController.text.trim(),
        lastName: _lastNameController.text.trim(),
        role: _selectedRole,
      ));

      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text('User created: ${response.user?.email}'),
            backgroundColor: Colors.green,
          ),
        );
        Navigator.pop(context, response.user);
      }
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text('Error: $e'),
            backgroundColor: Colors.red,
          ),
        );
      }
    } finally {
      if (mounted) setState(() => _isLoading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Create User')),
      body: Padding(
        padding: const EdgeInsets.all(16),
        child: Form(
          key: _formKey,
          child: ListView(
            children: [
              // Email
              TextFormField(
                controller: _emailController,
                decoration: const InputDecoration(
                  labelText: 'Email',
                  prefixIcon: Icon(Icons.email),
                ),
                keyboardType: TextInputType.emailAddress,
                validator: (v) => v?.contains('@') == true ? null : 'Invalid email',
              ),
              const SizedBox(height: 16),

              // Password
              TextFormField(
                controller: _passwordController,
                decoration: const InputDecoration(
                  labelText: 'Password',
                  prefixIcon: Icon(Icons.lock),
                ),
                obscureText: true,
                validator: (v) => (v?.length ?? 0) >= 8 ? null : 'Min 8 characters',
              ),
              const SizedBox(height: 16),

              // First Name
              TextFormField(
                controller: _firstNameController,
                decoration: const InputDecoration(
                  labelText: 'First Name',
                  prefixIcon: Icon(Icons.person),
                ),
                validator: (v) => v?.isNotEmpty == true ? null : 'Required',
              ),
              const SizedBox(height: 16),

              // Last Name
              TextFormField(
                controller: _lastNameController,
                decoration: const InputDecoration(
                  labelText: 'Last Name',
                  prefixIcon: Icon(Icons.person_outline),
                ),
                validator: (v) => v?.isNotEmpty == true ? null : 'Required',
              ),
              const SizedBox(height: 16),

              // Role Dropdown
              DropdownButtonFormField<String>(
                value: _selectedRole,
                decoration: const InputDecoration(
                  labelText: 'Role',
                  prefixIcon: Icon(Icons.badge),
                ),
                items: _roles.map((role) => DropdownMenuItem(
                  value: role,
                  child: Text(role),
                )).toList(),
                onChanged: (v) => setState(() => _selectedRole = v!),
              ),
              const SizedBox(height: 32),

              // Submit Button
              ElevatedButton(
                onPressed: _isLoading ? null : _createUser,
                style: ElevatedButton.styleFrom(
                  padding: const EdgeInsets.symmetric(vertical: 16),
                ),
                child: _isLoading
                    ? const CircularProgressIndicator()
                    : const Text('Create User'),
              ),
            ],
          ),
        ),
      ),
    );
  }

  @override
  void dispose() {
    _emailController.dispose();
    _passwordController.dispose();
    _firstNameController.dispose();
    _lastNameController.dispose();
    super.dispose();
  }
}
```

### create_tenant_screen.dart
```dart
import 'package:flutter/material.dart';

class CreateTenantScreen extends StatefulWidget {
  final SuperAdminService service;

  const CreateTenantScreen({Key? key, required this.service}) : super(key: key);

  @override
  State<CreateTenantScreen> createState() => _CreateTenantScreenState();
}

class _CreateTenantScreenState extends State<CreateTenantScreen> {
  final _formKey = GlobalKey<FormState>();
  final _nameController = TextEditingController();
  
  String _selectedType = 'CLINIC';
  String _selectedTimezone = 'Asia/Kolkata';
  UserInfo? _selectedOwner;
  
  List<UserInfo> _availableOwners = [];
  bool _isLoading = false;
  bool _isLoadingOwners = true;

  final List<String> _tenantTypes = ['CLINIC', 'RESTAURANT', 'SALON', 'OTHER'];
  final List<String> _timezones = [
    'Asia/Kolkata',
    'America/New_York',
    'America/Los_Angeles',
    'Europe/London',
    'Europe/Paris',
    'Asia/Tokyo',
    'Australia/Sydney',
  ];

  @override
  void initState() {
    super.initState();
    _loadAvailableOwners();
  }

  Future<void> _loadAvailableOwners() async {
    try {
      final owners = await widget.service.getAdminUsersWithoutTenant();
      if (mounted) {
        setState(() {
          _availableOwners = owners;
          _isLoadingOwners = false;
        });
      }
    } catch (e) {
      if (mounted) {
        setState(() => _isLoadingOwners = false);
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Failed to load owners: $e')),
        );
      }
    }
  }

  Future<void> _createTenant() async {
    if (!_formKey.currentState!.validate()) return;
    if (_selectedOwner == null) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('Please select an owner')),
      );
      return;
    }

    setState(() => _isLoading = true);

    try {
      // Step 1: Create Tenant
      final tenant = await widget.service.createTenant(CreateTenantRequest(
        name: _nameController.text.trim(),
        type: _selectedType,
        ownerUserId: _selectedOwner!.id,
        timezone: _selectedTimezone,
      ));

      // Step 2: Assign Tenant to Owner
      await widget.service.assignTenantToUser(
        userId: _selectedOwner!.id,
        tenantId: tenant.id,
      );

      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text('Tenant "${tenant.name}" created and assigned!'),
            backgroundColor: Colors.green,
          ),
        );
        Navigator.pop(context, tenant);
      }
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text('Error: $e'),
            backgroundColor: Colors.red,
          ),
        );
      }
    } finally {
      if (mounted) setState(() => _isLoading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Create Tenant')),
      body: Padding(
        padding: const EdgeInsets.all(16),
        child: Form(
          key: _formKey,
          child: ListView(
            children: [
              // Business Name
              TextFormField(
                controller: _nameController,
                decoration: const InputDecoration(
                  labelText: 'Business Name',
                  prefixIcon: Icon(Icons.business),
                ),
                validator: (v) => v?.isNotEmpty == true ? null : 'Required',
              ),
              const SizedBox(height: 16),

              // Business Type
              DropdownButtonFormField<String>(
                value: _selectedType,
                decoration: const InputDecoration(
                  labelText: 'Business Type',
                  prefixIcon: Icon(Icons.category),
                ),
                items: _tenantTypes.map((type) => DropdownMenuItem(
                  value: type,
                  child: Text(type),
                )).toList(),
                onChanged: (v) => setState(() => _selectedType = v!),
              ),
              const SizedBox(height: 16),

              // Timezone
              DropdownButtonFormField<String>(
                value: _selectedTimezone,
                decoration: const InputDecoration(
                  labelText: 'Timezone',
                  prefixIcon: Icon(Icons.schedule),
                ),
                items: _timezones.map((tz) => DropdownMenuItem(
                  value: tz,
                  child: Text(tz),
                )).toList(),
                onChanged: (v) => setState(() => _selectedTimezone = v!),
              ),
              const SizedBox(height: 16),

              // Owner Dropdown
              _isLoadingOwners
                  ? const Center(child: CircularProgressIndicator())
                  : _availableOwners.isEmpty
                      ? Card(
                          color: Colors.orange.shade50,
                          child: Padding(
                            padding: const EdgeInsets.all(16),
                            child: Column(
                              children: [
                                const Icon(Icons.warning, color: Colors.orange),
                                const SizedBox(height: 8),
                                const Text('No ADMIN users without tenant'),
                                const SizedBox(height: 8),
                                ElevatedButton(
                                  onPressed: () {
                                    // Navigate to create user
                                  },
                                  child: const Text('Create User First'),
                                ),
                              ],
                            ),
                          ),
                        )
                      : DropdownButtonFormField<UserInfo>(
                          value: _selectedOwner,
                          decoration: const InputDecoration(
                            labelText: 'Select Owner (ADMIN)',
                            prefixIcon: Icon(Icons.person),
                          ),
                          hint: const Text('Select business owner'),
                          items: _availableOwners.map((user) => DropdownMenuItem(
                            value: user,
                            child: Text(user.displayName),
                          )).toList(),
                          onChanged: (v) => setState(() => _selectedOwner = v),
                          validator: (v) => v != null ? null : 'Required',
                        ),
              const SizedBox(height: 32),

              // Submit Button
              ElevatedButton(
                onPressed: _isLoading || _selectedOwner == null ? null : _createTenant,
                style: ElevatedButton.styleFrom(
                  padding: const EdgeInsets.symmetric(vertical: 16),
                ),
                child: _isLoading
                    ? const CircularProgressIndicator()
                    : const Text('Create Tenant'),
              ),
            ],
          ),
        ),
      ),
    );
  }

  @override
  void dispose() {
    _nameController.dispose();
    super.dispose();
  }
}
```

### onboard_business_screen.dart (Complete Flow)
```dart
import 'package:flutter/material.dart';

/// Complete onboarding: Create User + Create Tenant + Assign in one screen
class OnboardBusinessScreen extends StatefulWidget {
  final SuperAdminService service;

  const OnboardBusinessScreen({Key? key, required this.service}) : super(key: key);

  @override
  State<OnboardBusinessScreen> createState() => _OnboardBusinessScreenState();
}

class _OnboardBusinessScreenState extends State<OnboardBusinessScreen> {
  final _formKey = GlobalKey<FormState>();
  
  // User fields
  final _emailController = TextEditingController();
  final _passwordController = TextEditingController();
  final _firstNameController = TextEditingController();
  final _lastNameController = TextEditingController();
  
  // Tenant fields
  final _businessNameController = TextEditingController();
  String _selectedType = 'CLINIC';
  String _selectedTimezone = 'Asia/Kolkata';
  
  bool _isLoading = false;
  int _currentStep = 0;

  final List<String> _tenantTypes = ['CLINIC', 'RESTAURANT', 'SALON', 'OTHER'];
  final List<String> _timezones = [
    'Asia/Kolkata',
    'America/New_York',
    'America/Los_Angeles',
    'Europe/London',
  ];

  Future<void> _onboardBusiness() async {
    if (!_formKey.currentState!.validate()) return;

    setState(() => _isLoading = true);

    try {
      final result = await widget.service.onboardNewBusiness(
        ownerEmail: _emailController.text.trim(),
        ownerPassword: _passwordController.text,
        ownerFirstName: _firstNameController.text.trim(),
        ownerLastName: _lastNameController.text.trim(),
        businessName: _businessNameController.text.trim(),
        businessType: _selectedType,
        timezone: _selectedTimezone,
      );

      if (mounted) {
        showDialog(
          context: context,
          builder: (ctx) => AlertDialog(
            title: const Row(
              children: [
                Icon(Icons.check_circle, color: Colors.green),
                SizedBox(width: 8),
                Text('Success!'),
              ],
            ),
            content: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text('Business Owner: ${result.user.email}'),
                Text('Business: ${result.tenant.name}'),
                Text('Tenant ID: ${result.tenant.id}'),
                const SizedBox(height: 16),
                const Text(
                  'The owner can now login and manage their business.',
                  style: TextStyle(fontStyle: FontStyle.italic),
                ),
              ],
            ),
            actions: [
              TextButton(
                onPressed: () {
                  Navigator.pop(ctx);
                  Navigator.pop(context, result);
                },
                child: const Text('Done'),
              ),
            ],
          ),
        );
      }
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text('Error: $e'),
            backgroundColor: Colors.red,
          ),
        );
      }
    } finally {
      if (mounted) setState(() => _isLoading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Onboard New Business')),
      body: Form(
        key: _formKey,
        child: Stepper(
          currentStep: _currentStep,
          onStepContinue: () {
            if (_currentStep < 1) {
              setState(() => _currentStep++);
            } else {
              _onboardBusiness();
            }
          },
          onStepCancel: () {
            if (_currentStep > 0) {
              setState(() => _currentStep--);
            }
          },
          controlsBuilder: (context, details) {
            return Padding(
              padding: const EdgeInsets.only(top: 16),
              child: Row(
                children: [
                  ElevatedButton(
                    onPressed: _isLoading ? null : details.onStepContinue,
                    child: _isLoading && _currentStep == 1
                        ? const SizedBox(
                            width: 20,
                            height: 20,
                            child: CircularProgressIndicator(strokeWidth: 2),
                          )
                        : Text(_currentStep == 1 ? 'Create Business' : 'Next'),
                  ),
                  if (_currentStep > 0) ...[
                    const SizedBox(width: 8),
                    TextButton(
                      onPressed: details.onStepCancel,
                      child: const Text('Back'),
                    ),
                  ],
                ],
              ),
            );
          },
          steps: [
            // Step 1: Owner Details
            Step(
              title: const Text('Owner Details'),
              subtitle: const Text('Create ADMIN user'),
              isActive: _currentStep >= 0,
              state: _currentStep > 0 ? StepState.complete : StepState.indexed,
              content: Column(
                children: [
                  TextFormField(
                    controller: _emailController,
                    decoration: const InputDecoration(labelText: 'Email'),
                    keyboardType: TextInputType.emailAddress,
                    validator: (v) => v?.contains('@') == true ? null : 'Invalid',
                  ),
                  const SizedBox(height: 12),
                  TextFormField(
                    controller: _passwordController,
                    decoration: const InputDecoration(labelText: 'Password'),
                    obscureText: true,
                    validator: (v) => (v?.length ?? 0) >= 8 ? null : 'Min 8 chars',
                  ),
                  const SizedBox(height: 12),
                  TextFormField(
                    controller: _firstNameController,
                    decoration: const InputDecoration(labelText: 'First Name'),
                    validator: (v) => v?.isNotEmpty == true ? null : 'Required',
                  ),
                  const SizedBox(height: 12),
                  TextFormField(
                    controller: _lastNameController,
                    decoration: const InputDecoration(labelText: 'Last Name'),
                    validator: (v) => v?.isNotEmpty == true ? null : 'Required',
                  ),
                ],
              ),
            ),
            
            // Step 2: Business Details
            Step(
              title: const Text('Business Details'),
              subtitle: const Text('Create tenant'),
              isActive: _currentStep >= 1,
              content: Column(
                children: [
                  TextFormField(
                    controller: _businessNameController,
                    decoration: const InputDecoration(labelText: 'Business Name'),
                    validator: (v) => v?.isNotEmpty == true ? null : 'Required',
                  ),
                  const SizedBox(height: 12),
                  DropdownButtonFormField<String>(
                    value: _selectedType,
                    decoration: const InputDecoration(labelText: 'Type'),
                    items: _tenantTypes.map((t) => DropdownMenuItem(
                      value: t,
                      child: Text(t),
                    )).toList(),
                    onChanged: (v) => setState(() => _selectedType = v!),
                  ),
                  const SizedBox(height: 12),
                  DropdownButtonFormField<String>(
                    value: _selectedTimezone,
                    decoration: const InputDecoration(labelText: 'Timezone'),
                    items: _timezones.map((tz) => DropdownMenuItem(
                      value: tz,
                      child: Text(tz),
                    )).toList(),
                    onChanged: (v) => setState(() => _selectedTimezone = v!),
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }

  @override
  void dispose() {
    _emailController.dispose();
    _passwordController.dispose();
    _firstNameController.dispose();
    _lastNameController.dispose();
    _businessNameController.dispose();
    super.dispose();
  }
}
```

---

## 4. Usage Example

### main.dart
```dart
void main() {
  final service = SuperAdminService(
    baseUrl: 'http://192.168.1.5:8000',
    token: 'your_super_admin_jwt_token',
  );

  runApp(MaterialApp(
    home: SuperAdminDashboard(service: service),
  ));
}

class SuperAdminDashboard extends StatelessWidget {
  final SuperAdminService service;

  const SuperAdminDashboard({Key? key, required this.service}) : super(key: key);

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Super Admin Dashboard')),
      body: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          // Option 1: Complete onboarding flow
          Card(
            child: ListTile(
              leading: const Icon(Icons.business, color: Colors.blue),
              title: const Text('Onboard New Business'),
              subtitle: const Text('Create owner + tenant in one flow'),
              trailing: const Icon(Icons.arrow_forward),
              onTap: () => Navigator.push(
                context,
                MaterialPageRoute(
                  builder: (_) => OnboardBusinessScreen(service: service),
                ),
              ),
            ),
          ),
          const SizedBox(height: 8),

          // Option 2: Create user separately
          Card(
            child: ListTile(
              leading: const Icon(Icons.person_add, color: Colors.green),
              title: const Text('Create User'),
              subtitle: const Text('Create ADMIN/STAFF/CUSTOMER'),
              trailing: const Icon(Icons.arrow_forward),
              onTap: () => Navigator.push(
                context,
                MaterialPageRoute(
                  builder: (_) => CreateUserScreen(service: service),
                ),
              ),
            ),
          ),
          const SizedBox(height: 8),

          // Option 3: Create tenant for existing user
          Card(
            child: ListTile(
              leading: const Icon(Icons.store, color: Colors.orange),
              title: const Text('Create Tenant'),
              subtitle: const Text('Assign to existing ADMIN user'),
              trailing: const Icon(Icons.arrow_forward),
              onTap: () => Navigator.push(
                context,
                MaterialPageRoute(
                  builder: (_) => CreateTenantScreen(service: service),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}
```

---

## Summary

| Feature | API | Description |
|---------|-----|-------------|
| List Users | `GET /api/v1/auth/users` | For dropdown (filter by role) |
| Create User | `POST /api/v1/auth/users` | Create ADMIN/STAFF/CUSTOMER |
| List Tenants | `GET /api/v1/tenants` | View all businesses |
| Create Tenant | `POST /api/v1/tenants` | Create new business |
| Assign Tenant | `PUT /api/v1/auth/users/tenant` | Link user to tenant |

---

## Complete Flow (3 Steps)

```
Step 1: Create User (ADMIN)
    ↓
Step 2: Create Tenant
    ↓
Step 3: Assign Tenant to User
    ↓
✅ Business Owner Ready!
```
