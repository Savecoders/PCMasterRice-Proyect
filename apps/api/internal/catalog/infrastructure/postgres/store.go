// Package postgres implements the storefront's read-only catalog repository.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"

	catalog "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/catalog/application"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	pageSize = 24
	columns  = `sku, name, brand, category, description, price_cents, available_qty,
 to_char(restock_eta, 'YYYY-MM-DD'), alternatives, specs`
	listWhereSQL = `SELECT ` + columns + ` FROM catalog_products
 WHERE ($1 = '' OR strpos(lower(sku), lower($1)) > 0 OR strpos(lower(name), lower($1)) > 0 OR strpos(lower(brand), lower($1)) > 0)
 AND ($2 = '' OR category = $2)
 AND ($3 = '' OR brand = $3)
 AND (NOT $4 OR available_qty > 0)
 AND ($5::bigint IS NULL OR price_cents >= $5::bigint)
 AND ($6::bigint IS NULL OR price_cents <= $6::bigint)`
	categoriesSQL = `SELECT DISTINCT category COLLATE "C" FROM catalog_products ORDER BY category COLLATE "C"`
	brandsSQL     = `SELECT DISTINCT brand COLLATE "C" FROM catalog_products WHERE brand <> '' ORDER BY brand COLLATE "C"`
)

type Store struct{ pool *pgxpool.Pool }

var _ catalog.Repository = (*Store)(nil)

func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func orderByClause(sort string) string {
	switch sort {
	case catalog.SortPriceAsc:
		return ` ORDER BY price_cents ASC, sku COLLATE "C" ASC LIMIT 25 OFFSET $7`
	case catalog.SortPriceDesc:
		return ` ORDER BY price_cents DESC, sku COLLATE "C" ASC LIMIT 25 OFFSET $7`
	case catalog.SortAvailable:
		return ` ORDER BY (available_qty > 0) DESC, available_qty DESC, sku COLLATE "C" ASC LIMIT 25 OFFSET $7`
	default:
		return ` ORDER BY sku COLLATE "C" ASC LIMIT 25 OFFSET $7`
	}
}

func scanProduct(row pgx.Row) (catalog.Product, error) {
	var p catalog.Product
	var rawSpecs []byte
	err := row.Scan(
		&p.SKU,
		&p.Name,
		&p.Brand,
		&p.Category,
		&p.Description,
		&p.PriceCents,
		&p.AvailableQty,
		&p.RestockETA,
		&p.Alternatives,
		&rawSpecs,
	)
	if err != nil {
		return catalog.Product{}, err
	}
	if p.Alternatives == nil {
		p.Alternatives = []string{}
	}
	if len(rawSpecs) > 0 {
		if err := json.Unmarshal(rawSpecs, &p.Specs); err != nil {
			return catalog.Product{}, fmt.Errorf("decode catalog specs for %s: %w", p.SKU, err)
		}
	}
	if p.Specs == nil {
		p.Specs = map[string]string{}
	}
	return p, nil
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

func (s *Store) queryDistinct(ctx context.Context, query, label string) ([]string, error) {
	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("postgres catalog %s: %w", label, err)
	}
	defer rows.Close()
	values := []string{}
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, fmt.Errorf("postgres catalog scan %s: %w", label, err)
		}
		values = append(values, value)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres catalog iterate %s: %w", label, err)
	}
	return values, nil
}

func (s *Store) List(ctx context.Context, f catalog.Filter) (catalog.Listing, error) {
	page, offset := pageWindow(f.Page)
	result := catalog.Listing{
		Items:      []catalog.Product{},
		Categories: []string{},
		Brands:     []string{},
		Page:       page,
	}
	categories, err := s.queryDistinct(ctx, categoriesSQL, "categories")
	if err != nil {
		return result, err
	}
	result.Categories = categories

	brands, err := s.queryDistinct(ctx, brandsSQL, "brands")
	if err != nil {
		return result, err
	}
	result.Brands = brands

	query := listWhereSQL + orderByClause(f.Sort)
	rows, err := s.pool.Query(ctx, query, f.Query, f.Category, f.Brand, f.AvailableOnly, f.MinPriceCents, f.MaxPriceCents, offset)
	if err != nil {
		return result, fmt.Errorf("postgres catalog list: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return result, fmt.Errorf("postgres catalog list scan: %w", err)
		}
		result.Items = append(result.Items, p)
	}
	if err := rows.Err(); err != nil {
		return result, fmt.Errorf("postgres catalog list rows: %w", err)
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
	if err != nil {
		return catalog.Product{}, fmt.Errorf("postgres catalog get: %w", err)
	}
	return p, nil
}

func (s *Store) Find(ctx context.Context, skus []string) (map[string]catalog.Product, error) {
	result := make(map[string]catalog.Product, len(skus))
	if len(skus) == 0 {
		return result, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT `+columns+` FROM catalog_products WHERE sku = ANY($1::text[]) ORDER BY sku COLLATE "C"`, skus)
	if err != nil {
		return nil, fmt.Errorf("postgres catalog find: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, fmt.Errorf("postgres catalog find scan: %w", err)
		}
		result[p.SKU] = p
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres catalog find rows: %w", err)
	}
	return result, nil
}
