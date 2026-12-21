// Package application orchestrates Stripe Checkout session creation and
// idempotent webhook-to-outbox payment confirmation.
package application

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/payments/domain"
	syncdomain "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/sync/domain"
)

type CheckoutItem struct {
	SKU            string `json:"sku"`
	Name           string `json:"name,omitempty"`
	Quantity       int    `json:"quantity"`
	UnitPriceCents int64  `json:"unit_price_cents"`
}

type PayableOrder struct {
	ID             string
	OwnerID        string
	Status         string
	TotalCents     int64
	BillingDocType string
	Items          []CheckoutItem
}

type CheckoutSession struct {
	SessionID   string `json:"sessionId"`
	CheckoutURL string `json:"checkoutUrl"`
}

type Gateway interface {
	CreateCheckoutSession(ctx context.Context, order PayableOrder, successURL, cancelURL string) (CheckoutSession, error)
	Refund(ctx context.Context, paymentIntentID, orderID string, amountCents int64) (string, error)
}

type Store interface {
	GetPayableOrder(ctx context.Context, owner, orderID string) (PayableOrder, error)
	SaveStripeSession(ctx context.Context, owner, orderID, sessionID, billingDocType string) error
	ConfirmPaidFromWebhook(
		ctx context.Context,
		stripeEventID string,
		orderID string,
		paymentIntentID string,
		outboxEventID string,
		occurredAt time.Time,
		buildEnvelope func(order PayableOrder) ([]byte, error),
	) (bool, error)
}

type ServiceOption func(*Service)

func WithAllowedOrigin(origin string) ServiceOption {
	return func(s *Service) {
		if trimmed := strings.TrimRight(strings.TrimSpace(origin), "/"); trimmed != "" {
			s.allowedOrigin = trimmed
		}
	}
}

type Service struct {
	store         Store
	gateway       Gateway
	webhookSecret string
	allowedOrigin string
	now           func() time.Time
}

func NewService(store Store, gateway Gateway, webhookSecret string, opts ...ServiceOption) *Service {
	s := &Service{
		store:         store,
		gateway:       gateway,
		webhookSecret: webhookSecret,
		allowedOrigin: "http://127.0.0.1:3000",
		now:           time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

func (s *Service) CreateSession(
	ctx context.Context,
	owner, orderID, billingDocType, successURL, cancelURL string,
) (CheckoutSession, error) {
	if !syncdomain.ValidUUID(orderID) || owner == "" {
		return CheckoutSession{}, domain.ErrInvalidRequest
	}
	if billingDocType == "" {
		billingDocType = "CONSUMIDOR_FINAL"
	}
	if !domain.ValidBillingDocType(billingDocType) {
		return CheckoutSession{}, domain.ErrInvalidRequest
	}
	if strings.TrimSpace(successURL) == "" {
		successURL = s.allowedOrigin + "/orders/" + orderID
	}
	if strings.TrimSpace(cancelURL) == "" {
		cancelURL = s.allowedOrigin + "/checkout"
	}
	if err := domain.ValidateRedirectURL(successURL, s.allowedOrigin); err != nil {
		return CheckoutSession{}, err
	}
	if err := domain.ValidateRedirectURL(cancelURL, s.allowedOrigin); err != nil {
		return CheckoutSession{}, err
	}
	order, err := s.store.GetPayableOrder(ctx, owner, orderID)
	if err != nil {
		return CheckoutSession{}, err
	}
	if order.Status != "PAYMENT_PROCESSING" {
		return CheckoutSession{}, domain.ErrInvalidState
	}
	order.BillingDocType = billingDocType
	session, err := s.gateway.CreateCheckoutSession(ctx, order, successURL, cancelURL)
	if err != nil {
		return CheckoutSession{}, err
	}
	if err := s.store.SaveStripeSession(ctx, owner, orderID, session.SessionID, billingDocType); err != nil {
		return CheckoutSession{}, err
	}
	return session, nil
}

type stripeWebhookEvent struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Data struct {
		Object struct {
			ID                string            `json:"id"`
			ClientReferenceID string            `json:"client_reference_id"`
			PaymentIntent     string            `json:"payment_intent"`
			Metadata          map[string]string `json:"metadata"`
		} `json:"object"`
	} `json:"data"`
}

func (s *Service) HandleWebhook(ctx context.Context, signatureHeader string, rawBody []byte) (bool, error) {
	if err := domain.VerifyStripeSignature(s.webhookSecret, signatureHeader, rawBody, s.now()); err != nil {
		return false, err
	}
	var ev stripeWebhookEvent
	if err := json.Unmarshal(rawBody, &ev); err != nil || ev.ID == "" || ev.Type == "" {
		return false, domain.ErrInvalidRequest
	}
	if ev.Type != "checkout.session.completed" {
		return false, nil
	}
	orderID := ev.Data.Object.ClientReferenceID
	if orderID == "" {
		orderID = ev.Data.Object.Metadata["order_id"]
	}
	if !syncdomain.ValidUUID(orderID) {
		return false, domain.ErrInvalidRequest
	}
	paymentIntentID := ev.Data.Object.PaymentIntent
	if paymentIntentID == "" {
		paymentIntentID = "pi_" + ev.ID
	}

	outboxEventID := deterministicUUID("stripe-paid:" + ev.ID)
	occurredAt := s.now().UTC()
	return s.store.ConfirmPaidFromWebhook(
		ctx,
		ev.ID,
		orderID,
		paymentIntentID,
		outboxEventID,
		occurredAt,
		func(order PayableOrder) ([]byte, error) {
			type paidItem struct {
				SKU            string `json:"sku"`
				Quantity       int    `json:"quantity"`
				UnitPriceCents int64  `json:"unit_price_cents"`
			}
			items := make([]paidItem, len(order.Items))
			for i, it := range order.Items {
				items[i] = paidItem{
					SKU:            it.SKU,
					Quantity:       it.Quantity,
					UnitPriceCents: it.UnitPriceCents,
				}
			}
			docType := order.BillingDocType
			if !domain.ValidBillingDocType(docType) {
				docType = "CONSUMIDOR_FINAL"
			}
			envelope := struct {
				EventID       string    `json:"event_id"`
				EventType     string    `json:"event_type"`
				Version       int       `json:"version"`
				OccurredAt    time.Time `json:"occurred_at"`
				CorrelationID string    `json:"correlation_id"`
				Producer      string    `json:"producer"`
				Payload       any       `json:"payload"`
			}{
				EventID:       outboxEventID,
				EventType:     syncdomain.EventOrderPaid,
				Version:       1,
				OccurredAt:    occurredAt,
				CorrelationID: order.ID,
				Producer:      "ecommerce-api",
				Payload: struct {
					OrderID               string     `json:"order_id"`
					OwnerID               string     `json:"owner_id"`
					Currency              string     `json:"currency"`
					TotalCents            int64      `json:"total_cents"`
					StripePaymentIntentID string     `json:"stripe_payment_intent_id"`
					BillingDocType        string     `json:"billing_doc_type"`
					Items                 []paidItem `json:"items"`
				}{
					OrderID:               order.ID,
					OwnerID:               order.OwnerID,
					Currency:              "USD",
					TotalCents:            order.TotalCents,
					StripePaymentIntentID: paymentIntentID,
					BillingDocType:        docType,
					Items:                 items,
				},
			}
			return json.Marshal(envelope)
		},
	)
}

func deterministicUUID(seed string) string {
	sum := sha256.Sum256([]byte(seed))
	sum[6] = (sum[6] & 0x0f) | 0x40
	sum[8] = (sum[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		sum[0:4], sum[4:6], sum[6:8], sum[8:10], sum[10:16])
}
