package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"

	"github.com/saas-platform/microservices/tenant-service/internal/model"
)

type tenantSettingsRepository struct {
	db *sql.DB
}

func NewTenantSettingsRepository(db *sql.DB) TenantSettingsRepository {
	return &tenantSettingsRepository{db: db}
}

func (r *tenantSettingsRepository) Create(ctx context.Context, settings *model.TenantSettings) error {
	query := `
		INSERT INTO tenant_settings (tenant_id, max_daily_bookings, allow_walkins, 
			cancellation_window_minutes, queue_enabled, auto_assign_staff, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, query,
		settings.TenantID,
		settings.MaxDailyBookings,
		settings.AllowWalkins,
		settings.CancellationWindowMinutes,
		settings.QueueEnabled,
		settings.AutoAssignStaff,
		now,
		now,
	)

	return err
}

func (r *tenantSettingsRepository) FindByTenantID(ctx context.Context, tenantID uuid.UUID) (*model.TenantSettings, error) {
	query := `
		SELECT tenant_id, max_daily_bookings, allow_walkins, cancellation_window_minutes,
			queue_enabled, auto_assign_staff
		FROM tenant_settings
		WHERE tenant_id = $1
	`

	settings := &model.TenantSettings{}
	err := r.db.QueryRowContext(ctx, query, tenantID).Scan(
		&settings.TenantID,
		&settings.MaxDailyBookings,
		&settings.AllowWalkins,
		&settings.CancellationWindowMinutes,
		&settings.QueueEnabled,
		&settings.AutoAssignStaff,
	)

	if err == sql.ErrNoRows {
		return nil, ErrSettingsNotFound
	}
	if err != nil {
		return nil, err
	}

	return settings, nil
}

func (r *tenantSettingsRepository) Update(ctx context.Context, settings *model.TenantSettings) error {
	query := `
		UPDATE tenant_settings
		SET max_daily_bookings = $1, allow_walkins = $2, cancellation_window_minutes = $3,
			queue_enabled = $4, auto_assign_staff = $5, updated_at = $6
		WHERE tenant_id = $7
	`

	_, err := r.db.ExecContext(ctx, query,
		settings.MaxDailyBookings,
		settings.AllowWalkins,
		settings.CancellationWindowMinutes,
		settings.QueueEnabled,
		settings.AutoAssignStaff,
		time.Now(),
		settings.TenantID,
	)

	return err
}
