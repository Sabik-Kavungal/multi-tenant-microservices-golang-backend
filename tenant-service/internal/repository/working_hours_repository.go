package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"

	"github.com/saas-platform/microservices/tenant-service/internal/model"
)

type workingHoursRepository struct {
	db *sql.DB
}

func NewWorkingHoursRepository(db *sql.DB) WorkingHoursRepository {
	return &workingHoursRepository{db: db}
}

func (r *workingHoursRepository) Create(ctx context.Context, hours *model.TenantWorkingHours) error {
	query := `
		INSERT INTO tenant_working_hours (id, tenant_id, day_of_week, open_time, close_time, is_closed, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, query,
		hours.ID,
		hours.TenantID,
		hours.DayOfWeek,
		hours.OpenTime,
		hours.CloseTime,
		hours.IsClosed,
		now,
		now,
	)

	return err
}

func (r *workingHoursRepository) FindByTenantID(ctx context.Context, tenantID uuid.UUID) ([]*model.TenantWorkingHours, error) {
	query := `
		SELECT id, tenant_id, day_of_week, open_time, close_time, is_closed
		FROM tenant_working_hours
		WHERE tenant_id = $1
		ORDER BY day_of_week
	`

	rows, err := r.db.QueryContext(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hoursList []*model.TenantWorkingHours
	for rows.Next() {
		hours := &model.TenantWorkingHours{}
		var openTime, closeTime sql.NullString
		err := rows.Scan(
			&hours.ID,
			&hours.TenantID,
			&hours.DayOfWeek,
			&openTime,
			&closeTime,
			&hours.IsClosed,
		)
		if err != nil {
			return nil, err
		}

		if openTime.Valid {
			hours.OpenTime = &openTime.String
		}
		if closeTime.Valid {
			hours.CloseTime = &closeTime.String
		}

		hoursList = append(hoursList, hours)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return hoursList, nil
}

func (r *workingHoursRepository) Upsert(ctx context.Context, hours *model.TenantWorkingHours) error {
	query := `
		INSERT INTO tenant_working_hours (id, tenant_id, day_of_week, open_time, close_time, is_closed, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (tenant_id, day_of_week)
		DO UPDATE SET
			open_time = EXCLUDED.open_time,
			close_time = EXCLUDED.close_time,
			is_closed = EXCLUDED.is_closed,
			updated_at = EXCLUDED.updated_at
	`

	now := time.Now()
	_, err := r.db.ExecContext(ctx, query,
		hours.ID,
		hours.TenantID,
		hours.DayOfWeek,
		hours.OpenTime,
		hours.CloseTime,
		hours.IsClosed,
		now,
		now,
	)

	return err
}

func (r *workingHoursRepository) DeleteByTenantID(ctx context.Context, tenantID uuid.UUID) error {
	query := `DELETE FROM tenant_working_hours WHERE tenant_id = $1`
	_, err := r.db.ExecContext(ctx, query, tenantID)
	return err
}
