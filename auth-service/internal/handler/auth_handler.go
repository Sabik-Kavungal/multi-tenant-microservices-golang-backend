package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/saas-platform/microservices/auth-service/internal/dto"
	"github.com/saas-platform/microservices/auth-service/internal/service"
)

type AuthHandler struct {
	authService service.AuthService
	logger      *zap.Logger
}

func NewAuthHandler(authService service.AuthService, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		logger:      logger,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Invalid register request", zap.Error(err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: err.Error(),
		})
		return
	}

	userAgent := c.GetHeader("User-Agent")
	ipAddress := c.ClientIP()

	resp, err := h.authService.Register(c.Request.Context(), &req, userAgent, ipAddress)
	if err != nil {
		h.logger.Error("Registration failed", zap.Error(err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "registration_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Invalid login request", zap.Error(err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: err.Error(),
		})
		return
	}

	userAgent := c.GetHeader("User-Agent")
	ipAddress := c.ClientIP()

	resp, err := h.authService.Login(c.Request.Context(), &req, userAgent, ipAddress)
	if err != nil {
		h.logger.Warn("Login failed", zap.Error(err))
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "authentication_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Invalid refresh token request", zap.Error(err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: err.Error(),
		})
		return
	}

	userAgent := c.GetHeader("User-Agent")
	ipAddress := c.ClientIP()

	resp, err := h.authService.RefreshToken(c.Request.Context(), req.RefreshToken, userAgent, ipAddress)
	if err != nil {
		h.logger.Warn("Token refresh failed", zap.Error(err))
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "token_refresh_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	// Get session ID from context (set by auth middleware)
	sessionIDStr, exists := c.Get("session_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "session not found",
		})
		return
	}

	sessionID, err := uuid.Parse(sessionIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_session",
			Message: "invalid session ID",
		})
		return
	}

	// Get access token from header
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "authorization header required",
		})
		return
	}

	// Extract token (Bearer <token>)
	var accessToken string
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		accessToken = authHeader[7:]
	} else {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "invalid authorization header format",
		})
		return
	}

	err = h.authService.Logout(c.Request.Context(), sessionID, accessToken)
	if err != nil {
		h.logger.Error("Logout failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "logout_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "logged out successfully",
	})
}

func (h *AuthHandler) GetMe(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userIDStr, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "user not found",
		})
		return
	}

	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_user",
			Message: "invalid user ID",
		})
		return
	}

	user, err := h.authService.GetMe(c.Request.Context(), userID)
	if err != nil {
		h.logger.Error("GetMe failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "get_me_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userIDStr, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "user not found",
		})
		return
	}

	userID, err := uuid.Parse(userIDStr.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_user",
			Message: "invalid user ID",
		})
		return
	}

	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Invalid change password request", zap.Error(err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: err.Error(),
		})
		return
	}

	err = h.authService.ChangePassword(c.Request.Context(), userID, &req)
	if err != nil {
		h.logger.Error("Change password failed", zap.Error(err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "change_password_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "password changed successfully",
	})
}

func (h *AuthHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "auth-service",
	})
}

// ListUsers - SUPER_ADMIN lists users (for dropdown in create tenant UI)
func (h *AuthHandler) ListUsers(c *gin.Context) {
	// Get requestor's role from context (set by auth middleware)
	requestorRole, exists := c.Get("user_role")
	if !exists {
		// Try from header (set by Kong)
		requestorRole = c.GetHeader("X-User-Role")
	}

	if requestorRole == "" {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "user role not found",
		})
		return
	}

	// Parse query parameters
	role := c.Query("role")                              // Filter by role (e.g., "ADMIN")
	withoutTenant := c.Query("without_tenant") == "true" // Only users without tenant

	resp, err := h.authService.ListUsers(c.Request.Context(), role, withoutTenant, requestorRole.(string))
	if err != nil {
		h.logger.Error("List users failed", zap.Error(err))
		status := http.StatusInternalServerError
		if err.Error() == "only SUPER_ADMIN can list users" {
			status = http.StatusForbidden
		}
		c.JSON(status, dto.ErrorResponse{
			Error:   "list_users_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// CreateUser - SUPER_ADMIN creates a new user
func (h *AuthHandler) CreateUser(c *gin.Context) {
	// Get creator's role from context (set by auth middleware)
	creatorRole, exists := c.Get("user_role")
	if !exists {
		// Try from header (set by Kong)
		creatorRole = c.GetHeader("X-User-Role")
	}

	if creatorRole == "" {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "user role not found",
		})
		return
	}

	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Invalid create user request", zap.Error(err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: err.Error(),
		})
		return
	}

	resp, err := h.authService.CreateUser(c.Request.Context(), &req, creatorRole.(string))
	if err != nil {
		h.logger.Error("Create user failed", zap.Error(err))
		status := http.StatusBadRequest
		if err.Error() == "only SUPER_ADMIN can create users" {
			status = http.StatusForbidden
		}
		c.JSON(status, dto.ErrorResponse{
			Error:   "create_user_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

// UpdateUserTenant - SUPER_ADMIN updates user's tenant_id
func (h *AuthHandler) UpdateUserTenant(c *gin.Context) {
	// Get requestor's role from context (set by auth middleware)
	requestorRole, exists := c.Get("user_role")
	if !exists {
		// Try from header (set by Kong)
		requestorRole = c.GetHeader("X-User-Role")
	}

	if requestorRole == "" {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "user role not found",
		})
		return
	}

	var req dto.UpdateUserTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Invalid update user tenant request", zap.Error(err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: err.Error(),
		})
		return
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_user_id",
			Message: "invalid user ID format",
		})
		return
	}

	tenantID, err := uuid.Parse(req.TenantID)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_tenant_id",
			Message: "invalid tenant ID format",
		})
		return
	}

	err = h.authService.UpdateUserTenant(c.Request.Context(), userID, tenantID, requestorRole.(string))
	if err != nil {
		h.logger.Error("Update user tenant failed", zap.Error(err))
		status := http.StatusBadRequest
		if err.Error() == "only SUPER_ADMIN can update user's tenant" {
			status = http.StatusForbidden
		}
		c.JSON(status, dto.ErrorResponse{
			Error:   "update_tenant_failed",
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, dto.UpdateUserTenantResponse{
		Success: true,
		Message: "User's tenant updated successfully",
	})
}
