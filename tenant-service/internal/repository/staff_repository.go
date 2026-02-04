package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"

	"github.com/saas-platform/microservices/tenant-service/internal/model"
)

type staffRepository struct {
	db *sql.DB
}

func NewStaffRepository(db *sql.DB) StaffRepository {
	return &staffRepository{db: db}
}

func (r *staffRepository) Create(ctx context.Context, staff *model.TenantStaff) error {
	query := `
		INSERT INTO tenant_staff (id, tenant_id, user_id, designation, is_active, joined_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	now := time.Now()
	if staff.JoinedAt.IsZero() {
		staff.JoinedAt = now
	}

	_, err := r.db.ExecContext(ctx, query,
		staff.ID,
		staff.TenantID,
		staff.UserID,
		staff.Designation,
		staff.IsActive,
		staff.JoinedAt,
		now,
		now,
	)

	return err
}

func (r *staffRepository) FindByTenantID(ctx context.Context, tenantID uuid.UUID) ([]*model.TenantStaff, error) {
	query := `
		SELECT id, tenant_id, user_id, designation, is_active, joined_at
		FROM tenant_staff
		WHERE tenant_id = $1
		ORDER BY joined_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var staffList []*model.TenantStaff
	for rows.Next() {
		staff := &model.TenantStaff{}
		err := rows.Scan(
			&staff.ID,
			&staff.TenantID,
			&staff.UserID,
			&staff.Designation,
			&staff.IsActive,
			&staff.JoinedAt,
		)
		if err != nil {
			return nil, err
		}
		staffList = append(staffList, staff)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return staffList, nil
}

func (r *staffRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.TenantStaff, error) {
	query := `
		SELECT id, tenant_id, user_id, designation, is_active, joined_at
		FROM tenant_staff
		WHERE id = $1
	`

	staff := &model.TenantStaff{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&staff.ID,
		&staff.TenantID,
		&staff.UserID,
		&staff.Designation,
		&staff.IsActive,
		&staff.JoinedAt,
	)

	if err == sql.ErrNoRows {
		return nil, ErrStaffNotFound
	}
	if err != nil {
		return nil, err
	}

	return staff, nil
}

func (r *staffRepository) Update(ctx context.Context, staff *model.TenantStaff) error {
	query := `
		UPDATE tenant_staff
		SET designation = $1, is_active = $2, updated_at = $3
		WHERE id = $4
	`

	_, err := r.db.ExecContext(ctx, query,
		staff.Designation,
		staff.IsActive,
		time.Now(),
		staff.ID,
	)

	return err
}

func (r *staffRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM tenant_staff WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *staffRepository) FindByUserIDAndTenantID(ctx context.Context, userID, tenantID uuid.UUID) (*model.TenantStaff, error) {
	query := `
		SELECT id, tenant_id, user_id, designation, is_active, joined_at
		FROM tenant_staff
		WHERE user_id = $1 AND tenant_id = $2
	`

	staff := &model.TenantStaff{}
	err := r.db.QueryRowContext(ctx, query, userID, tenantID).Scan(
		&staff.ID,
		&staff.TenantID,
		&staff.UserID,
		&staff.Designation,
		&staff.IsActive,
		&staff.JoinedAt,
	)

	if err == sql.ErrNoRows {
		return nil, ErrStaffNotFound
	}
	if err != nil {
		return nil, err
	}

	return staff, nil
}
