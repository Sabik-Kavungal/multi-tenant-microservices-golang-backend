# CORS Fix for Catalog Service

## Issue
Frontend requests to `/api/v1/tenants` were failing with CORS error:
```
ClientException: Failed to fetch
```

## Root Cause
The catalog-service route in Kong was missing CORS OPTIONS preflight handling in the `access` phase. It only had CORS headers in `header_filter`, which doesn't handle OPTIONS requests properly.

## Fix Applied
Added CORS OPTIONS handling in the `access` phase of catalog-service route (same pattern as tenant-service):

```lua
-- CORS: Handle OPTIONS preflight request immediately (before JWT validation)
if kong.request.get_method() == "OPTIONS" then
  local origin = kong.request.get_header("Origin")
  if origin then
    kong.response.set_header("Access-Control-Allow-Origin", origin)
    kong.response.set_header("Access-Control-Allow-Credentials", "true")
    kong.response.set_header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
    kong.response.set_header("Access-Control-Allow-Headers", "Accept, Content-Type, Authorization, X-Requested-With, X-User-ID, X-Tenant-ID, X-User-Role")
    kong.response.set_header("Access-Control-Max-Age", "86400")
  end
  return kong.response.exit(204)
end
```

## Apply the Fix

1. **Restart Kong Gateway:**
   ```bash
   docker-compose restart kong
   ```

   Or if Docker Desktop is not running:
   ```bash
   # Start Docker Desktop first, then:
   docker-compose restart kong
   ```

2. **Verify CORS is working:**
   ```bash
   curl -H "Origin: http://192.168.1.5:3000" \
        -H "Access-Control-Request-Method: GET" \
        -X OPTIONS \
        http://192.168.1.5:8000/api/v1/tenants
   ```

   Should return 204 with CORS headers.

## Route Configuration Note

**Current Configuration:**
- tenant-service: `/api/v1/tenants` (handles tenant CRUD)
- catalog-service: `/api/v1/tenants` (handles `/api/v1/tenants/:id/catalog/*`)

**Why it works:**
- Kong matches routes in order (tenant-service is defined first)
- `/api/v1/tenants` → matches tenant-service
- `/api/v1/tenants/:id/catalog/categories` → matches catalog-service (longer path)

**If you encounter route conflicts:**
Consider making catalog-service route more specific by using a route matcher or ensuring tenant-service routes are more specific.

## Testing

After restarting Kong, test from frontend:
```dart
// This should now work
final response = await http.get(
  Uri.parse('http://192.168.1.5:8000/api/v1/tenants?page=1&page_size=20'),
  headers: {
    'Authorization': 'Bearer $token',
  },
);
```

## Additional Notes

- CORS is now handled at the gateway level for all services
- OPTIONS preflight requests are handled before JWT validation
- Origin is dynamically echoed back (supports any origin)
- Credentials are allowed for authenticated requests
