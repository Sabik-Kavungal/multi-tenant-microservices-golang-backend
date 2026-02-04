package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/saas-platform/microservices/auth-service/internal/handler"
	"github.com/saas-platform/microservices/auth-service/internal/middleware"
	"github.com/saas-platform/microservices/auth-service/internal/repository"
	"github.com/saas-platform/microservices/auth-service/internal/security"
	"go.uber.org/zap"
)

func SetupAuthRoutes(router *gin.Engine, authHandler *handler.AuthHandler, jwtService *security.JWTService, redisClient *repository.RedisClient, logger *zap.Logger) {
	api := router.Group("/api/v1")
	{
		// Health check
		api.GET("/health", authHandler.HealthCheck)

		// Public auth endpoints
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
		}

		// Protected auth endpoints
		protected := api.Group("/auth")
		protected.Use(middleware.AuthMiddleware(jwtService, redisClient, logger))
		{
			protected.POST("/logout", authHandler.Logout)
			protected.GET("/me", authHandler.GetMe)
			protected.POST("/change-password", authHandler.ChangePassword)
			// SUPER_ADMIN only - user management
			protected.GET("/users", authHandler.ListUsers)              // List users (for dropdown)
			protected.POST("/users", authHandler.CreateUser)            // Create user
			protected.PUT("/users/tenant", authHandler.UpdateUserTenant) // Update user's tenant_id
		}
	}
}
