package routes

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/saas-platform/microservices/tenant-service/internal/handler"
	"github.com/saas-platform/microservices/tenant-service/internal/middleware"
)

func SetupRoutes(router *gin.Engine, tenantHandler *handler.TenantHandler, logger *zap.Logger) {
	api := router.Group("/api/v1")
	{
		// Health check (public)
		api.GET("/health", tenantHandler.HealthCheck)

		// Create tenant (public route, no tenant_id in path)
		api.POST("/tenants", middleware.ExtractJWTMiddleware(), tenantHandler.CreateTenant)

		// List all tenants - SUPER_ADMIN and CUSTOMER can browse (CUSTOMER defaults to ACTIVE only)
		api.GET("/tenants", middleware.ExtractJWTMiddleware(), tenantHandler.ListAllTenants)

		// Tenant management routes (with tenant isolation)
		tenants := api.Group("/tenants")
		tenants.Use(middleware.ExtractJWTMiddleware())
		tenants.Use(middleware.TenantAuthMiddleware(logger))
		{
			// Tenant CRUD
			tenants.GET("/:id", tenantHandler.GetTenant)
			tenants.PUT("/:id", middleware.AdminOnlyMiddleware(logger), tenantHandler.UpdateTenant)
			tenants.DELETE("/:id", middleware.AdminOnlyMiddleware(logger), tenantHandler.DeleteTenant)

			// Tenant settings
			tenants.GET("/:id/settings", tenantHandler.GetSettings)
			tenants.PUT("/:id/settings", middleware.AdminOnlyMiddleware(logger), tenantHandler.UpdateSettings)

			// Working hours
			tenants.GET("/:id/hours", tenantHandler.GetWorkingHours)
			tenants.PUT("/:id/hours", tenantHandler.UpdateWorkingHours)

			// Holidays
			tenants.POST("/:id/holidays", tenantHandler.CreateHoliday)
			tenants.GET("/:id/holidays", tenantHandler.GetHolidays)
			tenants.DELETE("/:id/holidays/:holiday_id", tenantHandler.DeleteHoliday)

			// Staff management
			tenants.POST("/:id/staff", tenantHandler.CreateStaff)
			tenants.GET("/:id/staff", tenantHandler.GetStaff)
			tenants.PUT("/:id/staff/:staff_id", middleware.AdminOnlyMiddleware(logger), tenantHandler.UpdateStaff)
			tenants.DELETE("/:id/staff/:staff_id", middleware.AdminOnlyMiddleware(logger), tenantHandler.DeleteStaff)
		}
	}
}
