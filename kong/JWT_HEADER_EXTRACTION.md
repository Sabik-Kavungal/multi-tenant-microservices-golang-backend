# JWT Header Extraction in Kong

## Current Implementation

The `pre-function` plugin extracts JWT claims from the Authorization header and forwards them as HTTP headers to upstream services.

## Method Used

1. **Extract Bearer Token**: From `Authorization: Bearer <token>` header
2. **Parse JWT Structure**: Split token by `.` to get `header.payload.signature`
3. **Decode Payload**: Convert base64url to base64, add padding, decode
4. **Extract Claims**: Use regex pattern matching to extract JSON values (sandbox-safe)
5. **Set Headers**: Forward claims as `X-User-ID`, `X-Tenant-ID`, `X-User-Role`, etc.

## Sandbox Restrictions

Kong's `pre-function` plugin runs in a sandbox that **blocks**:
- `require "cjson"` ❌
- `require "resty.redis"` ❌
- Other Lua modules not in allowlist ❌

**Allowed**:
- String manipulation ✅
- Regex pattern matching ✅
- `ngx.decode_base64()` ✅
- Kong API functions ✅

## Why Manual Parsing?

Since `cjson` is blocked, we use **regex pattern matching** to extract JSON values:
```lua
local sub = payload_json:match('"sub"%s*:%s*"([^"]+)"')
```

This safely extracts values like `"sub": "d639843b-d126-4ab4-8b42-141d254e9322"` without requiring JSON parsing.

## Redis Blacklist Check

The Redis blacklist check has been **removed** from the pre-function plugin because `resty.redis` is blocked in the sandbox.

If you need Redis blacklist checking, consider:
1. Using a separate plugin (not in sandbox)
2. Doing the check in the upstream service
3. Using Kong's built-in blacklist plugin if available

## Headers Set

- `X-User-ID`: From JWT `sub` claim
- `X-Tenant-ID`: From JWT `tenant_id` claim
- `X-User-Role`: From JWT `role` claim
- `X-User-Email`: From JWT `email` claim
- `X-Session-ID`: From JWT `session_id` claim
- `X-JTI`: From JWT `jti` or `session_id` claim
