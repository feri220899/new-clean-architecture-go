package product

import "context"

// Repository adalah kontrak penyimpanan data product.
type Repository interface {
	Create(ctx context.Context, p *Product) error
	FindByID(ctx context.Context, id string) (*Product, error)
	Update(ctx context.Context, p *Product) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, limit, offset int) ([]*Product, error)
	Count(ctx context.Context) (int, error)
}
