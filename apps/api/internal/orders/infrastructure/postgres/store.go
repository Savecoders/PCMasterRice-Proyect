package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/ecommerce-api/internal/orders/application"
	"github.com/Savecoders/PCMasterRice-Proyect/apps/ecommerce-api/internal/orders/domain"
)

type Store struct{ pool *pgxpool.Pool }

var _ application.PaidStore = (*Store)(nil)

func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func (s *Store) RecordPaid(ctx context.Context, id string, event application.PaidEvent) (bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer func() {
		// Cancellation must not prevent releasing the transaction/connection.
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = tx.Rollback(cleanup)
	}()
	var status string
	if err := tx.QueryRow(ctx, "SELECT status FROM web_orders WHERE id=$1 FOR UPDATE", id).Scan(&status); err != nil {
		return false, err
	}
	order, err := domain.NewWebOrder(id, status)
	if err != nil {
		return false, err
	}
	changed, err := order.MarkPaid()
	if err != nil || !changed {
		return false, err
	}
	if _, err := tx.Exec(ctx, "UPDATE web_orders SET status=$2 WHERE id=$1", id, order.Status()); err != nil {
		return false, err
	}
	// Do not suppress conflicts: a reused event ID must roll back the transition.
	if _, err := tx.Exec(ctx, "INSERT INTO outbox_events(event_id,event_type,occurred_at,body) VALUES ($1,$2,$3,$4)", event.ID, application.PaidEventType, event.OccurredAt, event.Body); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}
