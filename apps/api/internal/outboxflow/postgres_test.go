package outboxflow_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/ecommerce-api/internal/orders/application"
	"github.com/Savecoders/PCMasterRice-Proyect/apps/ecommerce-api/internal/platform/outbox"
)

func TestPaymentTransaction(t *testing.T) {
	f := newFixture(t)
	t.Run("outbox failure rolls back order", func(t *testing.T) {
		first := f.record(t)
		second := f.payment(t)
		second.EventID = first.EventID // existing primary key makes the insert fail
		if changed, err := f.recorder.RecordPaid(t.Context(), second); err == nil || changed {
			t.Fatalf("conflicting event: changed=%t error=%v", changed, err)
		}
		var status string
		var events int
		if err := f.pool.QueryRow(t.Context(), "SELECT status, (SELECT count(*) FROM outbox_events) FROM web_orders WHERE id=$1", second.OrderID).Scan(&status, &events); err != nil {
			t.Fatal(err)
		}
		if status != "PAYMENT_PROCESSING" || events != 1 {
			t.Fatalf("after rollback: status=%q total events=%d", status, events)
		}
	})
	t.Run("concurrent duplicate payments change order once", func(t *testing.T) {
		first := f.payment(t)
		second := first
		second.EventID = testID()
		results := make(chan bool, 2)
		var wg sync.WaitGroup
		for _, payment := range []application.Payment{first, second} {
			wg.Go(func() {
				changed, err := f.recorder.RecordPaid(t.Context(), payment)
				if err != nil {
					t.Error(err)
				}
				results <- changed
			})
		}
		wg.Wait()
		close(results)
		changedCount := 0
		for changed := range results {
			if changed {
				changedCount++
			}
		}
		if changedCount != 1 {
			t.Fatalf("%d payments changed the order, want 1", changedCount)
		}
		var status string
		var events int
		if err := f.pool.QueryRow(t.Context(), `SELECT status, (SELECT count(*) FROM outbox_events WHERE event_id IN ($2,$3)) FROM web_orders WHERE id=$1`, first.OrderID, first.EventID, second.EventID).Scan(&status, &events); err != nil {
			t.Fatal(err)
		}
		if status != "PAID_PENDING_FULFILLMENT" || events != 1 {
			t.Fatalf("after concurrent payments: status=%q events=%d", status, events)
		}
	})
}

func TestRecoverableClaims(t *testing.T) {
	f := newFixture(t)
	for range 10 {
		f.record(t)
	}
	s := outbox.NewPostgres(f.pool)
	results := make(chan []outbox.Claim, 2)
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			claims, err := s.Claim(t.Context(), 8, time.Minute)
			if err != nil {
				t.Error(err)
			}
			results <- claims
		})
	}
	wg.Wait()
	seen := map[string]outbox.Claim{}
	for range 2 {
		batch := <-results
		if len(batch) > 8 {
			t.Fatalf("claim exceeds batch limit: %d", len(batch))
		}
		for _, c := range batch {
			if _, duplicate := seen[c.ID]; duplicate {
				t.Fatalf("event %s leased twice", c.ID)
			}
			seen[c.ID] = c
		}
	}
	if len(seen) != 10 {
		t.Fatalf("claimed %d events, want 10", len(seen))
	}
	for id, stale := range seen {
		f.due(t, id)
		again, err := s.Claim(t.Context(), 1, time.Minute)
		if err != nil || len(again) != 1 || again[0].ID != id || again[0].Attempt != stale.Attempt+1 {
			t.Fatalf("lease recovery = %+v, %v", again, err)
		}
		if err := s.MarkPublished(t.Context(), stale); !errors.Is(err, outbox.ErrStaleClaim) {
			t.Fatalf("stale owner could complete event: %v", err)
		}
		if err := s.MarkPublished(t.Context(), again[0]); err != nil {
			t.Fatal(err)
		}
	}
}
