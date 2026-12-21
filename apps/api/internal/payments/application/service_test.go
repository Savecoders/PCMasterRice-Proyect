package application_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	paymentsapp "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/payments/application"
	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/payments/domain"
)

type stubStore struct {
	order paymentsapp.PayableOrder
}

func (s *stubStore) GetPayableOrder(context.Context, string, string) (paymentsapp.PayableOrder, error) {
	return s.order, nil
}

func (s *stubStore) SaveStripeSession(context.Context, string, string, string, string) error {
	return nil
}

func (s *stubStore) ConfirmPaidFromWebhook(
	context.Context,
	string,
	string,
	string,
	string,
	time.Time,
	func(paymentsapp.PayableOrder) ([]byte, error),
) (bool, error) {
	return true, nil
}

type stubGateway struct {
	lastSuccess string
	lastCancel  string
}

func (g *stubGateway) CreateCheckoutSession(
	_ context.Context,
	order paymentsapp.PayableOrder,
	successURL, cancelURL string,
) (paymentsapp.CheckoutSession, error) {
	g.lastSuccess = successURL
	g.lastCancel = cancelURL
	return paymentsapp.CheckoutSession{SessionID: "cs_test_1", CheckoutURL: successURL}, nil
}

func (g *stubGateway) Refund(context.Context, string, string, int64) (string, error) {
	return "re_test_1", nil
}

func TestCreateSessionValidatesRedirectOrigin(t *testing.T) {
	t.Parallel()
	const orderID = "11111111-1111-4111-8111-111111111111"
	store := &stubStore{
		order: paymentsapp.PayableOrder{
			ID:         orderID,
			OwnerID:    "buyer-1",
			Status:     "PAYMENT_PROCESSING",
			TotalCents: 10000,
		},
	}
	gw := &stubGateway{}
	svc := paymentsapp.NewService(
		store,
		gw,
		strings.Repeat("s", 32),
		paymentsapp.WithAllowedOrigin("https://tecnosmart.ec"),
	)

	_, err := svc.CreateSession(
		context.Background(),
		"buyer-1",
		orderID,
		"RUC",
		"https://tecnosmart.ec.evil.com/orders/"+orderID,
		"https://tecnosmart.ec/checkout",
	)
	if !errors.Is(err, domain.ErrInvalidRequest) {
		t.Fatalf("spoofed successUrl: expected ErrInvalidRequest, got %v", err)
	}

	_, err = svc.CreateSession(
		context.Background(),
		"buyer-1",
		orderID,
		"RUC",
		"https://tecnosmart.ec/orders/"+orderID,
		"javascript:alert(1)",
	)
	if !errors.Is(err, domain.ErrInvalidRequest) {
		t.Fatalf("javascript cancelUrl: expected ErrInvalidRequest, got %v", err)
	}

	sess, err := svc.CreateSession(context.Background(), "buyer-1", orderID, "CEDULA", "", "")
	if err != nil {
		t.Fatalf("empty defaults should build safe same-origin URLs, got %v", err)
	}
	if sess.CheckoutURL != "https://tecnosmart.ec/orders/"+orderID || gw.lastCancel != "https://tecnosmart.ec/checkout" {
		t.Fatalf("unexpected default URLs: success=%q cancel=%q", sess.CheckoutURL, gw.lastCancel)
	}
}
