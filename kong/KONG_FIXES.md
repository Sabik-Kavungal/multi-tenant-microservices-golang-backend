# 🔧 Kong Configuration Fixes

## Issues Fixed

### ✅ 1. JWT Consumer Fixed

**Before (WRONG):**
```yaml
consumers:
  - username: auth-service  # ❌ Wrong - consumer is not the auth service
    jwt_secrets:
      - key: auth-service-key
```

**After (CORRECT):**
```yaml
consumers:
  - username: jwt-users  # ✅ Represents users who own tokens
    jwt_secrets:
      - key: booking-platform  # ✅ Matches JWT issuer
        secret: ${JWT_SECRET}
```

**Why:** Consumer represents the token owner (user), not the issuer (auth service).

---

### ✅ 2. JWT Claim Access Fixed

**Before (WRONG):**
```lua
local jwt_token = ngx.ctx.authenticated_jwt_token
kong.service.request.set_header("X-User-ID", jwt_token.sub or "")
```

**After (CORRECT):**
```lua
local jwt = ngx.ctx.authenticated_jwt_token
if jwt and jwt.claims then
  local claims = jwt.claims
  kong.service.request.set_header("X-User-ID", claims.sub or "")
  kong.service.request.set_header("X-Tenant-ID", claims.tenant_id or "")
  -- ...
end
```

**Why:** `authenticated_jwt_token` is an object with a `claims` property, not the claims directly.

---

### ✅ 3. Auth Service Rate Limit Fixed

**Before (WRONG):**
```yaml
rate-limiting:
  minute: 10  # ❌ Too low - blocks legitimate users
  hour: 100
```

**After (CORRECT):**
```yaml
rate-limiting:
  minute: 60   # ✅ Higher limit for login/refresh
  hour: 500
```

**Why:** Login and refresh endpoints need higher limits to prevent blocking legitimate users.

---

### ✅ 4. JWT Preflight Fixed

**Before (WRONG):**
```yaml
jwt:
  config:
    run_on_preflight: true  # ❌ CORS OPTIONS fails
```

**After (CORRECT):**
```yaml
jwt:
  config:
    run_on_preflight: false  # ✅ Allow CORS preflight
```

**Why:** OPTIONS requests don't have Authorization headers, causing CORS failures.

---

### ✅ 5. JWT Configuration Enhanced

**Added:**
```yaml
jwt:
  config:
    claims_to_verify:
      - exp  # ✅ Verify expiration
    key_claim_name: iss  # ✅ Match issuer claim
```

**Why:** Ensures tokens are properly validated and match the issuer.

---

### ✅ 6. API Path Normalization

**Before:**
- Auth: `/v1/auth`
- Others: `/api/v1/...`

**After:**
- Auth: `/api/v1/auth` ✅
- Others: `/api/v1/...` ✅

**Why:** Consistent API versioning for future v2 rollout.

---

### ✅ 7. Token Blacklist Check Added

**Implementation:**
```lua
return function()
  local jwt = ngx.ctx.authenticated_jwt_token
  if jwt and jwt.claims then
    local jti = jwt.claims.jti or jwt.claims.session_id
    if jti then
      local redis = require "resty.redis"
      local red = redis:new()
      red:set_timeout(1000)
      local ok, err = red:connect("redis", 6379)
      if ok then
        local blacklisted = red:get("blacklist:" .. jti)
        red:close()
        if blacklisted == "1" then
          return kong.response.exit(401, { message = "Token has been revoked" })
        end
      end
    end
  end
end
```

**Why:** Checks Redis blacklist before allowing request through.

---

### ✅ 8. Service-to-Service Auth Header

**Added:**
```yaml
request-transformer:
  config:
    add:
      headers:
        - X-Internal-Service: "false"
```

**Why:** Services can identify if request is from internal service or external client.

**Future Enhancement:** Add internal token validation for service-to-service calls.

---

## JWT Token Structure (Updated)

**Auth Service now generates:**
```json
{
  "sub": "user-uuid",
  "iss": "booking-platform",  // ✅ Matches Kong consumer key
  "jti": "session-uuid",      // ✅ For blacklist lookup
  "tenant_id": "tenant-uuid",
  "role": "ADMIN",
  "email": "user@example.com",
  "session_id": "session-uuid",
  "exp": 1710000000,
  "iat": 1709990000
}
```

---

## Testing Checklist

- [ ] Login works without rate limit issues
- [ ] CORS preflight (OPTIONS) works
- [ ] JWT validation works with correct issuer
- [ ] User info headers are forwarded correctly
- [ ] Token blacklist check works
- [ ] API paths are consistent (`/api/v1/...`)

---

## Remaining Improvements (Future)

1. **Custom Kong Plugin** - Replace duplicated pre-function code
2. **Service-to-Service Auth** - Internal token validation
3. **Rate Limiting per Endpoint** - Different limits for different operations
4. **Request ID Tracking** - Add X-Request-ID header

---

**All critical issues fixed!** ✅
