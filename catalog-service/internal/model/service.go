package model

import (
	"time"

	"github.com/google/uuid"
)

// BookingType for a service.
const (
	BookingTypeTime  = "TIME"  // time slots (appointments)
	BookingTypeToken = "TOKEN" // queue/token
	BookingTypeSeat  = "SEAT"  // seat (bus, theater)
)

// Service is the main bookable item (offering).
type Service struct {
	ID              uuid.UUID `json:"id"`
	TenantID        uuid.UUID `json:"tenant_id"`
	CategoryID      uuid.UUID `json:"category_id"`
	Name            string    `json:"name"`
	Description     *string   `json:"description"`
	BookingType     string    `json:"booking_type"` // TIME, TOKEN, SEAT
	DurationMinutes *int      `json:"duration_minutes"`
	Capacity        *int      `json:"capacity"`
	Price           float64   `json:"price"`
	IsActive        bool      `json:"is_active"`
	CreatedAt       time.Time `json:"created_at"`
}
