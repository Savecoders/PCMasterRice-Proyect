package domain_test

import (
	"errors"
	"testing"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/orders/domain"
)

func TestWebOrder(t *testing.T) {
	for _, status := range []string{domain.PaymentProcessing, domain.PaidPendingFulfillment} {
		order, err := domain.NewWebOrder("order", status)
		if err != nil {
			t.Fatal(err)
		}
		changed, err := order.MarkPaid()
		if err != nil || changed != (status == domain.PaymentProcessing) || order.Status() != domain.PaidPendingFulfillment {
			t.Fatalf("transition: %t %v %s", changed, err, order.Status())
		}
		if changed, err := order.MarkPaid(); changed || err != nil {
			t.Fatalf("duplicate: %t %v", changed, err)
		}
	}
	for _, input := range [][2]string{{"", domain.PaymentProcessing}, {"  ", domain.PaymentProcessing}, {"order", domain.Confirmed}} {
		if _, err := domain.NewWebOrder(input[0], input[1]); err == nil {
			t.Fatal("invalid order accepted")
		}
	}
}

func TestWebOrderSagaTransitions(t *testing.T) {
	t.Parallel()

	t.Run("confirm succeeds after paid and is idempotent", func(t *testing.T) {
		t.Parallel()
		o, err := domain.NewWebOrder("ord-1", domain.PaymentProcessing)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := o.Confirm(); !errors.Is(err, domain.ErrInvalidOrder) {
			t.Fatalf("confirm before paid: expected ErrInvalidOrder, got %v", err)
		}
		if changed, err := o.MarkPaid(); err != nil || !changed {
			t.Fatalf("mark paid: changed=%v err=%v", changed, err)
		}
		if changed, err := o.Confirm(); err != nil || !changed || o.Status() != domain.Confirmed {
			t.Fatalf("confirm: changed=%v err=%v status=%s", changed, err, o.Status())
		}
		if changed, err := o.Confirm(); err != nil || changed {
			t.Fatalf("idempotent confirm: changed=%v err=%v", changed, err)
		}
		if _, err := o.Compensate(); !errors.Is(err, domain.ErrInvalidOrder) {
			t.Fatalf("compensate after confirmed: expected ErrInvalidOrder, got %v", err)
		}
	})

	t.Run("compensate succeeds after paid and is idempotent", func(t *testing.T) {
		t.Parallel()
		o, err := domain.NewWebOrder("ord-2", domain.PaidPendingFulfillment)
		if err != nil {
			t.Fatal(err)
		}
		if changed, err := o.Compensate(); err != nil || !changed || o.Status() != domain.OutOfStockCompensated {
			t.Fatalf("compensate: changed=%v err=%v status=%s", changed, err, o.Status())
		}
		if changed, err := o.Compensate(); err != nil || changed {
			t.Fatalf("idempotent compensate: changed=%v err=%v", changed, err)
		}
	})

	t.Run("status and identifier validators", func(t *testing.T) {
		t.Parallel()
		if !domain.IsFinalized(domain.PaidPendingFulfillment) || !domain.IsFinalized(domain.Confirmed) || !domain.IsFinalized(domain.OutOfStockCompensated) {
			t.Fatal("expected finalized states to return true")
		}
		if domain.IsFinalized(domain.PaymentProcessing) {
			t.Fatal("PAYMENT_PROCESSING should not be finalized")
		}
		if !domain.ValidOrderID("10000000-0000-4000-8000-000000000001") || domain.ValidOrderID("bad") {
			t.Fatal("unexpected ValidOrderID result")
		}
		if !domain.ValidRevision("ABCDEFGHIJKLMNOPQRSTUVWXYZ") || domain.ValidRevision("short") {
			t.Fatal("unexpected ValidRevision result")
		}
		if !domain.ValidSKU("GPU-4060") || domain.ValidSKU("bad sku") {
			t.Fatal("unexpected ValidSKU result")
		}
	})
}
