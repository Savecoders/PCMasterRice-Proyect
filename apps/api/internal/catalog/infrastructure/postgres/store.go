// Package postgres implements the storefront's read-only catalog repository.
package postgres

import (
	"context"
	"errors"
	"math"

	catalog "github.com/Savecoders/PCMasterRice-Proyect/apps/ecommerce-api/internal/catalog/application"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const pageSize = 24
const columns = `sku, name, category, description, price_cents, available_qty,
 to_char(restock_eta, 'YYYY-MM-DD'), alternatives`
const listSQL = `SELECT ` + columns + ` FROM catalog_products
 WHERE ($1 = '' OR strpos(lower(sku), lower($1)) > 0 OR strpos(lower(name), lower($1)) > 0)
 AND ($2 = '' OR category = $2)
 AND (NOT $3 OR available_qty > 0)
 ORDER BY sku COLLATE "C" LIMIT 25 OFFSET $4`
const categoriesSQL = `SELECT DISTINCT category COLLATE "C" FROM catalog_products ORDER BY category COLLATE "C"`

type Store struct{ pool *pgxpool.Pool }

var _ catalog.Repository = (*Store)(nil)

func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func scanProduct(row pgx.Row) (catalog.Product, error) {
	var p catalog.Product
	err := row.Scan(&p.SKU, &p.Name, &p.Category, &p.Description, &p.PriceCents, &p.AvailableQty, &p.RestockETA, &p.Alternatives)
	if p.Alternatives == nil {
		p.Alternatives = []string{}
	}
	return p, err
}
func pageWindow(page int) (int, int64) {
	if page < 1 {
		page = 1
	}
	// Saturate rather than overflow into a negative PostgreSQL OFFSET.
	if int64(page-1) > math.MaxInt64/pageSize {
		return page, math.MaxInt64
	}
	return page, int64(page-1) * pageSize
}
func (s *Store) List(ctx context.Context, f catalog.Filter) (catalog.Listing, error) {
	page, offset := pageWindow(f.Page)
	result := catalog.Listing{Items: []catalog.Product{}, Categories: []string{}, Page: page}
	rows, err := s.pool.Query(ctx, categoriesSQL)
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var category string
		if err = rows.Scan(&category); err != nil {
			rows.Close()
			return result, err
		}
		result.Categories = append(result.Categories, category)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	rows, err = s.pool.Query(ctx, listSQL, f.Query, f.Category, f.AvailableOnly, offset)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return result, err
		}
		result.Items = append(result.Items, p)
	}
	if err = rows.Err(); err != nil {
		return result, err
	}
	if len(result.Items) > pageSize {
		result.HasMore = true
		result.Items = result.Items[:pageSize]
	}
	return result, nil
}
func (s *Store) Get(ctx context.Context, sku string) (catalog.Product, error) {
	p, err := scanProduct(s.pool.QueryRow(ctx, `SELECT `+columns+` FROM catalog_products WHERE sku = $1`, sku))
	if errors.Is(err, pgx.ErrNoRows) {
		return catalog.Product{}, catalog.ErrNotFound
	}
	return p, err
}
func (s *Store) Find(ctx context.Context, skus []string) (map[string]catalog.Product, error) {
	result := make(map[string]catalog.Product, len(skus))
	if len(skus) == 0 {
		return result, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT `+columns+` FROM catalog_products WHERE sku = ANY($1::text[]) ORDER BY sku COLLATE "C"`, skus)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		result[p.SKU] = p
	}
	return result, rows.Err()
}
