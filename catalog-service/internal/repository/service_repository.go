package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/saas-platform/microservices/catalog-service/internal/model"
)

var ErrServiceNotFound = errors.New("service not found")

type ServiceRepository interface {
	Create(ctx context.Context, s *model.Service) error
	FindByIDAndTenant(ctx context.Context, id, tenantID uuid.UUID) (*model.Service, error)
	ListByTenant(ctx context.Context, tenantID uuid.UUID, categoryID *uuid.UUID, isActive *bool) ([]*model.Service, error)
	Update(ctx context.Context, s *model.Service) error
	SoftDelete(ctx context.Context, id, tenantID uuid.UUID) error
}

type serviceRepository struct{ db *sql.DB }

func NewServiceRepository(db *sql.DB) ServiceRepository {
	return &serviceRepository{db: db}
}

func (r *serviceRepository) Create(ctx context.Context, s *model.Service) error {
	q := `INSERT INTO services (id, tenant_id, category_id, name, description, booking_type, duration_minutes, capacity, price, is_active, created_at)
	      VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
	s.CreatedAt = time.Now()
	_, err := r.db.ExecContext(ctx, q,
		s.ID, s.TenantID, s.CategoryID, s.Name, s.Description, s.BookingType,
		s.DurationMinutes, s.Capacity, s.Price, s.IsActive, s.CreatedAt,
	)
	return err
}

func (r *serviceRepository) FindByIDAndTenant(ctx context.Context, id, tenantID uuid.UUID) (*model.Service, error) {
	q := `SELECT id, tenant_id, category_id, name, description, booking_type, duration_minutes, capacity, price, is_active, created_at
	      FROM services WHERE id = $1 AND tenant_id = $2`
	s := &model.Service{}
	err := r.db.QueryRowContext(ctx, q, id, tenantID).Scan(
		&s.ID, &s.TenantID, &s.CategoryID, &s.Name, &s.Description, &s.BookingType,
		&s.DurationMinutes, &s.Capacity, &s.Price, &s.IsActive, &s.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrServiceNotFound
	}
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *serviceRepository) ListByTenant(ctx context.Context, tenantID uuid.UUID, categoryID *uuid.UUID, isActive *bool) ([]*model.Service, error) {
	q := `SELECT id, tenant_id, category_id, name, description, booking_type, duration_minutes, capacity, price, is_active, created_at
	      FROM services WHERE tenant_id = $1`
	args := []interface{}{tenantID}
	if categoryID != nil {
		q += ` AND category_id = $2`
		args = append(args, *categoryID)
		if isActive != nil {
			q += ` AND is_active = $3`
			args = append(args, *isActive)
		}
	} else if isActive != nil {
		q += ` AND is_active = $2`
		args = append(args, *isActive)
	}
	q += ` ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*model.Service
	for rows.Next() {
		s := &model.Service{}
		if err := rows.Scan(&s.ID, &s.TenantID, &s.CategoryID, &s.Name, &s.Description, &s.BookingType,
			&s.DurationMinutes, &s.Capacity, &s.Price, &s.IsActive, &s.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func (r *serviceRepository) Update(ctx context.Context, s *model.Service) error {
	q := `UPDATE services SET category_id = $1, name = $2, description = $3, booking_type = $4, duration_minutes = $5, capacity = $6, price = $7, is_active = $8
	      WHERE id = $9 AND tenant_id = $10`
	res, err := r.db.ExecContext(ctx, q,
		s.CategoryID, s.Name, s.Description, s.BookingType, s.DurationMinutes, s.Capacity, s.Price, s.IsActive,
		s.ID, s.TenantID,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrServiceNotFound
	}
	return nil
}

func (r *serviceRepository) SoftDelete(ctx context.Context, id, tenantID uuid.UUID) error {
	q := `UPDATE services SET is_active = false WHERE id = $1 AND tenant_id = $2`
	res, err := r.db.ExecContext(ctx, q, id, tenantID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrServiceNotFound
	}
	return nil
}
