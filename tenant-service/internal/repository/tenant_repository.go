package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/saas-platform/microservices/tenant-service/internal/model"
)

var (
	ErrTenantNotFound       = errors.New("tenant not found")
	ErrSettingsNotFound     = errors.New("tenant settings not found")
	ErrWorkingHoursNotFound = errors.New("working hours not found")
	ErrHolidayNotFound      = errors.New("holiday not found")
	ErrStaffNotFound        = errors.New("staff not found")
	ErrDuplicateStaff       = errors.New("staff already exists for this tenant")
)

type TenantRepository interface {
	Create(ctx context.Context, tenant *model.Tenant) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.Tenant, error)
	FindAll(ctx context.Context, page, pageSize int, status string) ([]*model.Tenant, int64, error)
	Update(ctx context.Context, tenant *model.Tenant) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status model.TenantStatus) error
}

type TenantSettingsRepository interface {
	Create(ctx context.Context, settings *model.TenantSettings) error
	FindByTenantID(ctx context.Context, tenantID uuid.UUID) (*model.TenantSettings, error)
	Update(ctx context.Context, settings *model.TenantSettings) error
}

type WorkingHoursRepository interface {
	Create(ctx context.Context, hours *model.TenantWorkingHours) error
	FindByTenantID(ctx context.Context, tenantID uuid.UUID) ([]*model.TenantWorkingHours, error)
	Upsert(ctx context.Context, hours *model.TenantWorkingHours) error
	DeleteByTenantID(ctx context.Context, tenantID uuid.UUID) error
}

type HolidayRepository interface {
	Create(ctx context.Context, holiday *model.TenantHoliday) error
	FindByTenantID(ctx context.Context, tenantID uuid.UUID) ([]*model.TenantHoliday, error)
	FindByID(ctx context.Context, id uuid.UUID) (*model.TenantHoliday, error)
	Delete(ctx context.Context, id uuid.UUID) error
	FindByDate(ctx context.Context, tenantID uuid.UUID, date time.Time) (*model.TenantHoliday, error)
}

type StaffRepository interface {
	Create(ctx context.Context, staff *model.TenantStaff) error
	FindByTenantID(ctx context.Context, tenantID uuid.UUID) ([]*model.TenantStaff, error)
	FindByID(ctx context.Context, id uuid.UUID) (*model.TenantStaff, error)
	Update(ctx context.Context, staff *model.TenantStaff) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindByUserIDAndTenantID(ctx context.Context, userID, tenantID uuid.UUID) (*model.TenantStaff, error)
}

type tenantRepository struct {
	db *sql.DB
}

func NewTenantRepository(db *sql.DB) TenantRepository {
	return &tenantRepository{db: db}
}

func (r *tenantRepository) Create(ctx context.Context, tenant *model.Tenant) error {
	query := `
		INSERT INTO tenants (id, name, type, owner_user_id, status, timezone, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	now := time.Now()
	tenant.CreatedAt = now
	tenant.UpdatedAt = now

	_, err := r.db.ExecContext(ctx, query,
		tenant.ID,
		tenant.Name,
		tenant.Type,
		tenant.OwnerUserID,
		tenant.Status,
		tenant.Timezone,
		tenant.CreatedAt,
		tenant.UpdatedAt,
	)

	return err
}

func (r *tenantRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.Tenant, error) {
	query := `
		SELECT id, name, type, owner_user_id, status, timezone, created_at, updated_at
		FROM tenants
		WHERE id = $1 AND status != 'DELETED'
	`

	tenant := &model.Tenant{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&tenant.ID,
		&tenant.Name,
		&tenant.Type,
		&tenant.OwnerUserID,
		&tenant.Status,
		&tenant.Timezone,
		&tenant.CreatedAt,
		&tenant.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, ErrTenantNotFound
	}
	if err != nil {
		return nil, err
	}

	return tenant, nil
}

func (r *tenantRepository) Update(ctx context.Context, tenant *model.Tenant) error {
	query := `
		UPDATE tenants
		SET name = $1, type = $2, status = $3, timezone = $4, updated_at = $5
		WHERE id = $6
	`

	tenant.UpdatedAt = time.Now()
	_, err := r.db.ExecContext(ctx, query,
		tenant.Name,
		tenant.Type,
		tenant.Status,
		tenant.Timezone,
		tenant.UpdatedAt,
		tenant.ID,
	)

	return err
}

func (r *tenantRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE tenants SET status = 'DELETED', updated_at = $1 WHERE id = $2`
	_, err := r.db.ExecContext(ctx, query, time.Now(), id)
	return err
}

func (r *tenantRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status model.TenantStatus) error {
	query := `UPDATE tenants SET status = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.ExecContext(ctx, query, status, time.Now(), id)
	return err
}

func (r *tenantRepository) FindAll(ctx context.Context, page, pageSize int, status string) ([]*model.Tenant, int64, error) {
	// Calculate offset
	offset := (page - 1) * pageSize

	// Count total records
	var total int64
	countQuery := `SELECT COUNT(*) FROM tenants WHERE status != 'DELETED'`
	countArgs := []interface{}{}

	if status != "" {
		countQuery = `SELECT COUNT(*) FROM tenants WHERE status = $1`
		countArgs = append(countArgs, status)
	}

	err := r.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get paginated results
	query := `
		SELECT id, name, type, owner_user_id, status, timezone, created_at, updated_at
		FROM tenants
		WHERE status != 'DELETED'
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	args := []interface{}{pageSize, offset}

	if status != "" {
		query = `
			SELECT id, name, type, owner_user_id, status, timezone, created_at, updated_at
			FROM tenants
			WHERE status = $1
			ORDER BY created_at DESC
			LIMIT $2 OFFSET $3
		`
		args = []interface{}{status, pageSize, offset}
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var tenants []*model.Tenant
	for rows.Next() {
		tenant := &model.Tenant{}
		err := rows.Scan(
			&tenant.ID,
			&tenant.Name,
			&tenant.Type,
			&tenant.OwnerUserID,
			&tenant.Status,
			&tenant.Timezone,
			&tenant.CreatedAt,
			&tenant.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		tenants = append(tenants, tenant)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return tenants, total, nil
}
