package clickhouse_repository

import (
	"context"
	"fmt"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/newapp/backend/internal/domain/product"
)

// ProductReader membaca product dari ClickHouse. Sengaja HANYA memenuhi
// product.Reader — ClickHouse tidak dipakai untuk menulis (source of truth
// tetap SQL). Coba pasang sebagai Writer akan ditolak compiler.
//
// Asumsi skema tabel di ClickHouse:
//
//	CREATE TABLE products (
//	    id         String,
//	    owner_id   String,
//	    name       String,
//	    price      Int64,
//	    stock      Int32,
//	    created_at DateTime,
//	    updated_at DateTime
//	) ENGINE = MergeTree ORDER BY (created_at, id);
type ProductReader struct {
	conn driver.Conn
}

// NewProductReader mengembalikan implementasi product.Reader berbasis ClickHouse.
func NewProductReader(conn driver.Conn) product.Reader {
	return &ProductReader{conn: conn}
}

func (r *ProductReader) FindByID(ctx context.Context, id string) (*product.Product, error) {
	const q = `SELECT id, owner_id, name, price, stock, created_at, updated_at FROM products WHERE id = ? LIMIT 1`
	row := r.conn.QueryRow(ctx, q, id)
	p, err := scanRow(row)
	if err != nil {
		return nil, fmt.Errorf("clickhouse product.FindByID: %w", err)
	}
	return p, nil
}

func (r *ProductReader) List(ctx context.Context, limit, offset int) ([]*product.Product, error) {
	const q = `SELECT id, owner_id, name, price, stock, created_at, updated_at FROM products ORDER BY created_at DESC LIMIT ? OFFSET ?`
	rows, err := r.conn.Query(ctx, q, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("clickhouse product.List: %w", err)
	}
	defer rows.Close()

	var products []*product.Product
	for rows.Next() {
		p, err := scanRow(rows)
		if err != nil {
			return nil, fmt.Errorf("clickhouse product.List scan: %w", err)
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("clickhouse product.List rows: %w", err)
	}
	return products, nil
}

func (r *ProductReader) Count(ctx context.Context) (int, error) {
	var total uint64 // count() di ClickHouse bertipe UInt64
	if err := r.conn.QueryRow(ctx, `SELECT count() FROM products`).Scan(&total); err != nil {
		return 0, fmt.Errorf("clickhouse product.Count: %w", err)
	}
	return int(total), nil
}

// scanner menyatukan driver.Row (QueryRow) dan driver.Rows (Query) yang sama-sama
// punya Scan, sehingga logika pemetaan kolom → entity cukup ditulis sekali.
type scanner interface {
	Scan(dest ...any) error
}

// scanRow memetakan satu baris ke entity, dengan tipe antara sesuai skema
// ClickHouse (Int32 untuk stock) lalu dikonversi ke tipe entity (int).
func scanRow(s scanner) (*product.Product, error) {
	var (
		p     product.Product
		stock int32
	)
	if err := s.Scan(&p.ID, &p.OwnerID, &p.Name, &p.Price, &stock, &p.CreatedAt, &p.UpdatedAt); err != nil {
		return nil, err
	}
	p.Stock = int(stock)
	return &p, nil
}
