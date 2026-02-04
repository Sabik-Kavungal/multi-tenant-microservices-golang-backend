# Mobile App Flow & Wireframes

## App Navigation Flow by Role

### Customer Flow
```
Splash → Login → Browse Businesses → Business Detail → Book Appointment → My Bookings
```

### Staff Flow
```
Splash → Login → My Schedule → Queue Management → AI Features
```

### Tenant Admin Flow
```
Splash → Login → Dashboard → Tenant Management → Settings/Staff/Hours → Bookings → Payments
```

### Super Admin Flow
```
Splash → Login → All Tenants → Tenant Detail → Manage Tenant
```

---

## Screen 1: Splash Screen
- **Duration**: 2 seconds
- **Action**: Check if user is logged in + get role
- **Next**: Login (if not logged in) OR Role-based home (if logged in)

---

## Screen 2: Login Screen (All Roles)
- **API**: `POST /api/v1/auth/login`
- **Response includes**: `user.role` and `user.tenant_id`
- **Next**: Navigate based on role

```
┌─────────────────────────┐
│      Welcome            │
│   SaaS Platform         │
│                         │
│  Intelligent booking    │
│                         │
│  ┌─────────────────┐   │
│  │  Email          │   │
│  └─────────────────┘   │
│  ┌─────────────────┐   │
│  │  Password       │   │
│  └─────────────────┘   │
│  ┌─────────────────┐   │
│  │    Sign In      │   │
│  └─────────────────┘   │
└─────────────────────────┘
```

---

## Customer Screens

### Customer Home - Browse Businesses
```
┌─────────────────────────┐
│  Find a Business         │
├─────────────────────────┤
│  [Search businesses...] │
├─────────────────────────┤
│  Beauty Salon XYZ        │
│  123 Main St            │
│  [→]                    │
├─────────────────────────┤
│  Hair Studio ABC         │
│  456 Oak Ave            │
│  [→]                    │
├─────────────────────────┤
│ [Browse] [Bookings] [Me]│
└─────────────────────────┘
```

**API**: `GET /api/v1/tenants`

---

### Customer - Business Detail & Booking
```
┌─────────────────────────┐
│  Beauty Salon XYZ       │
├─────────────────────────┤
│  123 Main Street        │
│  Open: 9 AM - 6 PM     │
├─────────────────────────┤
│  ┌───────────────────┐  │
│  │ Smart Slots       │  │
│  │ [Get Best Times]  │  │
│  └───────────────────┘  │
├─────────────────────────┤
│  Services:              │
│  • Haircut - $30        │
│  • Coloring - $50       │
├─────────────────────────┤
│  [Book Appointment]     │
└─────────────────────────┘
```

**APIs**:
- `GET /api/v1/tenants/:id`
- `POST /api/v1/recommend-slot`
- `POST /api/v1/bookings`

---

### Customer - My Bookings
```
┌─────────────────────────┐
│  My Bookings            │
├─────────────────────────┤
│  Haircut                │
│  Beauty Salon XYZ       │
│  Jan 20, 2024 at 10:00  │
│  [Confirmed]            │
├─────────────────────────┤
│  Coloring               │
│  Hair Studio ABC        │
│  Jan 25, 2024 at 2:00   │
│  [Pending]              │
└─────────────────────────┘
```

**API**: `GET /api/v1/bookings?customer_id=:id`

---

## Staff Screens

### Staff Home - My Schedule
```
┌─────────────────────────┐
│  My Schedule            │
├─────────────────────────┤
│  Today                  │
├─────────────────────────┤
│  John Doe               │
│  10:00 AM - Haircut     │
│  [✓]                    │
├─────────────────────────┤
│  Jane Smith             │
│  2:00 PM - Coloring     │
│  [✓]                    │
├─────────────────────────┤
│ [Schedule] [Queue] [Me] │
└─────────────────────────┘
```

**API**: `GET /api/v1/bookings?staff_id=:id`

---

### Staff - Queue Management
```
┌─────────────────────────┐
│  Queue Management       │
├─────────────────────────┤
│  ┌───────────────────┐  │
│  │ Now Serving       │  │
│  │ Token #5          │  │
│  │ John Doe          │  │
│  └───────────────────┘  │
├─────────────────────────┤
│  Waiting Queue:          │
│  Token #6 - Jane         │
│  Est. wait: 15 min      │
│  [Next]                 │
├─────────────────────────┤
│  Token #7 - Bob          │
│  Est. wait: 30 min      │
│  [Next]                 │
└─────────────────────────┘
```

**API**: `GET /api/v1/queue?tenant_id=:id`

---

## Tenant Admin Screens

### Admin Home - Dashboard
```
┌─────────────────────────┐
│  Dashboard              │
│  Beauty Salon XYZ       │
├─────────────────────────┤
│  ┌──────┐  ┌──────┐    │
│  │  24  │  │  5   │    │
│  │Today │  │Queue │    │
│  └──────┘  └──────┘    │
├─────────────────────────┤
│  Quick Actions:          │
│  • Tenant Settings       │
│  • Staff Management      │
│  • Working Hours         │
│  • All Bookings          │
├─────────────────────────┤
│ [Dashboard] [Tenant] [More]│
└─────────────────────────┘
```

**API**: `GET /api/v1/tenants/:id`

---

### Admin - All Bookings
```
┌─────────────────────────┐
│  All Bookings    [Filter]│
├─────────────────────────┤
│  John Doe               │
│  Haircut - Jane         │
│  Jan 20, 10:00 AM       │
│  [Confirmed]            │
├─────────────────────────┤
│  Jane Smith             │
│  Coloring - Bob          │
│  Jan 20, 2:00 PM        │
│  [Pending]              │
└─────────────────────────┘
```

**API**: `GET /api/v1/bookings?tenant_id=:id`

---

## Super Admin Screens

### Super Admin - All Tenants
```
┌─────────────────────────┐
│  All Tenants      [+]   │
├─────────────────────────┤
│  Beauty Salon XYZ       │
│  ID: salon-123          │
│  [View] [Edit]          │
├─────────────────────────┤
│  Hair Studio ABC         │
│  ID: salon-456          │
│  [View] [Edit]          │
└─────────────────────────┘
```

**API**: `GET /api/v1/tenants` (all tenants)

---

## Bottom Navigation by Role

### Customer
```
[Browse] [My Bookings] [Profile]
```

### Staff
```
[Schedule] [Queue] [Profile]
```

### Tenant Admin
```
[Dashboard] [Tenant] [More]
```

### Super Admin
```
[Tenants] [Platform] [Settings]
```

---

## Role-Based Access Control

### Implementation in Flutter

```dart
class AppRouter {
  static Route<dynamic> generateRoute(RouteSettings settings) {
    final args = settings.arguments;
    final userRole = AuthService.getCurrentUser()?.role;
    
    switch (settings.name) {
      case '/home':
        // Route based on role
        if (userRole == 'CUSTOMER') {
          return MaterialPageRoute(builder: (_) => CustomerHomeScreen());
        } else if (userRole == 'STAFF') {
          return MaterialPageRoute(builder: (_) => StaffHomeScreen());
        } else if (userRole == 'ADMIN') {
          return MaterialPageRoute(builder: (_) => AdminHomeScreen());
        } else if (userRole == 'SUPER_ADMIN') {
          return MaterialPageRoute(builder: (_) => SuperAdminHomeScreen());
        }
        break;
        
      case '/tenant/settings':
        // Only Admin and Super Admin
        if (userRole == 'ADMIN' || userRole == 'SUPER_ADMIN') {
          return MaterialPageRoute(builder: (_) => TenantSettingsScreen());
        }
        return MaterialPageRoute(builder: (_) => AccessDeniedScreen());
        
      // ... more routes
    }
  }
}
```

---

## Complete Screen List

### Customer (4 screens)
1. ✅ Browse Businesses
2. ✅ Business Detail & Booking
3. ✅ My Bookings
4. ✅ Profile

### Staff (3 screens)
1. ✅ My Schedule
2. ✅ Queue Management
3. ✅ Profile

### Tenant Admin (8 screens)
1. ✅ Dashboard
2. ✅ Tenant Settings
3. ✅ Working Hours
4. ✅ Holidays
5. ✅ Staff Management
6. ⏳ Services/Catalog
7. ⏳ All Bookings
8. ⏳ Payments/Reports

### Super Admin (3 screens)
1. ✅ All Tenants
2. ✅ Tenant Detail/Management
3. ⏳ Platform Settings
