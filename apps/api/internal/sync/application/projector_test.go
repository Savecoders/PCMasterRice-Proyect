package application_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	syncapp "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/sync/application"
	syncdomain "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/sync/domain"
)

type fakeProjectionStore struct {
	upserts     int
	stockCalls  int
	confirmedID string
	compOrderID string
	compRefund  string
}

func (f *fakeProjectionStore) UpsertCatalogProduct(context.Context, string, syncapp.ProductUpsert) (bool, error) {
	f.upserts++
	return true, nil
}
func (f *fakeProjectionStore) UpdateProductStock(context.Context, string, syncapp.StockUpdate) (bool, error) {
	f.stockCalls++
	return true, nil
}
func (f *fakeProjectionStore) UpdateRestockETA(context.Context, string, syncapp.RestockEtaUpdate) (bool, error) {
	return true, nil
}
func (f *fakeProjectionStore) ConfirmOrder(_ context.Context, _, orderID string) (bool, error) {
	f.confirmedID = orderID
	return true, nil
}
func (f *fakeProjectionStore) LookupOrderForCompensation(_ context.Context, orderID string) (syncapp.CompensationOrder, error) {
	return syncapp.CompensationOrder{OrderID: orderID, TotalCents: 32900, StripePaymentIntentID: "pi_test_1"}, nil
}
func (f *fakeProjectionStore) CompensateOrder(_ context.Context, _, orderID, refundID, _ string) (bool, error) {
	f.compOrderID = orderID
	f.compRefund = refundID
	return true, nil
}

type fakeRefunder struct{ calls int }

func (r *fakeRefunder) Refund(_ context.Context, _, orderID string, _ int64) (string, error) {
	r.calls++
	return "re_test_" + orderID[:8], nil
}

func TestProjectorHandlesErpEventsAndSagaRefund(t *testing.T) {
	t.Parallel()
	store := &fakeProjectionStore{}
	refunder := &fakeRefunder{}
	proj := syncapp.NewProjector(store, refunder)

	mustMarshal := func(v any) []byte {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}

	now := time.Now().UTC()
	const orderID = "44444444-4444-4444-8444-444444444401"

	if _, err := proj.Handle(t.Context(), mustMarshal(map[string]any{
		"event_id": "11111111-1111-4111-8111-111111111101", "event_type": "catalog.product.upserted",
		"version": 1, "occurred_at": now, "correlation_id": "c1", "producer": "erp-api",
		"payload": map[string]any{
			"product_id": "22222222-2222-4222-8222-222222222201", "sku": "GPU-4060", "name": "RTX 4060",
			"description": "GPU", "category": "Tarjetas gráficas", "brand": "NVIDIA",
			"price_cents": 32900, "currency": "USD", "is_active": true, "alternatives": []string{}, "specs": map[string]string{},
		},
	})); err != nil || store.upserts != 1 {
		t.Fatalf("catalog upsert: err=%v upserts=%d", err, store.upserts)
	}

	if _, err := proj.Handle(t.Context(), mustMarshal(map[string]any{
		"event_id": "11111111-1111-4111-8111-111111111102", "event_type": "sales.web_order.stock_rejected",
		"version": 1, "occurred_at": now, "correlation_id": "c2", "producer": "erp-api",
		"payload": map[string]any{
			"order_id": orderID, "reason": "insufficient_available_stock",
			"insufficient_skus": []string{"GPU-4060"}, "expected_restock_at": nil,
			"alternatives": []string{"GPU-4070"}, "recommended_action": "REFUND",
		},
	})); err != nil || refunder.calls != 1 || store.compOrderID != orderID || store.compRefund != "re_test_44444444" {
		t.Fatalf("saga refund: err=%v refunder=%d order=%s refund=%s", err, refunder.calls, store.compOrderID, store.compRefund)
	}

	if _, err := proj.Handle(t.Context(), []byte(`{"bad":true}`)); !errors.Is(err, syncdomain.ErrInvalidEnvelope) {
		t.Fatalf("invalid envelope: expected ErrInvalidEnvelope, got %v", err)
	}
}
