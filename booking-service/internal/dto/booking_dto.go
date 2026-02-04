package dto

import (
	"time"

	"github.com/saas-platform/microservices/booking-service/internal/model"
)

// CreateBookingRequest is the payload for POST /bookings. service_id and booking_type required.
// For TIME: booking_date and start_time required. For TOKEN/SEAT: time fields optional.
type CreateBookingRequest struct {
	ServiceID   string     `json:"service_id"`
	BookingType string     `json:"booking_type"` // TIME, TOKEN, or SEAT
	BookingDate *time.Time `json:"booking_date,omitempty"`
	StartTime   *string    `json:"start_time,omitempty"`
	EndTime     *string    `json:"end_time,omitempty"`
	Quantity    int        `json:"quantity,omitempty"`
}

// BookingResponse is the API response shape for a booking.
type BookingResponse struct {
	ID          string     `json:"id"`
	TenantID    string     `json:"tenant_id"`
	UserID      string     `json:"user_id"`
	ServiceID   string     `json:"service_id"`
	BookingType string     `json:"booking_type"`
	BookingDate *string    `json:"booking_date,omitempty"`
	StartTime   *string    `json:"start_time,omitempty"`
	EndTime     *string    `json:"end_time,omitempty"`
	Quantity    int        `json:"quantity"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// BookingToResponse converts model.Booking to BookingResponse.
func BookingToResponse(b *model.Booking) BookingResponse {
	res := BookingResponse{
		ID:          b.ID.String(),
		TenantID:    b.TenantID.String(),
		UserID:      b.UserID.String(),
		ServiceID:   b.ServiceID.String(),
		BookingType: b.BookingType,
		Quantity:    b.Quantity,
		Status:      b.Status,
		CreatedAt:   b.CreatedAt,
		UpdatedAt:   b.UpdatedAt,
		StartTime:   b.StartTime,
		EndTime:     b.EndTime,
	}
	if b.BookingDate != nil {
		s := b.BookingDate.Format("2006-01-02")
		res.BookingDate = &s
	}
	return res
}
