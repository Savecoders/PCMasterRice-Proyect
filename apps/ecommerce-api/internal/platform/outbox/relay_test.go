package outbox

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"
)

type fakeStore struct {
	event Claim
	done  []Claim
	retry []Claim
	delay time.Duration
}

func (s *fakeStore) Claim(_ context.Context, limit int, lease time.Duration) ([]Claim, error) {
	if limit < 1 || lease <= 0 {
		return nil, errors.New("unbounded or invalid claim")
	}
	return []Claim{s.event}, nil
}

func (s *fakeStore) MarkPublished(_ context.Context, c Claim) error {
	s.done = append(s.done, c)
	return nil
}

func (s *fakeStore) Retry(_ context.Context, c Claim, delay time.Duration) error {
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
			relay := NewRelay(s, p, slog.New(slog.NewJSONHandler(io.Discard, nil)))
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
