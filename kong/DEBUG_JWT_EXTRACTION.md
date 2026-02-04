# Debugging JWT Extraction Issue

## Problem
`X-User-ID` header is not being set, causing "user ID not found" error.

## Possible Causes

1. **Context Variable Issue**: `ngx.ctx.authenticated_jwt_token` might not be set by JWT plugin
2. **Plugin Order**: Pre-function might run before JWT plugin sets context
3. **JWT Validation**: Token might be valid but context not populated

## Current Fix
Updated pre-function to try:
```lua
local jwt = kong.ctx.shared.authenticated_jwt_token or ngx.ctx.authenticated_jwt_token
```

## Test Steps

1. **Verify JWT is valid**: Check Kong logs for JWT validation errors
2. **Check headers**: Use `curl -v` to see if `X-User-ID` is being set
3. **Test direct access**: Try accessing JWT claims from headers Kong sets automatically

## Alternative Solution

If context variables don't work, we may need to parse the Authorization header directly (as we tried before).
