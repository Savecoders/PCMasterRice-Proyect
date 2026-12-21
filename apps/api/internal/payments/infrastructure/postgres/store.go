// Package postgres persists Stripe Checkout sessions and atomic webhook-to-outbox transitions.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	ordersdomain "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/orders/domain"
	app "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/payments/application"
	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/payments/domain"
	syncdomain "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/sync/domain"
)

type Store struct{ pool *pgxpool.Pool }

var _ app.Store = (*Store)(nil)

func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

type storedLine struct {
	SKU            string `json:"sku"`
	Name           string `json:"name"`
	Quantity       int    `json:"quantity"`
	UnitPriceCents int64  `json:"unitPriceCents"`
}

func decodeStoredItems(raw []byte) ([]app.CheckoutItem, error) {
	var lines []storedLine
	if err := json.Unmarshal(raw, &lines); err != nil {
		return nil, err
	}
	out := make([]app.CheckoutItem, len(lines))
	for i, l := range lines {
		out[i] = app.CheckoutItem{
			SKU:            l.SKU,
			Name:           l.Name,
			Quantity:       l.Quantity,
			UnitPriceCents: l.UnitPriceCents,
		}
	}
	return out, nil
}

func (s *Store) GetPayableOrder(ctx context.Context, owner, orderID string) (app.PayableOrder, error) {
	var (
		status     string
		totalCents int64
		billing    string
		itemsRaw   []byte
	)
	err := s.pool.QueryRow(
		ctx,
		`SELECT status, COALESCE(total_cents, 0), billing_doc_type, COALESCE(items, '[]'::jsonb)
		 FROM web_orders
		 WHERE id = $1::uuid AND owner_id = $2`,
		orderID,
		owner,
	).Scan(&status, &totalCents, &billing, &itemsRaw)
	if errors.Is(err, pgx.ErrNoRows) {
		return app.PayableOrder{}, domain.ErrNotFound
	}
	if err != nil {
		return app.PayableOrder{}, fmt.Errorf("payments get order: %w", err)
	}
	items, err := decodeStoredItems(itemsRaw)
	if err != nil {
		return app.PayableOrder{}, fmt.Errorf("payments decode items: %w", err)
	}
	return app.PayableOrder{
		ID:             orderID,
		OwnerID:        owner,
		Status:         status,
		TotalCents:     totalCents,
		BillingDocType: billing,
		Items:          items,
	}, nil
}

func (s *Store) SaveStripeSession(ctx context.Context, owner, orderID, sessionID, billingDocType string) error {
	tag, err := s.pool.Exec(
		ctx,
		`UPDATE web_orders
		 SET stripe_session_id = $3, billing_doc_type = $4
		 WHERE id = $1::uuid AND owner_id = $2 AND status = 'PAYMENT_PROCESSING'`,
		orderID,
		owner,
		sessionID,
		billingDocType,
	)
	if err != nil {
		return fmt.Errorf("payments save session: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrInvalidState
	}
	return nil
}

func (s *Store) ConfirmPaidFromWebhook(
	ctx context.Context,
	stripeEventID string,
	orderID string,
	paymentIntentID string,
	outboxEventID string,
	occurredAt time.Time,
	buildEnvelope func(order app.PayableOrder) ([]byte, error),
) (bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("payments begin tx: %w", err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = tx.Rollback(cleanup)
	}()

	var claimed string
	err = tx.QueryRow(
		ctx,
		`INSERT INTO inbox_processed_events (event_id, event_type)
		 VALUES ($1, 'stripe.checkout.session.completed')
		 ON CONFLICT (event_id) DO NOTHING
		 RETURNING event_id`,
		stripeEventID,
	).Scan(&claimed)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("payments claim stripe inbox: %w", err)
	}

	var (
		ownerID    string
		status     string
		totalCents int64
		billing    string
		itemsRaw   []byte
	)
	err = tx.QueryRow(
		ctx,
		`SELECT COALESCE(owner_id, 'guest'), status, COALESCE(total_cents, 0), billing_doc_type, COALESCE(items, '[]'::jsonb)
		 FROM web_orders
		 WHERE id = $1::uuid
		 FOR UPDATE`,
		orderID,
	).Scan(&ownerID, &status, &totalCents, &billing, &itemsRaw)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, domain.ErrNotFound
	}
	if err != nil {
		return false, fmt.Errorf("payments lock order: %w", err)
	}

	if status == ordersdomain.PaidPendingFulfillment ||
		status == "CONFIRMED" ||
		status == "OUT_OF_STOCK_COMPENSATED" {
		if err := tx.Commit(ctx); err != nil {
			return false, err
		}
		return false, nil
	}

	agg, err := ordersdomain.NewWebOrder(orderID, status)
	if err != nil {
		return false, domain.ErrInvalidState
	}
	changed, err := agg.MarkPaid()
	if err != nil || !changed {
		if err := tx.Commit(ctx); err != nil {
			return false, err
		}
		return false, nil
	}

	items, err := decodeStoredItems(itemsRaw)
	if err != nil {
		return false, fmt.Errorf("payments decode order items: %w", err)
	}
	body, err := buildEnvelope(app.PayableOrder{
		ID:             orderID,
		OwnerID:        ownerID,
		Status:         agg.Status(),
		TotalCents:     totalCents,
		BillingDocType: billing,
		Items:          items,
	})
	if err != nil {
		return false, err
	}

	if _, err := tx.Exec(
		ctx,
		`UPDATE web_orders
		 SET status = $2, stripe_payment_intent_id = $3
		 WHERE id = $1::uuid`,
		orderID,
		agg.Status(),
		paymentIntentID,
	); err != nil {
		return false, fmt.Errorf("payments update order paid: %w", err)
	}

	if _, err := tx.Exec(
		ctx,
		`INSERT INTO outbox_events (event_id, event_type, occurred_at, body)
		 VALUES ($1::uuid, $2, $3, $4)`,
		outboxEventID,
		syncdomain.EventOrderPaid,
		occurredAt,
		body,
	); err != nil {
		return false, fmt.Errorf("payments insert outbox: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("payments commit: %w", err)
	}
	return true, nil
}
