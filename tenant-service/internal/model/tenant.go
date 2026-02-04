package model

import (
	"time"

	"github.com/google/uuid"
)

// TenantStatus represents the status of a tenant
type TenantStatus string

const (
	TenantStatusActive    TenantStatus = "ACTIVE"
	TenantStatusSuspended TenantStatus = "SUSPENDED"
	TenantStatusDeleted   TenantStatus = "DELETED"
)

// TenantType represents the type of business
type TenantType string

const (
	TenantTypeClinic     TenantType = "CLINIC"
	TenantTypeRestaurant TenantType = "RESTAURANT"
	TenantTypeSalon      TenantType = "SALON"
	TenantTypeOther      TenantType = "OTHER"
)

// Tenant represents a business/organization in the system
type Tenant struct {
	ID          uuid.UUID    `json:"id"`
	Name        string       `json:"name"`
	Type        TenantType   `json:"type"`
	OwnerUserID uuid.UUID    `json:"owner_user_id"`
	Status      TenantStatus `json:"status"`
	Timezone    string       `json:"timezone"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// TenantSettings represents configuration for a tenant
type TenantSettings struct {
	TenantID                  uuid.UUID `json:"tenant_id"`
	MaxDailyBookings          *int      `json:"max_daily_bookings"`
	AllowWalkins              *bool     `json:"allow_walkins"`
	CancellationWindowMinutes *int      `json:"cancellation_window_minutes"`
	QueueEnabled              *bool     `json:"queue_enabled"`
	AutoAssignStaff           *bool     `json:"auto_assign_staff"`
}

// TenantWorkingHours represents working hours for a specific day
type TenantWorkingHours struct {
	ID        uuid.UUID `json:"id"`
	TenantID  uuid.UUID `json:"tenant_id"`
	DayOfWeek int       `json:"day_of_week"` // 0-6 (Sunday-Saturday)
	OpenTime  *string   `json:"open_time"`   // HH:MM format
	CloseTime *string   `json:"close_time"`  // HH:MM format
	IsClosed  bool      `json:"is_closed"`   // true if closed on this day
}

// TenantHoliday represents a holiday/closure day
type TenantHoliday struct {
	ID          uuid.UUID `json:"id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	HolidayDate time.Time `json:"holiday_date"` // DATE only, no time
	Reason      string    `json:"reason"`
}

// TenantStaff represents staff assignment to a tenant
type TenantStaff struct {
	ID          uuid.UUID `json:"id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	UserID      uuid.UUID `json:"user_id"`
	Designation string    `json:"designation"` // ADMIN or STAFF
	IsActive    bool      `json:"is_active"`
	JoinedAt    time.Time `json:"joined_at"`
}
