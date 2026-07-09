package user

import "context"

// Repository adalah kontrak penyimpanan data user.
// Implementasi konkret ada di internal/repository/postgres.
type Repository interface {
	Create(ctx context.Context, u *User) error
	FindByID(ctx context.Context, id string) (*User, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
}
