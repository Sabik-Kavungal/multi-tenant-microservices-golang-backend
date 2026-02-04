# CORS Architecture Decision: API Gateway vs Microservices

## 🎯 Recommendation: **Use API Gateway (Kong) for Production**

### Why API Gateway (Kong)?

✅ **Centralized Management**: Single point of CORS configuration  
✅ **Better Performance**: Handled at gateway level, not in each service  
✅ **Easier Updates**: Change CORS policy once, applies to all services  
✅ **Follows Best Practices**: Cross-cutting concerns belong at gateway  
✅ **Consistent Behavior**: All services have same CORS policy  

### Why NOT in Microservices?

❌ **Code Duplication**: Same CORS logic in every service  
❌ **Maintenance Overhead**: Update multiple services for CORS changes  
❌ **Performance Impact**: Each service processes CORS headers  
❌ **Inconsistency Risk**: Different services might have different configs  

---

## 📋 Implementation Strategy

### Production Setup

1. **Kong API Gateway**: Handle CORS at gateway level
   - Configure CORS plugin for each service route
   - Use specific allowed origins (not wildcard)
   - Enable credentials for authenticated requests

2. **Microservices**: Remove CORS middleware (optional)
   - Services accessed ONLY via gateway → Remove CORS
   - Services accessed directly → Keep CORS (for development/debugging)

### Development Setup

1. **Keep CORS in Microservices**: For direct access during development
2. **Kong CORS**: Also configured for gateway access
3. **Both work**: Allows flexibility during development

---

## 🔧 Current Configuration

### Kong CORS (API Gateway)
- **Location**: `kong/kong.yml`
- **Status**: ✅ Configured for all services
- **Current**: Using `origins: ["*"]` with `credentials: true`
- **Note**: Kong echoes back request origin, but browsers may still reject wildcard with credentials
- **Production Fix**: Replace `origins: ["*"]` with specific domain list

### Microservice CORS
- **Location**: `{service}/internal/middleware/cors.go`
- **Status**: ✅ Fixed (handles credentials correctly)
- **Use Case**: 
  - Direct service access (bypassing gateway)
  - Development/debugging
  - Fallback if gateway CORS fails

---

## 🚀 Production Configuration

### Option 1: Specific Origins (Recommended)

```yaml
plugins:
  - name: cors
    config:
      origins:
        - https://yourdomain.com
        - https://www.yourdomain.com
        - https://app.yourdomain.com
      credentials: true
```

### Option 2: Development Origins (For Testing)

```yaml
plugins:
  - name: cors
    config:
      origins:
        - http://localhost:*
        - http://127.0.0.1:*
        - http://192.168.*.*
        - https://yourdomain.com
      credentials: true
```

### Option 3: Dynamic Origin (Using Pre-function Plugin)

Use Kong's pre-function plugin to dynamically set allowed origin based on request.

---

## 📝 Action Items

1. ✅ **Fixed**: Microservice CORS middleware (handles credentials correctly)
2. ⚠️ **Fix**: Kong CORS configuration (update to use specific origins)
3. 🔄 **Optional**: Remove CORS from microservices if only accessed via gateway
4. 📚 **Document**: Update deployment docs with production CORS origins

---

## 🎓 Best Practice Summary

| Scenario | CORS Location | Reason |
|----------|--------------|--------|
| **Production** | API Gateway (Kong) | Centralized, performant, maintainable |
| **Development** | Both (Gateway + Services) | Flexibility for direct access |
| **Direct Service Access** | Microservices | Required if bypassing gateway |
| **Gateway Access Only** | API Gateway | Remove from microservices |

---

## 🔍 Testing

After updating Kong CORS config:

```bash
# Test via Gateway
curl -H "Origin: http://localhost:3000" \
     -H "Access-Control-Request-Method: POST" \
     -X OPTIONS \
     http://localhost:8002/api/v1/auth/login

# Should return CORS headers
```
