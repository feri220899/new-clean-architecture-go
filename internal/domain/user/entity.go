package user

import "time"

// Role merepresentasikan peran pengguna dalam sistem.
type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

// User adalah entity inti pengguna.
// Domain layer TIDAK boleh tahu tentang postgres/fiber/dll.
type User struct {
	ID           string    `json:"id"`
	FullName     string    `json:"full_name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         Role      `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
