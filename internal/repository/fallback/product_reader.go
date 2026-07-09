package fallback

import (
	"context"
	"log/slog"

	"github.com/newapp/backend/internal/domain/product"
)

// ProductReader mencoba baca dari primary (mis. ClickHouse); bila gagal, log +
// baca ulang dari secondary (mis. SQL sebagai source of truth). Memenuhi
// product.Reader sehingga transparan bagi usecase.
type ProductReader struct {
	primary   product.Reader
	secondary product.Reader
}

// NewProductReader membungkus primary + secondary menjadi Reader ber-fallback.
func NewProductReader(primary, secondary product.Reader) product.Reader {
	return &ProductReader{primary: primary, secondary: secondary}
}

func (r *ProductReader) FindByID(ctx context.Context, id string) (*product.Product, error) {
	p, err := r.primary.FindByID(ctx, id)
	if err != nil {
		slog.Warn("primary reader gagal — fallback ke secondary", "domain", "product", "op", "FindByID", "error", err)
		return r.secondary.FindByID(ctx, id)
	}
	return p, nil
}

func (r *ProductReader) List(ctx context.Context, limit, offset int) ([]*product.Product, error) {
	items, err := r.primary.List(ctx, limit, offset)
	if err != nil {
		slog.Warn("primary reader gagal — fallback ke secondary", "domain", "product", "op", "List", "error", err)
		return r.secondary.List(ctx, limit, offset)
	}
	return items, nil
}

func (r *ProductReader) Count(ctx context.Context) (int, error) {
	total, err := r.primary.Count(ctx)
	if err != nil {
		slog.Warn("primary reader gagal — fallback ke secondary", "domain", "product", "op", "Count", "error", err)
		return r.secondary.Count(ctx)
	}
	return total, nil
}
