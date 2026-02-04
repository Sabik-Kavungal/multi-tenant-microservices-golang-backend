# Tenant Settings API - Frontend Implementation Guide

## Overview

This document provides complete API documentation for **Tenant Settings** management, specifically designed for frontend developers implementing React, Flutter, or any other frontend framework.

**Base URL:** `http://your-domain:8000/api/v1/tenants`

**Authentication:** All endpoints require a valid JWT token in the `Authorization` header.

```
Authorization: Bearer <your_jwt_token>
```

---

## Table of Contents

1. [Get Settings](#1-get-settings)
2. [Update Settings](#2-update-settings)
3. [Settings Fields Explained](#3-settings-fields-explained)
4. [Frontend Implementation Examples](#4-frontend-implementation-examples)
   - [React/TypeScript](#reacttypescript)
   - [Flutter/Dart](#flutterdart)
5. [Error Handling](#5-error-handling)

---

## 1. Get Settings

### GET `/api/v1/tenants/{tenant_id}/settings`

**What it does:** Retrieves the configuration settings for a tenant (booking limits, walk-in policies, queue settings, etc.).

**Authentication:** Required (JWT token)

**Who can use:** Any user who belongs to the tenant (ADMIN, STAFF, SUPER_ADMIN)

**URL Parameters:**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `tenant_id` | string (UUID) | Yes | Tenant ID |

**Request:**
```
GET /api/v1/tenants/d290f1ee-6c54-4b01-90e6-d701748f0851/settings
Authorization: Bearer <jwt_token>
```

**Response (200 OK):**
```json
{
  "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "max_daily_bookings": 50,
  "allow_walkins": true,
  "cancellation_window_minutes": 60,
  "queue_enabled": true,
  "auto_assign_staff": false
}
```

**Response Fields:**

| Field | Type | Description | Default Value |
|-------|------|-------------|---------------|
| `tenant_id` | string (UUID) | Tenant identifier | - |
| `max_daily_bookings` | number \| null | Maximum bookings allowed per day. `null` = unlimited | `null` |
| `allow_walkins` | boolean \| null | Whether walk-in customers are allowed | `false` |
| `cancellation_window_minutes` | number \| null | Minutes before appointment when cancellation is allowed | `30` |
| `queue_enabled` | boolean \| null | Whether queue management is enabled | `true` |
| `auto_assign_staff` | boolean \| null | Whether to auto-assign staff to bookings | `false` |

**Note:** If settings don't exist, the API returns default values (see table above).

---

## 2. Update Settings

### PUT `/api/v1/tenants/{tenant_id}/settings`

**What it does:** Updates tenant configuration settings. Only ADMIN or SUPER_ADMIN can modify settings.

**Authentication:** Required (JWT token)

**Who can use:** 
- **ADMIN** - Can update settings for their own tenant
- **SUPER_ADMIN** - Can update settings for any tenant
- **STAFF** - Cannot update settings (403 Forbidden)
- **CUSTOMER** - Cannot update settings (403 Forbidden)

**URL Parameters:**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `tenant_id` | string (UUID) | Yes | Tenant ID |

**Request Body:**

All fields are **optional**. Only include fields you want to update.

```json
{
  "max_daily_bookings": 100,
  "allow_walkins": true,
  "cancellation_window_minutes": 120,
  "queue_enabled": false,
  "auto_assign_staff": true
}
```

**Request Body Fields:**

| Field | Type | Required | Validation | Description |
|-------|------|----------|------------|-------------|
| `max_daily_bookings` | number | No | `min: 1` | Maximum bookings per day. Set to `null` for unlimited |
| `allow_walkins` | boolean | No | - | Allow walk-in customers |
| `cancellation_window_minutes` | number | No | `min: 0` | Minutes before appointment when cancellation is allowed |
| `queue_enabled` | boolean | No | - | Enable queue management |
| `auto_assign_staff` | boolean | No | - | Auto-assign staff to bookings |

**Request Example:**
```
PUT /api/v1/tenants/d290f1ee-6c54-4b01-90e6-d701748f0851/settings
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

```json
{
  "max_daily_bookings": 75,
  "allow_walkins": false,
  "cancellation_window_minutes": 90
}
```

**Response (200 OK):**
```json
{
  "message": "settings updated successfully"
}
```

**Error Responses:**

| Status | Error | Message |
|--------|-------|---------|
| 400 | `validation_error` | Invalid field values (e.g., negative numbers) |
| 400 | `invalid_id` | Invalid tenant ID format |
| 403 | `update_settings_failed` | `only ADMIN can update tenant settings` |
| 403 | `update_settings_failed` | `user is not authorized for this tenant` |
| 500 | `update_settings_failed` | Internal server error |

---

## 3. Settings Fields Explained

### `max_daily_bookings`
- **Type:** `number | null`
- **Purpose:** Limits the number of bookings a tenant can accept per day
- **Use Cases:**
  - Prevent overbooking
  - Manage capacity
  - Control service quality
- **Example Values:**
  - `50` - Maximum 50 bookings per day
  - `null` - Unlimited bookings
- **Frontend UI:** Number input with optional "Unlimited" checkbox

### `allow_walkins`
- **Type:** `boolean | null`
- **Purpose:** Controls whether customers can walk in without prior booking
- **Use Cases:**
  - Restaurants: Usually `true`
  - Clinics: Usually `false` (appointment only)
  - Salons: Can be either
- **Frontend UI:** Toggle switch or checkbox

### `cancellation_window_minutes`
- **Type:** `number | null`
- **Purpose:** Minimum time before appointment when cancellation is allowed
- **Use Cases:**
  - Prevent last-minute cancellations
  - Allow time to fill the slot
  - Business policy enforcement
- **Example Values:**
  - `30` - Can cancel up to 30 minutes before
  - `60` - Can cancel up to 1 hour before
  - `0` - Can cancel anytime
- **Frontend UI:** Number input with unit selector (minutes/hours)

### `queue_enabled`
- **Type:** `boolean | null`
- **Purpose:** Enables queue/waitlist management for fully booked slots
- **Use Cases:**
  - Allow customers to join waitlist
  - Notify when slots become available
  - Manage overflow demand
- **Frontend UI:** Toggle switch

### `auto_assign_staff`
- **Type:** `boolean | null`
- **Purpose:** Automatically assign available staff to bookings
- **Use Cases:**
  - Reduce manual assignment work
  - Optimize staff utilization
  - Faster booking processing
- **Frontend UI:** Toggle switch

---

## 4. Frontend Implementation Examples

### React/TypeScript

#### Models

```typescript
// types/settings.ts
export interface TenantSettings {
  tenant_id: string;
  max_daily_bookings: number | null;
  allow_walkins: boolean | null;
  cancellation_window_minutes: number | null;
  queue_enabled: boolean | null;
  auto_assign_staff: boolean | null;
}

export interface UpdateSettingsRequest {
  max_daily_bookings?: number | null;
  allow_walkins?: boolean | null;
  cancellation_window_minutes?: number | null;
  queue_enabled?: boolean | null;
  auto_assign_staff?: boolean | null;
}
```

#### API Service

```typescript
// services/settingsService.ts
import axios from 'axios';

const API_BASE_URL = 'http://localhost:8000/api/v1';

class SettingsService {
  private getAuthHeaders() {
    const token = localStorage.getItem('token');
    return {
      'Authorization': `Bearer ${token}`,
      'Content-Type': 'application/json',
    };
  }

  /**
   * Get tenant settings
   */
  async getSettings(tenantId: string): Promise<TenantSettings> {
    const response = await axios.get(
      `${API_BASE_URL}/tenants/${tenantId}/settings`,
      { headers: this.getAuthHeaders() }
    );
    return response.data;
  }

  /**
   * Update tenant settings
   */
  async updateSettings(
    tenantId: string,
    settings: UpdateSettingsRequest
  ): Promise<void> {
    await axios.put(
      `${API_BASE_URL}/tenants/${tenantId}/settings`,
      settings,
      { headers: this.getAuthHeaders() }
    );
  }
}

export const settingsService = new SettingsService();
```

#### React Component

```typescript
// components/SettingsForm.tsx
import React, { useState, useEffect } from 'react';
import { settingsService } from '../services/settingsService';
import { TenantSettings, UpdateSettingsRequest } from '../types/settings';

interface SettingsFormProps {
  tenantId: string;
}

export const SettingsForm: React.FC<SettingsFormProps> = ({ tenantId }) => {
  const [settings, setSettings] = useState<TenantSettings | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState(false);

  // Form state
  const [maxDailyBookings, setMaxDailyBookings] = useState<number | null>(null);
  const [unlimitedBookings, setUnlimitedBookings] = useState(false);
  const [allowWalkins, setAllowWalkins] = useState(false);
  const [cancellationWindow, setCancellationWindow] = useState(30);
  const [queueEnabled, setQueueEnabled] = useState(true);
  const [autoAssignStaff, setAutoAssignStaff] = useState(false);

  // Load settings on mount
  useEffect(() => {
    loadSettings();
  }, [tenantId]);

  const loadSettings = async () => {
    try {
      setLoading(true);
      const data = await settingsService.getSettings(tenantId);
      setSettings(data);
      
      // Populate form
      setMaxDailyBookings(data.max_daily_bookings);
      setUnlimitedBookings(data.max_daily_bookings === null);
      setAllowWalkins(data.allow_walkins ?? false);
      setCancellationWindow(data.cancellation_window_minutes ?? 30);
      setQueueEnabled(data.queue_enabled ?? true);
      setAutoAssignStaff(data.auto_assign_staff ?? false);
    } catch (err: any) {
      setError(err.response?.data?.message || 'Failed to load settings');
    } finally {
      setLoading(false);
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    setError(null);
    setSuccess(false);

    try {
      const updateData: UpdateSettingsRequest = {
        max_daily_bookings: unlimitedBookings ? null : maxDailyBookings,
        allow_walkins: allowWalkins,
        cancellation_window_minutes: cancellationWindow,
        queue_enabled: queueEnabled,
        auto_assign_staff: autoAssignStaff,
      };

      await settingsService.updateSettings(tenantId, updateData);
      setSuccess(true);
      setTimeout(() => setSuccess(false), 3000);
    } catch (err: any) {
      setError(err.response?.data?.message || 'Failed to update settings');
    } finally {
      setSaving(false);
    }
  };

  if (loading) {
    return <div>Loading settings...</div>;
  }

  return (
    <div className="settings-form">
      <h2>Tenant Settings</h2>

      {error && (
        <div className="alert alert-error">
          {error}
        </div>
      )}

      {success && (
        <div className="alert alert-success">
          Settings updated successfully!
        </div>
      )}

      <form onSubmit={handleSubmit}>
        {/* Max Daily Bookings */}
        <div className="form-group">
          <label>
            <input
              type="checkbox"
              checked={unlimitedBookings}
              onChange={(e) => {
                setUnlimitedBookings(e.target.checked);
                if (e.target.checked) {
                  setMaxDailyBookings(null);
                }
              }}
            />
            Unlimited Daily Bookings
          </label>
          {!unlimitedBookings && (
            <input
              type="number"
              min="1"
              value={maxDailyBookings || ''}
              onChange={(e) => setMaxDailyBookings(parseInt(e.target.value) || null)}
              placeholder="Max bookings per day"
            />
          )}
        </div>

        {/* Allow Walk-ins */}
        <div className="form-group">
          <label>
            <input
              type="checkbox"
              checked={allowWalkins}
              onChange={(e) => setAllowWalkins(e.target.checked)}
            />
            Allow Walk-in Customers
          </label>
        </div>

        {/* Cancellation Window */}
        <div className="form-group">
          <label>
            Cancellation Window (minutes)
            <input
              type="number"
              min="0"
              value={cancellationWindow}
              onChange={(e) => setCancellationWindow(parseInt(e.target.value) || 0)}
            />
          </label>
          <small>Customers can cancel up to this many minutes before appointment</small>
        </div>

        {/* Queue Enabled */}
        <div className="form-group">
          <label>
            <input
              type="checkbox"
              checked={queueEnabled}
              onChange={(e) => setQueueEnabled(e.target.checked)}
            />
            Enable Queue/Waitlist
          </label>
        </div>

        {/* Auto Assign Staff */}
        <div className="form-group">
          <label>
            <input
              type="checkbox"
              checked={autoAssignStaff}
              onChange={(e) => setAutoAssignStaff(e.target.checked)}
            />
            Auto-assign Staff to Bookings
          </label>
        </div>

        <button type="submit" disabled={saving}>
          {saving ? 'Saving...' : 'Save Settings'}
        </button>
      </form>
    </div>
  );
};
```

---

### Flutter/Dart

#### Models

```dart
// models/tenant_settings.dart
class TenantSettings {
  final String tenantId;
  final int? maxDailyBookings;
  final bool? allowWalkins;
  final int? cancellationWindowMinutes;
  final bool? queueEnabled;
  final bool? autoAssignStaff;

  TenantSettings({
    required this.tenantId,
    this.maxDailyBookings,
    this.allowWalkins,
    this.cancellationWindowMinutes,
    this.queueEnabled,
    this.autoAssignStaff,
  });

  factory TenantSettings.fromJson(Map<String, dynamic> json) {
    return TenantSettings(
      tenantId: json['tenant_id'] ?? '',
      maxDailyBookings: json['max_daily_bookings'],
      allowWalkins: json['allow_walkins'],
      cancellationWindowMinutes: json['cancellation_window_minutes'],
      queueEnabled: json['queue_enabled'],
      autoAssignStaff: json['auto_assign_staff'],
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'max_daily_bookings': maxDailyBookings,
      'allow_walkins': allowWalkins,
      'cancellation_window_minutes': cancellationWindowMinutes,
      'queue_enabled': queueEnabled,
      'auto_assign_staff': autoAssignStaff,
    };
  }
}

class UpdateSettingsRequest {
  final int? maxDailyBookings;
  final bool? allowWalkins;
  final int? cancellationWindowMinutes;
  final bool? queueEnabled;
  final bool? autoAssignStaff;

  UpdateSettingsRequest({
    this.maxDailyBookings,
    this.allowWalkins,
    this.cancellationWindowMinutes,
    this.queueEnabled,
    this.autoAssignStaff,
  });

  Map<String, dynamic> toJson() {
    final Map<String, dynamic> json = {};
    if (maxDailyBookings != null) json['max_daily_bookings'] = maxDailyBookings;
    if (allowWalkins != null) json['allow_walkins'] = allowWalkins;
    if (cancellationWindowMinutes != null) {
      json['cancellation_window_minutes'] = cancellationWindowMinutes;
    }
    if (queueEnabled != null) json['queue_enabled'] = queueEnabled;
    if (autoAssignStaff != null) json['auto_assign_staff'] = autoAssignStaff;
    return json;
  }
}
```

#### API Service

```dart
// services/settings_service.dart
import 'dart:convert';
import 'package:http/http.dart' as http;

class SettingsService {
  final String baseUrl;
  final String token;

  SettingsService({required this.baseUrl, required this.token});

  Map<String, String> get _headers => {
    'Content-Type': 'application/json',
    'Authorization': 'Bearer $token',
  };

  /// Get tenant settings
  Future<TenantSettings> getSettings(String tenantId) async {
    final response = await http.get(
      Uri.parse('$baseUrl/api/v1/tenants/$tenantId/settings'),
      headers: _headers,
    );

    if (response.statusCode == 200) {
      return TenantSettings.fromJson(json.decode(response.body));
    } else {
      throw _handleError(response);
    }
  }

  /// Update tenant settings
  Future<void> updateSettings(
    String tenantId,
    UpdateSettingsRequest request,
  ) async {
    final response = await http.put(
      Uri.parse('$baseUrl/api/v1/tenants/$tenantId/settings'),
      headers: _headers,
      body: json.encode(request.toJson()),
    );

    if (response.statusCode != 200) {
      throw _handleError(response);
    }
  }

  Exception _handleError(http.Response response) {
    try {
      final body = json.decode(response.body);
      return Exception(body['message'] ?? 'Request failed: ${response.statusCode}');
    } catch (_) {
      return Exception('Request failed: ${response.statusCode}');
    }
  }
}
```

#### Flutter Widget

```dart
// screens/settings_screen.dart
import 'package:flutter/material.dart';
import '../models/tenant_settings.dart';
import '../services/settings_service.dart';

class SettingsScreen extends StatefulWidget {
  final String tenantId;
  final SettingsService settingsService;

  const SettingsScreen({
    Key? key,
    required this.tenantId,
    required this.settingsService,
  }) : super(key: key);

  @override
  State<SettingsScreen> createState() => _SettingsScreenState();
}

class _SettingsScreenState extends State<SettingsScreen> {
  TenantSettings? _settings;
  bool _isLoading = true;
  bool _isSaving = false;
  String? _error;
  bool _showSuccess = false;

  // Form state
  int? _maxDailyBookings;
  bool _unlimitedBookings = false;
  bool _allowWalkins = false;
  int _cancellationWindow = 30;
  bool _queueEnabled = true;
  bool _autoAssignStaff = false;

  @override
  void initState() {
    super.initState();
    _loadSettings();
  }

  Future<void> _loadSettings() async {
    try {
      setState(() {
        _isLoading = true;
        _error = null;
      });

      final settings = await widget.settingsService.getSettings(widget.tenantId);
      
      setState(() {
        _settings = settings;
        _maxDailyBookings = settings.maxDailyBookings;
        _unlimitedBookings = settings.maxDailyBookings == null;
        _allowWalkins = settings.allowWalkins ?? false;
        _cancellationWindow = settings.cancellationWindowMinutes ?? 30;
        _queueEnabled = settings.queueEnabled ?? true;
        _autoAssignStaff = settings.autoAssignStaff ?? false;
        _isLoading = false;
      });
    } catch (e) {
      setState(() {
        _error = e.toString();
        _isLoading = false;
      });
    }
  }

  Future<void> _saveSettings() async {
    setState(() {
      _isSaving = true;
      _error = null;
      _showSuccess = false;
    });

    try {
      await widget.settingsService.updateSettings(
        widget.tenantId,
        UpdateSettingsRequest(
          maxDailyBookings: _unlimitedBookings ? null : _maxDailyBookings,
          allowWalkins: _allowWalkins,
          cancellationWindowMinutes: _cancellationWindow,
          queueEnabled: _queueEnabled,
          autoAssignStaff: _autoAssignStaff,
        ),
      );

      setState(() {
        _showSuccess = true;
        _isSaving = false;
      });

      // Hide success message after 3 seconds
      Future.delayed(const Duration(seconds: 3), () {
        if (mounted) {
          setState(() => _showSuccess = false);
        }
      });
    } catch (e) {
      setState(() {
        _error = e.toString();
        _isSaving = false;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_isLoading) {
      return const Scaffold(
        body: Center(child: CircularProgressIndicator()),
      );
    }

    return Scaffold(
      appBar: AppBar(
        title: const Text('Tenant Settings'),
      ),
      body: SingleChildScrollView(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (_error != null)
              Card(
                color: Colors.red.shade50,
                child: Padding(
                  padding: const EdgeInsets.all(12),
                  child: Text(
                    _error!,
                    style: TextStyle(color: Colors.red.shade900),
                  ),
                ),
              ),
            if (_showSuccess)
              Card(
                color: Colors.green.shade50,
                child: const Padding(
                  padding: EdgeInsets.all(12),
                  child: Text(
                    'Settings updated successfully!',
                    style: TextStyle(color: Colors.green),
                  ),
                ),
              ),
            const SizedBox(height: 16),

            // Max Daily Bookings
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    CheckboxListTile(
                      title: const Text('Unlimited Daily Bookings'),
                      value: _unlimitedBookings,
                      onChanged: (value) {
                        setState(() {
                          _unlimitedBookings = value ?? false;
                          if (_unlimitedBookings) {
                            _maxDailyBookings = null;
                          }
                        });
                      },
                    ),
                    if (!_unlimitedBookings)
                      TextField(
                        decoration: const InputDecoration(
                          labelText: 'Max Bookings Per Day',
                          hintText: 'Enter number',
                        ),
                        keyboardType: TextInputType.number,
                        onChanged: (value) {
                          setState(() {
                            _maxDailyBookings = int.tryParse(value);
                          });
                        },
                      ),
                  ],
                ),
              ),
            ),
            const SizedBox(height: 16),

            // Allow Walk-ins
            Card(
              child: SwitchListTile(
                title: const Text('Allow Walk-in Customers'),
                subtitle: const Text('Allow customers without prior booking'),
                value: _allowWalkins,
                onChanged: (value) {
                  setState(() => _allowWalkins = value);
                },
              ),
            ),
            const SizedBox(height: 16),

            // Cancellation Window
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    const Text(
                      'Cancellation Window (minutes)',
                      style: TextStyle(fontWeight: FontWeight.bold),
                    ),
                    const SizedBox(height: 8),
                    TextField(
                      decoration: const InputDecoration(
                        hintText: 'Enter minutes',
                      ),
                      keyboardType: TextInputType.number,
                      onChanged: (value) {
                        setState(() {
                          _cancellationWindow = int.tryParse(value) ?? 30;
                        });
                      },
                    ),
                    const SizedBox(height: 8),
                    Text(
                      'Customers can cancel up to $_cancellationWindow minutes before appointment',
                      style: TextStyle(
                        fontSize: 12,
                        color: Colors.grey.shade600,
                      ),
                    ),
                  ],
                ),
              ),
            ),
            const SizedBox(height: 16),

            // Queue Enabled
            Card(
              child: SwitchListTile(
                title: const Text('Enable Queue/Waitlist'),
                subtitle: const Text('Allow customers to join waitlist when fully booked'),
                value: _queueEnabled,
                onChanged: (value) {
                  setState(() => _queueEnabled = value);
                },
              ),
            ),
            const SizedBox(height: 16),

            // Auto Assign Staff
            Card(
              child: SwitchListTile(
                title: const Text('Auto-assign Staff'),
                subtitle: const Text('Automatically assign available staff to bookings'),
                value: _autoAssignStaff,
                onChanged: (value) {
                  setState(() => _autoAssignStaff = value);
                },
              ),
            ),
            const SizedBox(height: 32),

            // Save Button
            ElevatedButton(
              onPressed: _isSaving ? null : _saveSettings,
              style: ElevatedButton.styleFrom(
                padding: const EdgeInsets.symmetric(vertical: 16),
              ),
              child: _isSaving
                  ? const SizedBox(
                      width: 20,
                      height: 20,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    )
                  : const Text('Save Settings'),
            ),
          ],
        ),
      ),
    );
  }
}
```

---

## 5. Error Handling

### Common Error Scenarios

#### 1. Unauthorized (401)
```json
{
  "error": "unauthorized",
  "message": "user ID not found"
}
```
**Solution:** Check if JWT token is valid and included in headers.

#### 2. Forbidden (403)
```json
{
  "error": "update_settings_failed",
  "message": "only ADMIN can update tenant settings"
}
```
**Solution:** Only ADMIN or SUPER_ADMIN can update settings. Check user role.

#### 3. Not Authorized for Tenant (403)
```json
{
  "error": "update_settings_failed",
  "message": "user is not authorized for this tenant"
}
```
**Solution:** User must be staff/admin of the tenant or SUPER_ADMIN.

#### 4. Validation Error (400)
```json
{
  "error": "validation_error",
  "message": "max_daily_bookings must be at least 1"
}
```
**Solution:** Check field validation rules (min values, required fields).

#### 5. Invalid Tenant ID (400)
```json
{
  "error": "invalid_id",
  "message": "invalid tenant ID format"
}
```
**Solution:** Ensure tenant ID is a valid UUID format.

---

## Quick Reference

| Endpoint | Method | Auth | Role Required |
|----------|--------|------|---------------|
| `/api/v1/tenants/{id}/settings` | GET | Yes | Any (tenant member) |
| `/api/v1/tenants/{id}/settings` | PUT | Yes | ADMIN or SUPER_ADMIN |

---

## Testing Examples

### cURL - Get Settings
```bash
curl -X GET \
  http://localhost:8000/api/v1/tenants/d290f1ee-6c54-4b01-90e6-d701748f0851/settings \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### cURL - Update Settings
```bash
curl -X PUT \
  http://localhost:8000/api/v1/tenants/d290f1ee-6c54-4b01-90e6-d701748f0851/settings \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "max_daily_bookings": 75,
    "allow_walkins": true,
    "cancellation_window_minutes": 60
  }'
```

---

## Summary

- **Get Settings:** Simple GET request, returns all settings with defaults
- **Update Settings:** PUT request with partial updates (only send fields to change)
- **Permissions:** ADMIN/SUPER_ADMIN only for updates
- **All Fields Optional:** Send only what you want to update
- **Null Values:** Use `null` for unlimited/unset values
