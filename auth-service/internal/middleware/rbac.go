package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/saas-platform/microservices/auth-service/internal/model"
	"github.com/saas-platform/microservices/auth-service/internal/repository"
	"github.com/saas-platform/microservices/auth-service/internal/security"
)

// RBACMiddleware checks if the user has the required role
// This middleware should be used AFTER AuthMiddleware
func RBACMiddleware(allowedRoles ...model.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get role from context (set by AuthMiddleware)
		roleStr, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
			c.Abort()
			return
		}

		// Check if user role is allowed
		userRole := model.Role(roleStr.(string))
		allowed := false
		for _, role := range allowedRoles {
			if userRole == role {
				allowed = true
				break
			}
		}

		if !allowed {
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// AuthMiddleware validates JWT token and sets user context
// Also checks Redis blacklist for revoked tokens
func AuthMiddleware(jwtService *security.JWTService, redisClient *repository.RedisClient, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract token from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization header required"})
			c.Abort()
			return
		}

		// Extract token (Bearer <token>)
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header format"})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Validate token
		claims, err := jwtService.ValidateToken(tokenString)
		if err != nil {
			logger.Warn("Invalid token", zap.Error(err))
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		// Check if token is blacklisted
		jti, err := jwtService.ExtractJTI(tokenString)
		if err == nil {
			blacklisted, err := redisClient.IsTokenBlacklisted(context.Background(), jti)
			if err == nil && blacklisted {
				logger.Warn("Token is blacklisted", zap.String("jti", jti))
				c.JSON(http.StatusUnauthorized, gin.H{"error": "token has been revoked"})
				c.Abort()
				return
			}
		}

		// Set user info in context
		c.Set("user_id", claims.UserID)
		c.Set("tenant_id", claims.TenantID)
		c.Set("role", claims.Role)
		c.Set("session_id", claims.SessionID)
		c.Set("email", claims.Email)
		c.Set("jwt_service", jwtService)

		c.Next()
	}
}
