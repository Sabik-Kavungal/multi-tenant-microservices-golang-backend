package model

import (
	"time"

	"github.com/google/uuid"
)

// Category groups services (e.g. Consultation, Hair, Bus Routes).
type Category struct {
	ID        uuid.UUID `json:"id"`
	TenantID  uuid.UUID `json:"tenant_id"`
	Name      string    `json:"name"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}
