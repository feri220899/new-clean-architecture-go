package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/newapp/backend/internal/domain/product"
)

// productListCacheKey menyimpan hasil List product pertama (halaman awal) di
// Redis selama TTL singkat untuk mengurangi beban DB pada endpoint publik.
const productListCacheKey = "product:list:first"
const productListCacheTTL = 60 * time.Second

type ProductUsecase struct {
	reader product.Reader // sumber baca (SQL / ClickHouse / Elasticsearch / dll)
	writer product.Writer // sumber tulis (umumnya SQL)
	cache  Cache          // opsional: bisa nil bila Redis tidak tersedia
	log    *slog.Logger   // pre-scoped: otomatis membawa layer & domain di tiap log
}

func NewProductUsecase(reader product.Reader, writer product.Writer, cache Cache) *ProductUsecase {
	return &ProductUsecase{
		reader: reader,
		writer: writer,
		cache:  cache,
		log:    slog.Default().With("layer", "usecase", "domain", "product"),
	}
}

type CreateProductInput struct {
	OwnerID string
	Name    string
	Price   int64
	Stock   int
}

func (u *ProductUsecase) Create(ctx context.Context, in CreateProductInput) (*product.Product, error) {
	if in.Price < 0 {
		return nil, errors.New("harga tidak boleh negatif")
	}
	if in.Stock < 0 {
		return nil, errors.New("stok tidak boleh negatif")
	}

	p := &product.Product{
		ID:      uuid.NewString(),
		OwnerID: in.OwnerID,
		Name:    in.Name,
		Price:   in.Price,
		Stock:   in.Stock,
	}
	if err := u.writer.Create(ctx, p); err != nil {
		return nil, err
	}
	u.invalidateListCache(ctx)
	return p, nil
}

type UpdateProductInput struct {
	Name  string
	Price int64
	Stock int
}

// Update memperbarui product; hanya pemilik yang boleh mengubah.
func (u *ProductUsecase) Update(ctx context.Context, id, requesterID string, in UpdateProductInput) (*product.Product, error) {
	existing, err := u.reader.FindByID(ctx, id)
	if err != nil {
		return nil, errors.New("product tidak ditemukan")
	}
	if existing.OwnerID != requesterID {
		return nil, errors.New("hanya pemilik yang dapat mengubah product")
	}
	if in.Price < 0 || in.Stock < 0 {
		return nil, errors.New("harga/stok tidak boleh negatif")
	}

	existing.Name = in.Name
	existing.Price = in.Price
	existing.Stock = in.Stock
	if err := u.writer.Update(ctx, existing); err != nil {
		return nil, err
	}
	u.invalidateListCache(ctx)
	return existing, nil
}

func (u *ProductUsecase) Delete(ctx context.Context, id, requesterID string) error {
	existing, err := u.reader.FindByID(ctx, id)
	if err != nil {
		return errors.New("product tidak ditemukan")
	}
	if existing.OwnerID != requesterID {
		return errors.New("hanya pemilik yang dapat menghapus product")
	}
	if err := u.writer.Delete(ctx, id); err != nil {
		return err
	}
	u.invalidateListCache(ctx)
	return nil
}

func (u *ProductUsecase) GetByID(ctx context.Context, id string) (*product.Product, error) {
	return u.reader.FindByID(ctx, id)
}

// List mengembalikan daftar product beserta total. Halaman pertama dilayani
// dari cache bila tersedia.
func (u *ProductUsecase) List(ctx context.Context, limit, offset int) ([]*product.Product, int, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	u.log.Debug("list product", "limit", limit, "offset", offset)
	useCache := u.cache != nil && offset == 0
	if useCache {
		if cached, err := u.cache.Get(ctx, productListCacheKey); err == nil && cached != "" {
			var products []*product.Product
			if json.Unmarshal([]byte(cached), &products) == nil {
				total, _ := u.reader.Count(ctx)
				u.log.Debug("list dilayani dari cache", "count", len(products), "total", total)
				return products, total, nil
			}
		}
	}

	products, err := u.reader.List(ctx, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	total, err := u.reader.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	if useCache {
		if raw, err := json.Marshal(products); err == nil {
			if err := u.cache.Set(ctx, productListCacheKey, string(raw), productListCacheTTL); err != nil {
				u.log.Warn("gagal menyimpan list ke cache", "error", err)
			}
		}
	}
	return products, total, nil
}

func (u *ProductUsecase) invalidateListCache(ctx context.Context) {
	if u.cache != nil {
		_ = u.cache.Delete(ctx, productListCacheKey)
	}
}
