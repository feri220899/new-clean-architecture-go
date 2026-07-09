package postgres

import (
	"context"
	"fmt"

	"github.com/newapp/backend/internal/domain/user"
	"github.com/newapp/backend/internal/infrastructure/database"
)

type UserRepository struct {
	db *database.DB
}

// NewUserRepository mengembalikan implementasi user.Repository yang bekerja
// lintas PostgreSQL & MySQL (driver ditentukan lewat DB_DRIVER).
func NewUserRepository(db *database.DB) user.Repository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, u *user.User) error {
	query := r.db.Rebind(`
		INSERT INTO users (id, full_name, email, password_hash, role, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, now(), now())
	`)
	_, err := r.db.ExecContext(ctx, query, u.ID, u.FullName, u.Email, u.PasswordHash, u.Role)
	if err != nil {
		return fmt.Errorf("user_repo.Create: %w", err)
	}
	return nil
}

func (r *UserRepository) FindByID(ctx context.Context, id string) (*user.User, error) {
	query := r.db.Rebind(`SELECT id, full_name, email, password_hash, role, created_at, updated_at FROM users WHERE id = ?`)
	return r.scanOne(r.db.QueryRowContext(ctx, query, id))
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	query := r.db.Rebind(`SELECT id, full_name, email, password_hash, role, created_at, updated_at FROM users WHERE email = ?`)
	return r.scanOne(r.db.QueryRowContext(ctx, query, email))
}

type rowScanner interface {
	Scan(dest ...any) error
}

func (r *UserRepository) scanOne(row rowScanner) (*user.User, error) {
	u := &user.User{}
	if err := row.Scan(&u.ID, &u.FullName, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt, &u.UpdatedAt); err != nil {
		return nil, fmt.Errorf("user_repo.scan: %w", err)
	}
	return u, nil
}
