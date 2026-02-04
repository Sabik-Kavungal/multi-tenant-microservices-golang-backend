package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/saas-platform/microservices/booking-service/internal/dto"
	"github.com/saas-platform/microservices/booking-service/internal/model"
	"github.com/saas-platform/microservices/booking-service/internal/repository"
)

// BookingService implements business rules only. Repository = DB; Handler = HTTP. No catalog client.
type BookingService interface {
	Create(ctx context.Context, tenantID, userID uuid.UUID, req *dto.CreateBookingRequest) (*model.Booking, error)
	List(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]*model.Booking, int, error)
	GetByID(ctx context.Context, id, tenantID uuid.UUID) (*model.Booking, error)
	Cancel(ctx context.Context, id, tenantID uuid.UUID) error
	Complete(ctx context.Context, id, tenantID uuid.UUID) error
}

type bookingService struct {
	repo repository.BookingRepository
}

// NewBookingService builds the service. Same pattern as catalog: repo only, no external client.
func NewBookingService(repo repository.BookingRepository) BookingService {
	return &bookingService{repo: repo}
}

// Create validates request (service_id, booking_type, TIME rules) and creates in status CREATED.
func (s *bookingService) Create(ctx context.Context, tenantID, userID uuid.UUID, req *dto.CreateBookingRequest) (*model.Booking, error) {
	if req.ServiceID == "" {
		return nil, ErrBadRequest("service_id is required")
	}
	serviceID, err := uuid.Parse(req.ServiceID)
	if err != nil {
		return nil, ErrBadRequest("invalid service_id")
	}
	if req.BookingType == "" {
		return nil, ErrBadRequest("booking_type is required")
	}
	// booking_type must be TIME, TOKEN, or SEAT
	switch req.BookingType {
	case model.BookingTypeTime, model.BookingTypeToken, model.BookingTypeSeat:
		// ok
	default:
		return nil, ErrBadRequest("booking_type must be TIME, TOKEN, or SEAT")
	}
	if req.Quantity < 1 {
		req.Quantity = 1
	}

	// For TIME, require booking_date and start_time. TOKEN/SEAT: optional.
	if req.BookingType == model.BookingTypeTime {
		if req.BookingDate == nil {
			return nil, ErrBadRequest("booking_date is required for TIME bookings")
		}
		if req.StartTime == nil || *req.StartTime == "" {
			return nil, ErrBadRequest("start_time is required for TIME bookings")
		}
	}

	b := &model.Booking{
		ID:          uuid.New(),
		TenantID:    tenantID,
		UserID:      userID,
		ServiceID:   serviceID,
		BookingType: req.BookingType,
		BookingDate: req.BookingDate,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		Quantity:    req.Quantity,
		Status:      model.StatusCreated,
	}
	if err := s.repo.Create(ctx, b); err != nil {
		return nil, err
	}
	return b, nil
}

// List returns tenant-scoped bookings. No cross-tenant access.
func (s *bookingService) List(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]*model.Booking, int, error) {
	return s.repo.ListByTenant(ctx, tenantID, limit, offset)
}

// GetByID returns one booking only if it belongs to the tenant.
func (s *bookingService) GetByID(ctx context.Context, id, tenantID uuid.UUID) (*model.Booking, error) {
	return s.repo.GetByIDAndTenant(ctx, id, tenantID)
}

// Cancel sets status to CANCELLED. Allowed only from CREATED or CONFIRMED.
func (s *bookingService) Cancel(ctx context.Context, id, tenantID uuid.UUID) error {
	b, err := s.repo.GetByIDAndTenant(ctx, id, tenantID)
	if err != nil {
		return err
	}
	if b == nil {
		return ErrNotFound("booking not found")
	}
	if b.Status != model.StatusCreated && b.Status != model.StatusConfirmed {
		return ErrBadRequest("can only cancel bookings with status CREATED or CONFIRMED")
	}
	return s.repo.UpdateStatus(ctx, id, tenantID, model.StatusCancelled)
}

// Complete sets status to COMPLETED. Allowed only from CREATED or CONFIRMED.
func (s *bookingService) Complete(ctx context.Context, id, tenantID uuid.UUID) error {
	b, err := s.repo.GetByIDAndTenant(ctx, id, tenantID)
	if err != nil {
		return err
	}
	if b == nil {
		return ErrNotFound("booking not found")
	}
	if b.Status != model.StatusCreated && b.Status != model.StatusConfirmed {
		return ErrBadRequest("can only complete bookings with status CREATED or CONFIRMED")
	}
	return s.repo.UpdateStatus(ctx, id, tenantID, model.StatusCompleted)
}

// ErrBadRequest and ErrNotFound for handler to map to 400 and 404.
type ErrBadRequest string
type ErrNotFound string

func (e ErrBadRequest) Error() string { return string(e) }
func (e ErrNotFound) Error() string   { return string(e) }
