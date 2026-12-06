package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	app "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/orders/application"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CheckoutStore struct{ pool *pgxpool.Pool }

var _ app.CheckoutStore = (*CheckoutStore)(nil)

func NewCheckoutStore(pool *pgxpool.Pool) *CheckoutStore { return &CheckoutStore{pool: pool} }

const checkoutColumns = "id::text,status,items,total_cents"

func scanCheckout(row pgx.Row) (app.Order, error) {
	var o app.Order
	var body []byte
	if err := row.Scan(&o.ID, &o.Status, &body, &o.TotalCents); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return o, app.ErrNotFound
		}
		return o, fmt.Errorf("scan checkout order: %w", err)
	}
	if err := json.Unmarshal(body, &o.Items); err != nil {
		return app.Order{}, fmt.Errorf("decode checkout order items: %w", err)
	}
	if o.Items == nil {
		o.Items = []app.Line{}
	}
	o.Currency = "USD"
	return o, nil
}

func (s *CheckoutStore) ByRevision(ctx context.Context, owner, revision string) (app.Order, error) {
	o, err := scanCheckout(s.pool.QueryRow(ctx, "SELECT "+checkoutColumns+" FROM web_orders WHERE owner_id=$1 AND cart_revision=$2", owner, revision))
	if err != nil {
		return app.Order{}, fmt.Errorf("postgres checkout by revision: %w", err)
	}
	return o, nil
}

func (s *CheckoutStore) Get(ctx context.Context, owner, id string) (app.Order, error) {
	if !app.ValidOrderID(id) {
		return app.Order{}, app.ErrNotFound
	}
	o, err := scanCheckout(s.pool.QueryRow(ctx, "SELECT "+checkoutColumns+" FROM web_orders WHERE owner_id=$1 AND id=$2::uuid", owner, id))
	if err != nil {
		return app.Order{}, fmt.Errorf("postgres checkout get: %w", err)
	}
	return o, nil
}

func (s *CheckoutStore) List(ctx context.Context, owner string) ([]app.Order, error) {
	rows, err := s.pool.Query(ctx, "SELECT "+checkoutColumns+" FROM web_orders WHERE owner_id=$1 ORDER BY created_at DESC,id DESC LIMIT 20", owner)
	if err != nil {
		return nil, fmt.Errorf("postgres checkout list: %w", err)
	}
	defer rows.Close()
	orders := []app.Order{}
	for rows.Next() {
		o, err := scanCheckout(rows)
		if err != nil {
			return nil, fmt.Errorf("postgres checkout list: %w", err)
		}
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres checkout list rows: %w", err)
	}
	return orders, nil
}

func (s *CheckoutStore) Insert(ctx context.Context, owner, revision string, items map[string]int, expectedTotal int64) (app.Order, bool, error) {
	invalidHeader := owner == "" || !app.ValidRevision(revision) || expectedTotal < 0
	if invalidHeader || app.ValidateCartItems(items) != nil {
		return app.Order{}, false, app.ErrStaleCart
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return app.Order{}, false, fmt.Errorf("postgres checkout begin tx: %w", err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = tx.Rollback(cleanup)
	}()
	existing, err := scanCheckout(tx.QueryRow(ctx, "SELECT "+checkoutColumns+" FROM web_orders WHERE owner_id=$1 AND cart_revision=$2", owner, revision))
	if err == nil {
		return existing, false, nil
	}
	if !errors.Is(err, app.ErrNotFound) {
		return app.Order{}, false, fmt.Errorf("postgres checkout lookup existing: %w", err)
	}
	basket, err := json.Marshal(items)
	if err != nil {
		return app.Order{}, false, fmt.Errorf("postgres checkout encode basket: %w", err)
	}
	// One statement observes all prices and stock in one PostgreSQL snapshot.
	rows, err := tx.Query(ctx, `SELECT p.sku,p.name,p.price_cents,p.available_qty,b.value::integer
 FROM jsonb_each_text($1::jsonb) b JOIN catalog_products p ON p.sku=b.key ORDER BY p.sku COLLATE "C"`, basket)
	if err != nil {
		return app.Order{}, false, fmt.Errorf("postgres checkout query catalog: %w", err)
	}
	lines := []app.Line{}
	var total int64
	valid := true
	for rows.Next() {
		var l app.Line
		var available int
		if err := rows.Scan(&l.SKU, &l.Name, &l.UnitPriceCents, &available, &l.Quantity); err != nil {
			rows.Close()
			return app.Order{}, false, fmt.Errorf("postgres checkout scan line: %w", err)
		}
		if l.UnitPriceCents < 0 || l.Quantity > available || l.UnitPriceCents > (math.MaxInt64-total)/int64(l.Quantity) {
			valid = false
		} else {
			total += l.UnitPriceCents * int64(l.Quantity)
		}
		lines = append(lines, l)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return app.Order{}, false, fmt.Errorf("postgres checkout iterate lines: %w", err)
	}
	if !valid || len(lines) != len(items) || total != expectedTotal {
		return app.Order{}, false, app.ErrStaleCart
	}
	body, err := json.Marshal(lines)
	if err != nil {
		return app.Order{}, false, fmt.Errorf("postgres checkout encode lines: %w", err)
	}
	o, err := scanCheckout(tx.QueryRow(ctx, `INSERT INTO web_orders(id,status,owner_id,cart_revision,total_cents,items)
 VALUES(gen_random_uuid(),'PAYMENT_PROCESSING',$1,$2,$3,$4)
 ON CONFLICT (owner_id,cart_revision) DO NOTHING RETURNING `+checkoutColumns, owner, revision, total, body))
	created := true
	if errors.Is(err, app.ErrNotFound) {
		created = false
		o, err = scanCheckout(tx.QueryRow(ctx, "SELECT "+checkoutColumns+" FROM web_orders WHERE owner_id=$1 AND cart_revision=$2", owner, revision))
	}
	if err != nil {
		return app.Order{}, false, fmt.Errorf("postgres checkout insert order: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return app.Order{}, false, fmt.Errorf("postgres checkout commit tx: %w", err)
	}
	return o, created, nil
}
