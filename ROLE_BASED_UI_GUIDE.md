# Role-Based UI Guide

## Role Hierarchy

```
SUPER ADMIN (Platform Owner)
    ↓
TENANT ADMIN (Business Owner)
    ↓
STAFF (Employee)
    ↓
CUSTOMER (End User)
```

---

## Role Permissions Matrix

| Screen | Customer | Staff | Tenant Admin | Super Admin |
|--------|----------|-------|--------------|-------------|
| Browse Businesses | ✅ | ❌ | ❌ | ✅ |
| Book Appointment | ✅ | ❌ | ❌ | ❌ |
| My Bookings | ✅ (own) | ✅ (assigned) | ✅ (all) | ✅ (all) |
| AI Predictions | ✅ | ✅ | ✅ | ✅ |
| Queue Management | ❌ | ✅ | ✅ | ✅ |
| Tenant Settings | ❌ | ❌ | ✅ | ✅ |
| Working Hours | ❌ | ❌ | ✅ | ✅ |
| Staff Management | ❌ | ❌ | ✅ | ✅ |
| Services/Catalog | ❌ | ❌ | ✅ | ✅ |
| Payments/Reports | ❌ | ❌ | ✅ | ✅ |
| All Tenants View | ❌ | ❌ | ❌ | ✅ |

---

## App Flow by Role

### Customer Flow
```
Login → Home (Browse Businesses) → Select Business → Book Appointment → My Bookings
```

### Staff Flow
```
Login → Home (My Assigned Bookings) → Queue Management → AI Features
```

### Tenant Admin Flow
```
Login → Home (Dashboard) → Tenant Management → Settings → Staff → Services → Bookings → Payments
```

### Super Admin Flow
```
Login → Home (All Tenants) → Select Tenant → View/Manage → Platform Settings
```

---

## Screen 1: Login (All Roles)

**API**: `POST /api/v1/auth/login`

**Response includes role**:
```json
{
  "access_token": "...",
  "user": {
    "id": "uuid",
    "email": "user@example.com",
    "role": "CUSTOMER", // or "STAFF", "ADMIN", "SUPER_ADMIN"
    "tenant_id": "uuid" // null for customers
  }
}
```

**Flutter - Role Detection**:
```dart
void handleLogin(Map<String, dynamic> response) {
  final user = response['user'];
  final role = user['role'];
  
  // Navigate based on role
  switch (role) {
    case 'CUSTOMER':
      Navigator.pushReplacementNamed(context, '/customer/home');
      break;
    case 'STAFF':
      Navigator.pushReplacementNamed(context, '/staff/home');
      break;
    case 'ADMIN':
      Navigator.pushReplacementNamed(context, '/admin/home');
      break;
    case 'SUPER_ADMIN':
      Navigator.pushReplacementNamed(context, '/super-admin/home');
      break;
  }
}
```

---

## Customer Screens

### Customer Home - Browse Businesses

**API**: `GET /api/v1/tenants` (public list or search)

**Flutter UI**:
```dart
Scaffold(
  backgroundColor: backgroundColor,
  appBar: AppBar(
    title: Text('Find a Business'),
    backgroundColor: primaryColor,
  ),
  body: Column(
    children: [
      // Search bar
      Padding(
        padding: EdgeInsets.all(16),
        child: TextField(
          decoration: InputDecoration(
            hintText: 'Search businesses...',
            prefixIcon: Icon(Icons.search),
            border: OutlineInputBorder(),
          ),
        ),
      ),
      // Business list
      Expanded(
        child: FutureBuilder(
          future: fetchBusinesses(), // GET /api/v1/tenants
          builder: (context, snapshot) {
            return ListView.builder(
              itemCount: snapshot.data?.length ?? 0,
              itemBuilder: (context, index) {
                final business = snapshot.data[index];
                return Card(
                  margin: EdgeInsets.symmetric(horizontal: 16, vertical: 8),
                  child: ListTile(
                    leading: CircleAvatar(
                      child: Text(business['name'][0]),
                    ),
                    title: Text(business['name'], style: bodyStyle),
                    subtitle: Text(business['address'] ?? '', style: captionStyle),
                    trailing: Icon(Icons.chevron_right),
                    onTap: () {
                      Navigator.pushNamed(
                        context,
                        '/customer/business-detail',
                        arguments: business,
                      );
                    },
                  ),
                );
              },
            );
          },
        ),
      ),
    ],
  ),
  bottomNavigationBar: BottomNavigationBar(
    items: [
      BottomNavigationBarItem(icon: Icon(Icons.search), label: 'Browse'),
      BottomNavigationBarItem(icon: Icon(Icons.calendar_today), label: 'My Bookings'),
      BottomNavigationBarItem(icon: Icon(Icons.person), label: 'Profile'),
    ],
  ),
)
```

---

### Customer - Business Detail & Booking

**APIs**:
- `GET /api/v1/tenants/:id` - Business details
- `GET /api/v1/tenants/:id/hours` - Working hours
- `POST /api/v1/recommend-slot` - AI slot recommendations
- `POST /api/v1/bookings` - Create booking

**Flutter UI**:
```dart
Scaffold(
  backgroundColor: backgroundColor,
  appBar: AppBar(
    title: Text(business.name),
    backgroundColor: primaryColor,
  ),
  body: SingleChildScrollView(
    padding: EdgeInsets.all(24),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        // Business info
        Text(business.name, style: titleStyle),
        SizedBox(height: 8),
        Text(business.address ?? '', style: captionStyle),
        SizedBox(height: 24),
        
        // AI Recommendations
        Card(
          child: Padding(
            padding: EdgeInsets.all(16),
            child: Column(
              children: [
                Text('Smart Slot Recommendations', style: bodyStyle.copyWith(fontWeight: FontWeight.w500)),
                SizedBox(height: 16),
                ElevatedButton(
                  onPressed: () async {
                    // POST /api/v1/recommend-slot
                    final slots = await getRecommendedSlots(business.id);
                    showSlotsDialog(slots);
                  },
                  style: ElevatedButton.styleFrom(backgroundColor: primaryColor),
                  child: Text('Get Best Times'),
                ),
              ],
            ),
          ),
        ),
        SizedBox(height: 24),
        
        // Services list
        Text('Services', style: titleStyle.copyWith(fontSize: 18)),
        SizedBox(height: 16),
        // Show services (from catalog-service when implemented)
        
        // Book Appointment button
        SizedBox(height: 24),
        SizedBox(
          width: double.infinity,
          child: ElevatedButton(
            onPressed: () {
              Navigator.pushNamed(context, '/customer/book', arguments: business);
            },
            style: ElevatedButton.styleFrom(
              backgroundColor: primaryColor,
              padding: EdgeInsets.symmetric(vertical: 14),
            ),
            child: Text('Book Appointment'),
          ),
        ),
      ],
    ),
  ),
)
```

---

### Customer - My Bookings

**API**: `GET /api/v1/bookings?customer_id=:id` (when implemented)

**Flutter UI**:
```dart
Scaffold(
  backgroundColor: backgroundColor,
  appBar: AppBar(
    title: Text('My Bookings'),
    backgroundColor: primaryColor,
  ),
  body: FutureBuilder(
    future: fetchMyBookings(), // GET /api/v1/bookings?customer_id=:id
    builder: (context, snapshot) {
      if (!snapshot.hasData) return CircularProgressIndicator();
      
      return ListView.builder(
        padding: EdgeInsets.all(24),
        itemCount: snapshot.data.length,
        itemBuilder: (context, index) {
          final booking = snapshot.data[index];
          return Card(
            child: ListTile(
              leading: Icon(Icons.calendar_today, color: primaryColor),
              title: Text(booking.serviceName, style: bodyStyle),
              subtitle: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(booking.businessName, style: captionStyle),
                  Text('${booking.date} at ${booking.time}', style: captionStyle),
                ],
              ),
              trailing: booking.status == 'confirmed'
                  ? Chip(label: Text('Confirmed', style: TextStyle(fontSize: 12)))
                  : null,
            ),
          );
        },
      );
    },
  ),
)
```

---

## Staff Screens

### Staff Home - Assigned Bookings

**API**: `GET /api/v1/bookings?staff_id=:id` (when implemented)

**Flutter UI**:
```dart
Scaffold(
  backgroundColor: backgroundColor,
  appBar: AppBar(
    title: Text('My Schedule'),
    backgroundColor: primaryColor,
  ),
  body: Column(
    children: [
      // Today's bookings
      Padding(
        padding: EdgeInsets.all(16),
        child: Text('Today', style: titleStyle),
      ),
      Expanded(
        child: FutureBuilder(
          future: fetchMyAssignedBookings(), // GET /api/v1/bookings?staff_id=:id
          builder: (context, snapshot) {
            return ListView.builder(
              padding: EdgeInsets.symmetric(horizontal: 16),
              itemCount: snapshot.data?.length ?? 0,
              itemBuilder: (context, index) {
                final booking = snapshot.data[index];
                return Card(
                  child: ListTile(
                    leading: CircleAvatar(
                      child: Text(booking.customerName[0]),
                    ),
                    title: Text(booking.customerName, style: bodyStyle),
                    subtitle: Text('${booking.time} - ${booking.serviceName}', style: captionStyle),
                    trailing: Icon(Icons.check_circle, color: Colors.green),
                  ),
                );
              },
            );
          },
        ),
      ),
    ],
  ),
  bottomNavigationBar: BottomNavigationBar(
    items: [
      BottomNavigationBarItem(icon: Icon(Icons.calendar_today), label: 'Schedule'),
      BottomNavigationBarItem(icon: Icon(Icons.queue), label: 'Queue'),
      BottomNavigationBarItem(icon: Icon(Icons.person), label: 'Profile'),
    ],
  ),
)
```

---

### Staff - Queue Management

**API**: `GET /api/v1/queue?tenant_id=:id` (when implemented)

**Flutter UI**:
```dart
Scaffold(
  backgroundColor: backgroundColor,
  appBar: AppBar(
    title: Text('Queue Management'),
    backgroundColor: primaryColor,
  ),
  body: Column(
    children: [
      // Current serving
      Card(
        margin: EdgeInsets.all(16),
        color: primaryColor.withOpacity(0.1),
        child: Padding(
          padding: EdgeInsets.all(16),
          child: Column(
            children: [
              Text('Now Serving', style: captionStyle),
              SizedBox(height: 8),
              Text('Token #5', style: titleStyle.copyWith(fontSize: 24)),
              Text('John Doe', style: bodyStyle),
            ],
          ),
        ),
      ),
      // Queue list
      Padding(
        padding: EdgeInsets.symmetric(horizontal: 16),
        child: Text('Waiting Queue', style: titleStyle),
      ),
      Expanded(
        child: FutureBuilder(
          future: fetchQueue(), // GET /api/v1/queue?tenant_id=:id
          builder: (context, snapshot) {
            return ListView.builder(
              padding: EdgeInsets.all(16),
              itemCount: snapshot.data?.length ?? 0,
              itemBuilder: (context, index) {
                final item = snapshot.data[index];
                return Card(
                  child: ListTile(
                    leading: CircleAvatar(
                      child: Text('${item.tokenNumber}'),
                    ),
                    title: Text(item.customerName, style: bodyStyle),
                    subtitle: Text('Estimated wait: ${item.waitTime} min', style: captionStyle),
                    trailing: ElevatedButton(
                      onPressed: () {
                        // Call next customer
                      },
                      child: Text('Next'),
                    ),
                  ),
                );
              },
            );
          },
        ),
      ),
    ],
  ),
)
```

---

## Tenant Admin Screens

### Admin Home - Dashboard

**API**: `GET /api/v1/tenants/:id` + stats

**Flutter UI**:
```dart
Scaffold(
  backgroundColor: backgroundColor,
  appBar: AppBar(
    title: Text('Dashboard'),
    backgroundColor: primaryColor,
  ),
  body: SingleChildScrollView(
    padding: EdgeInsets.all(24),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(tenant.name, style: titleStyle),
        SizedBox(height: 8),
        Text('Business Overview', style: captionStyle),
        SizedBox(height: 24),
        
        // Stats cards
        Row(
          children: [
            Expanded(
              child: Card(
                child: Padding(
                  padding: EdgeInsets.all(16),
                  child: Column(
                    children: [
                      Text('24', style: titleStyle.copyWith(fontSize: 32)),
                      Text('Today\'s Bookings', style: captionStyle),
                    ],
                  ),
                ),
              ),
            ),
            SizedBox(width: 16),
            Expanded(
              child: Card(
                child: Padding(
                  padding: EdgeInsets.all(16),
                  child: Column(
                    children: [
                      Text('5', style: titleStyle.copyWith(fontSize: 32)),
                      Text('In Queue', style: captionStyle),
                    ],
                  ),
                ),
              ),
            ),
          ],
        ),
        SizedBox(height: 24),
        
        // Quick actions
        Text('Quick Actions', style: titleStyle.copyWith(fontSize: 18)),
        SizedBox(height: 16),
        _buildMenuCard('Tenant Settings', Icons.settings, () {
          Navigator.pushNamed(context, '/admin/tenant/settings');
        }),
        SizedBox(height: 16),
        _buildMenuCard('Staff Management', Icons.people, () {
          Navigator.pushNamed(context, '/admin/tenant/staff');
        }),
        SizedBox(height: 16),
        _buildMenuCard('Working Hours', Icons.access_time, () {
          Navigator.pushNamed(context, '/admin/tenant/hours');
        }),
        SizedBox(height: 16),
        _buildMenuCard('All Bookings', Icons.calendar_today, () {
          Navigator.pushNamed(context, '/admin/bookings');
        }),
      ],
    ),
  ),
  bottomNavigationBar: BottomNavigationBar(
    items: [
      BottomNavigationBarItem(icon: Icon(Icons.dashboard), label: 'Dashboard'),
      BottomNavigationBarItem(icon: Icon(Icons.business), label: 'Tenant'),
      BottomNavigationBarItem(icon: Icon(Icons.more), label: 'More'),
    ],
  ),
)
```

---

### Admin - All Bookings

**API**: `GET /api/v1/bookings?tenant_id=:id` (when implemented)

**Flutter UI**:
```dart
Scaffold(
  backgroundColor: backgroundColor,
  appBar: AppBar(
    title: Text('All Bookings'),
    backgroundColor: primaryColor,
    actions: [
      IconButton(
        icon: Icon(Icons.filter_list),
        onPressed: () {
          // Show filter dialog
        },
      ),
    ],
  ),
  body: FutureBuilder(
    future: fetchAllBookings(), // GET /api/v1/bookings?tenant_id=:id
    builder: (context, snapshot) {
      return ListView.builder(
        padding: EdgeInsets.all(24),
        itemCount: snapshot.data?.length ?? 0,
        itemBuilder: (context, index) {
          final booking = snapshot.data[index];
          return Card(
            child: ListTile(
              leading: CircleAvatar(
                child: Text(booking.customerName[0]),
              ),
              title: Text(booking.customerName, style: bodyStyle),
              subtitle: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text('${booking.serviceName} - ${booking.staffName}', style: captionStyle),
                  Text('${booking.date} at ${booking.time}', style: captionStyle),
                ],
              ),
              trailing: Chip(
                label: Text(booking.status, style: TextStyle(fontSize: 12)),
                backgroundColor: _getStatusColor(booking.status),
              ),
            ),
          );
        },
      );
    },
  ),
)
```

---

## Super Admin Screens

### Super Admin - All Tenants

**API**: `GET /api/v1/tenants` (all tenants, no filtering)

**Flutter UI**:
```dart
Scaffold(
  backgroundColor: backgroundColor,
  appBar: AppBar(
    title: Text('All Tenants'),
    backgroundColor: primaryColor,
    actions: [
      IconButton(
        icon: Icon(Icons.add),
        onPressed: () {
          // Create new tenant
        },
      ),
    ],
  ),
  body: FutureBuilder(
    future: fetchAllTenants(), // GET /api/v1/tenants (super admin access)
    builder: (context, snapshot) {
      return ListView.builder(
        padding: EdgeInsets.all(24),
        itemCount: snapshot.data?.length ?? 0,
        itemBuilder: (context, index) {
          final tenant = snapshot.data[index];
          return Card(
            child: ListTile(
              leading: CircleAvatar(
                child: Text(tenant.name[0]),
              ),
              title: Text(tenant.name, style: bodyStyle),
              subtitle: Text('ID: ${tenant.id}', style: captionStyle),
              trailing: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  IconButton(
                    icon: Icon(Icons.visibility),
                    onPressed: () {
                      Navigator.pushNamed(context, '/super-admin/tenant-detail', arguments: tenant);
                    },
                  ),
                  IconButton(
                    icon: Icon(Icons.edit),
                    onPressed: () {
                      // Edit tenant
                    },
                  ),
                ],
              ),
            ),
          );
        },
      );
    },
  ),
)
```

---

## Role-Based Navigation Helper

```dart
class NavigationHelper {
  static void navigateBasedOnRole(BuildContext context, String role, String? tenantId) {
    switch (role) {
      case 'CUSTOMER':
        Navigator.pushReplacementNamed(context, '/customer/home');
        break;
      case 'STAFF':
        Navigator.pushReplacementNamed(context, '/staff/home');
        break;
      case 'ADMIN':
        Navigator.pushReplacementNamed(
          context,
          '/admin/home',
          arguments: {'tenant_id': tenantId},
        );
        break;
      case 'SUPER_ADMIN':
        Navigator.pushReplacementNamed(context, '/super-admin/home');
        break;
    }
  }
  
  static List<BottomNavigationBarItem> getBottomNavItems(String role) {
    switch (role) {
      case 'CUSTOMER':
        return [
          BottomNavigationBarItem(icon: Icon(Icons.search), label: 'Browse'),
          BottomNavigationBarItem(icon: Icon(Icons.calendar_today), label: 'Bookings'),
          BottomNavigationBarItem(icon: Icon(Icons.person), label: 'Profile'),
        ];
      case 'STAFF':
        return [
          BottomNavigationBarItem(icon: Icon(Icons.calendar_today), label: 'Schedule'),
          BottomNavigationBarItem(icon: Icon(Icons.queue), label: 'Queue'),
          BottomNavigationBarItem(icon: Icon(Icons.person), label: 'Profile'),
        ];
      case 'ADMIN':
        return [
          BottomNavigationBarItem(icon: Icon(Icons.dashboard), label: 'Dashboard'),
          BottomNavigationBarItem(icon: Icon(Icons.business), label: 'Tenant'),
          BottomNavigationBarItem(icon: Icon(Icons.more), label: 'More'),
        ];
      default:
        return [];
    }
  }
}
```

---

## Role Check Middleware (Flutter)

```dart
class RoleGuard extends StatelessWidget {
  final String requiredRole;
  final Widget child;
  
  RoleGuard({required this.requiredRole, required this.child});
  
  @override
  Widget build(BuildContext context) {
    final userRole = Provider.of<UserProvider>(context).user?.role;
    
    if (userRole == requiredRole || userRole == 'SUPER_ADMIN') {
      return child;
    }
    
    return Scaffold(
      body: Center(
        child: Text('Access Denied', style: titleStyle),
      ),
    );
  }
}

// Usage
RoleGuard(
  requiredRole: 'ADMIN',
  child: TenantSettingsScreen(),
)
```

---

## Complete Screen List by Role

### Customer (4 screens)
1. Browse Businesses
2. Business Detail & Booking
3. My Bookings
4. Profile

### Staff (3 screens)
1. My Schedule (Assigned Bookings)
2. Queue Management
3. Profile

### Tenant Admin (8 screens)
1. Dashboard
2. Tenant Settings
3. Working Hours
4. Holidays
5. Staff Management
6. Services/Catalog
7. All Bookings
8. Payments/Reports

### Super Admin (3 screens)
1. All Tenants List
2. Tenant Detail/Management
3. Platform Settings

---

## API Endpoints by Role

### Customer APIs
- `GET /api/v1/tenants` - Browse businesses
- `GET /api/v1/tenants/:id` - Business details
- `POST /api/v1/recommend-slot` - AI recommendations
- `POST /api/v1/bookings` - Create booking
- `GET /api/v1/bookings?customer_id=:id` - My bookings

### Staff APIs
- `GET /api/v1/bookings?staff_id=:id` - Assigned bookings
- `GET /api/v1/queue?tenant_id=:id` - Queue management
- `POST /api/v1/queue/next` - Call next customer

### Tenant Admin APIs
- `GET /api/v1/tenants/:id` - Tenant details
- `PUT /api/v1/tenants/:id/settings` - Update settings
- `GET/PUT /api/v1/tenants/:id/hours` - Working hours
- `GET/POST/DELETE /api/v1/tenants/:id/holidays` - Holidays
- `GET/POST/PUT/DELETE /api/v1/tenants/:id/staff` - Staff
- `GET /api/v1/bookings?tenant_id=:id` - All bookings

### Super Admin APIs
- `GET /api/v1/tenants` - All tenants (no filter)
- `POST /api/v1/tenants` - Create tenant
- `PUT /api/v1/tenants/:id` - Update any tenant
- `DELETE /api/v1/tenants/:id` - Delete tenant
