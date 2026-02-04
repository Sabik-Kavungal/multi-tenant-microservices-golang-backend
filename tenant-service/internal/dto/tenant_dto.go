package dto

import (
	"time"
)

// ErrorResponse represents a standardized error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// CreateTenantRequest represents the request to create a tenant
// owner_user_id:
//   - ADMIN: Optional (auto-set to authenticated user's ID)
//   - SUPER_ADMIN: Required (specify which ADMIN user will own the tenant)
type CreateTenantRequest struct {
	Name        string `json:"name" binding:"required,min=1,max=255"`
	Type        string `json:"type" binding:"required,oneof=CLINIC RESTAURANT SALON OTHER"`
	OwnerUserID string `json:"owner_user_id,omitempty" binding:"omitempty,uuid"` // Optional for ADMIN, required for SUPER_ADMIN
	Timezone    string `json:"timezone" binding:"required"`
}

// UpdateTenantRequest represents the request to update a tenant
type UpdateTenantRequest struct {
	Name     *string `json:"name,omitempty" binding:"omitempty,min=1,max=255"`
	Type     *string `json:"type,omitempty" binding:"omitempty,oneof=CLINIC RESTAURANT SALON OTHER"`
	Status   *string `json:"status,omitempty" binding:"omitempty,oneof=ACTIVE SUSPENDED"`
	Timezone *string `json:"timezone,omitempty"`
}

// TenantResponse represents a tenant in API responses
type TenantResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	OwnerUserID string    `json:"owner_user_id"`
	Status      string    `json:"status"`
	Timezone    string    `json:"timezone"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TenantListResponse represents paginated list of tenants (SUPER_ADMIN only)
type TenantListResponse struct {
	Tenants    []*TenantResponse `json:"tenants"`
	Total      int64             `json:"total"`
	Page       int               `json:"page"`
	PageSize   int               `json:"page_size"`
	TotalPages int               `json:"total_pages"`
}

// TenantSettingsRequest represents the request to update tenant settings
type TenantSettingsRequest struct {
	MaxDailyBookings          *int  `json:"max_daily_bookings,omitempty" binding:"omitempty,min=1"`
	AllowWalkins              *bool `json:"allow_walkins,omitempty"`
	CancellationWindowMinutes *int  `json:"cancellation_window_minutes,omitempty" binding:"omitempty,min=0"`
	QueueEnabled              *bool `json:"queue_enabled,omitempty"`
	AutoAssignStaff           *bool `json:"auto_assign_staff,omitempty"`
}

// TenantSettingsResponse represents tenant settings in API responses
type TenantSettingsResponse struct {
	TenantID                  string `json:"tenant_id"`
	MaxDailyBookings          *int   `json:"max_daily_bookings"`
	AllowWalkins              *bool  `json:"allow_walkins"`
	CancellationWindowMinutes *int   `json:"cancellation_window_minutes"`
	QueueEnabled              *bool  `json:"queue_enabled"`
	AutoAssignStaff           *bool  `json:"auto_assign_staff"`
}

// WorkingHoursRequest represents working hours for a day
type WorkingHoursRequest struct {
	DayOfWeek *int    `json:"day_of_week" binding:"required"`
	OpenTime  *string `json:"open_time,omitempty" binding:"omitempty,required_with=CloseTime"`
	CloseTime *string `json:"close_time,omitempty" binding:"omitempty,required_with=OpenTime"`
	IsClosed  bool    `json:"is_closed"`
}

// UpdateWorkingHoursRequest represents the request to update working hours
type UpdateWorkingHoursRequest struct {
	Hours []WorkingHoursRequest `json:"hours" binding:"required,min=1,max=7,dive"`
}

// WorkingHoursResponse represents working hours in API responses
type WorkingHoursResponse struct {
	ID        string  `json:"id"`
	TenantID  string  `json:"tenant_id"`
	DayOfWeek int     `json:"day_of_week"`
	OpenTime  *string `json:"open_time"`
	CloseTime *string `json:"close_time"`
	IsClosed  bool    `json:"is_closed"`
}

// CreateHolidayRequest represents the request to create a holiday
type CreateHolidayRequest struct {
	HolidayDate string `json:"holiday_date" binding:"required"` // YYYY-MM-DD format
	Reason      string `json:"reason" binding:"required,min=1"`
}

// HolidayResponse represents a holiday in API responses
type HolidayResponse struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	HolidayDate time.Time `json:"holiday_date"`
	Reason      string    `json:"reason"`
}

// CreateStaffRequest represents the request to assign staff to tenant.
// Two modes:
//  1. Existing user: provide user_id + designation.
//  2. Create user then staff: provide email, password, first_name, last_name + designation.
//     Role is set to designation (ADMIN or STAFF), then staff record is created with that user ID.
type CreateStaffRequest struct {
	// Existing user mode
	UserID string `json:"user_id,omitempty" binding:"omitempty,uuid"`
	// Create-user mode (role auto-set from designation)
	Email     string `json:"email,omitempty" binding:"omitempty,email"`
	Password  string `json:"password,omitempty" binding:"omitempty,min=8"`
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	// Required in both modes
	Designation string `json:"designation" binding:"required,oneof=ADMIN STAFF"`
}

// UpdateStaffRequest represents the request to update staff
type UpdateStaffRequest struct {
	Designation *string `json:"designation,omitempty" binding:"omitempty,oneof=ADMIN STAFF"`
	IsActive    *bool   `json:"is_active,omitempty"`
}

// StaffResponse represents staff in API responses
type StaffResponse struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	UserID      string    `json:"user_id"`
	Designation string    `json:"designation"`
	IsActive    bool      `json:"is_active"`
	JoinedAt    time.Time `json:"joined_at"`
}
