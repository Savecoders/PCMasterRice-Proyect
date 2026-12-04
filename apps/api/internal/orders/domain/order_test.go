package domain_test

import (
	"github.com/Savecoders/PCMasterRice-Proyect/apps/ecommerce-api/internal/orders/domain"
	"testing"
)

func TestWebOrder(t *testing.T) {
	for _, status := range []string{"PAYMENT_PROCESSING", "PAID_PENDING_FULFILLMENT"} {
		order, err := domain.NewWebOrder("order", status)
		if err != nil {
			t.Fatal(err)
		}
		changed, err := order.MarkPaid()
		if err != nil || changed != (status == "PAYMENT_PROCESSING") || order.Status() != "PAID_PENDING_FULFILLMENT" {
			t.Fatalf("transition: %t %v %s", changed, err, order.Status())
		}
		if changed, err := order.MarkPaid(); changed || err != nil {
			t.Fatalf("duplicate: %t %v", changed, err)
		}
	}
	for _, input := range [][2]string{{"", "PAYMENT_PROCESSING"}, {"  ", "PAYMENT_PROCESSING"}, {"order", "CONFIRMED"}} {
		if _, err := domain.NewWebOrder(input[0], input[1]); err == nil {
			t.Fatal("invalid order accepted")
		}
	}
}
