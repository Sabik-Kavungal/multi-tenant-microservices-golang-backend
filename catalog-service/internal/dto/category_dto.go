package dto

import (
	"time"

	"github.com/saas-platform/microservices/catalog-service/internal/model"
)

type CreateCategoryRequest struct {
	Name     string `json:"name" binding:"required,min=1,max=100"`
	IsActive *bool  `json:"is_active,omitempty"`
}

type UpdateCategoryRequest struct {
	Name     *string `json:"name,omitempty" binding:"omitempty,min=1,max=100"`
	IsActive *bool   `json:"is_active,omitempty"`
}

type CategoryResponse struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Name      string    `json:"name"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

func CategoryToResponse(c *model.Category) CategoryResponse {
	return CategoryResponse{
		ID:        c.ID.String(),
		TenantID:  c.TenantID.String(),
		Name:      c.Name,
		IsActive:  c.IsActive,
		CreatedAt: c.CreatedAt,
	}
}
