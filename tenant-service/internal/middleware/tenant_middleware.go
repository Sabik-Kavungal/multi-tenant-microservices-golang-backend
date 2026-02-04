package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// TenantAuthMiddleware validates tenant access from JWT context
// This assumes JWT is validated by Kong API Gateway
// The JWT claims should be available in the request context or headers
func TenantAuthMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {

		// 1️⃣ Parse tenant from URL
		tenantIDStr := c.Param("id")
		if tenantIDStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "tenant_id_required",
			})
			c.Abort()
			return
		}

		requestTenantID, err := uuid.Parse(tenantIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid_tenant_id",
			})
			c.Abort()
			return
		}

		// 2️⃣ Read identity from headers (Kong is source of truth)
		jwtTenantIDStr := c.GetHeader("X-Tenant-ID")
		userRole := c.GetHeader("X-User-Role")
		userID := c.GetHeader("X-User-ID")

		if jwtTenantIDStr == "" || userRole == "" || userID == "" {
			logger.Warn("Missing auth headers from gateway")
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
			})
			c.Abort()
			return
		}

		jwtTenantID, err := uuid.Parse(jwtTenantIDStr)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid_jwt_tenant",
			})
			c.Abort()
			return
		}

		// 3️⃣ Tenant isolation check
		// Allow if tenant IDs match OR user is ADMIN or SUPER_ADMIN
		tenantIDsMatch := jwtTenantID == requestTenantID
		isAdmin := userRole == "ADMIN"
		isSuperAdmin := userRole == "SUPER_ADMIN"

		if !tenantIDsMatch && !isAdmin && !isSuperAdmin {
			logger.Warn("Tenant isolation violation",
				zap.String("request_tenant", requestTenantID.String()),
				zap.String("jwt_tenant", jwtTenantID.String()),
				zap.String("role", userRole),
				zap.String("role_header", c.GetHeader("X-User-Role")),
				zap.String("user_id", userID),
				zap.Bool("tenant_ids_match", tenantIDsMatch),
				zap.Bool("is_admin", isAdmin),
				zap.Bool("is_super_admin", isSuperAdmin),
			)

			c.JSON(http.StatusForbidden, gin.H{
				"error": "access_denied",
			})
			c.Abort()
			return
		}

		// Log when admin/super_admin accesses different tenant
		if !tenantIDsMatch && (isAdmin || isSuperAdmin) {
			logger.Info("Admin/SuperAdmin accessing tenant (tenant ID mismatch, ownership validated in service layer)",
				zap.String("request_tenant", requestTenantID.String()),
				zap.String("jwt_tenant", jwtTenantID.String()),
				zap.String("user_id", userID),
				zap.String("role", userRole),
			)
		}

		// 4️⃣ Context set (SAFE)
		c.Set("request_tenant_id", requestTenantID)
		c.Set("jwt_tenant_id", jwtTenantID)
		c.Set("user_role", userRole)
		c.Set("user_id", userID)

		c.Next()
	}
}

// AdminOnlyMiddleware ensures only ADMIN or SUPER_ADMIN role can access
func AdminOnlyMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {

		role := c.GetHeader("X-User-Role")
		if role != "ADMIN" && role != "SUPER_ADMIN" {
			logger.Warn("Admin access denied", zap.String("role", role))
			c.JSON(http.StatusForbidden, gin.H{
				"error": "admin_only",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// Optional: Simple middleware that extracts JWT info from headers
// This is useful if Kong sets custom headers
func ExtractJWTMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract from headers (set by Kong after JWT validation)
		tenantID := c.GetHeader("X-Tenant-ID")
		userID := c.GetHeader("X-User-ID")
		role := c.GetHeader("X-User-Role")

		if tenantID != "" {
			c.Set("tenant_id", tenantID)
		}
		if userID != "" {
			c.Set("user_id", userID)
		}
		if role != "" {
			c.Set("role", role)
		}

		c.Next()
	}
}
