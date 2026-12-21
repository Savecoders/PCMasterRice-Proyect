// Package application projects ERP events into the e-commerce read model and
// drives Saga order confirmation and refund compensation idempotently.
package application

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/sync/domain"
)

type Envelope struct {
	EventID       string          `json:"event_id"`
	EventType     string          `json:"event_type"`
	Version       int             `json:"version"`
	OccurredAt    time.Time       `json:"occurred_at"`
	CorrelationID string          `json:"correlation_id"`
	Producer      string          `json:"producer"`
	Payload       json.RawMessage `json:"payload"`
}

type ProductUpsert struct {
	ProductID    string            `json:"product_id"`
	SKU          string            `json:"sku"`
	Name         string            `json:"name"`
	Description  string            `json:"description"`
	Category     string            `json:"category"`
	Brand        string            `json:"brand"`
	PriceCents   int64             `json:"price_cents"`
	Currency     string            `json:"currency"`
	IsActive     bool              `json:"is_active"`
	Alternatives []string          `json:"alternatives"`
	Specs        map[string]string `json:"specs"`
}

type StockUpdate struct {
	ProductID         string  `json:"product_id"`
	SKU               string  `json:"sku"`
	AvailableQty      int     `json:"available_qty"`
	InTransitQty      int     `json:"in_transit_qty"`
	ExpectedRestockAt *string `json:"expected_restock_at"`
}

type RestockEtaUpdate struct {
	ProductID         string  `json:"product_id"`
	SKU               string  `json:"sku"`
	PurchaseOrderID   string  `json:"purchase_order_id"`
	InTransitQty      int     `json:"in_transit_qty"`
	ExpectedRestockAt *string `json:"expected_restock_at"`
}

type OrderConfirmed struct {
	OrderID     string `json:"order_id"`
	ERPOrderID  string `json:"erp_order_id"`
	ConfirmedAt string `json:"confirmed_at"`
}

type OrderStockRejected struct {
	OrderID           string   `json:"order_id"`
	Reason            string   `json:"reason"`
	InsufficientSKUs  []string `json:"insufficient_skus"`
	ExpectedRestockAt *string  `json:"expected_restock_at"`
	Alternatives      []string `json:"alternatives"`
	RecommendedAction string   `json:"recommended_action"`
}

type CompensationOrder struct {
	OrderID               string
	TotalCents            int64
	StripePaymentIntentID string
	AlreadyCompensated    bool
}

type ProjectionStore interface {
	UpsertCatalogProduct(ctx context.Context, eventID string, p ProductUpsert) (bool, error)
	UpdateProductStock(ctx context.Context, eventID string, u StockUpdate) (bool, error)
	UpdateRestockETA(ctx context.Context, eventID string, u RestockEtaUpdate) (bool, error)
	ConfirmOrder(ctx context.Context, eventID, orderID string) (bool, error)
	LookupOrderForCompensation(ctx context.Context, orderID string) (CompensationOrder, error)
	CompensateOrder(ctx context.Context, eventID, orderID, refundID, reason string) (bool, error)
}

type PaymentRefunder interface {
	Refund(ctx context.Context, paymentIntentID, orderID string, amountCents int64) (string, error)
}

type Projector struct {
	store    ProjectionStore
	refunder PaymentRefunder
}

func NewProjector(store ProjectionStore, refunder PaymentRefunder) *Projector {
	return &Projector{store: store, refunder: refunder}
}

func (p *Projector) Handle(ctx context.Context, raw []byte) (bool, error) {
	var env Envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return false, fmt.Errorf("%w: %w", domain.ErrInvalidEnvelope, err)
	}
	if err := domain.ValidateEnvelopeMeta(env.EventID, env.EventType, env.Version, env.CorrelationID, env.Producer); err != nil {
		return false, err
	}
	if env.OccurredAt.IsZero() {
		return false, domain.ErrInvalidEnvelope
	}

	switch env.EventType {
	case domain.EventCatalogUpserted:
		if env.Producer != "erp-api" {
			return false, domain.ErrInvalidEnvelope
		}
		var payload ProductUpsert
		if err := json.Unmarshal(env.Payload, &payload); err != nil ||
			!domain.ValidSKU(payload.SKU) || payload.Name == "" || payload.Category == "" ||
			payload.PriceCents < 0 || payload.Currency != "USD" {
			return false, domain.ErrInvalidEnvelope
		}
		return p.store.UpsertCatalogProduct(ctx, env.EventID, payload)

	case domain.EventStockUpdated:
		if env.Producer != "erp-api" {
			return false, domain.ErrInvalidEnvelope
		}
		var payload StockUpdate
		if err := json.Unmarshal(env.Payload, &payload); err != nil ||
			!domain.ValidSKU(payload.SKU) || payload.AvailableQty < 0 || payload.InTransitQty < 0 {
			return false, domain.ErrInvalidEnvelope
		}
		return p.store.UpdateProductStock(ctx, env.EventID, payload)

	case domain.EventRestockEta:
		if env.Producer != "erp-api" {
			return false, domain.ErrInvalidEnvelope
		}
		var payload RestockEtaUpdate
		if err := json.Unmarshal(env.Payload, &payload); err != nil ||
			!domain.ValidSKU(payload.SKU) || payload.InTransitQty < 0 {
			return false, domain.ErrInvalidEnvelope
		}
		return p.store.UpdateRestockETA(ctx, env.EventID, payload)

	case domain.EventOrderConfirmed:
		if env.Producer != "erp-api" {
			return false, domain.ErrInvalidEnvelope
		}
		var payload OrderConfirmed
		if err := json.Unmarshal(env.Payload, &payload); err != nil || !domain.ValidUUID(payload.OrderID) {
			return false, domain.ErrInvalidEnvelope
		}
		return p.store.ConfirmOrder(ctx, env.EventID, payload.OrderID)

	case domain.EventOrderRejected:
		if env.Producer != "erp-api" {
			return false, domain.ErrInvalidEnvelope
		}
		var payload OrderStockRejected
		if err := json.Unmarshal(env.Payload, &payload); err != nil ||
			!domain.ValidUUID(payload.OrderID) || payload.Reason == "" {
			return false, domain.ErrInvalidEnvelope
		}
		refundID := ""
		if payload.RecommendedAction == "REFUND" && p.refunder != nil {
			ord, err := p.store.LookupOrderForCompensation(ctx, payload.OrderID)
			if err != nil {
				return false, err
			}
			if !ord.AlreadyCompensated && ord.StripePaymentIntentID != "" {
				id, err := p.refunder.Refund(ctx, ord.StripePaymentIntentID, payload.OrderID, ord.TotalCents)
				if err != nil {
					return false, fmt.Errorf("saga refund compensation: %w", err)
				}
				refundID = id
			}
		}
		return p.store.CompensateOrder(ctx, env.EventID, payload.OrderID, refundID, payload.Reason)

	default:
		return false, domain.ErrInvalidEnvelope
	}
}
