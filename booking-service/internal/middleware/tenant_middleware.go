package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// Context keys for tenant_id and user_id (set by Kong from JWT).
const (
	ContextKeyTenantID = "tenant_id"
	ContextKeyUserID   = "user_id"
)

// TenantContextMiddleware reads X-Tenant-ID and X-User-ID (set by Kong after JWT validation)
// and puts them in context. Returns 401 if either header is missing or invalid.
func TenantContextMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantS := c.GetHeader("X-Tenant-ID")
		if tenantS == "" {
			logger.Warn("Missing X-Tenant-ID header")
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "data": nil, "error": "Missing X-Tenant-ID"})
			c.Abort()
			return
		}
		tenantID, err := uuid.Parse(tenantS)
		if err != nil {
			logger.Warn("Invalid X-Tenant-ID", zap.String("value", tenantS))
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "data": nil, "error": "Invalid X-Tenant-ID"})
			c.Abort()
			return
		}
		userS := c.GetHeader("X-User-ID")
		if userS == "" {
			logger.Warn("Missing X-User-ID header")
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "data": nil, "error": "Missing X-User-ID"})
			c.Abort()
			return
		}
		userID, err := uuid.Parse(userS)
		if err != nil {
			logger.Warn("Invalid X-User-ID", zap.String("value", userS))
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "data": nil, "error": "Invalid X-User-ID"})
			c.Abort()
			return
		}
		c.Set(ContextKeyTenantID, tenantID)
		c.Set(ContextKeyUserID, userID)
		c.Next()
	}
}
