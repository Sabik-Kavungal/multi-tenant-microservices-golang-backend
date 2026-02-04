package repository

import (
	"context"
	"database/sql"

	"github.com/google/uuid"

	"github.com/saas-platform/microservices/booking-service/internal/model"
)

// BookingRepository defines DB operations. All methods are tenant-scoped to enforce isolation.
type BookingRepository interface {
	Create(ctx context.Context, b *model.Booking) error
	GetByIDAndTenant(ctx context.Context, id, tenantID uuid.UUID) (*model.Booking, error)
	ListByTenant(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]*model.Booking, int, error)
	UpdateStatus(ctx context.Context, id, tenantID uuid.UUID, status string) error
}

type bookingRepository struct {
	db *sql.DB
}

// NewBookingRepository creates a repository. DB must have booking.bookings table.
func NewBookingRepository(db *sql.DB) BookingRepository {
	return &bookingRepository{db: db}
}

// Create inserts a new booking. ID must be set by caller (e.g. uuid.New()).
func (r *bookingRepository) Create(ctx context.Context, b *model.Booking) error {
	q := `INSERT INTO booking.bookings (id, tenant_id, user_id, service_id, booking_type, booking_date, start_time, end_time, quantity, status, created_at, updated_at)
	      VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, now(), now())`
	_, err := r.db.ExecContext(ctx, q,
		b.ID, b.TenantID, b.UserID, b.ServiceID, b.BookingType,
		b.BookingDate, nullStr(b.StartTime), nullStr(b.EndTime), b.Quantity, b.Status)
	return err
}

// GetByIDAndTenant returns a booking only if it belongs to the tenant. No cross-tenant access.
func (r *bookingRepository) GetByIDAndTenant(ctx context.Context, id, tenantID uuid.UUID) (*model.Booking, error) {
	q := `SELECT id, tenant_id, user_id, service_id, booking_type, booking_date,
	             start_time::text, end_time::text, quantity, status, created_at, updated_at
	      FROM booking.bookings WHERE id = $1 AND tenant_id = $2`
	var b model.Booking
	var startTime, endTime sql.NullString
	err := r.db.QueryRowContext(ctx, q, id, tenantID).Scan(
		&b.ID, &b.TenantID, &b.UserID, &b.ServiceID, &b.BookingType, &b.BookingDate,
		&startTime, &endTime, &b.Quantity, &b.Status, &b.CreatedAt, &b.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	b.StartTime = nullStrToPtr(startTime)
	b.EndTime = nullStrToPtr(endTime)
	return &b, nil
}

// ListByTenant returns tenant-scoped bookings (newest first) with total count.
func (r *bookingRepository) ListByTenant(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]*model.Booking, int, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM booking.bookings WHERE tenant_id = $1`, tenantID).Scan(&total); err != nil {
		return nil, 0, err
	}

	q := `SELECT id, tenant_id, user_id, service_id, booking_type, booking_date,
	             start_time::text, end_time::text, quantity, status, created_at, updated_at
	      FROM booking.bookings WHERE tenant_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.QueryContext(ctx, q, tenantID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []*model.Booking
	for rows.Next() {
		var b model.Booking
		var startTime, endTime sql.NullString
		if err := rows.Scan(&b.ID, &b.TenantID, &b.UserID, &b.ServiceID, &b.BookingType, &b.BookingDate,
			&startTime, &endTime, &b.Quantity, &b.Status, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, 0, err
		}
		b.StartTime = nullStrToPtr(startTime)
		b.EndTime = nullStrToPtr(endTime)
		list = append(list, &b)
	}
	return list, total, rows.Err()
}

// UpdateStatus sets status and updated_at. Only for cancel/complete; enforces tenant.
func (r *bookingRepository) UpdateStatus(ctx context.Context, id, tenantID uuid.UUID, status string) error {
	q := `UPDATE booking.bookings SET status = $1, updated_at = now() WHERE id = $2 AND tenant_id = $3`
	res, err := r.db.ExecContext(ctx, q, status, id, tenantID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows // not found or wrong tenant
	}
	return nil
}

func nullStr(s *string) interface{} {
	if s == nil {
		return nil
	}
	return *s
}

func nullStrToPtr(n sql.NullString) *string {
	if !n.Valid {
		return nil
	}
	return &n.String
}
