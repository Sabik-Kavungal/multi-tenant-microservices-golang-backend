package routes

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/saas-platform/microservices/catalog-service/internal/handler"
	"github.com/saas-platform/microservices/catalog-service/internal/middleware"
)

func SetupRoutes(router *gin.Engine, h *handler.CatalogHandler, logger *zap.Logger) {
	api := router.Group("/api/v1")
	{
		api.GET("/health", h.HealthCheck)

		// Flat: /api/v1/categories, /api/v1/services
		categories := api.Group("/categories")
		categories.Use(middleware.RequireTenantMiddleware(logger))
		{
			categories.POST("", h.CreateCategory)
			categories.GET("", h.ListCategories)
			categories.PUT("/:id", h.UpdateCategory)
			categories.DELETE("/:id", h.DeleteCategory)
		}

		services := api.Group("/services")
		services.Use(middleware.RequireTenantMiddleware(logger))
		{
			services.POST("", h.CreateService)
			services.GET("", h.ListServices)
			services.GET("/:id", h.GetService)
			services.PUT("/:id", h.UpdateService)
			services.DELETE("/:id", h.DeleteService)
		}

		// Legacy: /api/v1/tenants/:tenant_id/catalog/categories and /catalog/services (for Flutter / existing clients)
		legacy := api.Group("/tenants/:tenant_id/catalog")
		legacy.Use(middleware.RequireTenantMiddleware(logger))
		{
			legacyCat := legacy.Group("/categories")
			{
				legacyCat.POST("", h.CreateCategory)
				legacyCat.GET("", h.ListCategories)
				legacyCat.PUT("/:id", h.UpdateCategory)
				legacyCat.DELETE("/:id", h.DeleteCategory)
			}
			legacySvc := legacy.Group("/services")
			{
				legacySvc.POST("", h.CreateService)
				legacySvc.GET("", h.ListServices)
				legacySvc.GET("/:id", h.GetService)
				legacySvc.PUT("/:id", h.UpdateService)
				legacySvc.DELETE("/:id", h.DeleteService)
			}
		}
	}
}
