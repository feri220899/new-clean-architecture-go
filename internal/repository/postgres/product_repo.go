package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/newapp/backend/internal/domain/product"
)

type ProductRepository struct {
	db *pgxpool.Pool
}

// NewProductRepository mengembalikan implementasi product.Repository berbasis PostgreSQL.
func NewProductRepository(db *pgxpool.Pool) product.Repository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Create(ctx context.Context, p *product.Product) error {
	query := `
		INSERT INTO products (id, owner_id, name, price, stock, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, now(), now())
	`
	_, err := r.db.Exec(ctx, query, p.ID, p.OwnerID, p.Name, p.Price, p.Stock)
	if err != nil {
		return fmt.Errorf("product_repo.Create: %w", err)
	}
	return nil
}

func (r *ProductRepository) FindByID(ctx context.Context, id string) (*product.Product, error) {
	query := `SELECT id, owner_id, name, price, stock, created_at, updated_at FROM products WHERE id = $1`
	row := r.db.QueryRow(ctx, query, id)
	p := &product.Product{}
	if err := row.Scan(&p.ID, &p.OwnerID, &p.Name, &p.Price, &p.Stock, &p.CreatedAt, &p.UpdatedAt); err != nil {
		return nil, fmt.Errorf("product_repo.FindByID: %w", err)
	}
	return p, nil
}

func (r *ProductRepository) Update(ctx context.Context, p *product.Product) error {
	query := `UPDATE products SET name=$1, price=$2, stock=$3, updated_at=now() WHERE id=$4`
	_, err := r.db.Exec(ctx, query, p.Name, p.Price, p.Stock, p.ID)
	if err != nil {
		return fmt.Errorf("product_repo.Update: %w", err)
	}
	return nil
}

func (r *ProductRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("product_repo.Delete: %w", err)
	}
	return nil
}

func (r *ProductRepository) List(ctx context.Context, limit, offset int) ([]*product.Product, error) {
	query := `SELECT id, owner_id, name, price, stock, created_at, updated_at FROM products ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("product_repo.List: %w", err)
	}
	defer rows.Close()

	var products []*product.Product
	for rows.Next() {
		p := &product.Product{}
		if err := rows.Scan(&p.ID, &p.OwnerID, &p.Name, &p.Price, &p.Stock, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("product_repo.List scan: %w", err)
		}
		products = append(products, p)
	}
	return products, nil
}

func (r *ProductRepository) Count(ctx context.Context) (int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT count(*) FROM products`).Scan(&total); err != nil {
		return 0, fmt.Errorf("product_repo.Count: %w", err)
	}
	return total, nil
}
