package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/saas-platform/microservices/booking-service/internal/dto"
	"github.com/saas-platform/microservices/booking-service/internal/middleware"
	"github.com/saas-platform/microservices/booking-service/internal/service"
)

// BookingHandler handles HTTP only; tenant and user come from middleware (Kong sets X-Tenant-ID, X-User-ID).
type BookingHandler struct {
	svc     service.BookingService
	logger  *zap.Logger
	devMode bool
}

// NewBookingHandler creates the handler. Require TenantContextMiddleware before booking routes.
// When env is "development", 500 responses include the underlying error to help fix e.g. missing booking schema/table.
func NewBookingHandler(svc service.BookingService, logger *zap.Logger, env string) *BookingHandler {
	return &BookingHandler{svc: svc, logger: logger, devMode: env == "development"}
}

// HealthCheck returns service health. Public, no auth.
func (h *BookingHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, dto.Success(gin.H{"status": "healthy", "service": "booking-service"}))
}

// getIDs reads tenant_id and user_id from context. Must be used after TenantContextMiddleware.
func (h *BookingHandler) getIDs(c *gin.Context) (tenantID, userID uuid.UUID, ok bool) {
	t, _ := c.Get(middleware.ContextKeyTenantID)
	u, _ := c.Get(middleware.ContextKeyUserID)
	tid, tok := t.(uuid.UUID)
	uid, uok := u.(uuid.UUID)
	if !tok || !uok {
		c.JSON(http.StatusUnauthorized, dto.Fail("Missing tenant or user context"))
		return uuid.Nil, uuid.Nil, false
	}
	return tid, uid, true
}

// Create handles POST /bookings. Validates service_id via Catalog, creates in CREATED.
func (h *BookingHandler) Create(c *gin.Context) {
	tenantID, userID, ok := h.getIDs(c)
	if !ok {
		return
	}
	var req dto.CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Fail("Invalid request: "+err.Error()))
		return
	}
	b, err := h.svc.Create(c.Request.Context(), tenantID, userID, &req)
	if err != nil {
		h.replyErr(c, err, "create booking")
		return
	}
	c.JSON(http.StatusCreated, dto.Success(dto.BookingToResponse(b)))
}

// List handles GET /bookings. Query: limit, offset. Tenant-scoped.
func (h *BookingHandler) List(c *gin.Context) {
	tenantID, _, ok := h.getIDs(c)
	if !ok {
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	list, total, err := h.svc.List(c.Request.Context(), tenantID, limit, offset)
	if err != nil {
		h.logger.Warn("List bookings failed", zap.Error(err))
		msg := "Failed to list bookings"
		if h.devMode {
			msg += ": " + err.Error()
		}
		c.JSON(http.StatusInternalServerError, dto.Fail(msg))
		return
	}
	items := make([]dto.BookingResponse, 0, len(list))
	for _, b := range list {
		items = append(items, dto.BookingToResponse(b))
	}
	c.JSON(http.StatusOK, dto.Success(gin.H{"items": items, "total": total}))
}

// GetByID handles GET /bookings/:id. 404 if not found or wrong tenant.
func (h *BookingHandler) GetByID(c *gin.Context) {
	tenantID, _, ok := h.getIDs(c)
	if !ok {
		return
	}
	id, ok := h.parseUUID(c, "id")
	if !ok {
		return
	}
	b, err := h.svc.GetByID(c.Request.Context(), id, tenantID)
	if err != nil {
		h.logger.Warn("GetByID failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, dto.Fail("Failed to get booking"))
		return
	}
	if b == nil {
		c.JSON(http.StatusNotFound, dto.Fail("booking not found"))
		return
	}
	c.JSON(http.StatusOK, dto.Success(dto.BookingToResponse(b)))
}

// Cancel handles PUT /bookings/:id/cancel. Allowed from CREATED or CONFIRMED.
func (h *BookingHandler) Cancel(c *gin.Context) {
	tenantID, _, ok := h.getIDs(c)
	if !ok {
		return
	}
	id, ok := h.parseUUID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Cancel(c.Request.Context(), id, tenantID); err != nil {
		h.replyErr(c, err, "cancel booking")
		return
	}
	c.JSON(http.StatusOK, dto.Success(gin.H{"message": "booking cancelled"}))
}

// Complete handles PUT /bookings/:id/complete. Allowed from CREATED or CONFIRMED.
func (h *BookingHandler) Complete(c *gin.Context) {
	tenantID, _, ok := h.getIDs(c)
	if !ok {
		return
	}
	id, ok := h.parseUUID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Complete(c.Request.Context(), id, tenantID); err != nil {
		h.replyErr(c, err, "complete booking")
		return
	}
	c.JSON(http.StatusOK, dto.Success(gin.H{"message": "booking completed"}))
}

func (h *BookingHandler) parseUUID(c *gin.Context, param string) (uuid.UUID, bool) {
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

func (h *BookingHandler) replyErr(c *gin.Context, err error, op string) {
	var berr service.ErrBadRequest
	var nerr service.ErrNotFound
	switch {
	case errors.As(err, &berr):
		c.JSON(http.StatusBadRequest, dto.Fail(err.Error()))
	case errors.As(err, &nerr):
		c.JSON(http.StatusNotFound, dto.Fail(err.Error()))
	default:
		h.logger.Warn(op+" failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, dto.Fail("Operation failed"))
	}
}
