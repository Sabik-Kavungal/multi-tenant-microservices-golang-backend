# Complete UI Guide - Backend API to Flutter Screens

## Role-Based Access

This guide implements **4 user roles**:
- **CUSTOMER** - Books appointments, views own bookings
- **STAFF** - Sees assigned bookings, manages queue
- **ADMIN** (Tenant Admin) - Manages their business/tenant
- **SUPER_ADMIN** - Manages all tenants (platform owner)

**See `ROLE_BASED_UI_GUIDE.md` for complete role-based screens.**

---

## Theme (Use Everywhere)

```dart
// Colors
const primaryColor = Color(0xFF1a237e);      // Deep Blue
const textPrimary = Color(0xFF212121);      // Charcoal
const textSecondary = Color(0xFF616161);    // Warm Gray
const textMuted = Color(0xFF9e9e9e);        // Muted
const backgroundColor = Color(0xFFfafafa);  // Off-white
const surfaceColor = Color(0xFFFFFFFF);     // White
const borderColor = Color(0xFFe0e0e0);      // Light Gray

// Typography
const titleStyle = TextStyle(
  fontSize: 22,
  fontWeight: FontWeight.w500,
  color: textPrimary,
);

const bodyStyle = TextStyle(
  fontSize: 14,
  fontWeight: FontWeight.w400,
  color: textPrimary,
);

const captionStyle = TextStyle(
  fontSize: 12,
  fontStyle: FontStyle.italic,
  color: textMuted,
);
```

---

## Screen 1: Login Screen

**API**: `POST /api/v1/auth/login`

**Request**:
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

**Response**:
```json
{
  "access_token": "eyJhbGci...",
  "refresh_token": "uuid",
  "token_type": "Bearer",
  "expires_in": 86400
}
```

**Flutter UI**:
```dart
Scaffold(
  backgroundColor: backgroundColor,
  body: Center(
    child: Container(
      padding: EdgeInsets.all(40),
      margin: EdgeInsets.all(24),
      decoration: BoxDecoration(
        color: surfaceColor,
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
          Text('Welcome', style: titleStyle.copyWith(fontSize: 28)),
          SizedBox(height: 8),
          Text('SaaS Platform', style: bodyStyle.copyWith(fontSize: 20)),
          SizedBox(height: 24),
          Text('Intelligent appointment booking', style: captionStyle),
          SizedBox(height: 32),
          TextField(
            decoration: InputDecoration(
              labelText: 'Email',
              border: OutlineInputBorder(
                borderRadius: BorderRadius.circular(4),
              ),
            ),
          ),
          SizedBox(height: 16),
          TextField(
            obscureText: true,
            decoration: InputDecoration(
              labelText: 'Password',
              border: OutlineInputBorder(
                borderRadius: BorderRadius.circular(4),
              ),
            ),
          ),
          SizedBox(height: 24),
          SizedBox(
            width: double.infinity,
            child: ElevatedButton(
              onPressed: () async {
                // Call POST /api/v1/auth/login
                // Save token
                // Navigate to Home
              },
              style: ElevatedButton.styleFrom(
                backgroundColor: primaryColor,
                padding: EdgeInsets.symmetric(vertical: 14),
              ),
              child: Text('Sign In'),
            ),
          ),
        ],
      ),
    ),
  ),
)
```

---

## Screen 2: Home Dashboard

**API**: `GET /api/v1/auth/me`

**Response**:
```json
{
  "id": "uuid",
  "email": "user@example.com",
  "first_name": "John",
  "last_name": "Doe",
  "role": "ADMIN"
}
```

**Flutter UI**:
```dart
Scaffold(
  backgroundColor: backgroundColor,
  appBar: AppBar(
    title: Text('Dashboard'),
    backgroundColor: primaryColor,
  ),
  body: Padding(
    padding: EdgeInsets.all(24),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text('Welcome, ${user.firstName}', style: titleStyle),
        SizedBox(height: 8),
        Text(user.role, style: captionStyle),
        SizedBox(height: 32),
        Expanded(
          child: GridView.count(
            crossAxisCount: 2,
            crossAxisSpacing: 16,
            mainAxisSpacing: 16,
            children: [
              _buildFeatureCard('Tenant', Icons.business, () {
                Navigator.pushNamed(context, '/tenant');
              }),
              _buildFeatureCard('Bookings', Icons.calendar_today, () {
                Navigator.pushNamed(context, '/bookings');
              }),
              _buildFeatureCard('Services', Icons.list, () {
                Navigator.pushNamed(context, '/services');
              }),
              _buildFeatureCard('Queue', Icons.queue, () {
                Navigator.pushNamed(context, '/queue');
              }),
              _buildFeatureCard('Payments', Icons.payment, () {
                Navigator.pushNamed(context, '/payments');
              }),
              _buildFeatureCard('AI Features', Icons.psychology, () {
                Navigator.pushNamed(context, '/ai');
              }),
            ],
          ),
        ),
      ],
    ),
  ),
  bottomNavigationBar: BottomNavigationBar(
    items: [
      BottomNavigationBarItem(icon: Icon(Icons.home), label: 'Home'),
      BottomNavigationBarItem(icon: Icon(Icons.business), label: 'Tenant'),
      BottomNavigationBarItem(icon: Icon(Icons.more), label: 'More'),
    ],
  ),
)

Widget _buildFeatureCard(String title, IconData icon, VoidCallback onTap) {
  return Card(
    elevation: 2,
    shape: RoundedRectangleBorder(
      borderRadius: BorderRadius.circular(8),
    ),
    child: InkWell(
      onTap: onTap,
      child: Padding(
        padding: EdgeInsets.all(20),
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            Icon(icon, size: 32, color: primaryColor),
            SizedBox(height: 8),
            Text(title, style: bodyStyle),
          ],
        ),
      ),
    ),
  );
}
```

---

## Screen 3: Tenant Dashboard

**API**: `GET /api/v1/tenants/:id`

**Response**:
```json
{
  "id": "uuid",
  "name": "My Organization",
  "timezone": "UTC",
  "created_at": "2024-01-01T00:00:00Z"
}
```

**Flutter UI**:
```dart
Scaffold(
  backgroundColor: backgroundColor,
  appBar: AppBar(
    title: Text('Tenant Management'),
    backgroundColor: primaryColor,
  ),
  body: Padding(
    padding: EdgeInsets.all(24),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(tenant.name, style: titleStyle),
        SizedBox(height: 8),
        Text('Manage your organization', style: captionStyle),
        SizedBox(height: 24),
        _buildMenuCard('Settings', Icons.settings, () {
          Navigator.pushNamed(context, '/tenant/settings');
        }),
        SizedBox(height: 16),
        _buildMenuCard('Working Hours', Icons.access_time, () {
          Navigator.pushNamed(context, '/tenant/hours');
        }),
        SizedBox(height: 16),
        _buildMenuCard('Holidays', Icons.calendar_month, () {
          Navigator.pushNamed(context, '/tenant/holidays');
        }),
        SizedBox(height: 16),
        _buildMenuCard('Staff', Icons.people, () {
          Navigator.pushNamed(context, '/tenant/staff');
        }),
      ],
    ),
  ),
)

Widget _buildMenuCard(String title, IconData icon, VoidCallback onTap) {
  return Card(
    elevation: 2,
    child: ListTile(
      leading: Icon(icon, color: primaryColor),
      title: Text(title, style: bodyStyle),
      trailing: Icon(Icons.chevron_right),
      onTap: onTap,
    ),
  );
}
```

---

## Screen 4: Tenant Settings

**APIs**:
- Load: `GET /api/v1/tenants/:id/settings`
- Save: `PUT /api/v1/tenants/:id/settings` (Admin only)

**Flutter UI**:
```dart
Scaffold(
  backgroundColor: backgroundColor,
  appBar: AppBar(
    title: Text('Settings'),
    backgroundColor: primaryColor,
    actions: [
      if (isAdmin)
        TextButton(
          onPressed: () async {
            // Call PUT /api/v1/tenants/:id/settings
            // Show success message
          },
          child: Text('Save', style: TextStyle(color: Colors.white)),
        ),
    ],
  ),
  body: ListView(
    padding: EdgeInsets.all(24),
    children: [
      Text('General', style: titleStyle.copyWith(fontSize: 18)),
      SizedBox(height: 16),
      TextField(
        controller: businessNameController,
        enabled: isAdmin,
        decoration: InputDecoration(
          labelText: 'Business Name',
          border: OutlineInputBorder(),
        ),
      ),
      SizedBox(height: 16),
      DropdownButtonFormField(
        value: timezone,
        enabled: isAdmin,
        decoration: InputDecoration(
          labelText: 'Timezone',
          border: OutlineInputBorder(),
        ),
        items: timezones.map((tz) {
          return DropdownMenuItem(value: tz, child: Text(tz));
        }).toList(),
        onChanged: (value) => timezone = value,
      ),
      if (!isAdmin) ...[
        SizedBox(height: 16),
        Text('Admin permission required', style: captionStyle),
      ],
    ],
  ),
)
```

---

## Screen 5: Working Hours

**APIs**:
- Load: `GET /api/v1/tenants/:id/hours`
- Save: `PUT /api/v1/tenants/:id/hours`

**Flutter UI**:
```dart
Scaffold(
  backgroundColor: backgroundColor,
  appBar: AppBar(
    title: Text('Working Hours'),
    backgroundColor: primaryColor,
    actions: [
      TextButton(
        onPressed: () async {
          // Call PUT /api/v1/tenants/:id/hours
        },
        child: Text('Save', style: TextStyle(color: Colors.white)),
      ),
    ],
  ),
  body: ListView(
    padding: EdgeInsets.all(24),
    children: [
      for (var day in ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'])
        Card(
          child: Padding(
            padding: EdgeInsets.all(16),
            child: Column(
              children: [
                Row(
                  mainAxisAlignment: MainAxisAlignment.spaceBetween,
                  children: [
                    Text(day, style: bodyStyle.copyWith(fontWeight: FontWeight.w500)),
                    Switch(
                      value: hours[day].isOpen,
                      onChanged: (value) {
                        setState(() {
                          hours[day].isOpen = value;
                        });
                      },
                    ),
                  ],
                ),
                if (hours[day].isOpen) ...[
                  SizedBox(height: 16),
                  Row(
                    children: [
                      Expanded(
                        child: TextField(
                          controller: hours[day].startTimeController,
                          decoration: InputDecoration(
                            labelText: 'Start',
                            border: OutlineInputBorder(),
                          ),
                        ),
                      ),
                      SizedBox(width: 16),
                      Text('─', style: bodyStyle),
                      SizedBox(width: 16),
                      Expanded(
                        child: TextField(
                          controller: hours[day].endTimeController,
                          decoration: InputDecoration(
                            labelText: 'End',
                            border: OutlineInputBorder(),
                          ),
                        ),
                      ),
                    ],
                  ),
                ],
              ],
            ),
          ),
        ),
    ],
  ),
)
```

---

## Screen 6: Holidays

**APIs**:
- List: `GET /api/v1/tenants/:id/holidays`
- Add: `POST /api/v1/tenants/:id/holidays`
- Delete: `DELETE /api/v1/tenants/:id/holidays/:holiday_id`

**Flutter UI**:
```dart
Scaffold(
  backgroundColor: backgroundColor,
  appBar: AppBar(
    title: Text('Holidays'),
    backgroundColor: primaryColor,
    actions: [
      IconButton(
        icon: Icon(Icons.add),
        onPressed: () {
          // Show dialog to add holiday
        },
      ),
    ],
  ),
  body: FutureBuilder(
    future: fetchHolidays(), // GET /api/v1/tenants/:id/holidays
    builder: (context, snapshot) {
      if (!snapshot.hasData) return CircularProgressIndicator();
      
      return ListView.builder(
        padding: EdgeInsets.all(24),
        itemCount: snapshot.data.length,
        itemBuilder: (context, index) {
          final holiday = snapshot.data[index];
          return Card(
            child: ListTile(
              title: Text(holiday.name, style: bodyStyle),
              subtitle: Text(holiday.date, style: captionStyle),
              trailing: IconButton(
                icon: Icon(Icons.delete, color: Colors.red),
                onPressed: () {
                  // Confirm and call DELETE /api/v1/tenants/:id/holidays/:id
                },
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

## Screen 7: Staff Management

**APIs**:
- List: `GET /api/v1/tenants/:id/staff`
- Add: `POST /api/v1/tenants/:id/staff`
- Update: `PUT /api/v1/tenants/:id/staff/:staff_id` (Admin)
- Delete: `DELETE /api/v1/tenants/:id/staff/:staff_id` (Admin)

**Flutter UI**:
```dart
Scaffold(
  backgroundColor: backgroundColor,
  appBar: AppBar(
    title: Text('Staff'),
    backgroundColor: primaryColor,
    actions: [
      IconButton(
        icon: Icon(Icons.add),
        onPressed: () {
          Navigator.pushNamed(context, '/tenant/staff/add');
        },
      ),
    ],
  ),
  body: FutureBuilder(
    future: fetchStaff(), // GET /api/v1/tenants/:id/staff
    builder: (context, snapshot) {
      if (!snapshot.hasData) return CircularProgressIndicator();
      
      return ListView.builder(
        padding: EdgeInsets.all(24),
        itemCount: snapshot.data.length,
        itemBuilder: (context, index) {
          final staff = snapshot.data[index];
          return Card(
            child: ListTile(
              leading: CircleAvatar(
                child: Text(staff.name[0]),
              ),
              title: Text(staff.name, style: bodyStyle),
              subtitle: Text(staff.role, style: captionStyle),
              trailing: isAdmin
                  ? Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        IconButton(
                          icon: Icon(Icons.edit),
                          onPressed: () {
                            Navigator.pushNamed(context, '/tenant/staff/edit', arguments: staff);
                          },
                        ),
                        IconButton(
                          icon: Icon(Icons.delete, color: Colors.red),
                          onPressed: () {
                            // Confirm and call DELETE /api/v1/tenants/:id/staff/:id
                          },
                        ),
                      ],
                    )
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

## Screen 8: AI Features

**APIs**:
- `POST /api/v1/predict-wait-time`
- `POST /api/v1/recommend-slot`

**Flutter UI**:
```dart
Scaffold(
  backgroundColor: backgroundColor,
  appBar: AppBar(
    title: Text('AI Features'),
    backgroundColor: primaryColor,
  ),
  body: Padding(
    padding: EdgeInsets.all(24),
    child: Column(
      children: [
        Card(
          child: Padding(
            padding: EdgeInsets.all(24),
            child: Column(
              children: [
                Icon(Icons.schedule, size: 48, color: primaryColor),
                SizedBox(height: 16),
                Text('Wait Time Prediction', style: titleStyle),
                SizedBox(height: 8),
                Text('Get accurate wait time estimates', style: captionStyle),
                SizedBox(height: 24),
                ElevatedButton(
                  onPressed: () async {
                    // Call POST /api/v1/predict-wait-time
                    // Show result
                  },
                  style: ElevatedButton.styleFrom(
                    backgroundColor: primaryColor,
                  ),
                  child: Text('Predict Wait Time'),
                ),
              ],
            ),
          ),
        ),
        SizedBox(height: 24),
        Card(
          child: Padding(
            padding: EdgeInsets.all(24),
            child: Column(
              children: [
                Icon(Icons.event_available, size: 48, color: primaryColor),
                SizedBox(height: 16),
                Text('Smart Slot Recommendations', style: titleStyle),
                SizedBox(height: 8),
                Text('Get optimal booking times', style: captionStyle),
                SizedBox(height: 24),
                ElevatedButton(
                  onPressed: () async {
                    // Call POST /api/v1/recommend-slot
                    // Show recommendations
                  },
                  style: ElevatedButton.styleFrom(
                    backgroundColor: primaryColor,
                  ),
                  child: Text('Get Recommendations'),
                ),
              ],
            ),
          ),
        ),
      ],
    ),
  ),
)
```

---

## API Service Helper (Flutter)

```dart
class ApiService {
  static const String baseUrl = 'http://192.168.1.5:8000/api/v1';
  static String? token;

  static Future<Map<String, dynamic>> login(String email, String password) async {
    final response = await http.post(
      Uri.parse('$baseUrl/auth/login'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({
        'email': email,
        'password': password,
      }),
    );
    final data = jsonDecode(response.body);
    token = data['access_token'];
    return data;
  }

  static Future<Map<String, dynamic>> getTenant(String tenantId) async {
    final response = await http.get(
      Uri.parse('$baseUrl/tenants/$tenantId'),
      headers: {
        'Authorization': 'Bearer $token',
      },
    );
    return jsonDecode(response.body);
  }

  // Add more methods for each API endpoint
}
```

---

## Complete Screen List by Role

### Customer Screens
1. ✅ **Browse Businesses** - `GET /api/v1/tenants`
2. ✅ **Business Detail** - `GET /api/v1/tenants/:id`
3. ✅ **Book Appointment** - `POST /api/v1/bookings`, `POST /api/v1/recommend-slot`
4. ✅ **My Bookings** - `GET /api/v1/bookings?customer_id=:id`

### Staff Screens
1. ✅ **My Schedule** - `GET /api/v1/bookings?staff_id=:id`
2. ✅ **Queue Management** - `GET /api/v1/queue?tenant_id=:id`
3. ✅ **AI Features** - `POST /api/v1/predict-wait-time`

### Tenant Admin Screens
1. ✅ **Dashboard** - `GET /api/v1/tenants/:id`
2. ✅ **Tenant Settings** - `GET/PUT /api/v1/tenants/:id/settings`
3. ✅ **Working Hours** - `GET/PUT /api/v1/tenants/:id/hours`
4. ✅ **Holidays** - `GET/POST/DELETE /api/v1/tenants/:id/holidays`
5. ✅ **Staff Management** - `GET/POST/PUT/DELETE /api/v1/tenants/:id/staff`
6. ⏳ **All Bookings** - `GET /api/v1/bookings?tenant_id=:id` (to be implemented)
7. ⏳ **Services/Catalog** - (to be implemented)
8. ⏳ **Payments/Reports** - (to be implemented)

### Super Admin Screens
1. ✅ **All Tenants** - `GET /api/v1/tenants` (all, no filter)
2. ✅ **Tenant Management** - `POST/PUT/DELETE /api/v1/tenants/:id`
3. ⏳ **Platform Settings** - (to be implemented)

### Common Screens
1. ✅ **Login** - `POST /api/v1/auth/login`
2. ✅ **Register** - `POST /api/v1/auth/register`
3. ✅ **Profile** - `GET /api/v1/auth/me`
4. ✅ **Change Password** - `POST /api/v1/auth/change-password`
