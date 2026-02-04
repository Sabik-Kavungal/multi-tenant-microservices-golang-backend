package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// CORSMiddleware adds CORS headers to all responses and responds to OPTIONS preflight.
// Use when the app is called from browsers (e.g. Flutter web) that may bypass Kong.
// Kong also adds CORS; this is a fallback for direct access or when Origin is missing.
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		allowOrigin := "*"
		allowCreds := ""
		if origin != "" {
			allowOrigin = origin
			allowCreds = "true"
		}

		c.Header("Access-Control-Allow-Origin", allowOrigin)
		if allowCreds != "" {
			c.Header("Access-Control-Allow-Credentials", allowCreds)
		}
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Accept, Content-Type, Authorization, X-Requested-With, X-User-ID, X-Tenant-ID, X-User-Role")
		c.Header("Access-Control-Expose-Headers", "Authorization, Content-Type")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
