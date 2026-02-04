package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/saas-platform/microservices/catalog-service/internal/model"
)

var ErrCategoryNotFound = errors.New("category not found")

type CategoryRepository interface {
	Create(ctx context.Context, c *model.Category) error
	FindByIDAndTenant(ctx context.Context, id, tenantID uuid.UUID) (*model.Category, error)
	ListByTenant(ctx context.Context, tenantID uuid.UUID, isActive *bool) ([]*model.Category, error)
	Update(ctx context.Context, c *model.Category) error
	SoftDelete(ctx context.Context, id, tenantID uuid.UUID) error
	CountServicesByCategory(ctx context.Context, categoryID uuid.UUID) (int, error)
}

type categoryRepository struct{ db *sql.DB }

func NewCategoryRepository(db *sql.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

func (r *categoryRepository) Create(ctx context.Context, c *model.Category) error {
	q := `INSERT INTO categories (id, tenant_id, name, is_active, created_at)
	      VALUES ($1, $2, $3, $4, $5)`
	c.CreatedAt = time.Now()
	_, err := r.db.ExecContext(ctx, q, c.ID, c.TenantID, c.Name, c.IsActive, c.CreatedAt)
	return err
}

func (r *categoryRepository) FindByIDAndTenant(ctx context.Context, id, tenantID uuid.UUID) (*model.Category, error) {
	q := `SELECT id, tenant_id, name, is_active, created_at FROM categories WHERE id = $1 AND tenant_id = $2`
	c := &model.Category{}
	err := r.db.QueryRowContext(ctx, q, id, tenantID).Scan(
		&c.ID, &c.TenantID, &c.Name, &c.IsActive, &c.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrCategoryNotFound
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *categoryRepository) ListByTenant(ctx context.Context, tenantID uuid.UUID, isActive *bool) ([]*model.Category, error) {
	q := `SELECT id, tenant_id, name, is_active, created_at FROM categories WHERE tenant_id = $1`
	args := []interface{}{tenantID}
	if isActive != nil {
		q += ` AND is_active = $2`
		args = append(args, *isActive)
	}
	q += ` ORDER BY created_at ASC`

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*model.Category
	for rows.Next() {
		c := &model.Category{}
		if err := rows.Scan(&c.ID, &c.TenantID, &c.Name, &c.IsActive, &c.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

func (r *categoryRepository) Update(ctx context.Context, c *model.Category) error {
	q := `UPDATE categories SET name = $1, is_active = $2 WHERE id = $3 AND tenant_id = $4`
	res, err := r.db.ExecContext(ctx, q, c.Name, c.IsActive, c.ID, c.TenantID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrCategoryNotFound
	}
	return nil
}

func (r *categoryRepository) SoftDelete(ctx context.Context, id, tenantID uuid.UUID) error {
	q := `UPDATE categories SET is_active = false WHERE id = $1 AND tenant_id = $2`
	res, err := r.db.ExecContext(ctx, q, id, tenantID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrCategoryNotFound
	}
	return nil
}

func (r *categoryRepository) CountServicesByCategory(ctx context.Context, categoryID uuid.UUID) (int, error) {
	q := `SELECT COUNT(*) FROM services WHERE category_id = $1`
	var n int
	err := r.db.QueryRowContext(ctx, q, categoryID).Scan(&n)
	return n, err
}
