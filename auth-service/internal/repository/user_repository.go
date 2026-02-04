package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"

	"github.com/saas-platform/microservices/auth-service/internal/model"
)

// ErrUserNotFound is returned when a user is not found
var ErrUserNotFound = errors.New("user not found")

// ErrRefreshTokenNotFound is returned when a refresh token is not found
var ErrRefreshTokenNotFound = errors.New("refresh token not found")

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*model.User, error)
	UpdatePassword(ctx context.Context, userID uuid.UUID, passwordHash string) error
	SaveRefreshToken(ctx context.Context, token *model.RefreshToken) error
	FindRefreshToken(ctx context.Context, token string) (*model.RefreshToken, error)
	DeleteRefreshToken(ctx context.Context, token string) error
	// Admin functions
	FindAllUsers(ctx context.Context, role string, withoutTenant bool) ([]*model.User, int64, error)
	UpdateTenantID(ctx context.Context, userID uuid.UUID, tenantID uuid.UUID) error
}

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *model.User) error {
	query := `
		INSERT INTO users (id, tenant_id, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	_, err := r.db.ExecContext(ctx, query,
		user.ID,
		user.TenantID,
		user.Email,
		user.PasswordHash,
		user.FirstName,
		user.LastName,
		user.Role,
		user.IsActive,
		user.CreatedAt,
		user.UpdatedAt,
	)

	return err
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	query := `
		SELECT id, tenant_id, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at
		FROM users
		WHERE email = $1
	`

	user := &model.User{}
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.TenantID,
		&user.Email,
		&user.PasswordHash,
		&user.FirstName,
		&user.LastName,
		&user.Role,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, ErrUserNotFound
	}

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *userRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	query := `
		SELECT id, tenant_id, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	user := &model.User{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.TenantID,
		&user.Email,
		&user.PasswordHash,
		&user.FirstName,
		&user.LastName,
		&user.Role,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, ErrUserNotFound
	}

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *userRepository) UpdatePassword(ctx context.Context, userID uuid.UUID, passwordHash string) error {
	query := `UPDATE users SET password_hash = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.ExecContext(ctx, query, passwordHash, time.Now(), userID)
	return err
}

func (r *userRepository) SaveRefreshToken(ctx context.Context, token *model.RefreshToken) error {
	query := `
		INSERT INTO refresh_tokens (id, user_id, token, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (token) DO UPDATE SET
			expires_at = EXCLUDED.expires_at,
			created_at = EXCLUDED.created_at
	`

	token.CreatedAt = time.Now()
	_, err := r.db.ExecContext(ctx, query,
		token.ID,
		token.UserID,
		token.Token,
		token.ExpiresAt,
		token.CreatedAt,
	)

	return err
}

func (r *userRepository) FindRefreshToken(ctx context.Context, token string) (*model.RefreshToken, error) {
	query := `
		SELECT id, user_id, token, expires_at, created_at
		FROM refresh_tokens
		WHERE token = $1
	`

	refreshToken := &model.RefreshToken{}
	err := r.db.QueryRowContext(ctx, query, token).Scan(
		&refreshToken.ID,
		&refreshToken.UserID,
		&refreshToken.Token,
		&refreshToken.ExpiresAt,
		&refreshToken.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, ErrRefreshTokenNotFound
	}

	if err != nil {
		return nil, err
	}

	return refreshToken, nil
}

func (r *userRepository) DeleteRefreshToken(ctx context.Context, token string) error {
	query := `DELETE FROM refresh_tokens WHERE token = $1`
	_, err := r.db.ExecContext(ctx, query, token)
	return err
}

// FindAllUsers - List users with filters (for SUPER_ADMIN)
func (r *userRepository) FindAllUsers(ctx context.Context, role string, withoutTenant bool) ([]*model.User, int64, error) {
	// Build select query based on filters
	var rows *sql.Rows
	var err error

	if role != "" && withoutTenant {
		selectQuery := `
			SELECT id, tenant_id, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at
			FROM users
			WHERE is_active = true AND role = $1 AND (tenant_id IS NULL OR tenant_id = '00000000-0000-0000-0000-000000000000')
			ORDER BY created_at DESC
		`
		rows, err = r.db.QueryContext(ctx, selectQuery, role)
	} else if role != "" {
		selectQuery := `
			SELECT id, tenant_id, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at
			FROM users
			WHERE is_active = true AND role = $1
			ORDER BY created_at DESC
		`
		rows, err = r.db.QueryContext(ctx, selectQuery, role)
	} else if withoutTenant {
		selectQuery := `
			SELECT id, tenant_id, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at
			FROM users
			WHERE is_active = true AND (tenant_id IS NULL OR tenant_id = '00000000-0000-0000-0000-000000000000')
			ORDER BY created_at DESC
		`
		rows, err = r.db.QueryContext(ctx, selectQuery)
	} else {
		selectQuery := `
			SELECT id, tenant_id, email, password_hash, first_name, last_name, role, is_active, created_at, updated_at
			FROM users
			WHERE is_active = true
			ORDER BY created_at DESC
		`
		rows, err = r.db.QueryContext(ctx, selectQuery)
	}

	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []*model.User
	for rows.Next() {
		user := &model.User{}
		err := rows.Scan(
			&user.ID,
			&user.TenantID,
			&user.Email,
			&user.PasswordHash,
			&user.FirstName,
			&user.LastName,
			&user.Role,
			&user.IsActive,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, err
	}

	return users, int64(len(users)), nil
}

// UpdateTenantID - Update user's tenant_id (when tenant is created for them)
func (r *userRepository) UpdateTenantID(ctx context.Context, userID uuid.UUID, tenantID uuid.UUID) error {
	query := `UPDATE users SET tenant_id = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.ExecContext(ctx, query, tenantID, time.Now(), userID)
	return err
}
