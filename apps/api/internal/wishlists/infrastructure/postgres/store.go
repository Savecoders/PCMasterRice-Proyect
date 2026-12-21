// Package postgres persists authenticated saved wishlists in PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	catalog "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/catalog/application"
	app "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/wishlists/application"
	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/wishlists/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store implements wishlists application.Repository on PostgreSQL.
type Store struct {
	pool *pgxpool.Pool
}

var _ app.Repository = (*Store)(nil)

// New constructs a PostgreSQL-backed wishlist store.
func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (s *Store) Create(ctx context.Context, owner, name string) (app.Wishlist, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return app.Wishlist{}, fmt.Errorf("postgres wishlists begin tx: %w", err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = tx.Rollback(cleanup)
	}()

	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", "wishlists:"+owner); err != nil {
		return app.Wishlist{}, fmt.Errorf("postgres wishlists lock owner: %w", err)
	}

	var count int
	if err := tx.QueryRow(ctx, "SELECT count(*)::integer FROM wishlists WHERE owner_id = $1", owner).Scan(&count); err != nil {
		return app.Wishlist{}, fmt.Errorf("postgres wishlists count: %w", err)
	}
	if count >= domain.MaxListsPerOwner {
		return app.Wishlist{}, domain.ErrLimit
	}

	var (
		id        string
		stored    string
		createdAt time.Time
	)
	err = tx.QueryRow(
		ctx,
		`INSERT INTO wishlists (owner_id, name) VALUES ($1, $2) RETURNING id::text, name, created_at`,
		owner,
		name,
	).Scan(&id, &stored, &createdAt)
	if isUniqueViolation(err) {
		return app.Wishlist{}, domain.ErrDuplicateName
	}
	if err != nil {
		return app.Wishlist{}, fmt.Errorf("postgres wishlists insert: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return app.Wishlist{}, fmt.Errorf("postgres wishlists commit: %w", err)
	}
	return app.Wishlist{
		ID:        id,
		Name:      stored,
		Items:     []app.Item{},
		Currency:  "USD",
		CreatedAt: createdAt.UTC().Format(time.RFC3339),
	}, nil
}

func (s *Store) Delete(ctx context.Context, owner, id string) error {
	tag, err := s.pool.Exec(ctx, "DELETE FROM wishlists WHERE id = $1::uuid AND owner_id = $2", id, owner)
	if err != nil {
		return fmt.Errorf("postgres wishlists delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) AddItem(ctx context.Context, owner, id, sku string) (app.Wishlist, bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return app.Wishlist{}, false, fmt.Errorf("postgres wishlist add begin tx: %w", err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = tx.Rollback(cleanup)
	}()

	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", "wishlists:"+owner); err != nil {
		return app.Wishlist{}, false, fmt.Errorf("postgres wishlist add lock: %w", err)
	}

	var exists bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM wishlists WHERE id = $1::uuid AND owner_id = $2)", id, owner).Scan(&exists); err != nil {
		return app.Wishlist{}, false, fmt.Errorf("postgres wishlist check owner: %w", err)
	}
	if !exists {
		return app.Wishlist{}, false, domain.ErrNotFound
	}

	var productExists bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM catalog_products WHERE sku = $1)", sku).Scan(&productExists); err != nil {
		return app.Wishlist{}, false, fmt.Errorf("postgres wishlist check sku: %w", err)
	}
	if !productExists {
		return app.Wishlist{}, false, catalog.ErrNotFound
	}

	var alreadyPresent bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM wishlist_items WHERE wishlist_id = $1::uuid AND sku = $2)", id, sku).Scan(&alreadyPresent); err != nil {
		return app.Wishlist{}, false, fmt.Errorf("postgres wishlist check item: %w", err)
	}

	created := false
	if !alreadyPresent {
		var itemCount int
		if err := tx.QueryRow(ctx, "SELECT count(*)::integer FROM wishlist_items WHERE wishlist_id = $1::uuid", id).Scan(&itemCount); err != nil {
			return app.Wishlist{}, false, fmt.Errorf("postgres wishlist count items: %w", err)
		}
		if itemCount >= domain.MaxItemsPerList {
			return app.Wishlist{}, false, domain.ErrLimit
		}
		tag, err := tx.Exec(
			ctx,
			`INSERT INTO wishlist_items (wishlist_id, sku) VALUES ($1::uuid, $2) ON CONFLICT (wishlist_id, sku) DO NOTHING`,
			id,
			sku,
		)
		if err != nil {
			return app.Wishlist{}, false, fmt.Errorf("postgres wishlist insert item: %w", err)
		}
		created = tag.RowsAffected() > 0
		if created {
			if _, err := tx.Exec(ctx, "UPDATE wishlists SET updated_at = now() WHERE id = $1::uuid", id); err != nil {
				return app.Wishlist{}, false, fmt.Errorf("postgres wishlist touch: %w", err)
			}
		}
	}

	wl, err := loadOne(ctx, tx, owner, id)
	if err != nil {
		return app.Wishlist{}, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return app.Wishlist{}, false, fmt.Errorf("postgres wishlist add commit: %w", err)
	}
	return wl, created, nil
}

func (s *Store) RemoveItem(ctx context.Context, owner, id, sku string) error {
	tag, err := s.pool.Exec(
		ctx,
		`DELETE FROM wishlist_items wi
		 USING wishlists w
		 WHERE wi.wishlist_id = w.id AND w.id = $1::uuid AND w.owner_id = $2 AND wi.sku = $3`,
		id,
		owner,
		sku,
	)
	if err != nil {
		return fmt.Errorf("postgres wishlist remove item: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) Get(ctx context.Context, owner, id string) (app.Wishlist, error) {
	return loadOne(ctx, s.pool, owner, id)
}

func (s *Store) ListByOwner(ctx context.Context, owner string) ([]app.Wishlist, error) {
	rows, err := s.pool.Query(
		ctx,
		`SELECT id::text, name, created_at
		 FROM wishlists
		 WHERE owner_id = $1
		 ORDER BY created_at DESC, id DESC
		 LIMIT $2`,
		owner,
		domain.MaxListsPerOwner,
	)
	if err != nil {
		return nil, fmt.Errorf("postgres wishlists list: %w", err)
	}
	defer rows.Close()

	lists := []app.Wishlist{}
	indexByID := map[string]int{}
	ids := []string{}
	for rows.Next() {
		var (
			wl        app.Wishlist
			createdAt time.Time
		)
		if err := rows.Scan(&wl.ID, &wl.Name, &createdAt); err != nil {
			return nil, fmt.Errorf("postgres wishlists list scan: %w", err)
		}
		wl.Items = []app.Item{}
		wl.Currency = "USD"
		wl.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		indexByID[wl.ID] = len(lists)
		ids = append(ids, wl.ID)
		lists = append(lists, wl)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres wishlists list rows: %w", err)
	}
	if len(ids) == 0 {
		return lists, nil
	}

	itemRows, err := s.pool.Query(
		ctx,
		`SELECT wi.wishlist_id::text, p.sku, p.name, p.brand, p.category, p.price_cents, p.available_qty, p.restock_eta::text, wi.added_at
		 FROM wishlist_items wi
		 JOIN catalog_products p ON p.sku = wi.sku
		 WHERE wi.wishlist_id = ANY($1::uuid[])
		 ORDER BY wi.added_at ASC, p.sku COLLATE "C" ASC`,
		ids,
	)
	if err != nil {
		return nil, fmt.Errorf("postgres wishlist items batch: %w", err)
	}
	defer itemRows.Close()

	for itemRows.Next() {
		var (
			wlID    string
			item    app.Item
			addedAt time.Time
		)
		if err := itemRows.Scan(
			&wlID,
			&item.SKU,
			&item.Name,
			&item.Brand,
			&item.Category,
			&item.PriceCents,
			&item.AvailableQty,
			&item.RestockETA,
			&addedAt,
		); err != nil {
			return nil, fmt.Errorf("postgres wishlist items scan: %w", err)
		}
		item.AddedAt = addedAt.UTC().Format(time.RFC3339)
		idx, ok := indexByID[wlID]
		if !ok {
			continue
		}
		if err := appendItem(&lists[idx], item); err != nil {
			return nil, err
		}
	}
	if err := itemRows.Err(); err != nil {
		return nil, fmt.Errorf("postgres wishlist items rows: %w", err)
	}
	return lists, nil
}

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func loadOne(ctx context.Context, q querier, owner, id string) (app.Wishlist, error) {
	var (
		wl        app.Wishlist
		createdAt time.Time
	)
	err := q.QueryRow(
		ctx,
		`SELECT id::text, name, created_at FROM wishlists WHERE id = $1::uuid AND owner_id = $2`,
		id,
		owner,
	).Scan(&wl.ID, &wl.Name, &createdAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return app.Wishlist{}, domain.ErrNotFound
	}
	if err != nil {
		return app.Wishlist{}, fmt.Errorf("postgres wishlist get: %w", err)
	}
	wl.Items = []app.Item{}
	wl.Currency = "USD"
	wl.CreatedAt = createdAt.UTC().Format(time.RFC3339)

	rows, err := q.Query(
		ctx,
		`SELECT p.sku, p.name, p.brand, p.category, p.price_cents, p.available_qty, p.restock_eta::text, wi.added_at
		 FROM wishlist_items wi
		 JOIN catalog_products p ON p.sku = wi.sku
		 WHERE wi.wishlist_id = $1::uuid
		 ORDER BY wi.added_at ASC, p.sku COLLATE "C" ASC`,
		id,
	)
	if err != nil {
		return app.Wishlist{}, fmt.Errorf("postgres wishlist get items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var (
			item    app.Item
			addedAt time.Time
		)
		if err := rows.Scan(
			&item.SKU,
			&item.Name,
			&item.Brand,
			&item.Category,
			&item.PriceCents,
			&item.AvailableQty,
			&item.RestockETA,
			&addedAt,
		); err != nil {
			return app.Wishlist{}, fmt.Errorf("postgres wishlist get item scan: %w", err)
		}
		item.AddedAt = addedAt.UTC().Format(time.RFC3339)
		if err := appendItem(&wl, item); err != nil {
			return app.Wishlist{}, err
		}
	}
	if err := rows.Err(); err != nil {
		return app.Wishlist{}, fmt.Errorf("postgres wishlist get items rows: %w", err)
	}
	return wl, nil
}

func appendItem(wl *app.Wishlist, item app.Item) error {
	if item.PriceCents < 0 || item.PriceCents > math.MaxInt64-wl.TotalCents {
		return domain.ErrLimit
	}
	wl.TotalCents += item.PriceCents
	if item.AvailableQty > 0 {
		wl.InStockCount++
	}
	wl.Items = append(wl.Items, item)
	return nil
}
