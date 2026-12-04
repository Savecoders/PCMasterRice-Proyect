package outbox

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrStaleClaim means the event was already completed or its lease reclaimed.
var ErrStaleClaim = errors.New("outbox claim is no longer current")

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

func (s *Postgres) Claim(ctx context.Context, limit int, lease time.Duration) ([]Claim, error) {
	if limit < 1 || limit > batchSize || lease < time.Microsecond {
		return nil, errors.New("invalid outbox claim limits")
	}

	// One statement atomically leases and returns the rows. CollectRows closes
	// the result before returning, so no lock is held when the caller publishes.
	rows, err := s.pool.Query(ctx, `
WITH due AS (
    SELECT event_id FROM outbox_events
    WHERE published_at IS NULL AND next_attempt_at <= statement_timestamp()
    ORDER BY next_attempt_at, event_id
    LIMIT $1 FOR UPDATE SKIP LOCKED
)
UPDATE outbox_events AS e
SET next_attempt_at = statement_timestamp() + ($2::bigint * interval '1 microsecond'),
    attempts = e.attempts + 1
FROM due
WHERE e.event_id = due.event_id
RETURNING e.event_id::text AS id, e.event_type AS routing_key,
          e.body, e.occurred_at, e.attempts AS attempt`, limit, lease.Microseconds())
	if err != nil {
		return nil, fmt.Errorf("claim outbox events: %w", err)
	}
	claims, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Claim])
	if err != nil {
		return nil, fmt.Errorf("read outbox claims: %w", err)
	}
	return claims, nil
}

func (s *Postgres) MarkPublished(ctx context.Context, claim Claim) error {
	return s.finish(ctx, claim, `
UPDATE outbox_events SET published_at = statement_timestamp()
WHERE event_id = $1 AND attempts = $2 AND published_at IS NULL`)
}

func (s *Postgres) Retry(ctx context.Context, claim Claim, delay time.Duration) error {
	if delay <= 0 || delay > maxRetry {
		return errors.New("invalid outbox retry delay")
	}
	return s.finish(ctx, claim, `
UPDATE outbox_events
SET next_attempt_at = statement_timestamp() + ($3::bigint * interval '1 microsecond')
WHERE event_id = $1 AND attempts = $2 AND published_at IS NULL`, delay.Microseconds())
}

func (s *Postgres) finish(ctx context.Context, claim Claim, statement string, args ...any) error {
	params := append([]any{claim.ID, claim.Attempt}, args...)
	result, err := s.pool.Exec(ctx, statement, params...)
	if err != nil {
		return fmt.Errorf("complete outbox claim: %w", err)
	}
	if result.RowsAffected() != 1 {
		return ErrStaleClaim
	}
	return nil
}
