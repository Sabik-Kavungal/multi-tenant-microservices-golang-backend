package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/saas-platform/microservices/tenant-service/internal/dto"
	"github.com/saas-platform/microservices/tenant-service/internal/service"
)

type TenantHandler struct {
	tenantService service.TenantService
	logger        *zap.Logger
}

func NewTenantHandler(tenantService service.TenantService, logger *zap.Logger) *TenantHandler {
	return &TenantHandler{
		tenantService: tenantService,
		logger:        logger,
	}
}

// CreateTenant creates a new tenant (business/organization)
// @Summary Create a new tenant
// @Description Create a new tenant with owner user ID
// @Tags tenants
// @Accept json
// @Produce json
// @Param request body dto.CreateTenantRequest true "Create tenant request"
// @Success 201 {object} dto.TenantResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /v1/tenants [post]
func (h *TenantHandler) CreateTenant(c *gin.Context) {
	var req dto.CreateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Invalid create tenant request", zap.Error(err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: err.Error(),
		})
		return
	}

	// Get user ID from context (set by middleware)
	var userIDStr string
	if userIDFromCtx, exists := c.Get("user_id"); exists {
		if idStr, ok := userIDFromCtx.(string); ok {
			userIDStr = idStr
		}
	}

	if userIDStr == "" {
		// Try header as fallback
		userIDStr = c.GetHeader("X-User-ID")
	}

	if userIDStr == "" {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "user ID not found",
		})
		return
	}

	authenticatedUserID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_user_id",
			Message: "invalid user ID format",
		})
		return
	}

	// Get user role from context or header
	var userRole string
	if roleFromCtx, exists := c.Get("user_role"); exists {
		if roleStr, ok := roleFromCtx.(string); ok {
			userRole = roleStr
		}
	}
	if userRole == "" {
		userRole = c.GetHeader("X-User-Role")
	}

	tenant, err := h.tenantService.CreateTenant(c.Request.Context(), &req, authenticatedUserID, userRole)
	if err != nil {
		h.logger.Error("Failed to create tenant", zap.Error(err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "creation_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, tenant)
}

// ListAllTenants retrieves all tenants (SUPER_ADMIN and CUSTOMER)
// @Summary List all tenants
// @Description Get paginated list of all tenants. SUPER_ADMIN can see all tenants, CUSTOMER can browse businesses (defaults to ACTIVE only)
// @Tags tenants
// @Produce json
// @Param page query int false "Page number (default: 1)"
// @Param page_size query int false "Items per page (default: 20, max: 100)"
// @Param status query string false "Filter by status (ACTIVE, SUSPENDED)"
// @Success 200 {object} dto.TenantListResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /v1/tenants [get]
func (h *TenantHandler) ListAllTenants(c *gin.Context) {
	// Get user role from context or header
	var userRoleStr string
	if userRoleFromCtx, exists := c.Get("user_role"); exists {
		if roleStr, ok := userRoleFromCtx.(string); ok {
			userRoleStr = roleStr
		}
	}

	if userRoleStr == "" {
		userRoleStr = c.GetHeader("X-User-Role")
	}

	if userRoleStr == "" {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "user role not found",
		})
		return
	}

	// Parse query parameters
	page := 1
	pageSize := 20
	status := c.Query("status")

	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if pageSizeStr := c.Query("page_size"); pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 {
			pageSize = ps
		}
	}

	result, err := h.tenantService.ListAllTenants(c.Request.Context(), page, pageSize, status, userRoleStr)
	if err != nil {
		h.logger.Error("Failed to list tenants", zap.Error(err))
		status := http.StatusInternalServerError
		if err.Error() == "only SUPER_ADMIN and CUSTOMER can list tenants" {
			status = http.StatusForbidden
		}
		c.JSON(status, dto.ErrorResponse{
			Error:   "list_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetTenant retrieves a tenant by ID
// @Summary Get tenant by ID
// @Description Get tenant details by ID
// @Tags tenants
// @Produce json
// @Param id path string true "Tenant ID"
// @Success 200 {object} dto.TenantResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /v1/tenants/{id} [get]
func (h *TenantHandler) GetTenant(c *gin.Context) {
	tenantIDStr := c.Param("id")
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "invalid tenant ID format",
		})
		return
	}

	tenant, err := h.tenantService.GetTenant(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("Failed to get tenant", zap.Error(err))
		status := http.StatusInternalServerError
		if err.Error() == "tenant not found" {
			status = http.StatusNotFound
		}
		c.JSON(status, dto.ErrorResponse{
			Error:   "not_found",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, tenant)
}

// UpdateTenant updates tenant details
// @Summary Update tenant
// @Description Update tenant details (ADMIN only)
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Param request body dto.UpdateTenantRequest true "Update tenant request"
// @Success 200 {object} gin.H
// @Failure 400 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Router /v1/tenants/{id} [put]
func (h *TenantHandler) UpdateTenant(c *gin.Context) {
	tenantIDStr := c.Param("id")
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "invalid tenant ID format",
		})
		return
	}

	var req dto.UpdateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Invalid update tenant request", zap.Error(err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: err.Error(),
		})
		return
	}

	var userIDStr string
	if userIDFromCtx, exists := c.Get("user_id"); exists {
		if idStr, ok := userIDFromCtx.(string); ok {
			userIDStr = idStr
		}
	}

	if userIDStr == "" {
		userIDStr = c.GetHeader("X-User-ID")
	}

	if userIDStr == "" {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "user ID not found",
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_user_id",
			Message: "invalid user ID format",
		})
		return
	}

	var userRoleStr string
	if userRoleFromCtx, exists := c.Get("user_role"); exists {
		if roleStr, ok := userRoleFromCtx.(string); ok {
			userRoleStr = roleStr
		}
	}

	if userRoleStr == "" {
		userRoleStr = c.GetHeader("X-User-Role")
	}

	err = h.tenantService.UpdateTenant(c.Request.Context(), tenantID, &req, userID, userRoleStr)
	if err != nil {
		h.logger.Error("Failed to update tenant", zap.Error(err))
		status := http.StatusInternalServerError
		if err.Error() == "tenant not found" {
			status = http.StatusNotFound
		} else if err.Error() == "only ADMIN can update tenant" || err.Error() == "user is not authorized for this tenant" {
			status = http.StatusForbidden
		}
		c.JSON(status, dto.ErrorResponse{
			Error:   "update_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "tenant updated successfully"})
}

// DeleteTenant soft deletes a tenant
// @Summary Delete tenant
// @Description Soft delete a tenant (ADMIN only)
// @Tags tenants
// @Produce json
// @Param id path string true "Tenant ID"
// @Success 200 {object} gin.H
// @Failure 403 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Router /v1/tenants/{id} [delete]
func (h *TenantHandler) DeleteTenant(c *gin.Context) {
	tenantIDStr := c.Param("id")
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "invalid tenant ID format",
		})
		return
	}

	var userIDStr string
	if userIDFromCtx, exists := c.Get("user_id"); exists {
		if idStr, ok := userIDFromCtx.(string); ok {
			userIDStr = idStr
		}
	}

	if userIDStr == "" {
		userIDStr = c.GetHeader("X-User-ID")
	}

	if userIDStr == "" {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "user ID not found",
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_user_id",
			Message: "invalid user ID format",
		})
		return
	}

	var userRoleStr string
	if userRoleFromCtx, exists := c.Get("user_role"); exists {
		if roleStr, ok := userRoleFromCtx.(string); ok {
			userRoleStr = roleStr
		}
	}

	if userRoleStr == "" {
		userRoleStr = c.GetHeader("X-User-Role")
	}

	err = h.tenantService.DeleteTenant(c.Request.Context(), tenantID, userID, userRoleStr)
	if err != nil {
		h.logger.Error("Failed to delete tenant", zap.Error(err))
		status := http.StatusInternalServerError
		if err.Error() == "tenant not found" {
			status = http.StatusNotFound
		} else if err.Error() == "only ADMIN can delete tenant" || err.Error() == "only owner or ADMIN can delete tenant" {
			status = http.StatusForbidden
		}
		c.JSON(status, dto.ErrorResponse{
			Error:   "delete_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "tenant deleted successfully"})
}

// GetSettings retrieves tenant settings
// @Summary Get tenant settings
// @Description Get configuration settings for a tenant
// @Tags settings
// @Produce json
// @Param id path string true "Tenant ID"
// @Success 200 {object} dto.TenantSettingsResponse
// @Router /v1/tenants/{id}/settings [get]
func (h *TenantHandler) GetSettings(c *gin.Context) {
	tenantIDStr := c.Param("id")
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "invalid tenant ID format",
		})
		return
	}

	settings, err := h.tenantService.GetSettings(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("Failed to get settings", zap.Error(err))
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "get_settings_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, settings)
}

// UpdateSettings updates tenant settings
// @Summary Update tenant settings
// @Description Update configuration settings for a tenant (ADMIN only)
// @Tags settings
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Param request body dto.TenantSettingsRequest true "Settings update request"
// @Success 200 {object} gin.H
// @Failure 403 {object} dto.ErrorResponse
// @Router /v1/tenants/{id}/settings [put]
func (h *TenantHandler) UpdateSettings(c *gin.Context) {
	tenantIDStr := c.Param("id")
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "invalid tenant ID format",
		})
		return
	}

	var req dto.TenantSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Invalid update settings request", zap.Error(err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: err.Error(),
		})
		return
	}

	var userIDStr string
	if userIDFromCtx, exists := c.Get("user_id"); exists {
		if idStr, ok := userIDFromCtx.(string); ok {
			userIDStr = idStr
		}
	}

	if userIDStr == "" {
		userIDStr = c.GetHeader("X-User-ID")
	}

	if userIDStr == "" {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "user ID not found",
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_user_id",
			Message: "invalid user ID format",
		})
		return
	}

	var userRoleStr string
	if userRoleFromCtx, exists := c.Get("user_role"); exists {
		if roleStr, ok := userRoleFromCtx.(string); ok {
			userRoleStr = roleStr
		}
	}

	if userRoleStr == "" {
		userRoleStr = c.GetHeader("X-User-Role")
	}

	err = h.tenantService.UpdateSettings(c.Request.Context(), tenantID, &req, userID, userRoleStr)
	if err != nil {
		h.logger.Error("Failed to update settings", zap.Error(err))
		status := http.StatusInternalServerError
		if err.Error() == "only ADMIN can update tenant settings" || err.Error() == "user is not authorized for this tenant" {
			status = http.StatusForbidden
		}
		c.JSON(status, dto.ErrorResponse{
			Error:   "update_settings_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "settings updated successfully"})
}

// GetWorkingHours retrieves working hours for a tenant
// @Summary Get working hours
// @Description Get working hours configuration for a tenant
// @Tags working-hours
// @Produce json
// @Param id path string true "Tenant ID"
// @Success 200 {array} dto.WorkingHoursResponse
// @Router /v1/tenants/{id}/hours [get]
func (h *TenantHandler) GetWorkingHours(c *gin.Context) {
	tenantIDStr := c.Param("id")
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "invalid tenant ID format",
		})
		return
	}

	hours, err := h.tenantService.GetWorkingHours(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("Failed to get working hours", zap.Error(err))
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "get_hours_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, hours)
}

// UpdateWorkingHours updates working hours for a tenant
// @Summary Update working hours
// @Description Update working hours configuration for a tenant
// @Tags working-hours
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Param request body dto.UpdateWorkingHoursRequest true "Working hours update request"
// @Success 200 {object} gin.H
// @Router /v1/tenants/{id}/hours [put]
func (h *TenantHandler) UpdateWorkingHours(c *gin.Context) {
	tenantIDStr := c.Param("id")
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		h.logger.Warn("Invalid tenant ID format", zap.String("tenant_id", tenantIDStr), zap.Error(err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "invalid tenant ID format",
		})
		return
	}

	h.logger.Info("Received update working hours request", zap.String("tenant_id", tenantID.String()))

	var req dto.UpdateWorkingHoursRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Invalid update working hours request", zap.String("tenant_id", tenantID.String()), zap.Error(err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: err.Error(),
		})
		return
	}

	h.logger.Info("Processing update working hours", zap.String("tenant_id", tenantID.String()), zap.Int("hours_count", len(req.Hours)))

	err = h.tenantService.UpdateWorkingHours(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to update working hours", zap.String("tenant_id", tenantID.String()), zap.Error(err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "update_hours_failed",
			Message: err.Error(),
		})
		return
	}

	h.logger.Info("Successfully updated working hours", zap.String("tenant_id", tenantID.String()))
	c.JSON(http.StatusOK, gin.H{"message": "working hours updated successfully"})
}

// CreateHoliday creates a holiday for a tenant
// @Summary Create holiday
// @Description Add a holiday/closure day for a tenant
// @Tags holidays
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Param request body dto.CreateHolidayRequest true "Create holiday request"
// @Success 201 {object} dto.HolidayResponse
// @Router /v1/tenants/{id}/holidays [post]
func (h *TenantHandler) CreateHoliday(c *gin.Context) {
	tenantIDStr := c.Param("id")
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "invalid tenant ID format",
		})
		return
	}

	var req dto.CreateHolidayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Invalid create holiday request", zap.Error(err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: err.Error(),
		})
		return
	}

	holiday, err := h.tenantService.CreateHoliday(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to create holiday", zap.Error(err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "create_holiday_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, holiday)
}

// GetHolidays retrieves all holidays for a tenant
// @Summary Get holidays
// @Description Get all holidays for a tenant
// @Tags holidays
// @Produce json
// @Param id path string true "Tenant ID"
// @Success 200 {array} dto.HolidayResponse
// @Router /v1/tenants/{id}/holidays [get]
func (h *TenantHandler) GetHolidays(c *gin.Context) {
	tenantIDStr := c.Param("id")
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "invalid tenant ID format",
		})
		return
	}

	holidays, err := h.tenantService.GetHolidays(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("Failed to get holidays", zap.Error(err))
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "get_holidays_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, holidays)
}

// DeleteHoliday deletes a holiday
// @Summary Delete holiday
// @Description Delete a holiday for a tenant
// @Tags holidays
// @Produce json
// @Param id path string true "Tenant ID"
// @Param holiday_id path string true "Holiday ID"
// @Success 200 {object} gin.H
// @Router /v1/tenants/{id}/holidays/{holiday_id} [delete]
func (h *TenantHandler) DeleteHoliday(c *gin.Context) {
	tenantIDStr := c.Param("id")
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "invalid tenant ID format",
		})
		return
	}

	holidayIDStr := c.Param("holiday_id")
	holidayID, err := uuid.Parse(holidayIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "invalid holiday ID format",
		})
		return
	}

	err = h.tenantService.DeleteHoliday(c.Request.Context(), tenantID, holidayID)
	if err != nil {
		h.logger.Error("Failed to delete holiday", zap.Error(err))
		status := http.StatusInternalServerError
		if err.Error() == "holiday not found" {
			status = http.StatusNotFound
		}
		c.JSON(status, dto.ErrorResponse{
			Error:   "delete_holiday_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "holiday deleted successfully"})
}

// CreateStaff assigns a user as staff to a tenant
// @Summary Create staff
// @Description Assign a user as staff/admin to a tenant
// @Tags staff
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Param request body dto.CreateStaffRequest true "Create staff request"
// @Success 201 {object} dto.StaffResponse
// @Router /v1/tenants/{id}/staff [post]
func (h *TenantHandler) CreateStaff(c *gin.Context) {
	tenantIDStr := c.Param("id")
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "invalid tenant ID format",
		})
		return
	}

	var req dto.CreateStaffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Invalid create staff request", zap.Error(err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: err.Error(),
		})
		return
	}

	// Validate: either user_id (existing user) or email+password+first_name+last_name (create user then staff)
	if strings.TrimSpace(req.UserID) == "" {
		if strings.TrimSpace(req.Email) == "" || strings.TrimSpace(req.Password) == "" || strings.TrimSpace(req.FirstName) == "" || strings.TrimSpace(req.LastName) == "" {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Error:   "validation_error",
				Message: "either user_id (existing user) or email, password, first_name, and last_name (create new user) are required",
			})
			return
		}
	} else if strings.TrimSpace(req.Email) != "" || strings.TrimSpace(req.Password) != "" || strings.TrimSpace(req.FirstName) != "" || strings.TrimSpace(req.LastName) != "" {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: "provide either user_id or user details (email, password, first_name, last_name), not both",
		})
		return
	}

	staff, err := h.tenantService.CreateStaff(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.logger.Error("Failed to create staff", zap.Error(err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "create_staff_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, staff)
}

// GetStaff retrieves all staff for a tenant
// @Summary Get staff
// @Description Get all staff members for a tenant
// @Tags staff
// @Produce json
// @Param id path string true "Tenant ID"
// @Success 200 {array} dto.StaffResponse
// @Router /v1/tenants/{id}/staff [get]
func (h *TenantHandler) GetStaff(c *gin.Context) {
	tenantIDStr := c.Param("id")
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "invalid tenant ID format",
		})
		return
	}

	staff, err := h.tenantService.GetStaff(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("Failed to get staff", zap.Error(err))
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "get_staff_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, staff)
}

// UpdateStaff updates staff information
// @Summary Update staff
// @Description Update staff designation or active status (ADMIN only)
// @Tags staff
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Param staff_id path string true "Staff ID"
// @Param request body dto.UpdateStaffRequest true "Update staff request"
// @Success 200 {object} gin.H
// @Failure 403 {object} dto.ErrorResponse
// @Router /v1/tenants/{id}/staff/{staff_id} [put]
func (h *TenantHandler) UpdateStaff(c *gin.Context) {
	tenantIDStr := c.Param("id")
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "invalid tenant ID format",
		})
		return
	}

	staffIDStr := c.Param("staff_id")
	staffID, err := uuid.Parse(staffIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "invalid staff ID format",
		})
		return
	}

	var req dto.UpdateStaffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Invalid update staff request", zap.Error(err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: err.Error(),
		})
		return
	}

	var userIDStr string
	if userIDFromCtx, exists := c.Get("user_id"); exists {
		if idStr, ok := userIDFromCtx.(string); ok {
			userIDStr = idStr
		}
	}

	if userIDStr == "" {
		userIDStr = c.GetHeader("X-User-ID")
	}

	if userIDStr == "" {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "user ID not found",
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_user_id",
			Message: "invalid user ID format",
		})
		return
	}

	var userRoleStr string
	if userRoleFromCtx, exists := c.Get("user_role"); exists {
		if roleStr, ok := userRoleFromCtx.(string); ok {
			userRoleStr = roleStr
		}
	}

	if userRoleStr == "" {
		userRoleStr = c.GetHeader("X-User-Role")
	}

	err = h.tenantService.UpdateStaff(c.Request.Context(), tenantID, staffID, &req, userID, userRoleStr)
	if err != nil {
		h.logger.Error("Failed to update staff", zap.Error(err))
		status := http.StatusInternalServerError
		if err.Error() == "staff not found" {
			status = http.StatusNotFound
		} else if err.Error() == "only ADMIN can update staff" || err.Error() == "user is not authorized for this tenant" {
			status = http.StatusForbidden
		}
		c.JSON(status, dto.ErrorResponse{
			Error:   "update_staff_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "staff updated successfully"})
}

// DeleteStaff removes staff from a tenant
// @Summary Delete staff
// @Description Remove staff from tenant (ADMIN only)
// @Tags staff
// @Produce json
// @Param id path string true "Tenant ID"
// @Param staff_id path string true "Staff ID"
// @Success 200 {object} gin.H
// @Failure 403 {object} dto.ErrorResponse
// @Router /v1/tenants/{id}/staff/{staff_id} [delete]
func (h *TenantHandler) DeleteStaff(c *gin.Context) {
	tenantIDStr := c.Param("id")
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "invalid tenant ID format",
		})
		return
	}

	staffIDStr := c.Param("staff_id")
	staffID, err := uuid.Parse(staffIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "invalid staff ID format",
		})
		return
	}

	var userIDStr string
	if userIDFromCtx, exists := c.Get("user_id"); exists {
		if idStr, ok := userIDFromCtx.(string); ok {
			userIDStr = idStr
		}
	}

	if userIDStr == "" {
		userIDStr = c.GetHeader("X-User-ID")
	}

	if userIDStr == "" {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "user ID not found",
		})
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_user_id",
			Message: "invalid user ID format",
		})
		return
	}

	var userRoleStr string
	if userRoleFromCtx, exists := c.Get("user_role"); exists {
		if roleStr, ok := userRoleFromCtx.(string); ok {
			userRoleStr = roleStr
		}
	}

	if userRoleStr == "" {
		userRoleStr = c.GetHeader("X-User-Role")
	}

	err = h.tenantService.DeleteStaff(c.Request.Context(), tenantID, staffID, userID, userRoleStr)
	if err != nil {
		h.logger.Error("Failed to delete staff", zap.Error(err))
		status := http.StatusInternalServerError
		if err.Error() == "staff not found" {
			status = http.StatusNotFound
		} else if err.Error() == "only ADMIN can delete staff" || err.Error() == "user is not authorized for this tenant" {
			status = http.StatusForbidden
		}
		c.JSON(status, dto.ErrorResponse{
			Error:   "delete_staff_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "staff deleted successfully"})
}

// HealthCheck returns service health status
func (h *TenantHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "tenant-service",
	})
}
