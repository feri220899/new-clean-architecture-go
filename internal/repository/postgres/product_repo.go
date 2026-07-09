package postgres

import (
	"context"
	"fmt"

	"github.com/newapp/backend/internal/domain/product"
	"github.com/newapp/backend/internal/infrastructure/database"
)

type ProductRepository struct {
	db *database.DB
}

// NewProductRepository mengembalikan implementasi product.Repository yang bekerja
// lintas PostgreSQL & MySQL (driver ditentukan lewat DB_DRIVER).
func NewProductRepository(db *database.DB) product.Repository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Create(ctx context.Context, p *product.Product) error {
	query := r.db.Rebind(`
		INSERT INTO products (id, owner_id, name, price, stock, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, now(), now())
	`)
	_, err := r.db.ExecContext(ctx, query, p.ID, p.OwnerID, p.Name, p.Price, p.Stock)
	if err != nil {
		return fmt.Errorf("product_repo.Create: %w", err)
	}
	return nil
}

func (r *ProductRepository) FindByID(ctx context.Context, id string) (*product.Product, error) {
	query := r.db.Rebind(`SELECT id, owner_id, name, price, stock, created_at, updated_at FROM products WHERE id = ?`)
	row := r.db.QueryRowContext(ctx, query, id)
	p := &product.Product{}
	if err := row.Scan(&p.ID, &p.OwnerID, &p.Name, &p.Price, &p.Stock, &p.CreatedAt, &p.UpdatedAt); err != nil {
		return nil, fmt.Errorf("product_repo.FindByID: %w", err)
	}
	return p, nil
}

func (r *ProductRepository) Update(ctx context.Context, p *product.Product) error {
	query := r.db.Rebind(`UPDATE products SET name=?, price=?, stock=?, updated_at=now() WHERE id=?`)
	_, err := r.db.ExecContext(ctx, query, p.Name, p.Price, p.Stock, p.ID)
	if err != nil {
		return fmt.Errorf("product_repo.Update: %w", err)
	}
	return nil
}

func (r *ProductRepository) Delete(ctx context.Context, id string) error {
	query := r.db.Rebind(`DELETE FROM products WHERE id = ?`)
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("product_repo.Delete: %w", err)
	}
	return nil
}

func (r *ProductRepository) List(ctx context.Context, limit, offset int) ([]*product.Product, error) {
	query := r.db.Rebind(`SELECT id, owner_id, name, price, stock, created_at, updated_at FROM products ORDER BY created_at DESC LIMIT ? OFFSET ?`)
	rows, err := r.db.QueryContext(ctx, query, limit, offset)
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
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("product_repo.List rows: %w", err)
	}
	return products, nil
}

func (r *ProductRepository) Count(ctx context.Context) (int, error) {
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM products`).Scan(&total); err != nil {
		return 0, fmt.Errorf("product_repo.Count: %w", err)
	}
	return total, nil
}
