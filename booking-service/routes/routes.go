package routes

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/saas-platform/microservices/booking-service/internal/handler"
	"github.com/saas-platform/microservices/booking-service/internal/middleware"
)

// SetupRoutes registers /api/v1/health (public) and /api/v1/bookings (TenantContext + JWT via Kong).
func SetupRoutes(router *gin.Engine, h *handler.BookingHandler, logger *zap.Logger) {
	api := router.Group("/api/v1")
	{
		api.GET("/health", h.HealthCheck)

		// All booking routes require X-Tenant-ID and X-User-ID (set by Kong from JWT).
		bookings := api.Group("/bookings")
		bookings.Use(middleware.TenantContextMiddleware(logger))
		{
			bookings.POST("", h.Create)
			bookings.GET("", h.List)
			bookings.GET("/:id", h.GetByID)
			bookings.PUT("/:id/cancel", h.Cancel)
			bookings.PUT("/:id/complete", h.Complete)
		}
	}
}
