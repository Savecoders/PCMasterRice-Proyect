package outbox

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"
)

type fakeStore struct {
	event       Claim
	claimErr    error
	done        []Claim
	retry       []Claim
	delay       time.Duration
	onClaim     func()
	markHasDead bool
}

func (s *fakeStore) Claim(_ context.Context, limit int, lease time.Duration) ([]Claim, error) {
	if s.onClaim != nil {
		s.onClaim()
	}
	if s.claimErr != nil {
		return nil, s.claimErr
	}
	if limit < 1 || lease <= 0 {
		return nil, errors.New("unbounded or invalid claim")
	}
	return []Claim{s.event}, nil
}

func (s *fakeStore) MarkPublished(ctx context.Context, c Claim) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	_, s.markHasDead = ctx.Deadline()
	s.done = append(s.done, c)
	return nil
}

func (s *fakeStore) Retry(ctx context.Context, c Claim, delay time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.retry = append(s.retry, c)
	s.delay = delay
	return nil
}

type publishFunc func(context.Context, string, string, []byte) error

func (f publishFunc) Publish(ctx context.Context, id, key string, body []byte) error {
	return f(ctx, id, key, body)
}

func TestRelayOnce(t *testing.T) {
	for _, tt := range []struct {
		name string
		err  error
	}{
		{"broker confirms", nil},
		{"broker unavailable", errors.New("broker unavailable")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			event := Claim{
				ID: "event-id", RoutingKey: "ecommerce.order.paid", Body: []byte(`{"test":true}`),
				OccurredAt: time.Now(), Attempt: 1,
			}
			s := &fakeStore{event: event}
			var calls int
			p := publishFunc(func(ctx context.Context, id, key string, body []byte) error {
				calls++
				if _, ok := ctx.Deadline(); !ok {
					t.Error("publish has no deadline")
				}
				if id != event.ID || key != event.RoutingKey || !bytes.Equal(body, event.Body) {
					t.Errorf("unexpected publish: %s %s %s", id, key, body)
				}
				if len(s.done) != 0 || len(s.retry) != 0 {
					t.Error("lease was changed before the publish outcome")
				}
				return tt.err
			})
			relay := NewRelay(s, p, slog.New(slog.DiscardHandler))
			n, err := relay.RunOnce(t.Context())
			if n != 1 || err != nil || calls != 1 {
				t.Fatalf("RunOnce = (%d, %v), publish calls = %d", n, err, calls)
			}
			if tt.err == nil {
				if len(s.done) != 1 || len(s.retry) != 0 || s.done[0].Attempt != event.Attempt {
					t.Errorf("confirm did not complete its claim: %+v", s)
				}
			} else if len(s.done) != 0 || len(s.retry) != 1 || s.retry[0].Attempt != event.Attempt || s.delay <= 0 || s.delay > 30*time.Second {
				t.Errorf("failure did not schedule bounded retry: %+v", s)
			}
		})
	}
}

func TestRelayMarksPublishedAfterShutdownCancel(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	event := Claim{
		ID: "event-id", RoutingKey: "ecommerce.order.paid", Body: []byte(`{"test":true}`),
		OccurredAt: time.Now(), Attempt: 1,
	}
	s := &fakeStore{event: event}
	p := publishFunc(func(context.Context, string, string, []byte) error {
		// Broker confirmed right as SIGTERM cancels the relay context.
		cancel()
		return nil
	})
	relay := NewRelay(s, p, slog.New(slog.DiscardHandler))
	n, err := relay.RunOnce(ctx)
	if n != 1 || err != nil {
		t.Fatalf("RunOnce = (%d, %v), want (1, nil)", n, err)
	}
	if len(s.done) != 1 || !s.markHasDead {
		t.Fatalf("MarkPublished should persist with bounded uncanceled ctx: done=%d deadline=%v", len(s.done), s.markHasDead)
	}
}

func TestRelayLogsErrorDetailsAndHandlesNilLogger(t *testing.T) {
	t.Parallel()
	t.Run("publish failure logs error attribute", func(t *testing.T) {
		t.Parallel()
		var logs bytes.Buffer
		s := &fakeStore{event: Claim{ID: "evt-1", RoutingKey: "order.paid", OccurredAt: time.Now(), Attempt: 1}}
		p := publishFunc(func(context.Context, string, string, []byte) error {
			return errors.New("broker code 312")
		})
		relay := NewRelay(s, p, slog.New(slog.NewJSONHandler(&logs, nil)))
		if _, err := relay.RunOnce(t.Context()); err != nil {
			t.Fatalf("RunOnce failed: %v", err)
		}
		if !strings.Contains(logs.String(), "broker code 312") {
			t.Fatalf("expected error detail in retry log, got %q", logs.String())
		}
	})

	t.Run("run batch failure logs error attribute", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithCancel(t.Context())
		var logs bytes.Buffer
		var calls int
		s := &fakeStore{
			claimErr: errors.New("postgres pool exhausted"),
			onClaim: func() {
				calls++
				if calls == 2 {
					cancel()
				}
			},
		}
		relay := NewRelay(s, publishFunc(func(context.Context, string, string, []byte) error { return nil }), slog.New(slog.NewJSONHandler(&logs, nil)))
		relay.Run(ctx)
		if !strings.Contains(logs.String(), "postgres pool exhausted") {
			t.Fatalf("expected error detail in batch log, got %q", logs.String())
		}
	})

	t.Run("nil logger does not panic", func(t *testing.T) {
		t.Parallel()
		s := &fakeStore{event: Claim{ID: "evt-2", RoutingKey: "order.paid", OccurredAt: time.Now(), Attempt: 1}}
		p := publishFunc(func(context.Context, string, string, []byte) error {
			return errors.New("transient failure")
		})
		relay := NewRelay(s, p, nil)
		if _, err := relay.RunOnce(t.Context()); err != nil {
			t.Fatalf("RunOnce with nil logger failed: %v", err)
		}
	})
}
