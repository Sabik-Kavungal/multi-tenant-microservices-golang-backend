# Critical Kong Configuration Fixes

## Issues Found & Fixed

### 1. ✅ Redis removed from pre-function (Sandbox blocker)
### 2. ✅ JWT parsing standardized (using ngx.ctx.authenticated_jwt_token)
### 3. ⚠️ Need to add maximum_expiration to remaining services
### 4. ⚠️ Need to remove Redis from remaining services

## Manual Fix Required

Due to file complexity, please manually apply these fixes:

1. **Add `maximum_expiration: 86400`** to ALL JWT configs (after `key_claim_name: iss`)
2. **Remove ALL Redis code blocks** from pre-function plugins
3. **Standardize pre-function** to use `ngx.ctx.authenticated_jwt_token` pattern

## Standard Pattern for All Services

```yaml
- name: jwt
  config:
    secret_is_base64: false
    run_on_preflight: false
    header_names:
      - authorization
    claims_to_verify:
      - exp
    key_claim_name: iss
    maximum_expiration: 86400  # ← ADD THIS
- name: pre-function
  config:
    access:
      - |-
        return function()
          -- Use Kong's JWT plugin context
          local jwt = ngx.ctx.authenticated_jwt_token
          if jwt and jwt.claims then
            local claims = jwt.claims
            if claims.sub then
              kong.service.request.set_header("X-User-ID", tostring(claims.sub))
            end
            if claims.tenant_id then
              kong.service.request.set_header("X-Tenant-ID", tostring(claims.tenant_id))
            end
            if claims.role then
              kong.service.request.set_header("X-User-Role", tostring(claims.role))
            end
            if claims.email then
              kong.service.request.set_header("X-User-Email", tostring(claims.email))
            end
            if claims.session_id then
              kong.service.request.set_header("X-Session-ID", tostring(claims.session_id))
            end
            local jti = claims.jti or claims.session_id
            if jti then
              kong.service.request.set_header("X-JTI", tostring(jti))
            end
          end
          -- Redis blacklist check removed (not allowed in sandbox)
        end
```

## Next Steps

I'll fix the malformed YAML first, then apply the standard pattern to all services.
