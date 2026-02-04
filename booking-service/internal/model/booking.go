package model

import (
	"time"

	"github.com/google/uuid"
)

// BookingType matches Catalog: TIME (clinic/salon), TOKEN (queue later), SEAT (bus/class).
const (
	BookingTypeTime  = "TIME"
	BookingTypeToken = "TOKEN"
	BookingTypeSeat  = "SEAT"
)

// Status lifecycle: CREATED → CONFIRMED → COMPLETED; CREATED/CONFIRMED → CANCELLED.
const (
	StatusCreated   = "CREATED"
	StatusConfirmed = "CONFIRMED"
	StatusCancelled = "CANCELLED"
	StatusCompleted = "COMPLETED"
)

// Booking is the main entity. All queries MUST be tenant-scoped.
type Booking struct {
	ID          uuid.UUID  `json:"id"`
	TenantID    uuid.UUID  `json:"tenant_id"`
	UserID      uuid.UUID  `json:"user_id"`
	ServiceID   uuid.UUID  `json:"service_id"`
	BookingType string     `json:"booking_type"`
	BookingDate *time.Time `json:"booking_date,omitempty"`
	StartTime   *string    `json:"start_time,omitempty"`
	EndTime     *string    `json:"end_time,omitempty"`
	Quantity    int        `json:"quantity"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
