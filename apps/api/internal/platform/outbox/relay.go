package outbox

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

const (
	batchSize      = 8
	operationLimit = time.Second
	publishLimit   = 2 * time.Second
	// Allow one claim plus a bounded publish and update per item, with margin.
	claimLease   = 30 * time.Second
	pollInterval = 250 * time.Millisecond
	maxRetry     = 30 * time.Second
)

// Claim is the validated event and the attempt number that fences its lease.
type Claim struct {
	ID, RoutingKey string
	Body           []byte
	OccurredAt     time.Time
	Attempt        int32
}

type Store interface {
	Claim(ctx context.Context, limit int, lease time.Duration) ([]Claim, error)
	MarkPublished(ctx context.Context, claim Claim) error
	Retry(ctx context.Context, claim Claim, delay time.Duration) error
}

type Publisher interface {
	Publish(ctx context.Context, eventID, routingKey string, body []byte) error
}

// Relay uses one synchronous publisher. Run and RunOnce must not overlap.
type Relay struct {
	store     Store
	publisher Publisher
	logger    *slog.Logger
}

func NewRelay(store Store, publisher Publisher, logger *slog.Logger) *Relay {
	if store == nil || publisher == nil {
		panic("outbox: nil relay dependency")
	}
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &Relay{store: store, publisher: publisher, logger: logger}
}

// RunOnce processes at most one batch. Store failures leave leases recoverable;
// publish failures schedule retries instead of marking the event published.
func (r *Relay) RunOnce(ctx context.Context) (int, error) {
	started := time.Now()
	dbCtx, cancel := context.WithTimeout(ctx, operationLimit)
	claims, err := r.store.Claim(dbCtx, batchSize, claimLease)
	cancel()
	if err != nil {
		return 0, fmt.Errorf("outbox claim batch: %w", err)
	}

	processed := 0
	for _, claim := range claims {
		if err := ctx.Err(); err != nil {
			return processed, err
		}
		// Do not start a publish if the claim could expire before we record
		// its result. Any unprocessed rows are reclaimed after expiry.
		if time.Since(started)+publishLimit+operationLimit >= claimLease {
			break
		}
		if err := r.publishClaim(ctx, claim); err != nil {
			return processed, err
		}
		processed++
	}
	return processed, nil
}

func (r *Relay) publishClaim(ctx context.Context, claim Claim) error {
	sendCtx, cancel := context.WithTimeout(ctx, publishLimit)
	err := r.publisher.Publish(sendCtx, claim.ID, claim.RoutingKey, claim.Body)
	cancel()

	// Finish recording the publish outcome under a bounded, non-cancellable
	// context so shutdown cancellation after broker confirmation does not
	// drop MarkPublished and force duplicate delivery on restart.
	dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), operationLimit)
	defer cancel()
	if err == nil {
		if markErr := r.store.MarkPublished(dbCtx, claim); markErr != nil {
			return fmt.Errorf("outbox mark published %s: %w", claim.ID, markErr)
		}
		return nil
	}

	delay := retryDelay(claim.Attempt)
	r.logger.LogAttrs(ctx, slog.LevelWarn, "outbox publish will retry",
		slog.String("event_id", claim.ID),
		slog.Int("attempt", int(claim.Attempt)),
		slog.Duration("event_age", time.Since(claim.OccurredAt)),
		slog.Duration("retry_after", delay),
		slog.Any("error", err),
	)
	if retryErr := r.store.Retry(dbCtx, claim, delay); retryErr != nil {
		return fmt.Errorf("outbox schedule retry %s: %w", claim.ID, retryErr)
	}
	return nil
}

func retryDelay(attempt int32) time.Duration {
	// Clamp before shifting so very old events cannot overflow or wrap.
	return min(maxRetry, time.Second<<min(max(attempt-1, 0), 5))
}

// Run polls when idle or after a store error. It returns after cancellation.
func (r *Relay) Run(ctx context.Context) {
	timer := time.NewTimer(pollInterval)
	timer.Stop()
	defer timer.Stop()

	for ctx.Err() == nil {
		n, err := r.RunOnce(ctx)
		if err != nil && ctx.Err() == nil {
			r.logger.WarnContext(ctx, "outbox batch could not be completed", slog.Any("error", err))
		}
		if n == batchSize && err == nil {
			continue
		}
		timer.Reset(pollInterval)
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
	}
}
