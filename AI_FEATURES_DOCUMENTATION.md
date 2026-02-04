# AI Features

## Overview

AI-powered features enhance appointment booking through intelligent predictions and recommendations.

---

## Features

### Wait Time Prediction

Predicts customer wait time using machine learning.

**Endpoint**: `POST /api/v1/predict-wait-time`

**Request**:
```json
{
  "service_type": "consultation",
  "time_of_day": 14,
  "day_of_week": 1,
  "current_queue_length": 3
}
```

**Response**:
```json
{
  "predicted_wait_time_minutes": 45.5,
  "service_type": "consultation"
}
```

---

### Smart Slot Recommendations

Suggests optimal booking times.

**Endpoint**: `POST /api/v1/recommend-slot`

**Request**:
```json
{
  "service_type": "consultation",
  "preferred_date": "2024-01-20",
  "duration_minutes": 30
}
```

**Response**:
```json
{
  "recommended_slots": [
    {
      "start_time": "2024-01-20T10:00:00Z",
      "end_time": "2024-01-20T10:30:00Z",
      "score": 0.92
    }
  ]
}
```

---

## Integration

### Flutter Example

```dart
// Wait Time Prediction
Future<double> predictWaitTime({
  required String serviceType,
  required int timeOfDay,
  required int queueLength,
}) async {
  final response = await http.post(
    Uri.parse('$baseUrl/api/v1/predict-wait-time'),
    headers: {'Authorization': 'Bearer $token'},
    body: jsonEncode({
      'service_type': serviceType,
      'time_of_day': timeOfDay,
      'current_queue_length': queueLength,
    }),
  );
  final data = jsonDecode(response.body);
  return data['predicted_wait_time_minutes'];
}
```

---

## Benefits

- Better customer experience
- Optimized scheduling
- Reduced wait times
- Improved utilization
