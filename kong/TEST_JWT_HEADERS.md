# Testing JWT Header Extraction

## Current Configuration

The `pre-function` plugin tries to extract JWT claims from:
1. `kong.ctx.shared.authenticated_jwt_token` (Kong 3.4 preferred)
2. `ngx.ctx.authenticated_jwt_token` (fallback)

## Test Your Request

```bash
curl -X POST http://localhost:8000/api/v1/tenants \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJkNjM5ODQzYi1kMTI2LTRhYjQtOGI0Mi0xNDFkMjU0ZTkzMjIiLCJlbWFpbCI6InNhYmlra3NAZ21haWwuY29tIiwicm9sZSI6IkFETUlOIiwidGVuYW50X2lkIjoiNmNkYzA1Y2ItZjhmNC00ZmFlLWIyN2ItODI0ZTVkZDAxNGU5Iiwic2Vzc2lvbl9pZCI6IjRlZDNmOTNjLTVkOGEtNDJmOC05NTk1LTU4ODBkZWE5OGRhYSIsInR5cGUiOiJhY2Nlc3MiLCJpc3MiOiJib29raW5nLXBsYXRmb3JtIiwiZXhwIjoxNzY4NzI4NDQwLCJuYmYiOjE3Njg3Mjc1NDAsImlhdCI6MTc2ODcyNzU0MCwianRpIjoiNGVkM2Y5M2MtNWQ4YS00MmY4LTk1OTUtNTg4MGRlYTk4ZGFhIn0.1ePMlc6TMrN3cPHSExKflZE8h02n8b4Df7y91R2n5_s" \
  -d '{
    "name": "Downtown Medical Clinic",
    "type": "CLINIC",
    "owner_user_id": "d639843b-d126-4ab4-8b42-141d254e9322",
    "timezone": "America/New_York"
  }'
```

## If Still Not Working

We may need to use an alternative method. Check Kong logs:

```bash
docker logs kong-gateway --tail 50 | grep -i "error\|warn\|jwt\|x-user-id"
```

## Alternative Solution

If the pre-function still doesn't work, we can use Kong's JWT plugin's built-in header forwarding (requires Kong Plus) or use a custom Lua script that parses the Authorization header directly.
