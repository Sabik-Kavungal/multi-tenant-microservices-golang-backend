package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/saas-platform/microservices/tenant-service/internal/dto"
	"github.com/saas-platform/microservices/tenant-service/internal/model"
	"github.com/saas-platform/microservices/tenant-service/internal/repository"
	"github.com/saas-platform/microservices/tenant-service/internal/security"
)

type TenantService interface {
	CreateTenant(ctx context.Context, req *dto.CreateTenantRequest, authenticatedUserID uuid.UUID, userRole string) (*dto.TenantResponse, error)
	GetTenant(ctx context.Context, tenantID uuid.UUID) (*dto.TenantResponse, error)
	ListAllTenants(ctx context.Context, page, pageSize int, status string, userRole string) (*dto.TenantListResponse, error)
	UpdateTenant(ctx context.Context, tenantID uuid.UUID, req *dto.UpdateTenantRequest, userID uuid.UUID, userRole string) error
	DeleteTenant(ctx context.Context, tenantID uuid.UUID, userID uuid.UUID, userRole string) error
	ActivateTenant(ctx context.Context, tenantID uuid.UUID, userID uuid.UUID, userRole string) error
	SuspendTenant(ctx context.Context, tenantID uuid.UUID, userID uuid.UUID, userRole string) error

	GetSettings(ctx context.Context, tenantID uuid.UUID) (*dto.TenantSettingsResponse, error)
	UpdateSettings(ctx context.Context, tenantID uuid.UUID, req *dto.TenantSettingsRequest, userID uuid.UUID, userRole string) error

	GetWorkingHours(ctx context.Context, tenantID uuid.UUID) ([]*dto.WorkingHoursResponse, error)
	UpdateWorkingHours(ctx context.Context, tenantID uuid.UUID, req *dto.UpdateWorkingHoursRequest) error

	CreateHoliday(ctx context.Context, tenantID uuid.UUID, req *dto.CreateHolidayRequest) (*dto.HolidayResponse, error)
	GetHolidays(ctx context.Context, tenantID uuid.UUID) ([]*dto.HolidayResponse, error)
	DeleteHoliday(ctx context.Context, tenantID uuid.UUID, holidayID uuid.UUID) error

	CreateStaff(ctx context.Context, tenantID uuid.UUID, req *dto.CreateStaffRequest) (*dto.StaffResponse, error)
	GetStaff(ctx context.Context, tenantID uuid.UUID) ([]*dto.StaffResponse, error)
	UpdateStaff(ctx context.Context, tenantID uuid.UUID, staffID uuid.UUID, req *dto.UpdateStaffRequest, userID uuid.UUID, userRole string) error
	DeleteStaff(ctx context.Context, tenantID uuid.UUID, staffID uuid.UUID, userID uuid.UUID, userRole string) error
}

type tenantService struct {
	tenantRepo       repository.TenantRepository
	settingsRepo     repository.TenantSettingsRepository
	workingHoursRepo repository.WorkingHoursRepository
	holidayRepo      repository.HolidayRepository
	staffRepo        repository.StaffRepository
	userRepo         repository.UserRepository
	logger           *zap.Logger
}

func NewTenantService(
	tenantRepo repository.TenantRepository,
	settingsRepo repository.TenantSettingsRepository,
	workingHoursRepo repository.WorkingHoursRepository,
	holidayRepo repository.HolidayRepository,
	staffRepo repository.StaffRepository,
	userRepo repository.UserRepository,
	logger *zap.Logger,
) TenantService {
	return &tenantService{
		tenantRepo:       tenantRepo,
		settingsRepo:     settingsRepo,
		workingHoursRepo: workingHoursRepo,
		holidayRepo:      holidayRepo,
		staffRepo:        staffRepo,
		userRepo:         userRepo,
		logger:           logger,
	}
}

func (s *tenantService) CreateTenant(ctx context.Context, req *dto.CreateTenantRequest, authenticatedUserID uuid.UUID, userRole string) (*dto.TenantResponse, error) {
	// Parse owner_user_id from request
	requestOwnerID, err := uuid.Parse(req.OwnerUserID)
	if err != nil {
		return nil, fmt.Errorf("invalid owner_user_id: %w", err)
	}

	// Determine the actual owner based on role
	var ownerUserID uuid.UUID
	if userRole == "SUPER_ADMIN" {
		// SUPER_ADMIN can create tenant for any user
		ownerUserID = requestOwnerID
		s.logger.Info("SUPER_ADMIN creating tenant for user",
			zap.String("owner_user_id", ownerUserID.String()),
			zap.String("admin_user_id", authenticatedUserID.String()))
	} else {
		// Regular user can only create tenant for themselves
		if requestOwnerID != authenticatedUserID {
			return nil, fmt.Errorf("owner_user_id must match authenticated user")
		}
		ownerUserID = authenticatedUserID
	}

	tenantType := model.TenantType(req.Type)
	if !isValidTenantType(tenantType) {
		return nil, fmt.Errorf("invalid tenant type: %s", req.Type)
	}

	tenant := &model.Tenant{
		ID:          uuid.New(),
		Name:        req.Name,
		Type:        tenantType,
		OwnerUserID: ownerUserID,
		Status:      model.TenantStatusActive,
		Timezone:    req.Timezone,
	}

	if err := s.tenantRepo.Create(ctx, tenant); err != nil {
		s.logger.Error("Failed to create tenant", zap.Error(err))
		return nil, fmt.Errorf("failed to create tenant")
	}

	// Create default settings
	defaultSettings := &model.TenantSettings{
		TenantID:                  tenant.ID,
		MaxDailyBookings:          nil,
		AllowWalkins:              boolPtr(false),
		CancellationWindowMinutes: intPtr(30),
		QueueEnabled:              boolPtr(true),
		AutoAssignStaff:           boolPtr(false),
	}

	if err := s.settingsRepo.Create(ctx, defaultSettings); err != nil {
		s.logger.Warn("Failed to create default settings", zap.Error(err))
		// Non-fatal, continue
	}

	// Create staff entry for owner as ADMIN
	staff := &model.TenantStaff{
		ID:          uuid.New(),
		TenantID:    tenant.ID,
		UserID:      ownerUserID,
		Designation: "ADMIN",
		IsActive:    true,
	}

	if err := s.staffRepo.Create(ctx, staff); err != nil {
		s.logger.Warn("Failed to create owner staff entry", zap.Error(err))
		// Non-fatal, continue
	}

	return s.tenantToDTO(tenant), nil
}

func (s *tenantService) GetTenant(ctx context.Context, tenantID uuid.UUID) (*dto.TenantResponse, error) {
	tenant, err := s.tenantRepo.FindByID(ctx, tenantID)
	if err != nil {
		if errors.Is(err, repository.ErrTenantNotFound) {
			return nil, fmt.Errorf("tenant not found")
		}
		s.logger.Error("Failed to get tenant", zap.Error(err))
		return nil, fmt.Errorf("failed to get tenant")
	}

	return s.tenantToDTO(tenant), nil
}

func (s *tenantService) ListAllTenants(ctx context.Context, page, pageSize int, status string, userRole string) (*dto.TenantListResponse, error) {
	// Allow SUPER_ADMIN and CUSTOMER to list tenants
	// CUSTOMER needs to browse businesses to make bookings
	if userRole != "SUPER_ADMIN" && userRole != "CUSTOMER" {
		return nil, fmt.Errorf("only SUPER_ADMIN and CUSTOMER can list tenants")
	}

	// For CUSTOMER, default to showing only ACTIVE tenants if no status filter is provided
	if userRole == "CUSTOMER" && status == "" {
		status = "ACTIVE"
	}

	// Validate and set defaults
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	tenants, total, err := s.tenantRepo.FindAll(ctx, page, pageSize, status)
	if err != nil {
		s.logger.Error("Failed to list tenants", zap.Error(err))
		return nil, fmt.Errorf("failed to list tenants")
	}

	// Convert to DTOs
	var tenantDTOs []*dto.TenantResponse
	for _, t := range tenants {
		tenantDTOs = append(tenantDTOs, s.tenantToDTO(t))
	}

	// Calculate total pages
	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	return &dto.TenantListResponse{
		Tenants:    tenantDTOs,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

func (s *tenantService) UpdateTenant(ctx context.Context, tenantID uuid.UUID, req *dto.UpdateTenantRequest, userID uuid.UUID, userRole string) error {
	// Only ADMIN or SUPER_ADMIN can update tenant
	if userRole != "ADMIN" && userRole != "SUPER_ADMIN" {
		return fmt.Errorf("only ADMIN can update tenant")
	}

	tenant, err := s.tenantRepo.FindByID(ctx, tenantID)
	if err != nil {
		if errors.Is(err, repository.ErrTenantNotFound) {
			return fmt.Errorf("tenant not found")
		}
		s.logger.Error("Failed to get tenant", zap.Error(err))
		return fmt.Errorf("failed to get tenant")
	}

	// SUPER_ADMIN can update any tenant, ADMIN must be staff of the tenant
	if userRole != "SUPER_ADMIN" {
		// Check if user is staff/admin for this tenant
		_, err = s.staffRepo.FindByUserIDAndTenantID(ctx, userID, tenantID)
		if err != nil && errors.Is(err, repository.ErrStaffNotFound) {
			return fmt.Errorf("user is not authorized for this tenant")
		}
	}

	// Update fields
	if req.Name != nil {
		tenant.Name = *req.Name
	}
	if req.Type != nil {
		tenantType := model.TenantType(*req.Type)
		if !isValidTenantType(tenantType) {
			return fmt.Errorf("invalid tenant type: %s", *req.Type)
		}
		tenant.Type = tenantType
	}
	if req.Status != nil {
		status := model.TenantStatus(*req.Status)
		if status != model.TenantStatusActive && status != model.TenantStatusSuspended {
			return fmt.Errorf("invalid status: %s", *req.Status)
		}
		tenant.Status = status
	}
	if req.Timezone != nil {
		tenant.Timezone = *req.Timezone
	}

	if err := s.tenantRepo.Update(ctx, tenant); err != nil {
		s.logger.Error("Failed to update tenant", zap.Error(err))
		return fmt.Errorf("failed to update tenant")
	}

	return nil
}

func (s *tenantService) DeleteTenant(ctx context.Context, tenantID uuid.UUID, userID uuid.UUID, userRole string) error {
	// Only ADMIN or SUPER_ADMIN can delete tenant
	if userRole != "ADMIN" && userRole != "SUPER_ADMIN" {
		return fmt.Errorf("only ADMIN can delete tenant")
	}

	tenant, err := s.tenantRepo.FindByID(ctx, tenantID)
	if err != nil {
		if errors.Is(err, repository.ErrTenantNotFound) {
			return fmt.Errorf("tenant not found")
		}
		return fmt.Errorf("failed to get tenant")
	}

	// SUPER_ADMIN can delete any tenant
	if userRole != "SUPER_ADMIN" {
		// Verify user is owner or admin staff
		if tenant.OwnerUserID != userID {
			staff, err := s.staffRepo.FindByUserIDAndTenantID(ctx, userID, tenantID)
			if err != nil || staff.Designation != "ADMIN" {
				return fmt.Errorf("only owner or ADMIN can delete tenant")
			}
		}
	}

	if err := s.tenantRepo.SoftDelete(ctx, tenantID); err != nil {
		s.logger.Error("Failed to delete tenant", zap.Error(err))
		return fmt.Errorf("failed to delete tenant")
	}

	return nil
}

func (s *tenantService) ActivateTenant(ctx context.Context, tenantID uuid.UUID, userID uuid.UUID, userRole string) error {
	if userRole != "ADMIN" && userRole != "SUPER_ADMIN" {
		return fmt.Errorf("only ADMIN can activate tenant")
	}

	// SUPER_ADMIN can activate any tenant
	if userRole == "SUPER_ADMIN" {
		if err := s.tenantRepo.UpdateStatus(ctx, tenantID, model.TenantStatusActive); err != nil {
			s.logger.Error("Failed to activate tenant", zap.Error(err))
			return fmt.Errorf("failed to activate tenant")
		}
		return nil
	}

	_, err := s.staffRepo.FindByUserIDAndTenantID(ctx, userID, tenantID)
	if err != nil && errors.Is(err, repository.ErrStaffNotFound) {
		return fmt.Errorf("user is not authorized for this tenant")
	}

	if err := s.tenantRepo.UpdateStatus(ctx, tenantID, model.TenantStatusActive); err != nil {
		s.logger.Error("Failed to activate tenant", zap.Error(err))
		return fmt.Errorf("failed to activate tenant")
	}

	return nil
}

func (s *tenantService) SuspendTenant(ctx context.Context, tenantID uuid.UUID, userID uuid.UUID, userRole string) error {
	if userRole != "ADMIN" && userRole != "SUPER_ADMIN" {
		return fmt.Errorf("only ADMIN can suspend tenant")
	}

	// SUPER_ADMIN can suspend any tenant
	if userRole != "SUPER_ADMIN" {
		_, err := s.staffRepo.FindByUserIDAndTenantID(ctx, userID, tenantID)
		if err != nil && errors.Is(err, repository.ErrStaffNotFound) {
			return fmt.Errorf("user is not authorized for this tenant")
		}
	}

	if err := s.tenantRepo.UpdateStatus(ctx, tenantID, model.TenantStatusSuspended); err != nil {
		s.logger.Error("Failed to suspend tenant", zap.Error(err))
		return fmt.Errorf("failed to suspend tenant")
	}

	return nil
}

func (s *tenantService) GetSettings(ctx context.Context, tenantID uuid.UUID) (*dto.TenantSettingsResponse, error) {
	settings, err := s.settingsRepo.FindByTenantID(ctx, tenantID)
	if err != nil {
		if errors.Is(err, repository.ErrSettingsNotFound) {
			// Return default settings if not found
			return &dto.TenantSettingsResponse{
				TenantID:                  tenantID.String(),
				MaxDailyBookings:          nil,
				AllowWalkins:              boolPtr(false),
				CancellationWindowMinutes: intPtr(30),
				QueueEnabled:              boolPtr(true),
				AutoAssignStaff:           boolPtr(false),
			}, nil
		}
		s.logger.Error("Failed to get settings", zap.Error(err))
		return nil, fmt.Errorf("failed to get settings")
	}

	return &dto.TenantSettingsResponse{
		TenantID:                  settings.TenantID.String(),
		MaxDailyBookings:          settings.MaxDailyBookings,
		AllowWalkins:              settings.AllowWalkins,
		CancellationWindowMinutes: settings.CancellationWindowMinutes,
		QueueEnabled:              settings.QueueEnabled,
		AutoAssignStaff:           settings.AutoAssignStaff,
	}, nil
}

func (s *tenantService) UpdateSettings(ctx context.Context, tenantID uuid.UUID, req *dto.TenantSettingsRequest, userID uuid.UUID, userRole string) error {
	// Only ADMIN or SUPER_ADMIN can update settings
	if userRole != "ADMIN" && userRole != "SUPER_ADMIN" {
		return fmt.Errorf("only ADMIN can update tenant settings")
	}

	// SUPER_ADMIN can update any tenant settings
	if userRole != "SUPER_ADMIN" {
		_, err := s.staffRepo.FindByUserIDAndTenantID(ctx, userID, tenantID)
		if err != nil && errors.Is(err, repository.ErrStaffNotFound) {
			return fmt.Errorf("user is not authorized for this tenant")
		}
	}

	settings, err := s.settingsRepo.FindByTenantID(ctx, tenantID)
	if err != nil {
		if errors.Is(err, repository.ErrSettingsNotFound) {
			// Create if not exists
			settings = &model.TenantSettings{
				TenantID: tenantID,
			}
		} else {
			s.logger.Error("Failed to get settings", zap.Error(err))
			return fmt.Errorf("failed to get settings")
		}
	}

	// Update fields
	if req.MaxDailyBookings != nil {
		settings.MaxDailyBookings = req.MaxDailyBookings
	}
	if req.AllowWalkins != nil {
		settings.AllowWalkins = req.AllowWalkins
	}
	if req.CancellationWindowMinutes != nil {
		settings.CancellationWindowMinutes = req.CancellationWindowMinutes
	}
	if req.QueueEnabled != nil {
		settings.QueueEnabled = req.QueueEnabled
	}
	if req.AutoAssignStaff != nil {
		settings.AutoAssignStaff = req.AutoAssignStaff
	}

	if settings.TenantID == uuid.Nil {
		if err := s.settingsRepo.Create(ctx, settings); err != nil {
			s.logger.Error("Failed to create settings", zap.Error(err))
			return fmt.Errorf("failed to create settings")
		}
	} else {
		if err := s.settingsRepo.Update(ctx, settings); err != nil {
			s.logger.Error("Failed to update settings", zap.Error(err))
			return fmt.Errorf("failed to update settings")
		}
	}

	return nil
}

func (s *tenantService) GetWorkingHours(ctx context.Context, tenantID uuid.UUID) ([]*dto.WorkingHoursResponse, error) {
	hours, err := s.workingHoursRepo.FindByTenantID(ctx, tenantID)
	if err != nil {
		s.logger.Error("Failed to get working hours", zap.Error(err))
		return nil, fmt.Errorf("failed to get working hours")
	}

	var result []*dto.WorkingHoursResponse
	for _, h := range hours {
		result = append(result, &dto.WorkingHoursResponse{
			ID:        h.ID.String(),
			TenantID:  h.TenantID.String(),
			DayOfWeek: h.DayOfWeek,
			OpenTime:  h.OpenTime,
			CloseTime: h.CloseTime,
			IsClosed:  h.IsClosed,
		})
	}

	return result, nil
}

func (s *tenantService) UpdateWorkingHours(ctx context.Context, tenantID uuid.UUID, req *dto.UpdateWorkingHoursRequest) error {
	s.logger.Info("Starting update working hours", zap.String("tenant_id", tenantID.String()), zap.Int("hours_count", len(req.Hours)))

	// Validate days are unique
	dayMap := make(map[int]bool)
	for i, hour := range req.Hours {
		// Validate day_of_week is not nil
		if hour.DayOfWeek == nil {
			s.logger.Warn("Missing day_of_week", zap.Int("index", i))
			return fmt.Errorf("day_of_week is required")
		}

		dayOfWeek := *hour.DayOfWeek
		if dayOfWeek < 0 || dayOfWeek > 6 {
			s.logger.Warn("Invalid day_of_week range", zap.Int("day_of_week", dayOfWeek))
			return fmt.Errorf("day_of_week must be between 0 and 6, got: %d", dayOfWeek)
		}

		if dayMap[dayOfWeek] {
			s.logger.Warn("Duplicate day_of_week", zap.Int("day_of_week", dayOfWeek))
			return fmt.Errorf("duplicate day_of_week: %d", dayOfWeek)
		}
		dayMap[dayOfWeek] = true

		// Validate time format if provided
		if !hour.IsClosed && (hour.OpenTime == nil || hour.CloseTime == nil) {
			s.logger.Warn("Missing times for open day", zap.Int("day_of_week", dayOfWeek))
			return fmt.Errorf("open_time and close_time required when not closed for day %d", dayOfWeek)
		}
	}

	s.logger.Info("Validation passed, starting database upserts", zap.String("tenant_id", tenantID.String()))

	// Upsert each working hour
	for i, hour := range req.Hours {
		dayOfWeek := *hour.DayOfWeek // Already validated above
		h := &model.TenantWorkingHours{
			ID:        uuid.New(),
			TenantID:  tenantID,
			DayOfWeek: dayOfWeek,
			IsClosed:  hour.IsClosed,
			OpenTime:  hour.OpenTime,
			CloseTime: hour.CloseTime,
		}

		s.logger.Debug("Upserting working hour", zap.String("tenant_id", tenantID.String()), zap.Int("day_of_week", dayOfWeek), zap.Int("index", i))
		if err := s.workingHoursRepo.Upsert(ctx, h); err != nil {
			s.logger.Error("Failed to upsert working hour", zap.String("tenant_id", tenantID.String()), zap.Int("day_of_week", dayOfWeek), zap.Error(err))
			return fmt.Errorf("failed to update working hours: %w", err)
		}
		s.logger.Debug("Successfully upserted working hour", zap.String("tenant_id", tenantID.String()), zap.Int("day_of_week", dayOfWeek))
	}

	s.logger.Info("Successfully updated all working hours", zap.String("tenant_id", tenantID.String()))
	return nil
}

func (s *tenantService) CreateHoliday(ctx context.Context, tenantID uuid.UUID, req *dto.CreateHolidayRequest) (*dto.HolidayResponse, error) {
	holidayDate, err := time.Parse("2006-01-02", req.HolidayDate)
	if err != nil {
		return nil, fmt.Errorf("invalid date format, expected YYYY-MM-DD: %w", err)
	}

	// Check if holiday already exists
	_, err = s.holidayRepo.FindByDate(ctx, tenantID, holidayDate)
	if err == nil {
		return nil, fmt.Errorf("holiday already exists for this date")
	}

	holiday := &model.TenantHoliday{
		ID:          uuid.New(),
		TenantID:    tenantID,
		HolidayDate: holidayDate,
		Reason:      req.Reason,
	}

	if err := s.holidayRepo.Create(ctx, holiday); err != nil {
		s.logger.Error("Failed to create holiday", zap.Error(err))
		return nil, fmt.Errorf("failed to create holiday")
	}

	return &dto.HolidayResponse{
		ID:          holiday.ID.String(),
		TenantID:    holiday.TenantID.String(),
		HolidayDate: holiday.HolidayDate,
		Reason:      holiday.Reason,
	}, nil
}

func (s *tenantService) GetHolidays(ctx context.Context, tenantID uuid.UUID) ([]*dto.HolidayResponse, error) {
	holidays, err := s.holidayRepo.FindByTenantID(ctx, tenantID)
	if err != nil {
		s.logger.Error("Failed to get holidays", zap.Error(err))
		return nil, fmt.Errorf("failed to get holidays")
	}

	var result []*dto.HolidayResponse
	for _, h := range holidays {
		result = append(result, &dto.HolidayResponse{
			ID:          h.ID.String(),
			TenantID:    h.TenantID.String(),
			HolidayDate: h.HolidayDate,
			Reason:      h.Reason,
		})
	}

	return result, nil
}

func (s *tenantService) DeleteHoliday(ctx context.Context, tenantID uuid.UUID, holidayID uuid.UUID) error {
	holiday, err := s.holidayRepo.FindByID(ctx, holidayID)
	if err != nil {
		if errors.Is(err, repository.ErrHolidayNotFound) {
			return fmt.Errorf("holiday not found")
		}
		return fmt.Errorf("failed to get holiday")
	}

	if holiday.TenantID != tenantID {
		return fmt.Errorf("holiday does not belong to this tenant")
	}

	if err := s.holidayRepo.Delete(ctx, holidayID); err != nil {
		s.logger.Error("Failed to delete holiday", zap.Error(err))
		return fmt.Errorf("failed to delete holiday")
	}

	return nil
}

func (s *tenantService) CreateStaff(ctx context.Context, tenantID uuid.UUID, req *dto.CreateStaffRequest) (*dto.StaffResponse, error) {
	var userID uuid.UUID

	if strings.TrimSpace(req.UserID) != "" {
		// Mode 1: Existing user — use provided user_id
		var err error
		userID, err = uuid.Parse(req.UserID)
		if err != nil {
			return nil, fmt.Errorf("invalid user_id: %w", err)
		}
	} else {
		// Mode 2: Create user then staff — same pattern as tenant create (owner → staff)
		// Validate create-user fields
		email := strings.TrimSpace(req.Email)
		password := strings.TrimSpace(req.Password)
		firstName := strings.TrimSpace(req.FirstName)
		lastName := strings.TrimSpace(req.LastName)
		if email == "" || password == "" || firstName == "" || lastName == "" {
			return nil, fmt.Errorf("when creating new user: email, password, first_name, and last_name are required")
		}

		// Role = designation (ADMIN or STAFF)
		role := req.Designation

		_, err := s.userRepo.FindByEmail(ctx, email)
		if err == nil {
			return nil, fmt.Errorf("user with email %s already exists", email)
		}
		if !errors.Is(err, repository.ErrUserNotFound) {
			s.logger.Error("Failed to check user by email", zap.Error(err))
			return nil, fmt.Errorf("failed to check user")
		}

		hashedPassword, err := security.HashPassword(password)
		if err != nil {
			s.logger.Error("Failed to hash password", zap.Error(err))
			return nil, fmt.Errorf("failed to process password")
		}

		user := &model.User{
			ID:           uuid.New(),
			TenantID:     tenantID,
			Email:        email,
			PasswordHash: hashedPassword,
			FirstName:    firstName,
			LastName:     lastName,
			Role:         role,
			IsActive:     true,
		}
		if err := s.userRepo.Create(ctx, user); err != nil {
			s.logger.Error("Failed to create user for staff", zap.Error(err))
			return nil, fmt.Errorf("failed to create user")
		}
		userID = user.ID
		s.logger.Info("Created user for staff", zap.String("user_id", userID.String()), zap.String("email", email), zap.String("role", role))
	}

	// Check if staff already exists
	_, err := s.staffRepo.FindByUserIDAndTenantID(ctx, userID, tenantID)
	if err == nil {
		return nil, fmt.Errorf("staff already exists for this tenant")
	}
	if err != nil && !errors.Is(err, repository.ErrStaffNotFound) {
		s.logger.Error("Failed to check staff", zap.Error(err))
		return nil, fmt.Errorf("failed to create staff")
	}

	staff := &model.TenantStaff{
		ID:          uuid.New(),
		TenantID:    tenantID,
		UserID:      userID,
		Designation: req.Designation,
		IsActive:    true,
	}

	if err := s.staffRepo.Create(ctx, staff); err != nil {
		s.logger.Error("Failed to create staff", zap.Error(err))
		return nil, fmt.Errorf("failed to create staff")
	}

	return &dto.StaffResponse{
		ID:          staff.ID.String(),
		TenantID:    staff.TenantID.String(),
		UserID:      staff.UserID.String(),
		Designation: staff.Designation,
		IsActive:    staff.IsActive,
		JoinedAt:    staff.JoinedAt,
	}, nil
}

func (s *tenantService) GetStaff(ctx context.Context, tenantID uuid.UUID) ([]*dto.StaffResponse, error) {
	staff, err := s.staffRepo.FindByTenantID(ctx, tenantID)
	if err != nil {
		s.logger.Error("Failed to get staff", zap.Error(err))
		return nil, fmt.Errorf("failed to get staff")
	}

	var result []*dto.StaffResponse
	for _, s := range staff {
		result = append(result, &dto.StaffResponse{
			ID:          s.ID.String(),
			TenantID:    s.TenantID.String(),
			UserID:      s.UserID.String(),
			Designation: s.Designation,
			IsActive:    s.IsActive,
			JoinedAt:    s.JoinedAt,
		})
	}

	return result, nil
}

func (s *tenantService) UpdateStaff(ctx context.Context, tenantID uuid.UUID, staffID uuid.UUID, req *dto.UpdateStaffRequest, userID uuid.UUID, userRole string) error {
	// Only ADMIN can update staff
	if userRole != "ADMIN" {
		return fmt.Errorf("only ADMIN can update staff")
	}

	staff, err := s.staffRepo.FindByID(ctx, staffID)
	if err != nil {
		if errors.Is(err, repository.ErrStaffNotFound) {
			return fmt.Errorf("staff not found")
		}
		return fmt.Errorf("failed to get staff")
	}

	if staff.TenantID != tenantID {
		return fmt.Errorf("staff does not belong to this tenant")
	}

	// Verify user is authorized for this tenant
	_, err = s.staffRepo.FindByUserIDAndTenantID(ctx, userID, tenantID)
	if err != nil && errors.Is(err, repository.ErrStaffNotFound) {
		return fmt.Errorf("user is not authorized for this tenant")
	}

	if req.Designation != nil {
		staff.Designation = *req.Designation
	}
	if req.IsActive != nil {
		staff.IsActive = *req.IsActive
	}

	if err := s.staffRepo.Update(ctx, staff); err != nil {
		s.logger.Error("Failed to update staff", zap.Error(err))
		return fmt.Errorf("failed to update staff")
	}

	return nil
}

func (s *tenantService) DeleteStaff(ctx context.Context, tenantID uuid.UUID, staffID uuid.UUID, userID uuid.UUID, userRole string) error {
	// Only ADMIN can delete staff
	if userRole != "ADMIN" {
		return fmt.Errorf("only ADMIN can delete staff")
	}

	staff, err := s.staffRepo.FindByID(ctx, staffID)
	if err != nil {
		if errors.Is(err, repository.ErrStaffNotFound) {
			return fmt.Errorf("staff not found")
		}
		return fmt.Errorf("failed to get staff")
	}

	if staff.TenantID != tenantID {
		return fmt.Errorf("staff does not belong to this tenant")
	}

	// Verify user is authorized for this tenant
	_, err = s.staffRepo.FindByUserIDAndTenantID(ctx, userID, tenantID)
	if err != nil && errors.Is(err, repository.ErrStaffNotFound) {
		return fmt.Errorf("user is not authorized for this tenant")
	}

	if err := s.staffRepo.Delete(ctx, staffID); err != nil {
		s.logger.Error("Failed to delete staff", zap.Error(err))
		return fmt.Errorf("failed to delete staff")
	}

	return nil
}

// Helper functions

func (s *tenantService) tenantToDTO(tenant *model.Tenant) *dto.TenantResponse {
	return &dto.TenantResponse{
		ID:          tenant.ID.String(),
		Name:        tenant.Name,
		Type:        string(tenant.Type),
		OwnerUserID: tenant.OwnerUserID.String(),
		Status:      string(tenant.Status),
		Timezone:    tenant.Timezone,
		CreatedAt:   tenant.CreatedAt,
		UpdatedAt:   tenant.UpdatedAt,
	}
}

func isValidTenantType(t model.TenantType) bool {
	return t == model.TenantTypeClinic ||
		t == model.TenantTypeRestaurant ||
		t == model.TenantTypeSalon ||
		t == model.TenantTypeOther
}

func boolPtr(b bool) *bool {
	return &b
}

func intPtr(i int) *int {
	return &i
}
