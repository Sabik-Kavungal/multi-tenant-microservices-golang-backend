package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// RequireTenantMiddleware reads X-Tenant-ID from headers (set by Kong from JWT)
// and sets tenant_id (uuid.UUID) in context. All catalog queries MUST filter by tenant_id.
// Returns 401 if header is missing or invalid.
func RequireTenantMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		s := c.GetHeader("X-Tenant-ID")
		if s == "" {
			logger.Warn("Missing X-Tenant-ID header")
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"data":    nil,
				"error":   strPtr("Missing X-Tenant-ID"),
			})
			c.Abort()
			return
		}
		id, err := uuid.Parse(s)
		if err != nil {
			logger.Warn("Invalid X-Tenant-ID", zap.String("value", s))
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"data":    nil,
				"error":   strPtr("Invalid X-Tenant-ID"),
			})
			c.Abort()
			return
		}
		c.Set("tenant_id", id)
		c.Next()
	}
}

func strPtr(s string) *string { return &s }
