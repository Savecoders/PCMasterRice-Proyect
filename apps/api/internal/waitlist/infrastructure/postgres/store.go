// Package postgres persists FIFO restock waitlist subscriptions in PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	catalog "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/catalog/application"
	app "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/waitlist/application"
	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/waitlist/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store implements the waitlist Repository port on PostgreSQL.
type Store struct {
	pool *pgxpool.Pool
}

var _ app.Repository = (*Store)(nil)

// New constructs a PostgreSQL-backed FIFO waitlist store.
func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

const getBySKUSQL = `
WITH queued AS (
	SELECT
		id,
		sku,
		owner_id,
		status,
		created_at,
		ROW_NUMBER() OVER (ORDER BY created_at ASC, id ASC)::integer AS position,
		COUNT(*) OVER ()::integer AS queue_length
	FROM restock_waitlist_entries
	WHERE sku = $1 AND status = 'WAITING'
)
SELECT
	q.sku,
	p.name,
	p.brand,
	p.category,
	p.price_cents,
	p.available_qty,
	p.restock_eta::text,
	q.status,
	q.position,
	q.queue_length,
	q.created_at
FROM queued q
JOIN catalog_products p ON p.sku = q.sku
WHERE q.owner_id = $2
`

const listByOwnerSQL = `
WITH owner_skus AS (
	SELECT DISTINCT sku
	FROM restock_waitlist_entries
	WHERE owner_id = $1 AND status = 'WAITING'
),
queued AS (
	SELECT
		w.id,
		w.sku,
		w.owner_id,
		w.status,
		w.created_at,
		ROW_NUMBER() OVER (PARTITION BY w.sku ORDER BY w.created_at ASC, w.id ASC)::integer AS position,
		COUNT(*) OVER (PARTITION BY w.sku)::integer AS queue_length
	FROM restock_waitlist_entries w
	JOIN owner_skus os ON os.sku = w.sku
	WHERE w.status = 'WAITING'
)
SELECT
	q.sku,
	p.name,
	p.brand,
	p.category,
	p.price_cents,
	p.available_qty,
	p.restock_eta::text,
	q.status,
	q.position,
	q.queue_length,
	q.created_at
FROM queued q
JOIN catalog_products p ON p.sku = q.sku
WHERE q.owner_id = $1
ORDER BY q.created_at DESC, q.id DESC
LIMIT $2
`

func scanSubscription(row pgx.Row) (app.Subscription, error) {
	var (
		sub       app.Subscription
		createdAt time.Time
	)
	err := row.Scan(
		&sub.SKU,
		&sub.ProductName,
		&sub.Brand,
		&sub.Category,
		&sub.PriceCents,
		&sub.AvailableQty,
		&sub.RestockETA,
		&sub.Status,
		&sub.Position,
		&sub.QueueLength,
		&createdAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return app.Subscription{}, domain.ErrNotFound
		}
		return app.Subscription{}, fmt.Errorf("scan waitlist subscription: %w", err)
	}
	sub.CreatedAt = createdAt.UTC().Format(time.RFC3339)
	return sub, nil
}

// Subscribe atomically verifies stock is zero, enforces MaxActivePerOwner under an
// advisory per-owner lock, idempotently inserts into the FIFO queue, and returns
// the caller's exact FIFO position.
func (s *Store) Subscribe(ctx context.Context, owner, sku string) (app.Subscription, bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return app.Subscription{}, false, fmt.Errorf("postgres waitlist begin tx: %w", err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = tx.Rollback(cleanup)
	}()

	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", "waitlist:"+owner); err != nil {
		return app.Subscription{}, false, fmt.Errorf("postgres waitlist lock owner: %w", err)
	}

	var availableQty int
	err = tx.QueryRow(ctx, "SELECT available_qty FROM catalog_products WHERE sku = $1", sku).Scan(&availableQty)
	if errors.Is(err, pgx.ErrNoRows) {
		return app.Subscription{}, false, catalog.ErrNotFound
	}
	if err != nil {
		return app.Subscription{}, false, fmt.Errorf("postgres waitlist check catalog: %w", err)
	}
	if availableQty > 0 {
		return app.Subscription{}, false, domain.ErrAlreadyInStock
	}

	existing, err := scanSubscription(tx.QueryRow(ctx, getBySKUSQL, sku, owner))
	if err == nil {
		if commitErr := tx.Commit(ctx); commitErr != nil {
			return app.Subscription{}, false, fmt.Errorf("postgres waitlist commit replay: %w", commitErr)
		}
		return existing, false, nil
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return app.Subscription{}, false, fmt.Errorf("postgres waitlist lookup existing: %w", err)
	}

	var activeCount int
	if err := tx.QueryRow(
		ctx,
		"SELECT count(*)::integer FROM restock_waitlist_entries WHERE owner_id = $1 AND status = 'WAITING'",
		owner,
	).Scan(&activeCount); err != nil {
		return app.Subscription{}, false, fmt.Errorf("postgres waitlist count active: %w", err)
	}
	if activeCount >= domain.MaxActivePerOwner {
		return app.Subscription{}, false, domain.ErrLimit
	}

	tag, err := tx.Exec(
		ctx,
		`INSERT INTO restock_waitlist_entries (sku, owner_id, status)
		 VALUES ($1, $2, 'WAITING')
		 ON CONFLICT (sku, owner_id) WHERE status = 'WAITING' DO NOTHING`,
		sku,
		owner,
	)
	if err != nil {
		return app.Subscription{}, false, fmt.Errorf("postgres waitlist insert: %w", err)
	}
	created := tag.RowsAffected() > 0

	sub, err := scanSubscription(tx.QueryRow(ctx, getBySKUSQL, sku, owner))
	if err != nil {
		return app.Subscription{}, false, fmt.Errorf("postgres waitlist load subscribed: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return app.Subscription{}, false, fmt.Errorf("postgres waitlist commit: %w", err)
	}
	return sub, created, nil
}

// Cancel transitions the owner's active WAITING subscription for sku to CANCELLED.
func (s *Store) Cancel(ctx context.Context, owner, sku string) error {
	tag, err := s.pool.Exec(
		ctx,
		`UPDATE restock_waitlist_entries
		 SET status = 'CANCELLED', updated_at = now()
		 WHERE sku = $1 AND owner_id = $2 AND status = 'WAITING'`,
		sku,
		owner,
	)
	if err != nil {
		return fmt.Errorf("postgres waitlist cancel: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// GetBySKU returns the owner's active WAITING subscription for sku with FIFO position.
func (s *Store) GetBySKU(ctx context.Context, owner, sku string) (app.Subscription, error) {
	sub, err := scanSubscription(s.pool.QueryRow(ctx, getBySKUSQL, sku, owner))
	if err != nil {
		return app.Subscription{}, fmt.Errorf("postgres waitlist get: %w", err)
	}
	return sub, nil
}

// ListByOwner returns up to MaxActivePerOwner active WAITING subscriptions for owner.
func (s *Store) ListByOwner(ctx context.Context, owner string) ([]app.Subscription, error) {
	rows, err := s.pool.Query(ctx, listByOwnerSQL, owner, domain.MaxActivePerOwner)
	if err != nil {
		return nil, fmt.Errorf("postgres waitlist list: %w", err)
	}
	defer rows.Close()

	items := []app.Subscription{}
	for rows.Next() {
		sub, err := scanSubscription(rows)
		if err != nil {
			return nil, fmt.Errorf("postgres waitlist list scan: %w", err)
		}
		items = append(items, sub)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres waitlist list rows: %w", err)
	}
	return items, nil
}
