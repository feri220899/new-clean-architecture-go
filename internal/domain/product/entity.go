package product

import "time"

// Product adalah entity contoh untuk mendemonstrasikan CRUD lengkap
// menembus seluruh layer (domain → usecase → repository → delivery).
type Product struct {
	ID        string    `json:"id"`
	OwnerID   string    `json:"owner_id"`
	Name      string    `json:"name"`
	Price     int64     `json:"price"`
	Stock     int       `json:"stock"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
