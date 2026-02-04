package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"

	"github.com/saas-platform/microservices/tenant-service/internal/model"
)

type holidayRepository struct {
	db *sql.DB
}

func NewHolidayRepository(db *sql.DB) HolidayRepository {
	return &holidayRepository{db: db}
}

func (r *holidayRepository) Create(ctx context.Context, holiday *model.TenantHoliday) error {
	query := `
		INSERT INTO tenant_holidays (id, tenant_id, holiday_date, reason, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`

	holiday.HolidayDate = time.Date(
		holiday.HolidayDate.Year(),
		holiday.HolidayDate.Month(),
		holiday.HolidayDate.Day(),
		0, 0, 0, 0,
		holiday.HolidayDate.Location(),
	)

	_, err := r.db.ExecContext(ctx, query,
		holiday.ID,
		holiday.TenantID,
		holiday.HolidayDate,
		holiday.Reason,
		time.Now(),
	)

	return err
}

func (r *holidayRepository) FindByTenantID(ctx context.Context, tenantID uuid.UUID) ([]*model.TenantHoliday, error) {
	query := `
		SELECT id, tenant_id, holiday_date, reason
		FROM tenant_holidays
		WHERE tenant_id = $1
		ORDER BY holiday_date DESC
	`

	rows, err := r.db.QueryContext(ctx, query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var holidays []*model.TenantHoliday
	for rows.Next() {
		holiday := &model.TenantHoliday{}
		err := rows.Scan(
			&holiday.ID,
			&holiday.TenantID,
			&holiday.HolidayDate,
			&holiday.Reason,
		)
		if err != nil {
			return nil, err
		}
		holidays = append(holidays, holiday)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return holidays, nil
}

func (r *holidayRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.TenantHoliday, error) {
	query := `
		SELECT id, tenant_id, holiday_date, reason
		FROM tenant_holidays
		WHERE id = $1
	`

	holiday := &model.TenantHoliday{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&holiday.ID,
		&holiday.TenantID,
		&holiday.HolidayDate,
		&holiday.Reason,
	)

	if err == sql.ErrNoRows {
		return nil, ErrHolidayNotFound
	}
	if err != nil {
		return nil, err
	}

	return holiday, nil
}

func (r *holidayRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM tenant_holidays WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *holidayRepository) FindByDate(ctx context.Context, tenantID uuid.UUID, date time.Time) (*model.TenantHoliday, error) {
	query := `
		SELECT id, tenant_id, holiday_date, reason
		FROM tenant_holidays
		WHERE tenant_id = $1 AND holiday_date = $2
	`

	dateOnly := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())

	holiday := &model.TenantHoliday{}
	err := r.db.QueryRowContext(ctx, query, tenantID, dateOnly).Scan(
		&holiday.ID,
		&holiday.TenantID,
		&holiday.HolidayDate,
		&holiday.Reason,
	)

	if err == sql.ErrNoRows {
		return nil, ErrHolidayNotFound
	}
	if err != nil {
		return nil, err
	}

	return holiday, nil
}
