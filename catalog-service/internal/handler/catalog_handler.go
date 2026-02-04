package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/saas-platform/microservices/catalog-service/internal/dto"
	"github.com/saas-platform/microservices/catalog-service/internal/service"
)

type CatalogHandler struct {
	svc    service.CatalogService
	logger *zap.Logger
}

func NewCatalogHandler(svc service.CatalogService, logger *zap.Logger) *CatalogHandler {
	return &CatalogHandler{svc: svc, logger: logger}
}

// getTenantID reads tenant_id from context (set by RequireTenantMiddleware). Must not be used without the middleware.
func (h *CatalogHandler) getTenantID(c *gin.Context) (uuid.UUID, bool) {
	v, ok := c.Get("tenant_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.Fail("Missing X-Tenant-ID"))
		return uuid.Nil, false
	}
	id, ok := v.(uuid.UUID)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.Fail("Invalid X-Tenant-ID"))
		return uuid.Nil, false
	}
	return id, true
}

func (h *CatalogHandler) parseUUID(c *gin.Context, param string) (uuid.UUID, bool) {
	s := c.Param(param)
	if s == "" {
		c.JSON(http.StatusBadRequest, dto.Fail(param+" is required"))
		return uuid.Nil, false
	}
	id, err := uuid.Parse(s)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Fail("Invalid "+param))
		return uuid.Nil, false
	}
	return id, true
}

func (h *CatalogHandler) parseOptionalBool(q string) *bool {
	if q == "" {
		return nil
	}
	b, err := strconv.ParseBool(q)
	if err != nil {
		return nil
	}
	return &b
}

// HealthCheck returns service health. Public, no tenant required.
func (h *CatalogHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, dto.Success(gin.H{"status": "healthy", "service": "catalog-service"}))
}

// --- Categories ---

func (h *CatalogHandler) CreateCategory(c *gin.Context) {
	tenantID, ok := h.getTenantID(c)
	if !ok {
		return
	}
	var req dto.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Fail("Invalid request: "+err.Error()))
		return
	}
	resp, err := h.svc.CreateCategory(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.replyError(c, err, "create category")
		return
	}
	c.JSON(http.StatusCreated, dto.Success(resp))
}

func (h *CatalogHandler) ListCategories(c *gin.Context) {
	tenantID, ok := h.getTenantID(c)
	if !ok {
		return
	}
	isActive := h.parseOptionalBool(c.Query("is_active"))
	list, err := h.svc.ListCategories(c.Request.Context(), tenantID, isActive)
	if err != nil {
		h.replyError(c, err, "list categories")
		return
	}
	c.JSON(http.StatusOK, dto.Success(list))
}

func (h *CatalogHandler) UpdateCategory(c *gin.Context) {
	tenantID, ok := h.getTenantID(c)
	if !ok {
		return
	}
	id, ok := h.parseUUID(c, "id")
	if !ok {
		return
	}
	var req dto.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Fail("Invalid request: "+err.Error()))
		return
	}
	resp, err := h.svc.UpdateCategory(c.Request.Context(), tenantID, id, &req)
	if err != nil {
		h.replyError(c, err, "update category")
		return
	}
	c.JSON(http.StatusOK, dto.Success(resp))
}

func (h *CatalogHandler) DeleteCategory(c *gin.Context) {
	tenantID, ok := h.getTenantID(c)
	if !ok {
		return
	}
	id, ok := h.parseUUID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.DeleteCategory(c.Request.Context(), tenantID, id); err != nil {
		h.replyError(c, err, "delete category")
		return
	}
	c.JSON(http.StatusOK, dto.Success(gin.H{"message": "category deleted"}))
}

// --- Services ---

func (h *CatalogHandler) CreateService(c *gin.Context) {
	tenantID, ok := h.getTenantID(c)
	if !ok {
		return
	}
	var req dto.CreateServiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Fail("Invalid request: "+err.Error()))
		return
	}
	resp, err := h.svc.CreateService(c.Request.Context(), tenantID, &req)
	if err != nil {
		h.replyError(c, err, "create service")
		return
	}
	c.JSON(http.StatusCreated, dto.Success(resp))
}

func (h *CatalogHandler) ListServices(c *gin.Context) {
	tenantID, ok := h.getTenantID(c)
	if !ok {
		return
	}
	var categoryID *uuid.UUID
	if s := c.Query("category_id"); s != "" {
		if id, err := uuid.Parse(s); err == nil {
			categoryID = &id
		}
	}
	isActive := h.parseOptionalBool(c.Query("is_active"))
	list, err := h.svc.ListServices(c.Request.Context(), tenantID, categoryID, isActive)
	if err != nil {
		h.replyError(c, err, "list services")
		return
	}
	c.JSON(http.StatusOK, dto.Success(list))
}

func (h *CatalogHandler) GetService(c *gin.Context) {
	tenantID, ok := h.getTenantID(c)
	if !ok {
		return
	}
	id, ok := h.parseUUID(c, "id")
	if !ok {
		return
	}
	resp, err := h.svc.GetService(c.Request.Context(), tenantID, id)
	if err != nil {
		h.replyError(c, err, "get service")
		return
	}
	c.JSON(http.StatusOK, dto.Success(resp))
}

func (h *CatalogHandler) UpdateService(c *gin.Context) {
	tenantID, ok := h.getTenantID(c)
	if !ok {
		return
	}
	id, ok := h.parseUUID(c, "id")
	if !ok {
		return
	}
	var req dto.UpdateServiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Fail("Invalid request: "+err.Error()))
		return
	}
	resp, err := h.svc.UpdateService(c.Request.Context(), tenantID, id, &req)
	if err != nil {
		h.replyError(c, err, "update service")
		return
	}
	c.JSON(http.StatusOK, dto.Success(resp))
}

func (h *CatalogHandler) DeleteService(c *gin.Context) {
	tenantID, ok := h.getTenantID(c)
	if !ok {
		return
	}
	id, ok := h.parseUUID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.DeleteService(c.Request.Context(), tenantID, id); err != nil {
		h.replyError(c, err, "delete service")
		return
	}
	c.JSON(http.StatusOK, dto.Success(gin.H{"message": "service deleted"}))
}

func (h *CatalogHandler) replyError(c *gin.Context, err error, op string) {
	msg := err.Error()
	status := http.StatusInternalServerError
	switch msg {
	case "category not found", "service not found":
		status = http.StatusNotFound
	case "cannot delete category with existing services":
		status = http.StatusBadRequest
	default:
		if msg == "name is required" || msg == "duration must be greater than 0 for TIME booking" ||
			msg == "capacity is required for TOKEN and SEAT booking" || msg == "price must be greater than or equal to 0" {
			status = http.StatusBadRequest
		}
	}
	h.logger.Warn(op+" failed", zap.String("error", msg))
	c.JSON(status, dto.Fail(msg))
}
