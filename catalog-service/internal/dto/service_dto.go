package dto

import (
	"time"

	"github.com/saas-platform/microservices/catalog-service/internal/model"
)

type CreateServiceRequest struct {
	CategoryID      string  `json:"category_id" binding:"required,uuid"`
	Name            string  `json:"name" binding:"required,min=1,max=150"`
	Description     *string `json:"description,omitempty"`
	BookingType     string  `json:"booking_type" binding:"required,oneof=TIME TOKEN SEAT"`
	DurationMinutes *int    `json:"duration_minutes,omitempty"`
	Capacity        *int    `json:"capacity,omitempty"`
	Price           float64 `json:"price" binding:"gte=0"`
	IsActive        *bool   `json:"is_active,omitempty"`
}

type UpdateServiceRequest struct {
	CategoryID      *string  `json:"category_id,omitempty" binding:"omitempty,uuid"`
	Name            *string  `json:"name,omitempty" binding:"omitempty,min=1,max=150"`
	Description     *string  `json:"description,omitempty"`
	BookingType     *string  `json:"booking_type,omitempty" binding:"omitempty,oneof=TIME TOKEN SEAT"`
	DurationMinutes *int     `json:"duration_minutes,omitempty"`
	Capacity        *int     `json:"capacity,omitempty"`
	Price           *float64 `json:"price,omitempty" binding:"omitempty,gte=0"`
	IsActive        *bool    `json:"is_active,omitempty"`
}

type ServiceResponse struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenant_id"`
	CategoryID      string    `json:"category_id"`
	Name            string    `json:"name"`
	Description     *string   `json:"description"`
	BookingType     string    `json:"booking_type"`
	DurationMinutes *int      `json:"duration_minutes"`
	Capacity        *int      `json:"capacity"`
	Price           float64   `json:"price"`
	IsActive        bool      `json:"is_active"`
	CreatedAt       time.Time `json:"created_at"`
}

func ServiceToResponse(s *model.Service) ServiceResponse {
	return ServiceResponse{
		ID:              s.ID.String(),
		TenantID:        s.TenantID.String(),
		CategoryID:      s.CategoryID.String(),
		Name:            s.Name,
		Description:     s.Description,
		BookingType:     s.BookingType,
		DurationMinutes: s.DurationMinutes,
		Capacity:        s.Capacity,
		Price:           s.Price,
		IsActive:        s.IsActive,
		CreatedAt:       s.CreatedAt,
	}
}
