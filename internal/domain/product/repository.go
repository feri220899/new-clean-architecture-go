package product

import "context"

// Reader adalah kontrak sumber baca product. Implementasinya bebas: SQL,
// ClickHouse, Elasticsearch, dll — usecase tidak peduli asalnya.
type Reader interface {
	FindByID(ctx context.Context, id string) (*Product, error)
	List(ctx context.Context, limit, offset int) ([]*Product, error)
	Count(ctx context.Context) (int, error)
}

// Writer adalah kontrak sumber tulis product (umumnya SQL sebagai source of truth).
type Writer interface {
	Create(ctx context.Context, p *Product) error
	Update(ctx context.Context, p *Product) error
	Delete(ctx context.Context, id string) error
}

// Repository menggabungkan Reader + Writer untuk store yang melayani keduanya
// (mis. PostgreSQL/MySQL). Store khusus-baca cukup memenuhi Reader saja.
type Repository interface {
	Reader
	Writer
}
