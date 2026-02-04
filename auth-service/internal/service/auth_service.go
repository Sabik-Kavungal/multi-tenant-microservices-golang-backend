package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/saas-platform/microservices/auth-service/internal/dto"
	"github.com/saas-platform/microservices/auth-service/internal/model"
	"github.com/saas-platform/microservices/auth-service/internal/repository"
	"github.com/saas-platform/microservices/auth-service/internal/security"
)

type AuthService interface {
	Register(ctx context.Context, req *dto.RegisterRequest, userAgent, ipAddress string) (*dto.AuthResponse, error)
	Login(ctx context.Context, req *dto.LoginRequest, userAgent, ipAddress string) (*dto.AuthResponse, error)
	RefreshToken(ctx context.Context, refreshToken string, userAgent, ipAddress string) (*dto.AuthResponse, error)
	Logout(ctx context.Context, sessionID uuid.UUID, accessToken string) error
	GetMe(ctx context.Context, userID uuid.UUID) (*dto.UserResponse, error)
	ChangePassword(ctx context.Context, userID uuid.UUID, req *dto.ChangePasswordRequest) error
	ValidateToken(ctx context.Context, tokenString string) (*security.JWTClaims, error)
	// Admin functions
	CreateUser(ctx context.Context, req *dto.CreateUserRequest, creatorRole string) (*dto.CreateUserResponse, error)
	ListUsers(ctx context.Context, role string, withoutTenant bool, requestorRole string) (*dto.ListUsersResponse, error)
	UpdateUserTenant(ctx context.Context, userID uuid.UUID, tenantID uuid.UUID, requestorRole string) error
}

type authService struct {
	userRepo    repository.UserRepository
	sessionRepo repository.SessionRepository
	redisClient *repository.RedisClient
	jwtService  *security.JWTService
	logger      *zap.Logger
}

func NewAuthService(
	userRepo repository.UserRepository,
	sessionRepo repository.SessionRepository,
	redisClient *repository.RedisClient,
	jwtService *security.JWTService,
	logger *zap.Logger,
) AuthService {
	return &authService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		redisClient: redisClient,
		jwtService:  jwtService,
		logger:      logger,
	}
}

func (s *authService) Register(ctx context.Context, req *dto.RegisterRequest, userAgent, ipAddress string) (*dto.AuthResponse, error) {
	// PUBLIC REGISTRATION: Only CUSTOMER role allowed
	// ADMIN/STAFF users must be created by SUPER_ADMIN via POST /api/v1/auth/users

	// Check if user already exists
	existingUser, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err == nil && existingUser != nil {
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}
	// If error is not ErrUserNotFound, it's a database error - return it
	if err != nil && !errors.Is(err, repository.ErrUserNotFound) {
		s.logger.Error("Database error checking user existence", zap.Error(err))
		return nil, fmt.Errorf("failed to check user existence")
	}

	// Hash password
	hashedPassword, err := security.HashPassword(req.Password)
	if err != nil {
		s.logger.Error("Failed to hash password", zap.Error(err))
		return nil, fmt.Errorf("failed to process password")
	}

	// Create CUSTOMER user with NO tenant (tenant_id = nil/empty UUID)
	// Customers don't need a tenant - they get linked when making bookings
	user := &model.User{
		ID:           uuid.New(),
		TenantID:     uuid.Nil, // No tenant for customers
		Email:        req.Email,
		PasswordHash: hashedPassword,
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Role:         model.RoleCustomer, // Always CUSTOMER for public registration
		IsActive:     true,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		s.logger.Error("Failed to create user", zap.Error(err))
		return nil, fmt.Errorf("failed to create user")
	}

	s.logger.Info("Customer registered successfully",
		zap.String("user_id", user.ID.String()),
		zap.String("email", user.Email))

	// Generate tokens with session (isRegistration = true, isNewTenant = false)
	return s.generateTokens(ctx, user, userAgent, ipAddress, true, false)
}

func (s *authService) Login(ctx context.Context, req *dto.LoginRequest, userAgent, ipAddress string) (*dto.AuthResponse, error) {
	// Find user
	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, fmt.Errorf("user account is inactive")
	}

	// Verify password
	if !security.VerifyPassword(req.Password, user.PasswordHash) {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Generate tokens with session (isRegistration = false for login, isNewTenant = false)
	return s.generateTokens(ctx, user, userAgent, ipAddress, false, false)
}

func (s *authService) RefreshToken(ctx context.Context, refreshToken string, userAgent, ipAddress string) (*dto.AuthResponse, error) {
	// Find session by refresh token
	session, err := s.sessionRepo.FindByRefreshToken(ctx, refreshToken)
	if err != nil {
		if errors.Is(err, repository.ErrSessionNotFound) {
			return nil, fmt.Errorf("invalid refresh token")
		}
		s.logger.Error("Error finding session", zap.Error(err))
		return nil, fmt.Errorf("failed to validate refresh token")
	}

	// Check if session is revoked
	if session.IsRevoked {
		return nil, fmt.Errorf("session has been revoked")
	}

	// Check if token is expired
	if time.Now().After(session.ExpiresAt) {
		_ = s.sessionRepo.RevokeSession(ctx, session.ID)
		return nil, fmt.Errorf("refresh token expired")
	}

	// Find user
	user, err := s.userRepo.FindByID(ctx, session.UserID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, fmt.Errorf("user not found")
		}
		s.logger.Error("Error finding user", zap.Error(err))
		return nil, fmt.Errorf("failed to find user")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, fmt.Errorf("user account is inactive")
	}

	// Revoke old session (refresh token rotation)
	_ = s.sessionRepo.RevokeSession(ctx, session.ID)

	// Blacklist old access token if we had it (we don't have it here, but in real scenario we might)
	// Generate new tokens with new session (isRegistration = false for refresh, isNewTenant = false)
	return s.generateTokens(ctx, user, userAgent, ipAddress, false, false)
}

func (s *authService) Logout(ctx context.Context, sessionID uuid.UUID, accessToken string) error {
	// Revoke session
	if err := s.sessionRepo.RevokeSession(ctx, sessionID); err != nil {
		s.logger.Error("Failed to revoke session", zap.Error(err))
		return fmt.Errorf("failed to logout")
	}

	// Blacklist access token
	jti, err := s.jwtService.ExtractJTI(accessToken)
	if err == nil {
		// Get token expiry from claims
		claims, err := s.jwtService.ValidateToken(accessToken)
		if err == nil {
			expiry := time.Until(claims.ExpiresAt.Time)
			if expiry > 0 {
				_ = s.redisClient.BlacklistToken(ctx, jti, expiry)
			}
		}
	}

	return nil
}

func (s *authService) GetMe(ctx context.Context, userID uuid.UUID) (*dto.UserResponse, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, fmt.Errorf("user not found")
		}
		s.logger.Error("Error finding user", zap.Error(err))
		return nil, fmt.Errorf("failed to find user")
	}

	return &dto.UserResponse{
		ID:        user.ID.String(),
		TenantID:  user.TenantID.String(),
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Role:      string(user.Role),
		IsActive:  user.IsActive,
	}, nil
}

func (s *authService) ChangePassword(ctx context.Context, userID uuid.UUID, req *dto.ChangePasswordRequest) error {
	// Find user
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return fmt.Errorf("user not found")
		}
		s.logger.Error("Error finding user", zap.Error(err))
		return fmt.Errorf("failed to find user")
	}

	// Verify current password
	if !security.VerifyPassword(req.CurrentPassword, user.PasswordHash) {
		return fmt.Errorf("current password is incorrect")
	}

	// Hash new password
	hashedPassword, err := security.HashPassword(req.NewPassword)
	if err != nil {
		s.logger.Error("Failed to hash password", zap.Error(err))
		return fmt.Errorf("failed to process password")
	}

	// Update password
	if err := s.userRepo.UpdatePassword(ctx, userID, hashedPassword); err != nil {
		s.logger.Error("Failed to update password", zap.Error(err))
		return fmt.Errorf("failed to update password")
	}

	// Revoke all user sessions (force re-login for security)
	_ = s.sessionRepo.RevokeAllUserSessions(ctx, userID)

	return nil
}

func (s *authService) ValidateToken(ctx context.Context, tokenString string) (*security.JWTClaims, error) {
	// Validate token
	claims, err := s.jwtService.ValidateToken(tokenString)
	if err != nil {
		return nil, err
	}

	// Check if token is blacklisted
	jti, err := s.jwtService.ExtractJTI(tokenString)
	if err == nil {
		blacklisted, err := s.redisClient.IsTokenBlacklisted(ctx, jti)
		if err == nil && blacklisted {
			return nil, fmt.Errorf("token has been revoked")
		}
	}

	return claims, nil
}

// CreateUser - SUPER_ADMIN creates a new user (no auto-login, just returns user info)
func (s *authService) CreateUser(ctx context.Context, req *dto.CreateUserRequest, creatorRole string) (*dto.CreateUserResponse, error) {
	// Only SUPER_ADMIN can create users
	if creatorRole != "SUPER_ADMIN" {
		return nil, fmt.Errorf("only SUPER_ADMIN can create users")
	}

	// Check if user already exists
	existingUser, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err == nil && existingUser != nil {
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}
	if err != nil && !errors.Is(err, repository.ErrUserNotFound) {
		s.logger.Error("Database error checking user existence", zap.Error(err))
		return nil, fmt.Errorf("failed to check user existence")
	}

	// Hash password
	hashedPassword, err := security.HashPassword(req.Password)
	if err != nil {
		s.logger.Error("Failed to hash password", zap.Error(err))
		return nil, fmt.Errorf("failed to process password")
	}

	// Create user with empty tenant_id (will be assigned when tenant is created)
	user := &model.User{
		ID:           uuid.New(),
		TenantID:     uuid.Nil, // No tenant yet - will be assigned later
		Email:        req.Email,
		PasswordHash: hashedPassword,
		FirstName:    req.FirstName,
		LastName:     req.LastName,
		Role:         model.Role(req.Role),
		IsActive:     true,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		s.logger.Error("Failed to create user", zap.Error(err))
		return nil, fmt.Errorf("failed to create user")
	}

	s.logger.Info("SUPER_ADMIN created new user",
		zap.String("user_id", user.ID.String()),
		zap.String("email", user.Email),
		zap.String("role", string(user.Role)))

	return &dto.CreateUserResponse{
		Success: true,
		Message: fmt.Sprintf("User %s %s created successfully", user.FirstName, user.LastName),
		User: &dto.UserInfo{
			ID:        user.ID.String(),
			TenantID:  user.TenantID.String(),
			Email:     user.Email,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			Role:      string(user.Role),
			IsActive:  user.IsActive,
		},
	}, nil
}

// ListUsers - SUPER_ADMIN lists users (can filter by role and withoutTenant)
func (s *authService) ListUsers(ctx context.Context, role string, withoutTenant bool, requestorRole string) (*dto.ListUsersResponse, error) {
	// Only SUPER_ADMIN can list users
	if requestorRole != "SUPER_ADMIN" {
		return nil, fmt.Errorf("only SUPER_ADMIN can list users")
	}

	users, total, err := s.userRepo.FindAllUsers(ctx, role, withoutTenant)
	if err != nil {
		s.logger.Error("Failed to list users", zap.Error(err))
		return nil, fmt.Errorf("failed to list users")
	}

	// Convert to DTOs (without password hash)
	var userDTOs []*dto.UserInfo
	for _, u := range users {
		userDTOs = append(userDTOs, &dto.UserInfo{
			ID:        u.ID.String(),
			TenantID:  u.TenantID.String(),
			Email:     u.Email,
			FirstName: u.FirstName,
			LastName:  u.LastName,
			Role:      string(u.Role),
			IsActive:  u.IsActive,
		})
	}

	return &dto.ListUsersResponse{
		Users: userDTOs,
		Total: total,
	}, nil
}

func (s *authService) generateTokens(ctx context.Context, user *model.User, userAgent, ipAddress string, isRegistration bool, isNewTenant bool) (*dto.AuthResponse, error) {
	// Create new session
	sessionID := uuid.New()
	refreshToken := uuid.New().String()
	refreshTokenExpiry := time.Now().Add(7 * 24 * time.Hour) // 7 days

	session := &model.Session{
		ID:           sessionID,
		UserID:       user.ID,
		RefreshToken: refreshToken,
		UserAgent:    userAgent,
		IPAddress:    ipAddress,
		ExpiresAt:    refreshTokenExpiry,
		IsRevoked:    false,
	}

	if err := s.sessionRepo.Create(ctx, session); err != nil {
		s.logger.Error("Failed to create session", zap.Error(err))
		return nil, fmt.Errorf("failed to create session")
	}

	// Generate access token with all claims
	accessToken, err := s.jwtService.GenerateAccessToken(user, sessionID)
	if err != nil {
		s.logger.Error("Failed to generate access token", zap.Error(err))
		return nil, fmt.Errorf("failed to generate access token")
	}

	// Generate professional, role-based and context-aware message
	message := s.generateWelcomeMessage(user, isRegistration, isNewTenant)

	return &dto.AuthResponse{
		Success:      true,
		Message:      message,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    900, // 15 minutes in seconds
		User: &dto.UserInfo{
			ID:        user.ID.String(),
			TenantID:  user.TenantID.String(),
			Email:     user.Email,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			Role:      string(user.Role),
			IsActive:  user.IsActive,
		},
	}, nil
}

// UpdateUserTenant - SUPER_ADMIN updates user's tenant_id (called when creating tenant for a user)
func (s *authService) UpdateUserTenant(ctx context.Context, userID uuid.UUID, tenantID uuid.UUID, requestorRole string) error {
	// Only SUPER_ADMIN can update user's tenant
	if requestorRole != "SUPER_ADMIN" {
		return fmt.Errorf("only SUPER_ADMIN can update user's tenant")
	}

	// Update user's tenant_id
	if err := s.userRepo.UpdateTenantID(ctx, userID, tenantID); err != nil {
		s.logger.Error("Failed to update user's tenant_id",
			zap.String("user_id", userID.String()),
			zap.String("tenant_id", tenantID.String()),
			zap.Error(err))
		return fmt.Errorf("failed to update user's tenant")
	}

	s.logger.Info("User's tenant_id updated successfully",
		zap.String("user_id", userID.String()),
		zap.String("tenant_id", tenantID.String()))

	return nil
}

// generateWelcomeMessage creates professional, role-based messages
func (s *authService) generateWelcomeMessage(user *model.User, isRegistration bool, isNewTenant bool) string {
	fullName := fmt.Sprintf("%s %s", user.FirstName, user.LastName)
	tenantRef := fmt.Sprintf("Organization %s", user.TenantID.String()[:8]) // Short tenant ID for display

	if isRegistration {
		// Registration messages
		if isNewTenant {
			// User created a new organization (ADMIN)
			switch user.Role {
			case model.RoleAdmin:
				return fmt.Sprintf("Welcome, %s! You have successfully created your organization and been assigned the Administrator role. You now have full access to manage your organization.", fullName)
			default:
				return fmt.Sprintf("Welcome, %s! Your account has been created successfully.", fullName)
			}
		} else {
			// User joined via invitation (with tenant_id)
			switch user.Role {
			case model.RoleAdmin:
				return fmt.Sprintf("Welcome, %s! You have successfully joined %s as an Administrator. You have full access to manage the organization.", fullName, tenantRef)
			case model.RoleStaff:
				return fmt.Sprintf("Welcome, %s! You have successfully joined %s as a Staff member. You can manage bookings and queue operations.", fullName, tenantRef)
			case model.RoleCustomer:
				return fmt.Sprintf("Welcome, %s! You have successfully joined %s. You can now make bookings and view your booking status.", fullName, tenantRef)
			default:
				return fmt.Sprintf("Welcome, %s! You have successfully joined %s.", fullName, tenantRef)
			}
		}
	} else {
		// Login messages (role-based)
		switch user.Role {
		case model.RoleAdmin:
			return fmt.Sprintf("Welcome back, %s! You are logged in as Administrator of %s. You have full access to manage your organization.", fullName, tenantRef)
		case model.RoleStaff:
			return fmt.Sprintf("Welcome back, %s! You are logged in as Staff member of %s. You can manage bookings and queue operations.", fullName, tenantRef)
		case model.RoleCustomer:
			return fmt.Sprintf("Welcome back, %s! You are logged in to %s. You can make bookings and view your booking status.", fullName, tenantRef)
		default:
			return fmt.Sprintf("Welcome back, %s! You have successfully logged in.", fullName)
		}
	}
}
