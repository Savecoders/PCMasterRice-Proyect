package rabbitmq

import (
	"context"
	"errors"
	"testing"
	"time"

	syncdomain "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/sync/domain"
)

type stubHandler struct {
	fn func(ctx context.Context, raw []byte) (bool, error)
}

func (s stubHandler) Handle(ctx context.Context, raw []byte) (bool, error) {
	return s.fn(ctx, raw)
}

func TestConsumerDecideBoundsRetriesAndDeadLettersPoisonMessages(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("invalid envelope routes immediately to DLQ", func(t *testing.T) {
		t.Parallel()
		c := newConsumerWithHandler("", []string{"q"}, 1, 1, 3, time.Millisecond, stubHandler{
			fn: func(context.Context, []byte) (bool, error) {
				return false, syncdomain.ErrInvalidEnvelope
			},
		}, nil)

		outcome, _ := c.decide(ctx, "q", "rk", "msg-invalid", []byte(`{}`))
		if outcome != outcomeDLQ {
			t.Fatalf("expected outcomeDLQ, got %v", outcome)
		}
		if len(c.attempts) != 0 {
			t.Fatalf("expected attempt tracker cleaned up, got %d", len(c.attempts))
		}
	})

	t.Run("transient error recovers and cleans up tracker", func(t *testing.T) {
		t.Parallel()
		calls := 0
		c := newConsumerWithHandler("", []string{"q"}, 1, 1, 3, 10*time.Millisecond, stubHandler{
			fn: func(context.Context, []byte) (bool, error) {
				calls++
				if calls < 2 {
					return false, errors.New("product not projected yet")
				}
				return true, nil
			},
		}, nil)

		outcome1, delay1 := c.decide(ctx, "q", "inventory.stock.updated", "msg-transient", []byte(`{"sku":"A"}`))
		if outcome1 != outcomeRetry || delay1 != 10*time.Millisecond {
			t.Fatalf("attempt 1: expected outcomeRetry/10ms, got %v/%v", outcome1, delay1)
		}
		outcome2, _ := c.decide(ctx, "q", "inventory.stock.updated", "msg-transient", []byte(`{"sku":"A"}`))
		if outcome2 != outcomeAck {
			t.Fatalf("attempt 2: expected outcomeAck, got %v", outcome2)
		}
		if len(c.attempts) != 0 {
			t.Fatalf("expected tracker empty after ACK, got %d", len(c.attempts))
		}
	})

	t.Run("persistent poison error dead-letters at maxRetries", func(t *testing.T) {
		t.Parallel()
		c := newConsumerWithHandler("", []string{"q"}, 1, 1, 3, 5*time.Millisecond, stubHandler{
			fn: func(context.Context, []byte) (bool, error) {
				return false, errors.New("db check constraint violation")
			},
		}, nil)

		if got, d := c.decide(ctx, "q", "rk", "msg-poison", []byte(`{"bad":1}`)); got != outcomeRetry || d != 5*time.Millisecond {
			t.Fatalf("attempt 1: expected retry/5ms, got %v/%v", got, d)
		}
		if got, d := c.decide(ctx, "q", "rk", "msg-poison", []byte(`{"bad":1}`)); got != outcomeRetry || d != 10*time.Millisecond {
			t.Fatalf("attempt 2: expected retry/10ms, got %v/%v", got, d)
		}
		if got, _ := c.decide(ctx, "q", "rk", "msg-poison", []byte(`{"bad":1}`)); got != outcomeDLQ {
			t.Fatalf("attempt 3: expected outcomeDLQ, got %v", got)
		}
		if len(c.attempts) != 0 {
			t.Fatalf("expected tracker cleaned up on DLQ, got %d", len(c.attempts))
		}
	})
}
