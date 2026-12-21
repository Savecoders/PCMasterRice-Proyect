// Package postgres applies idempotent ERP read-model projections and Saga order transitions.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	app "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/sync/application"
	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/sync/domain"
)

var ErrProductNotProjected = errors.New("sync: catalog product not yet projected")

type Store struct{ pool *pgxpool.Pool }

var _ app.ProjectionStore = (*Store)(nil)

func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func claimInbox(ctx context.Context, tx pgx.Tx, eventID, eventType string) (bool, error) {
	var claimed string
	err := tx.QueryRow(
		ctx,
		`INSERT INTO inbox_processed_events (event_id, event_type)
		 VALUES ($1, $2)
		 ON CONFLICT (event_id) DO NOTHING
		 RETURNING event_id`,
		eventID,
		eventType,
	).Scan(&claimed)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func parseDatePtr(raw *string) *time.Time {
	if raw == nil || *raw == "" {
		return nil
	}
	if t, err := time.Parse(time.RFC3339, *raw); err == nil {
		u := t.UTC()
		return &u
	}
	if t, err := time.Parse("2006-01-02", *raw); err == nil {
		u := t.UTC()
		return &u
	}
	return nil
}

func (s *Store) withInboxTx(ctx context.Context, eventID, eventType string, fn func(pgx.Tx) error) (bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("sync begin tx: %w", err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = tx.Rollback(cleanup)
	}()

	claimed, err := claimInbox(ctx, tx, eventID, eventType)
	if err != nil {
		return false, fmt.Errorf("sync claim inbox: %w", err)
	}
	if !claimed {
		return false, nil
	}
	if err := fn(tx); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("sync commit: %w", err)
	}
	return true, nil
}

func (s *Store) UpsertCatalogProduct(ctx context.Context, eventID string, p app.ProductUpsert) (bool, error) {
	alts := p.Alternatives
	if alts == nil {
		alts = []string{}
	}
	specs := p.Specs
	if specs == nil {
		specs = map[string]string{}
	}
	specsJSON, err := json.Marshal(specs)
	if err != nil {
		return false, err
	}
	return s.withInboxTx(ctx, eventID, domain.EventCatalogUpserted, func(tx pgx.Tx) error {
		_, err := tx.Exec(
			ctx,
			`INSERT INTO catalog_products (sku, name, category, brand, description, price_cents, available_qty, alternatives, specs)
			 VALUES ($1, $2, $3, $4, $5, $6, 0, $7, $8::jsonb)
			 ON CONFLICT (sku) DO UPDATE
			   SET name = EXCLUDED.name,
			       category = EXCLUDED.category,
			       brand = EXCLUDED.brand,
			       description = EXCLUDED.description,
			       price_cents = EXCLUDED.price_cents,
			       alternatives = CASE
			         WHEN cardinality(EXCLUDED.alternatives) > 0 THEN EXCLUDED.alternatives
			         ELSE catalog_products.alternatives
			       END,
			       specs = COALESCE(catalog_products.specs, '{}'::jsonb) || EXCLUDED.specs`,
			p.SKU, p.Name, p.Category, p.Brand, p.Description, p.PriceCents, alts, specsJSON,
		)
		return err
	})
}

func (s *Store) UpdateProductStock(ctx context.Context, eventID string, u app.StockUpdate) (bool, error) {
	eta := parseDatePtr(u.ExpectedRestockAt)
	return s.withInboxTx(ctx, eventID, domain.EventStockUpdated, func(tx pgx.Tx) error {
		tag, err := tx.Exec(
			ctx,
			`UPDATE catalog_products
			 SET available_qty = $2,
			     in_transit_qty = $3,
			     restock_eta = $4
			 WHERE sku = $1`,
			u.SKU, u.AvailableQty, u.InTransitQty, eta,
		)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrProductNotProjected
		}
		return nil
	})
}

func (s *Store) UpdateRestockETA(ctx context.Context, eventID string, u app.RestockEtaUpdate) (bool, error) {
	eta := parseDatePtr(u.ExpectedRestockAt)
	return s.withInboxTx(ctx, eventID, domain.EventRestockEta, func(tx pgx.Tx) error {
		tag, err := tx.Exec(
			ctx,
			`UPDATE catalog_products
			 SET in_transit_qty = $2,
			     restock_eta = $3
			 WHERE sku = $1`,
			u.SKU, u.InTransitQty, eta,
		)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrProductNotProjected
		}
		return nil
	})
}

func (s *Store) ConfirmOrder(ctx context.Context, eventID, orderID string) (bool, error) {
	return s.withInboxTx(ctx, eventID, domain.EventOrderConfirmed, func(tx pgx.Tx) error {
		_, err := tx.Exec(
			ctx,
			`UPDATE web_orders
			 SET status = 'CONFIRMED'
			 WHERE id = $1::uuid AND status = 'PAID_PENDING_FULFILLMENT'`,
			orderID,
		)
		return err
	})
}

func (s *Store) LookupOrderForCompensation(ctx context.Context, orderID string) (app.CompensationOrder, error) {
	var (
		status string
		total  *int64
		pi     *string
		refund *string
	)
	err := s.pool.QueryRow(
		ctx,
		`SELECT status, total_cents, stripe_payment_intent_id, refund_id
		 FROM web_orders WHERE id = $1::uuid`,
		orderID,
	).Scan(&status, &total, &pi, &refund)
	if errors.Is(err, pgx.ErrNoRows) {
		return app.CompensationOrder{OrderID: orderID, AlreadyCompensated: true}, nil
	}
	if err != nil {
		return app.CompensationOrder{}, fmt.Errorf("lookup compensation order: %w", err)
	}
	out := app.CompensationOrder{
		OrderID:            orderID,
		AlreadyCompensated: status == "OUT_OF_STOCK_COMPENSATED" || (refund != nil && *refund != ""),
	}
	if total != nil {
		out.TotalCents = *total
	}
	if pi != nil {
		out.StripePaymentIntentID = *pi
	}
	return out, nil
}

func (s *Store) CompensateOrder(ctx context.Context, eventID, orderID, refundID, reason string) (bool, error) {
	return s.withInboxTx(ctx, eventID, domain.EventOrderRejected, func(tx pgx.Tx) error {
		var refundArg any
		if refundID != "" {
			refundArg = refundID
		}
		_, err := tx.Exec(
			ctx,
			`UPDATE web_orders
			 SET status = 'OUT_OF_STOCK_COMPENSATED',
			     refund_id = COALESCE(refund_id, $2),
			     compensation_reason = $3
			 WHERE id = $1::uuid AND status = 'PAID_PENDING_FULFILLMENT'`,
			orderID,
			refundArg,
			reason,
		)
		return err
	})
}
