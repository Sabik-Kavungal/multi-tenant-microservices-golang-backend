# Tenant Working Hours API - Frontend Implementation Guide

## Overview

This document provides complete API documentation for **Tenant Working Hours** management, including detailed JSON response structures for frontend implementation.

**Base URL:** `http://your-domain:8000/api/v1/tenants`

**Authentication:** All endpoints require a valid JWT token in the `Authorization` header.

```
Authorization: Bearer <your_jwt_token>
```

---

## Table of Contents

1. [Get Working Hours](#1-get-working-hours)
2. [Update Working Hours](#2-update-working-hours)
3. [Day of Week Reference](#3-day-of-week-reference)
4. [JSON Response Structures](#4-json-response-structures)
5. [Frontend Implementation Examples](#5-frontend-implementation-examples)
   - [React/TypeScript](#reacttypescript)
   - [Flutter/Dart](#flutterdart)
6. [Error Handling](#6-error-handling)

---

## 1. Get Working Hours

### GET `/api/v1/tenants/{tenant_id}/hours`

**What it does:** Retrieves working hours configuration for all days of the week for a tenant.

**Authentication:** Required (JWT token)

**Who can use:** Any user who belongs to the tenant (ADMIN, STAFF, SUPER_ADMIN)

**URL Parameters:**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `tenant_id` | string (UUID) | Yes | Tenant ID |

**Request:**
```
GET /api/v1/tenants/d290f1ee-6c54-4b01-90e6-d701748f0851/hours
Authorization: Bearer <jwt_token>
```

**Response (200 OK):**
```json
[
  {
    "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 0,
    "open_time": "09:00",
    "close_time": "17:00",
    "is_closed": false
  },
  {
    "id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 1,
    "open_time": "09:00",
    "close_time": "17:00",
    "is_closed": false
  },
  {
    "id": "c3d4e5f6-a7b8-9012-cdef-123456789012",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 2,
    "open_time": "09:00",
    "close_time": "17:00",
    "is_closed": false
  },
  {
    "id": "d4e5f6a7-b8c9-0123-def4-567890123456",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 3,
    "open_time": "09:00",
    "close_time": "17:00",
    "is_closed": false
  },
  {
    "id": "e5f6a7b8-c9d0-1234-ef56-789012345678",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 4,
    "open_time": "09:00",
    "close_time": "17:00",
    "is_closed": false
  },
  {
    "id": "f6a7b8c9-d0e1-2345-f678-901234567890",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 5,
    "open_time": "10:00",
    "close_time": "16:00",
    "is_closed": false
  },
  {
    "id": "a7b8c9d0-e1f2-3456-7890-123456789012",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 6,
    "open_time": null,
    "close_time": null,
    "is_closed": true
  }
]
```

**Response Fields:**

| Field | Type | Description |
|-------|------|-------------|
| `id` | string (UUID) | Working hours record ID |
| `tenant_id` | string (UUID) | Tenant identifier |
| `day_of_week` | number | Day of week (0=Sunday, 1=Monday, ..., 6=Saturday) |
| `open_time` | string \| null | Opening time in HH:MM format (24-hour) |
| `close_time` | string \| null | Closing time in HH:MM format (24-hour) |
| `is_closed` | boolean | Whether the business is closed on this day |

**Note:** 
- Response is an **array** of working hours (one for each day)
- If no working hours are set, returns empty array `[]`
- `open_time` and `close_time` are `null` when `is_closed` is `true`

---

## 2. Update Working Hours

### PUT `/api/v1/tenants/{tenant_id}/hours`

**What it does:** Updates working hours configuration for a tenant. You can update all days or specific days.

**Authentication:** Required (JWT token)

**Who can use:** Any user who belongs to the tenant (ADMIN, STAFF, SUPER_ADMIN)

**URL Parameters:**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `tenant_id` | string (UUID) | Yes | Tenant ID |

**Request Body:**

```json
{
  "hours": [
    {
      "day_of_week": 0,
      "open_time": "09:00",
      "close_time": "17:00",
      "is_closed": false
    },
    {
      "day_of_week": 1,
      "open_time": "09:00",
      "close_time": "17:00",
      "is_closed": false
    },
    {
      "day_of_week": 2,
      "open_time": "09:00",
      "close_time": "17:00",
      "is_closed": false
    },
    {
      "day_of_week": 3,
      "open_time": "09:00",
      "close_time": "17:00",
      "is_closed": false
    },
    {
      "day_of_week": 4,
      "open_time": "09:00",
      "close_time": "17:00",
      "is_closed": false
    },
    {
      "day_of_week": 5,
      "open_time": "10:00",
      "close_time": "16:00",
      "is_closed": false
    },
    {
      "day_of_week": 6,
      "open_time": null,
      "close_time": null,
      "is_closed": true
    }
  ]
}
```

**Request Body Fields:**

| Field | Type | Required | Validation | Description |
|-------|------|----------|------------|-------------|
| `hours` | array | Yes | `min: 1, max: 7` | Array of working hours (one per day) |
| `hours[].day_of_week` | number | Yes | `min: 0, max: 6` | Day of week (0=Sunday, 6=Saturday) |
| `hours[].open_time` | string \| null | Conditional | `HH:MM` format | Opening time (required if not closed) |
| `hours[].close_time` | string \| null | Conditional | `HH:MM` format | Closing time (required if not closed) |
| `hours[].is_closed` | boolean | Yes | - | Whether business is closed this day |

**Validation Rules:**
- `day_of_week` must be unique in the array (no duplicates)
- If `is_closed = false`, both `open_time` and `close_time` are required
- If `is_closed = true`, `open_time` and `close_time` should be `null`
- Time format: `HH:MM` (24-hour format, e.g., "09:00", "17:30")

**Request Example:**
```
PUT /api/v1/tenants/d290f1ee-6c54-4b01-90e6-d701748f0851/hours
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**⚠️ IMPORTANT: Correct Request Format**

Make sure your request body has this exact structure:

```json
{
  "hours": [
    {
      "day_of_week": 0,
      "open_time": "09:00",
      "close_time": "17:00",
      "is_closed": false
    },
    {
      "day_of_week": 1,
      "open_time": "09:00",
      "close_time": "17:00",
      "is_closed": false
    }
  ]
}
```

**Key Points:**
- ✅ `day_of_week` must be a **number** (0-6), not a string
- ✅ `day_of_week` must be present in **every** object in the `hours` array
- ✅ Use `day_of_week` (snake_case), not `dayOfWeek` (camelCase)
- ✅ `is_closed` must be a **boolean** (true/false), not a string

**Response (200 OK):**
```json
{
  "message": "working hours updated successfully"
}
```

**Error Responses:**

| Status | Error | Message |
|--------|-------|---------|
| 400 | `validation_error` | Invalid field values (e.g., invalid day_of_week, missing times) |
| 400 | `update_hours_failed` | `duplicate day_of_week: X` |
| 400 | `update_hours_failed` | `open_time and close_time required when not closed for day X` |
| 400 | `invalid_id` | Invalid tenant ID format |
| 500 | `update_hours_failed` | Internal server error |

**⚠️ Common Validation Error Fix:**

If you get: `"Field validation for 'DayOfWeek' failed on the 'required' tag"`

**Problem:** The `day_of_week` field is missing or null in your request.

**Solution:** Ensure every object in the `hours` array includes `day_of_week` as a **number** (0-6):

```json
{
  "hours": [
    {
      "day_of_week": 0,  // ← MUST be present and a number (0-6)
      "open_time": "09:00",
      "close_time": "17:00",
      "is_closed": false
    }
  ]
}
```

**Common Mistakes:**
- ❌ Missing `day_of_week` field
- ❌ Using `dayOfWeek` (camelCase) instead of `day_of_week` (snake_case)
- ❌ Sending `day_of_week` as string `"0"` instead of number `0`
- ❌ Sending `day_of_week: null` or `day_of_week: undefined`

---

## 3. Day of Week Reference

| Value | Day | Common Usage |
|-------|-----|--------------|
| `0` | Sunday | Weekend |
| `1` | Monday | Weekday |
| `2` | Tuesday | Weekday |
| `3` | Wednesday | Weekday |
| `4` | Thursday | Weekday |
| `5` | Friday | Weekday |
| `6` | Saturday | Weekend |

---

## 4. JSON Response Structures

### Complete Response Example (All Days)

```json
[
  {
    "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 0,
    "open_time": "10:00",
    "close_time": "18:00",
    "is_closed": false
  },
  {
    "id": "b2c3d4e5-f6a7-8901-bcde-f12345678901",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 1,
    "open_time": "09:00",
    "close_time": "17:00",
    "is_closed": false
  },
  {
    "id": "c3d4e5f6-a7b8-9012-cdef-123456789012",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 2,
    "open_time": "09:00",
    "close_time": "17:00",
    "is_closed": false
  },
  {
    "id": "d4e5f6a7-b8c9-0123-def4-567890123456",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 3,
    "open_time": "09:00",
    "close_time": "17:00",
    "is_closed": false
  },
  {
    "id": "e5f6a7b8-c9d0-1234-ef56-789012345678",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 4,
    "open_time": "09:00",
    "close_time": "17:00",
    "is_closed": false
  },
  {
    "id": "f6a7b8c9-d0e1-2345-f678-901234567890",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 5,
    "open_time": "09:00",
    "close_time": "17:00",
    "is_closed": false
  },
  {
    "id": "a7b8c9d0-e1f2-3456-7890-123456789012",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 6,
    "open_time": null,
    "close_time": null,
    "is_closed": true
  }
]
```

### Empty Response (No Hours Set)

```json
[]
```

### Single Day Response Example

```json
[
  {
    "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 1,
    "open_time": "09:00",
    "close_time": "17:00",
    "is_closed": false
  }
]
```

### Closed Day Response Example

```json
[
  {
    "id": "a7b8c9d0-e1f2-3456-7890-123456789012",
    "tenant_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "day_of_week": 6,
    "open_time": null,
    "close_time": null,
    "is_closed": true
  }
]
```

---

## 5. Frontend Implementation Examples

### React/TypeScript

#### Models

```typescript
// types/workingHours.ts
export interface WorkingHours {
  id: string;
  tenant_id: string;
  day_of_week: number;
  open_time: string | null;
  close_time: string | null;
  is_closed: boolean;
}

export interface WorkingHoursRequest {
  day_of_week: number;
  open_time?: string | null;
  close_time?: string | null;
  is_closed: boolean;
}

export interface UpdateWorkingHoursRequest {
  hours: WorkingHoursRequest[];
}

export const DAYS_OF_WEEK = [
  { value: 0, label: 'Sunday' },
  { value: 1, label: 'Monday' },
  { value: 2, label: 'Tuesday' },
  { value: 3, label: 'Wednesday' },
  { value: 4, label: 'Thursday' },
  { value: 5, label: 'Friday' },
  { value: 6, label: 'Saturday' },
] as const;
```

#### API Service

```typescript
// services/workingHoursService.ts
import axios from 'axios';

const API_BASE_URL = 'http://localhost:8000/api/v1';

class WorkingHoursService {
  private getAuthHeaders() {
    const token = localStorage.getItem('token');
    return {
      'Authorization': `Bearer ${token}`,
      'Content-Type': 'application/json',
    };
  }

  /**
   * Get working hours for a tenant
   */
  async getWorkingHours(tenantId: string): Promise<WorkingHours[]> {
    const response = await axios.get(
      `${API_BASE_URL}/tenants/${tenantId}/hours`,
      { headers: this.getAuthHeaders() }
    );
    return response.data;
  }

  /**
   * Update working hours for a tenant
   */
  async updateWorkingHours(
    tenantId: string,
    hours: WorkingHoursRequest[]
  ): Promise<void> {
    await axios.put(
      `${API_BASE_URL}/tenants/${tenantId}/hours`,
      { hours },
      { headers: this.getAuthHeaders() }
    );
  }
}

export const workingHoursService = new WorkingHoursService();
```

#### React Component

```typescript
// components/WorkingHoursForm.tsx
import React, { useState, useEffect } from 'react';
import { workingHoursService } from '../services/workingHoursService';
import { WorkingHours, WorkingHoursRequest, DAYS_OF_WEEK } from '../types/workingHours';

interface WorkingHoursFormProps {
  tenantId: string;
}

export const WorkingHoursForm: React.FC<WorkingHoursFormProps> = ({ tenantId }) => {
  const [hours, setHours] = useState<WorkingHours[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState(false);

  // Form state - initialize with all 7 days
  const [formHours, setFormHours] = useState<WorkingHoursRequest[]>(
    DAYS_OF_WEEK.map(day => ({
      day_of_week: day.value,
      open_time: '09:00',
      close_time: '17:00',
      is_closed: false,
    }))
  );

  useEffect(() => {
    loadWorkingHours();
  }, [tenantId]);

  const loadWorkingHours = async () => {
    try {
      setLoading(true);
      const data = await workingHoursService.getWorkingHours(tenantId);
      setHours(data);

      // Merge with form state (fill missing days with defaults)
      const hoursMap = new Map(data.map(h => [h.day_of_week, h]));
      const merged = DAYS_OF_WEEK.map(day => {
        const existing = hoursMap.get(day.value);
        return existing ? {
          day_of_week: existing.day_of_week,
          open_time: existing.open_time,
          close_time: existing.close_time,
          is_closed: existing.is_closed,
        } : {
          day_of_week: day.value,
          open_time: '09:00',
          close_time: '17:00',
          is_closed: false,
        };
      });
      setFormHours(merged);
    } catch (err: any) {
      setError(err.response?.data?.message || 'Failed to load working hours');
    } finally {
      setLoading(false);
    }
  };

  const updateDay = (dayOfWeek: number, updates: Partial<WorkingHoursRequest>) => {
    setFormHours(prev => prev.map(h => 
      h.day_of_week === dayOfWeek ? { ...h, ...updates } : h
    ));
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    setError(null);
    setSuccess(false);

    try {
      // Filter out closed days and format properly
      // IMPORTANT: Ensure day_of_week is always a number (not string or null)
      const hoursToSubmit = formHours.map(h => ({
        day_of_week: Number(h.day_of_week), // ← Convert to number to prevent validation errors
        is_closed: Boolean(h.is_closed),
        open_time: h.is_closed ? null : h.open_time || null,
        close_time: h.is_closed ? null : h.close_time || null,
      }));

      // Debug: Log the request before sending
      console.log('Sending working hours:', JSON.stringify({ hours: hoursToSubmit }, null, 2));

      await workingHoursService.updateWorkingHours(tenantId, hoursToSubmit);
      setSuccess(true);
      setTimeout(() => setSuccess(false), 3000);
      await loadWorkingHours(); // Reload to get updated data
    } catch (err: any) {
      setError(err.response?.data?.message || 'Failed to update working hours');
    } finally {
      setSaving(false);
    }
  };

  if (loading) {
    return <div>Loading working hours...</div>;
  }

  return (
    <div className="working-hours-form">
      <h2>Working Hours</h2>

      {error && (
        <div className="alert alert-error">{error}</div>
      )}

      {success && (
        <div className="alert alert-success">
          Working hours updated successfully!
        </div>
      )}

      <form onSubmit={handleSubmit}>
        {DAYS_OF_WEEK.map(day => {
          const dayHours = formHours.find(h => h.day_of_week === day.value)!;
          
          return (
            <div key={day.value} className="day-row">
              <div className="day-name">
                <label>
                  <input
                    type="checkbox"
                    checked={!dayHours.is_closed}
                    onChange={(e) => updateDay(day.value, { is_closed: !e.target.checked })}
                  />
                  {day.label}
                </label>
              </div>

              {!dayHours.is_closed && (
                <div className="time-inputs">
                  <input
                    type="time"
                    value={dayHours.open_time || ''}
                    onChange={(e) => updateDay(day.value, { open_time: e.target.value })}
                    required
                  />
                  <span>to</span>
                  <input
                    type="time"
                    value={dayHours.close_time || ''}
                    onChange={(e) => updateDay(day.value, { close_time: e.target.value })}
                    required
                  />
                </div>
              )}

              {dayHours.is_closed && (
                <span className="closed-badge">Closed</span>
              )}
            </div>
          );
        })}

        <button type="submit" disabled={saving}>
          {saving ? 'Saving...' : 'Save Working Hours'}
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
// models/working_hours.dart
class WorkingHours {
  final String id;
  final String tenantId;
  final int dayOfWeek;
  final String? openTime;
  final String? closeTime;
  final bool isClosed;

  WorkingHours({
    required this.id,
    required this.tenantId,
    required this.dayOfWeek,
    this.openTime,
    this.closeTime,
    required this.isClosed,
  });

  factory WorkingHours.fromJson(Map<String, dynamic> json) {
    return WorkingHours(
      id: json['id'] ?? '',
      tenantId: json['tenant_id'] ?? '',
      dayOfWeek: json['day_of_week'] ?? 0,
      openTime: json['open_time'],
      closeTime: json['close_time'],
      isClosed: json['is_closed'] ?? false,
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'tenant_id': tenantId,
      'day_of_week': dayOfWeek,
      'open_time': openTime,
      'close_time': closeTime,
      'is_closed': isClosed,
    };
  }
}

class WorkingHoursRequest {
  final int dayOfWeek;
  final String? openTime;
  final String? closeTime;
  final bool isClosed;

  WorkingHoursRequest({
    required this.dayOfWeek,
    this.openTime,
    this.closeTime,
    required this.isClosed,
  });

  Map<String, dynamic> toJson() {
    return {
      'day_of_week': dayOfWeek,
      'open_time': isClosed ? null : openTime,
      'close_time': isClosed ? null : closeTime,
      'is_closed': isClosed,
    };
  }
}

class UpdateWorkingHoursRequest {
  final List<WorkingHoursRequest> hours;

  UpdateWorkingHoursRequest({required this.hours});

  Map<String, dynamic> toJson() {
    return {
      'hours': hours.map((h) => h.toJson()).toList(),
    };
  }
}

// Day of week constants
class DaysOfWeek {
  static const List<Map<String, dynamic>> days = [
    {'value': 0, 'label': 'Sunday'},
    {'value': 1, 'label': 'Monday'},
    {'value': 2, 'label': 'Tuesday'},
    {'value': 3, 'label': 'Wednesday'},
    {'value': 4, 'label': 'Thursday'},
    {'value': 5, 'label': 'Friday'},
    {'value': 6, 'label': 'Saturday'},
  ];
}
```

#### API Service

```dart
// services/working_hours_service.dart
import 'dart:convert';
import 'package:http/http.dart' as http;
import '../models/working_hours.dart';

class WorkingHoursService {
  final String baseUrl;
  final String token;

  WorkingHoursService({required this.baseUrl, required this.token});

  Map<String, String> get _headers => {
    'Content-Type': 'application/json',
    'Authorization': 'Bearer $token',
  };

  /// Get working hours for a tenant
  Future<List<WorkingHours>> getWorkingHours(String tenantId) async {
    final response = await http.get(
      Uri.parse('$baseUrl/api/v1/tenants/$tenantId/hours'),
      headers: _headers,
    );

    if (response.statusCode == 200) {
      final List<dynamic> data = json.decode(response.body);
      return data.map((json) => WorkingHours.fromJson(json)).toList();
    } else {
      throw _handleError(response);
    }
  }

  /// Update working hours for a tenant
  Future<void> updateWorkingHours(
    String tenantId,
    UpdateWorkingHoursRequest request,
  ) async {
    final response = await http.put(
      Uri.parse('$baseUrl/api/v1/tenants/$tenantId/hours'),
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
// screens/working_hours_screen.dart
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import '../models/working_hours.dart';
import '../services/working_hours_service.dart';

class WorkingHoursScreen extends StatefulWidget {
  final String tenantId;
  final WorkingHoursService service;

  const WorkingHoursScreen({
    Key? key,
    required this.tenantId,
    required this.service,
  }) : super(key: key);

  @override
  State<WorkingHoursScreen> createState() => _WorkingHoursScreenState();
}

class _WorkingHoursScreenState extends State<WorkingHoursScreen> {
  List<WorkingHours> _hours = [];
  bool _isLoading = true;
  bool _isSaving = false;
  String? _error;
  bool _showSuccess = false;

  // Form state
  final Map<int, WorkingHoursRequest> _formHours = {};

  @override
  void initState() {
    super.initState();
    _loadWorkingHours();
  }

  Future<void> _loadWorkingHours() async {
    try {
      setState(() {
        _isLoading = true;
        _error = null;
      });

      final hours = await widget.service.getWorkingHours(widget.tenantId);
      
      // Initialize form with loaded hours or defaults
      for (var day in DaysOfWeek.days) {
        final dayValue = day['value'] as int;
        final existing = hours.firstWhere(
          (h) => h.dayOfWeek == dayValue,
          orElse: () => WorkingHours(
            id: '',
            tenantId: widget.tenantId,
            dayOfWeek: dayValue,
            openTime: '09:00',
            closeTime: '17:00',
            isClosed: false,
          ),
        );

        _formHours[dayValue] = WorkingHoursRequest(
          dayOfWeek: dayValue,
          openTime: existing.openTime,
          closeTime: existing.closeTime,
          isClosed: existing.isClosed,
        );
      }

      setState(() {
        _hours = hours;
        _isLoading = false;
      });
    } catch (e) {
      setState(() {
        _error = e.toString();
        _isLoading = false;
      });
    }
  }

  void _updateDay(int dayOfWeek, WorkingHoursRequest updated) {
    setState(() {
      _formHours[dayOfWeek] = updated;
    });
  }

  Future<void> _saveWorkingHours() async {
    setState(() {
      _isSaving = true;
      _error = null;
      _showSuccess = false;
    });

    try {
      final hoursList = _formHours.values.toList();
      
      // Debug: Print request before sending
      final request = UpdateWorkingHoursRequest(hours: hoursList);
      print('Sending working hours: ${json.encode(request.toJson())}');
      
      await widget.service.updateWorkingHours(
        widget.tenantId,
        request,
      );

      setState(() {
        _showSuccess = true;
        _isSaving = false;
      });

      Future.delayed(const Duration(seconds: 3), () {
        if (mounted) {
          setState(() => _showSuccess = false);
        }
      });

      await _loadWorkingHours();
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
        title: const Text('Working Hours'),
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
                    'Working hours updated successfully!',
                    style: TextStyle(color: Colors.green),
                  ),
                ),
              ),
            const SizedBox(height: 16),

            // Days list
            ...DaysOfWeek.days.map((day) {
              final dayValue = day['value'] as int;
              final dayLabel = day['label'] as String;
              final dayHours = _formHours[dayValue]!;

              return Card(
                margin: const EdgeInsets.only(bottom: 12),
                child: Padding(
                  padding: const EdgeInsets.all(16),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        children: [
                          Checkbox(
                            value: !dayHours.isClosed,
                            onChanged: (value) {
                              _updateDay(
                                dayValue,
                                WorkingHoursRequest(
                                  dayOfWeek: dayValue,
                                  openTime: dayHours.openTime,
                                  closeTime: dayHours.closeTime,
                                  isClosed: !(value ?? false),
                                ),
                              );
                            },
                          ),
                          Text(
                            dayLabel,
                            style: const TextStyle(
                              fontSize: 16,
                              fontWeight: FontWeight.bold,
                            ),
                          ),
                        ],
                      ),
                      if (!dayHours.isClosed) ...[
                        const SizedBox(height: 12),
                        Row(
                          children: [
                            Expanded(
                              child: TextFormField(
                                initialValue: dayHours.openTime,
                                decoration: const InputDecoration(
                                  labelText: 'Open Time',
                                  hintText: '09:00',
                                ),
                                inputFormatters: [
                                  FilteringTextInputFormatter.allow(RegExp(r'^([0-1]?[0-9]|2[0-3]):[0-5][0-9]$')),
                                ],
                                onChanged: (value) {
                                  _updateDay(
                                    dayValue,
                                    WorkingHoursRequest(
                                      dayOfWeek: dayValue,
                                      openTime: value,
                                      closeTime: dayHours.closeTime,
                                      isClosed: false,
                                    ),
                                  );
                                },
                              ),
                            ),
                            const Padding(
                              padding: EdgeInsets.symmetric(horizontal: 8),
                              child: Text('to'),
                            ),
                            Expanded(
                              child: TextFormField(
                                initialValue: dayHours.closeTime,
                                decoration: const InputDecoration(
                                  labelText: 'Close Time',
                                  hintText: '17:00',
                                ),
                                inputFormatters: [
                                  FilteringTextInputFormatter.allow(RegExp(r'^([0-1]?[0-9]|2[0-3]):[0-5][0-9]$')),
                                ],
                                onChanged: (value) {
                                  _updateDay(
                                    dayValue,
                                    WorkingHoursRequest(
                                      dayOfWeek: dayValue,
                                      openTime: dayHours.openTime,
                                      closeTime: value,
                                      isClosed: false,
                                    ),
                                  );
                                },
                              ),
                            ),
                          ],
                        ),
                      ] else
                        Padding(
                          padding: const EdgeInsets.only(left: 48),
                          child: Text(
                            'Closed',
                            style: TextStyle(
                              color: Colors.grey.shade600,
                              fontStyle: FontStyle.italic,
                            ),
                          ),
                        ),
                    ],
                  ),
                ),
              );
            }),

            const SizedBox(height: 32),

            // Save Button
            ElevatedButton(
              onPressed: _isSaving ? null : _saveWorkingHours,
              style: ElevatedButton.styleFrom(
                padding: const EdgeInsets.symmetric(vertical: 16),
              ),
              child: _isSaving
                  ? const SizedBox(
                      width: 20,
                      height: 20,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    )
                  : const Text('Save Working Hours'),
            ),
          ],
        ),
      ),
    );
  }
}
```

---

## 6. Error Handling

### Common Error Scenarios

#### 1. Validation Error (400)
```json
{
  "error": "validation_error",
  "message": "Key: 'UpdateWorkingHoursRequest.Hours[0].DayOfWeek' Error:Field validation for 'DayOfWeek' failed on the 'min' tag"
}
```
**Solution:** Ensure `day_of_week` is between 0-6.

#### 2. Duplicate Day (400)
```json
{
  "error": "update_hours_failed",
  "message": "duplicate day_of_week: 1"
}
```
**Solution:** Each day_of_week must be unique in the request array.

#### 3. Missing Times (400)
```json
{
  "error": "update_hours_failed",
  "message": "open_time and close_time required when not closed for day 1"
}
```
**Solution:** If `is_closed = false`, both `open_time` and `close_time` must be provided.

#### 4. Invalid Tenant ID (400)
```json
{
  "error": "invalid_id",
  "message": "invalid tenant ID format"
}
```
**Solution:** Ensure tenant ID is a valid UUID format.

---

## Troubleshooting: "DayOfWeek validation failed on 'required' tag"

### Problem
You're getting this error:
```json
{
  "error": "validation_error",
  "message": "Key: 'UpdateWorkingHoursRequest.Hours[0].DayOfWeek' Error:Field validation for 'DayOfWeek' failed on the 'required' tag"
}
```

### Root Causes

1. **Missing `day_of_week` field**
   ```json
   // ❌ WRONG - missing day_of_week
   {
     "hours": [
       {
         "open_time": "09:00",
         "close_time": "17:00",
         "is_closed": false
       }
     ]
   }
   
   // ✅ CORRECT
   {
     "hours": [
       {
         "day_of_week": 0,  // ← Required!
         "open_time": "09:00",
         "close_time": "17:00",
         "is_closed": false
       }
     ]
   }
   ```

2. **Wrong field name (camelCase instead of snake_case)**
   ```json
   // ❌ WRONG - using camelCase
   {
     "hours": [
       {
         "dayOfWeek": 0,  // ← Wrong!
         "open_time": "09:00",
         "close_time": "17:00",
         "is_closed": false
       }
     ]
   }
   
   // ✅ CORRECT - using snake_case
   {
     "hours": [
       {
         "day_of_week": 0,  // ← Correct!
         "open_time": "09:00",
         "close_time": "17:00",
         "is_closed": false
       }
     ]
   }
   ```

3. **Sending as string instead of number**
   ```json
   // ❌ WRONG - string value
   {
     "hours": [
       {
         "day_of_week": "0",  // ← String!
         "open_time": "09:00",
         "close_time": "17:00",
         "is_closed": false
       }
     ]
   }
   
   // ✅ CORRECT - number value
   {
     "hours": [
       {
         "day_of_week": 0,  // ← Number!
         "open_time": "09:00",
         "close_time": "17:00",
         "is_closed": false
       }
     ]
   }
   ```

4. **Sending null or undefined**
   ```json
   // ❌ WRONG - null value
   {
     "hours": [
       {
         "day_of_week": null,  // ← Null!
         "open_time": "09:00",
         "close_time": "17:00",
         "is_closed": false
       }
     ]
   }
   ```

### Solutions by Framework

#### JavaScript/TypeScript
```typescript
// ✅ CORRECT - Ensure day_of_week is always a number
const hoursToSubmit = formHours.map(h => ({
  day_of_week: Number(h.day_of_week),  // ← Convert to number
  is_closed: h.is_closed,
  open_time: h.is_closed ? null : h.open_time,
  close_time: h.is_closed ? null : h.close_time,
}));

// Debug: Log before sending
console.log('Sending:', JSON.stringify({ hours: hoursToSubmit }, null, 2));
```

#### Flutter/Dart
```dart
// ✅ CORRECT - Ensure day_of_week is int
Map<String, dynamic> toJson() {
  return {
    'day_of_week': dayOfWeek,  // ← Already int, no conversion needed
    'open_time': isClosed ? null : openTime,
    'close_time': isClosed ? null : closeTime,
    'is_closed': isClosed,
  };
}

// Debug: Print before sending
print('Sending: ${json.encode(request.toJson())}');
```

### Quick Fix Checklist

- [ ] Every object in `hours` array has `day_of_week` field
- [ ] `day_of_week` is a **number** (0-6), not a string
- [ ] Using `day_of_week` (snake_case), not `dayOfWeek` (camelCase)
- [ ] No `null` or `undefined` values for `day_of_week`
- [ ] Request body has `{ "hours": [...] }` structure

### Test with cURL

```bash
curl -X PUT \
  http://localhost:8000/api/v1/tenants/YOUR_TENANT_ID/hours \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "hours": [
      {
        "day_of_week": 1,
        "open_time": "09:00",
        "close_time": "17:00",
        "is_closed": false
      }
    ]
  }'
```

---

## Quick Reference

| Endpoint | Method | Auth | Response Type |
|----------|--------|------|---------------|
| `/api/v1/tenants/{id}/hours` | GET | Yes | Array of WorkingHours |
| `/api/v1/tenants/{id}/hours` | PUT | Yes | Success message |

---

## Testing Examples

### cURL - Get Working Hours
```bash
curl -X GET \
  http://localhost:8000/api/v1/tenants/d290f1ee-6c54-4b01-90e6-d701748f0851/hours \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### cURL - Update Working Hours
```bash
curl -X PUT \
  http://localhost:8000/api/v1/tenants/d290f1ee-6c54-4b01-90e6-d701748f0851/hours \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "hours": [
      {
        "day_of_week": 1,
        "open_time": "09:00",
        "close_time": "17:00",
        "is_closed": false
      },
      {
        "day_of_week": 2,
        "open_time": "09:00",
        "close_time": "17:00",
        "is_closed": false
      },
      {
        "day_of_week": 6,
        "open_time": null,
        "close_time": null,
        "is_closed": true
      }
    ]
  }'
```

---

## Summary

- **Get Working Hours:** Returns array of all days (0-6)
- **Update Working Hours:** Send array of hours (1-7 days, no duplicates)
- **Day of Week:** 0=Sunday, 6=Saturday
- **Time Format:** HH:MM (24-hour, e.g., "09:00", "17:30")
- **Closed Days:** Set `is_closed: true`, `open_time: null`, `close_time: null`
- **Response:** Array of WorkingHours objects with all fields
