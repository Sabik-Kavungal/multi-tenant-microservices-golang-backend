# Add Staff Feature - Flutter Implementation Guide

## Overview

This document covers the complete implementation for **ADMIN** users to add staff members to their tenant. The feature supports two modes:

1. **Add Existing User as Staff** - Assign an existing user to the tenant as staff
2. **Create New User and Add as Staff** - Create a new user account and automatically add them as staff (same pattern as tenant creation)

---

## API Endpoint

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/v1/tenants/:id/staff` | POST | Add staff to tenant (supports both modes) |
| `/api/v1/tenants/:id/staff` | GET | Get all staff for a tenant |
| `/api/v1/tenants/:id/staff/:staff_id` | PUT | Update staff (ADMIN only) |
| `/api/v1/tenants/:id/staff/:staff_id` | DELETE | Remove staff (ADMIN only) |

---

## Complete Flow Diagram

```
┌─────────────────────────────────────────────────────────────────────────┐
│                    ADD STAFF COMPLETE WORKFLOW                            │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                          │
│  ┌──────────────────────────────────────────────────────────────┐      │
│  │                    Mode Selection                              │      │
│  └──────────────────────────────────────────────────────────────┘      │
│                           │                                             │
│        ┌───────────────────┴───────────────────┐                       │
│        │                                       │                       │
│        ▼                                       ▼                       │
│  ┌──────────────┐                    ┌─────────────────┐             │
│  │ Mode 1:      │                    │ Mode 2:          │             │
│  │ Existing     │                    │ Create New User   │             │
│  │ User         │                    │ + Add Staff      │             │
│  └──────────────┘                    └─────────────────┘             │
│        │                                       │                       │
│        │                                       │                       │
│        ▼                                       ▼                       │
│  ┌──────────────────────┐          ┌──────────────────────┐         │
│  │ Provide:             │          │ Provide:              │         │
│  │ - user_id            │          │ - email              │         │
│  │ - designation        │          │ - password            │         │
│  └──────────────────────┘          │ - first_name         │         │
│                                     │ - last_name          │         │
│                                     │ - designation        │         │
│                                     └──────────────────────┘         │
│                                             │                          │
│                                             ▼                          │
│                                     ┌──────────────────┐              │
│                                     │ Create User       │              │
│                                     │ (role = designation)│            │
│                                     │ (tenant_id = tenant)│            │
│                                     └──────────────────┘              │
│                                             │                          │
│        ┌───────────────────────────────────┘                          │
│        │                                                                 │
│        ▼                                                                 │
│  ┌──────────────────────┐                                             │
│  │ Create Staff Record   │                                             │
│  │ (user_id, tenant_id,  │                                             │
│  │  designation)         │                                             │
│  └──────────────────────┘                                             │
│        │                                                                 │
│        ▼                                                                 │
│  ┌──────────────────────┐                                             │
│  │ Return Staff Response │                                             │
│  │ (id, user_id, etc.)   │                                             │
│  └──────────────────────┘                                             │
│                                                                          │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## API: Add Staff

### POST `/api/v1/tenants/:id/staff`

Add a staff member to a tenant. Supports two modes based on the request body.

**Path Parameters:**

| Parameter | Type | Description |
|-----------|------|-------------|
| `id` | UUID | Tenant ID |

**Headers:**

```
Authorization: Bearer <ADMIN_TOKEN>
Content-Type: application/json
```

---

## Mode 1: Add Existing User as Staff

Use this mode when the user already exists in the system and you just want to assign them to your tenant.

### Request Body (Mode 1):

```json
{
  "user_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "designation": "STAFF"
}
```

**Fields:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `user_id` | UUID | Yes | ID of existing user |
| `designation` | string | Yes | `ADMIN` or `STAFF` |

### Flutter Implementation (Mode 1):

```dart
import 'package:http/http.dart' as http;
import 'dart:convert';

class TenantService {
  final String baseUrl;
  final String? token;

  TenantService({required this.baseUrl, this.token});

  // Add existing user as staff
  Future<StaffResponse> addExistingUserAsStaff({
    required String tenantId,
    required String userId,
    required String designation, // "ADMIN" or "STAFF"
  }) async {
    final url = Uri.parse('$baseUrl/api/v1/tenants/$tenantId/staff');
    
    final body = jsonEncode({
      'user_id': userId,
      'designation': designation,
    });

    final response = await http.post(
      url,
      headers: {
        'Content-Type': 'application/json',
        'Authorization': 'Bearer $token',
      },
      body: body,
    );

    if (response.statusCode == 201) {
      return StaffResponse.fromJson(jsonDecode(response.body));
    } else {
      final error = jsonDecode(response.body);
      throw Exception(error['message'] ?? 'Failed to add staff');
    }
  }
}

// Staff Response Model
class StaffResponse {
  final String id;
  final String tenantId;
  final String userId;
  final String designation;
  final bool isActive;
  final DateTime joinedAt;

  StaffResponse({
    required this.id,
    required this.tenantId,
    required this.userId,
    required this.designation,
    required this.isActive,
    required this.joinedAt,
  });

  factory StaffResponse.fromJson(Map<String, dynamic> json) {
    return StaffResponse(
      id: json['id'],
      tenantId: json['tenant_id'],
      userId: json['user_id'],
      designation: json['designation'],
      isActive: json['is_active'],
      joinedAt: DateTime.parse(json['joined_at']),
    );
  }
}
```

### Example Usage (Mode 1):

```dart
final tenantService = TenantService(
  baseUrl: 'https://api.example.com',
  token: userToken,
);

try {
  final staff = await tenantService.addExistingUserAsStaff(
    tenantId: '550e8400-e29b-41d4-a716-446655440000',
    userId: 'a1b2c3d4-e5f6-7890-abcd-ef1234567890',
    designation: 'STAFF',
  );
  
  print('Staff added: ${staff.id}');
} catch (e) {
  print('Error: $e');
}
```

---

## Mode 2: Create New User and Add as Staff

Use this mode to create a new user account and automatically add them as staff. The user's role will be automatically set to match the designation (ADMIN or STAFF).

### Request Body (Mode 2):

```json
{
  "email": "jane.doe@example.com",
  "password": "SecurePassword123!",
  "first_name": "Jane",
  "last_name": "Doe",
  "designation": "STAFF"
}
```

**Fields:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `email` | string | Yes | User's email address |
| `password` | string | Yes | Password (min 8 characters) |
| `first_name` | string | Yes | User's first name |
| `last_name` | string | Yes | User's last name |
| `designation` | string | Yes | `ADMIN` or `STAFF` (role will match this) |

**Note:** When using Mode 2:
- A new user account is created with `role = designation`
- The user's `tenant_id` is automatically set to the tenant
- The staff record is created with the new user's ID
- The user can immediately log in using the provided email and password

### Flutter Implementation (Mode 2):

```dart
class TenantService {
  // ... (previous code)

  // Create new user and add as staff
  Future<StaffResponse> createUserAndAddAsStaff({
    required String tenantId,
    required String email,
    required String password,
    required String firstName,
    required String lastName,
    required String designation, // "ADMIN" or "STAFF"
  }) async {
    final url = Uri.parse('$baseUrl/api/v1/tenants/$tenantId/staff');
    
    final body = jsonEncode({
      'email': email,
      'password': password,
      'first_name': firstName,
      'last_name': lastName,
      'designation': designation,
    });

    final response = await http.post(
      url,
      headers: {
        'Content-Type': 'application/json',
        'Authorization': 'Bearer $token',
      },
      body: body,
    );

    if (response.statusCode == 201) {
      return StaffResponse.fromJson(jsonDecode(response.body));
    } else {
      final error = jsonDecode(response.body);
      throw Exception(error['message'] ?? 'Failed to create staff');
    }
  }
}
```

### Example Usage (Mode 2):

```dart
final tenantService = TenantService(
  baseUrl: 'https://api.example.com',
  token: userToken,
);

try {
  final staff = await tenantService.createUserAndAddAsStaff(
    tenantId: '550e8400-e29b-41d4-a716-446655440000',
    email: 'jane.doe@example.com',
    password: 'SecurePassword123!',
    firstName: 'Jane',
    lastName: 'Doe',
    designation: 'STAFF',
  );
  
  print('New user created and added as staff: ${staff.id}');
  print('User ID: ${staff.userId}');
} catch (e) {
  print('Error: $e');
}
```

---

## Complete Flutter Widget Example

### Add Staff Screen with Mode Selection

```dart
import 'package:flutter/material.dart';

class AddStaffScreen extends StatefulWidget {
  final String tenantId;
  final TenantService tenantService;

  const AddStaffScreen({
    Key? key,
    required this.tenantId,
    required this.tenantService,
  }) : super(key: key);

  @override
  State<AddStaffScreen> createState() => _AddStaffScreenState();
}

class _AddStaffScreenState extends State<AddStaffScreen> {
  final _formKey = GlobalKey<FormState>();
  bool _isMode1 = true; // true = existing user, false = create new
  bool _isLoading = false;

  // Mode 1 fields
  String _userId = '';
  String _designation = 'STAFF';

  // Mode 2 fields
  String _email = '';
  String _password = '';
  String _firstName = '';
  String _lastName = '';

  Future<void> _addStaff() async {
    if (!_formKey.currentState!.validate()) {
      return;
    }

    setState(() => _isLoading = true);

    try {
      StaffResponse staff;
      
      if (_isMode1) {
        // Mode 1: Add existing user
        staff = await widget.tenantService.addExistingUserAsStaff(
          tenantId: widget.tenantId,
          userId: _userId,
          designation: _designation,
        );
      } else {
        // Mode 2: Create new user and add
        staff = await widget.tenantService.createUserAndAddAsStaff(
          tenantId: widget.tenantId,
          email: _email,
          password: _password,
          firstName: _firstName,
          lastName: _lastName,
          designation: _designation,
        );
      }

      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text('Staff added successfully!'),
            backgroundColor: Colors.green,
          ),
        );
        Navigator.pop(context, staff);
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
      if (mounted) {
        setState(() => _isLoading = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: Text('Add Staff'),
      ),
      body: SingleChildScrollView(
        padding: EdgeInsets.all(16),
        child: Form(
          key: _formKey,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              // Mode Selection
              Card(
                child: Padding(
                  padding: EdgeInsets.all(16),
                  child: Column(
                    children: [
                      Text(
                        'Select Mode',
                        style: TextStyle(
                          fontSize: 18,
                          fontWeight: FontWeight.bold,
                        ),
                      ),
                      SizedBox(height: 16),
                      RadioListTile<bool>(
                        title: Text('Add Existing User'),
                        subtitle: Text('User already exists in system'),
                        value: true,
                        groupValue: _isMode1,
                        onChanged: (value) {
                          setState(() => _isMode1 = value!);
                        },
                      ),
                      RadioListTile<bool>(
                        title: Text('Create New User'),
                        subtitle: Text('Create account and add as staff'),
                        value: false,
                        groupValue: _isMode1,
                        onChanged: (value) {
                          setState(() => _isMode1 = value!);
                        },
                      ),
                    ],
                  ),
                ),
              ),
              SizedBox(height: 24),

              // Mode 1: Existing User
              if (_isMode1) ...[
                TextFormField(
                  decoration: InputDecoration(
                    labelText: 'User ID',
                    hintText: 'Enter existing user UUID',
                    border: OutlineInputBorder(),
                  ),
                  validator: (value) {
                    if (value == null || value.isEmpty) {
                      return 'User ID is required';
                    }
                    // Basic UUID validation
                    if (!RegExp(r'^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$', caseSensitive: false).hasMatch(value)) {
                      return 'Invalid UUID format';
                    }
                    return null;
                  },
                  onSaved: (value) => _userId = value ?? '',
                ),
                SizedBox(height: 16),
              ],

              // Mode 2: Create New User
              if (!_isMode1) ...[
                TextFormField(
                  decoration: InputDecoration(
                    labelText: 'Email',
                    hintText: 'user@example.com',
                    border: OutlineInputBorder(),
                  ),
                  keyboardType: TextInputType.emailAddress,
                  validator: (value) {
                    if (value == null || value.isEmpty) {
                      return 'Email is required';
                    }
                    if (!RegExp(r'^[\w-\.]+@([\w-]+\.)+[\w-]{2,4}$').hasMatch(value)) {
                      return 'Invalid email format';
                    }
                    return null;
                  },
                  onSaved: (value) => _email = value ?? '',
                ),
                SizedBox(height: 16),
                TextFormField(
                  decoration: InputDecoration(
                    labelText: 'Password',
                    hintText: 'Minimum 8 characters',
                    border: OutlineInputBorder(),
                  ),
                  obscureText: true,
                  validator: (value) {
                    if (value == null || value.isEmpty) {
                      return 'Password is required';
                    }
                    if (value.length < 8) {
                      return 'Password must be at least 8 characters';
                    }
                    return null;
                  },
                  onSaved: (value) => _password = value ?? '',
                ),
                SizedBox(height: 16),
                Row(
                  children: [
                    Expanded(
                      child: TextFormField(
                        decoration: InputDecoration(
                          labelText: 'First Name',
                          border: OutlineInputBorder(),
                        ),
                        validator: (value) {
                          if (value == null || value.isEmpty) {
                            return 'First name is required';
                          }
                          return null;
                        },
                        onSaved: (value) => _firstName = value ?? '',
                      ),
                    ),
                    SizedBox(width: 16),
                    Expanded(
                      child: TextFormField(
                        decoration: InputDecoration(
                          labelText: 'Last Name',
                          border: OutlineInputBorder(),
                        ),
                        validator: (value) {
                          if (value == null || value.isEmpty) {
                            return 'Last name is required';
                          }
                          return null;
                        },
                        onSaved: (value) => _lastName = value ?? '',
                      ),
                    ),
                  ],
                ),
                SizedBox(height: 16),
              ],

              // Designation (common for both modes)
              SizedBox(height: 16),
              DropdownButtonFormField<String>(
                decoration: InputDecoration(
                  labelText: 'Designation',
                  border: OutlineInputBorder(),
                ),
                value: _designation,
                items: ['ADMIN', 'STAFF']
                    .map((role) => DropdownMenuItem(
                          value: role,
                          child: Text(role),
                        ))
                    .toList(),
                onChanged: (value) {
                  setState(() => _designation = value!);
                },
                validator: (value) {
                  if (value == null || value.isEmpty) {
                    return 'Designation is required';
                  }
                  return null;
                },
              ),
              SizedBox(height: 32),

              // Submit Button
              ElevatedButton(
                onPressed: _isLoading ? null : () {
                  if (_formKey.currentState!.validate()) {
                    _formKey.currentState!.save();
                    _addStaff();
                  }
                },
                style: ElevatedButton.styleFrom(
                  padding: EdgeInsets.symmetric(vertical: 16),
                ),
                child: _isLoading
                    ? SizedBox(
                        height: 20,
                        width: 20,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      )
                    : Text('Add Staff'),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
```

---

## Response Format

### Success Response (201 Created):

```json
{
  "id": "staff-uuid-here",
  "tenant_id": "550e8400-e29b-41d4-a716-446655440000",
  "user_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "designation": "STAFF",
  "is_active": true,
  "joined_at": "2024-01-15T10:30:00Z"
}
```

### Error Responses:

**400 Bad Request - Validation Error:**
```json
{
  "error": "validation_error",
  "message": "either user_id (existing user) or email, password, first_name, and last_name (create new user) are required"
}
```

**400 Bad Request - User Already Exists:**
```json
{
  "error": "create_staff_failed",
  "message": "user with email jane@example.com already exists"
}
```

**400 Bad Request - Staff Already Exists:**
```json
{
  "error": "create_staff_failed",
  "message": "staff already exists for this tenant"
}
```

---

## Key Points

1. **Two Modes Supported:**
   - **Mode 1:** Provide `user_id` + `designation` → Assigns existing user as staff
   - **Mode 2:** Provide `email`, `password`, `first_name`, `last_name` + `designation` → Creates new user (role = designation) and adds as staff

2. **Automatic Role Assignment (Mode 2):**
   - When creating a new user, the user's `role` is automatically set to match the `designation` (ADMIN or STAFF)
   - The user's `tenant_id` is automatically set to the tenant

3. **Same Pattern as Tenant Creation:**
   - Just like tenant creation creates the owner as ADMIN staff, this creates the user and adds them as staff in one operation

4. **Validation:**
   - You must provide either `user_id` OR all of (`email`, `password`, `first_name`, `last_name`)
   - You cannot provide both modes at the same time
   - `designation` is always required and must be "ADMIN" or "STAFF"

5. **User Can Login Immediately (Mode 2):**
   - After creating a new user via Mode 2, they can immediately log in using the provided email and password

---

## Complete Service Class

```dart
import 'package:http/http.dart' as http;
import 'dart:convert';

class TenantService {
  final String baseUrl;
  final String? token;

  TenantService({required this.baseUrl, this.token});

  // Mode 1: Add existing user as staff
  Future<StaffResponse> addExistingUserAsStaff({
    required String tenantId,
    required String userId,
    required String designation,
  }) async {
    return _addStaff(
      tenantId: tenantId,
      body: {
        'user_id': userId,
        'designation': designation,
      },
    );
  }

  // Mode 2: Create new user and add as staff
  Future<StaffResponse> createUserAndAddAsStaff({
    required String tenantId,
    required String email,
    required String password,
    required String firstName,
    required String lastName,
    required String designation,
  }) async {
    return _addStaff(
      tenantId: tenantId,
      body: {
        'email': email,
        'password': password,
        'first_name': firstName,
        'last_name': lastName,
        'designation': designation,
      },
    );
  }

  // Internal method to handle both modes
  Future<StaffResponse> _addStaff({
    required String tenantId,
    required Map<String, dynamic> body,
  }) async {
    final url = Uri.parse('$baseUrl/api/v1/tenants/$tenantId/staff');

    final response = await http.post(
      url,
      headers: {
        'Content-Type': 'application/json',
        if (token != null) 'Authorization': 'Bearer $token',
      },
      body: jsonEncode(body),
    );

    if (response.statusCode == 201) {
      return StaffResponse.fromJson(jsonDecode(response.body));
    } else {
      final error = jsonDecode(response.body);
      throw Exception(error['message'] ?? 'Failed to add staff');
    }
  }

  // Get all staff for a tenant
  Future<List<StaffResponse>> getStaff(String tenantId) async {
    final url = Uri.parse('$baseUrl/api/v1/tenants/$tenantId/staff');

    final response = await http.get(
      url,
      headers: {
        if (token != null) 'Authorization': 'Bearer $token',
      },
    );

    if (response.statusCode == 200) {
      final List<dynamic> data = jsonDecode(response.body);
      return data.map((json) => StaffResponse.fromJson(json)).toList();
    } else {
      final error = jsonDecode(response.body);
      throw Exception(error['message'] ?? 'Failed to get staff');
    }
  }
}

// Staff Response Model
class StaffResponse {
  final String id;
  final String tenantId;
  final String userId;
  final String designation;
  final bool isActive;
  final DateTime joinedAt;

  StaffResponse({
    required this.id,
    required this.tenantId,
    required this.userId,
    required this.designation,
    required this.isActive,
    required this.joinedAt,
  });

  factory StaffResponse.fromJson(Map<String, dynamic> json) {
    return StaffResponse(
      id: json['id'],
      tenantId: json['tenant_id'],
      userId: json['user_id'],
      designation: json['designation'],
      isActive: json['is_active'],
      joinedAt: DateTime.parse(json['joined_at']),
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'tenant_id': tenantId,
      'user_id': userId,
      'designation': designation,
      'is_active': isActive,
      'joined_at': joinedAt.toIso8601String(),
    };
  }
}
```

---

## Testing Examples

### Test Mode 1 (Existing User):

```dart
// Test adding existing user as STAFF
final staff1 = await tenantService.addExistingUserAsStaff(
  tenantId: '550e8400-e29b-41d4-a716-446655440000',
  userId: 'a1b2c3d4-e5f6-7890-abcd-ef1234567890',
  designation: 'STAFF',
);
print('Staff ID: ${staff1.id}');
print('User ID: ${staff1.userId}');
```

### Test Mode 2 (Create New User):

```dart
// Test creating new user and adding as ADMIN
final staff2 = await tenantService.createUserAndAddAsStaff(
  tenantId: '550e8400-e29b-41d4-a716-446655440000',
  email: 'admin@example.com',
  password: 'SecurePass123!',
  firstName: 'John',
  lastName: 'Admin',
  designation: 'ADMIN',
);
print('New staff created: ${staff2.id}');
print('New user ID: ${staff2.userId}');
// User can now login with: admin@example.com / SecurePass123!
```

---

## Summary

The Add Staff feature provides a flexible way to add staff members to a tenant:

- **Quick Assignment:** Use Mode 1 to quickly assign existing users
- **Complete Onboarding:** Use Mode 2 to create new accounts and add them in one step
- **Automatic Setup:** Mode 2 automatically sets the user's role and tenant, ready for immediate login
- **Same Pattern:** Follows the same pattern as tenant creation (create owner → add as staff)

This makes it easy for ADMIN users to manage their team members efficiently!
