# JWT Secret Configuration

## Important: JWT Secret Must Match

The JWT secret used by **auth-service** to **sign** tokens must **exactly match** the secret used by **Kong** to **verify** tokens.

## Current Configuration

Both services use the same default secret:
- **Secret Value**: `your-super-secret-jwt-key-change-in-production`

### Auth Service
- Location: `docker-compose.yml` → `auth-service` environment
- Used to: **Sign** JWT tokens
- Format: `JWT_SECRET=${JWT_SECRET:-your-super-secret-jwt-key-change-in-production}`

### Kong API Gateway
- Location: `kong/kong.yml` → JWT consumer secret
- Used to: **Verify** JWT tokens
- Format: `secret: your-super-secret-jwt-key-change-in-production` (hardcoded)

## Why "Invalid signature" Error?

If you get `{"message": "Invalid signature"}` from Kong:

1. **Secret Mismatch**: The secret in `kong/kong.yml` doesn't match auth-service's secret
2. **Solution**: Update `kong/kong.yml` line 9 to match auth-service's `JWT_SECRET`

## How to Verify

```bash
# Check auth-service secret
docker exec auth-service env | grep JWT_SECRET

# Check Kong is using correct secret (in kong.yml)
grep -A 2 "jwt_secrets:" kong/kong.yml
```

Both should show the **same secret value**.

## Updating JWT Secret

If you change `JWT_SECRET` environment variable:

1. **Update docker-compose.yml** - Both `auth-service` and `kong` sections
2. **Update kong/kong.yml** - Line 9: Change `secret:` value
3. **Restart services**:
   ```bash
   docker-compose restart auth-service kong
   ```

## Security Note

⚠️ **For Production**: Change `JWT_SECRET` to a strong, random secret (minimum 32 characters) in:
- `.env` file (used by docker-compose)
- `kong/kong.yml` (JWT consumer secret)

Do NOT use the default secret in production!
