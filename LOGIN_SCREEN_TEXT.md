# Login Screen Text

## Recommended Text

**Welcome**

SaaS Platform

*Intelligent appointment booking*

---

## Alternative Options

### Option 1: Minimal
```
SaaS Platform
AI-Powered Booking
```

### Option 2: Classic
```
Welcome
Intelligent appointment scheduling
with AI-powered predictions
```

### Option 3: Elegant
```
SaaS Platform
Smart scheduling made simple
```

---

## Flutter Implementation

```dart
Column(
  mainAxisAlignment: MainAxisAlignment.center,
  children: [
    Text(
      'Welcome',
      style: TextStyle(
        fontSize: 32,
        fontWeight: FontWeight.w300,
        letterSpacing: 2,
      ),
    ),
    SizedBox(height: 8),
    Text(
      'SaaS Platform',
      style: TextStyle(
        fontSize: 24,
        fontWeight: FontWeight.w400,
      ),
    ),
    SizedBox(height: 12),
    Text(
      'Intelligent appointment booking',
      style: TextStyle(
        fontSize: 14,
        color: Colors.grey[600],
        fontStyle: FontStyle.italic,
      ),
    ),
  ],
)
```
