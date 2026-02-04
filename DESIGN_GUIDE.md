# Design Guide

## Classic & Elegant Style

### Color Palette
- **Primary**: Deep Blue (#1a237e)
- **Secondary**: Warm Gray (#616161)
- **Accent**: Soft Gold (#f9a825)
- **Background**: Off-white (#fafafa)
- **Text**: Charcoal (#212121)

### Typography
- **Headings**: Serif font, light weight
- **Body**: Sans-serif, clean and readable
- **Spacing**: Generous whitespace

### UI Principles
- Minimal and clean
- Classic proportions
- Subtle shadows
- Elegant borders
- Refined spacing

---

## Login Screen Design

### Layout
```
┌─────────────────────────┐
│                         │
│      Welcome            │
│   SaaS Platform         │
│                         │
│  Intelligent booking    │
│                         │
│  ┌─────────────────┐   │
│  │  Email          │   │
│  └─────────────────┘   │
│                         │
│  ┌─────────────────┐   │
│  │  Password       │   │
│  └─────────────────┘   │
│                         │
│  ┌─────────────────┐   │
│  │    Sign In      │   │
│  └─────────────────┘   │
│                         │
└─────────────────────────┘
```

### Flutter Styling

```dart
// Classic Login Screen
Container(
  padding: EdgeInsets.all(40),
  decoration: BoxDecoration(
    color: Colors.white,
    borderRadius: BorderRadius.circular(8),
    boxShadow: [
      BoxShadow(
        color: Colors.black.withOpacity(0.1),
        blurRadius: 20,
        offset: Offset(0, 10),
      ),
    ],
  ),
  child: Column(
    mainAxisSize: MainAxisSize.min,
    children: [
      // Title
      Text(
        'Welcome',
        style: TextStyle(
          fontSize: 28,
          fontWeight: FontWeight.w300,
          letterSpacing: 3,
          color: Color(0xFF1a237e),
        ),
      ),
      SizedBox(height: 8),
      Text(
        'SaaS Platform',
        style: TextStyle(
          fontSize: 20,
          fontWeight: FontWeight.w400,
          color: Color(0xFF616161),
        ),
      ),
      SizedBox(height: 24),
      
      // Subtitle
      Text(
        'Intelligent appointment booking',
        style: TextStyle(
          fontSize: 13,
          color: Color(0xFF9e9e9e),
          fontStyle: FontStyle.italic,
        ),
      ),
      SizedBox(height: 32),
      
      // Email Field
      TextField(
        decoration: InputDecoration(
          labelText: 'Email',
          border: OutlineInputBorder(
            borderRadius: BorderRadius.circular(4),
          ),
          contentPadding: EdgeInsets.symmetric(
            horizontal: 16,
            vertical: 12,
          ),
        ),
      ),
      SizedBox(height: 16),
      
      // Password Field
      TextField(
        obscureText: true,
        decoration: InputDecoration(
          labelText: 'Password',
          border: OutlineInputBorder(
            borderRadius: BorderRadius.circular(4),
          ),
          contentPadding: EdgeInsets.symmetric(
            horizontal: 16,
            vertical: 12,
          ),
        ),
      ),
      SizedBox(height: 24),
      
      // Sign In Button
      SizedBox(
        width: double.infinity,
        child: ElevatedButton(
          onPressed: () {},
          style: ElevatedButton.styleFrom(
            backgroundColor: Color(0xFF1a237e),
            padding: EdgeInsets.symmetric(vertical: 14),
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(4),
            ),
          ),
          child: Text(
            'Sign In',
            style: TextStyle(
              fontSize: 16,
              fontWeight: FontWeight.w500,
              letterSpacing: 1,
            ),
          ),
        ),
      ),
    ],
  ),
)
```

---

## Card Design

```dart
// Classic Card Style
Card(
  elevation: 2,
  shape: RoundedRectangleBorder(
    borderRadius: BorderRadius.circular(8),
  ),
  child: Padding(
    padding: EdgeInsets.all(24),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          'Feature Title',
          style: TextStyle(
            fontSize: 18,
            fontWeight: FontWeight.w500,
          ),
        ),
        SizedBox(height: 8),
        Text(
          'Feature description text',
          style: TextStyle(
            fontSize: 14,
            color: Colors.grey[600],
          ),
        ),
      ],
    ),
  ),
)
```

---

## Button Styles

```dart
// Primary Button
ElevatedButton(
  style: ElevatedButton.styleFrom(
    backgroundColor: Color(0xFF1a237e),
    padding: EdgeInsets.symmetric(horizontal: 32, vertical: 12),
    shape: RoundedRectangleBorder(
      borderRadius: BorderRadius.circular(4),
    ),
  ),
  child: Text('Button Text'),
)

// Secondary Button
OutlinedButton(
  style: OutlinedButton.styleFrom(
    padding: EdgeInsets.symmetric(horizontal: 32, vertical: 12),
    shape: RoundedRectangleBorder(
      borderRadius: BorderRadius.circular(4),
    ),
    side: BorderSide(color: Color(0xFF1a237e)),
  ),
  child: Text('Button Text'),
)
```

---

## Spacing Guidelines

- **Small**: 8px
- **Medium**: 16px
- **Large**: 24px
- **Extra Large**: 32px

---

## Typography Scale

- **H1**: 32px, Light
- **H2**: 24px, Regular
- **H3**: 20px, Medium
- **Body**: 14px, Regular
- **Caption**: 12px, Regular
