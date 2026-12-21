// Package domain defines pure v1 RabbitMQ event validation rules with zero
// infrastructure or broker dependencies.
package domain

import (
	"errors"
	"regexp"
	"strings"
)

var (
	ErrInvalidEnvelope = errors.New("sync: invalid v1 event envelope")
	skuPattern         = regexp.MustCompile(`^[A-Z0-9-]{1,40}$`)
	uuidPattern        = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

const (
	EventCatalogUpserted = "catalog.product.upserted"
	EventStockUpdated    = "inventory.stock.updated"
	EventRestockEta      = "procurement.restock.eta_updated"
	EventOrderPaid       = "ecommerce.order.paid"
	EventOrderCancelled  = "ecommerce.order.cancelled"
	EventOrderConfirmed  = "sales.web_order.confirmed"
	EventOrderRejected   = "sales.web_order.stock_rejected"
)

func ValidSKU(sku string) bool { return skuPattern.MatchString(sku) }
func ValidUUID(id string) bool { return uuidPattern.MatchString(id) }
func ValidBillingDoc(v string) bool {
	return v == "CONSUMIDOR_FINAL" || v == "RUC" || v == "CEDULA"
}

func ValidateEnvelopeMeta(eventID, eventType string, version int, correlationID, producer string) error {
	if !ValidUUID(eventID) || version != 1 || strings.TrimSpace(correlationID) == "" || len(correlationID) > 128 {
		return ErrInvalidEnvelope
	}
	if producer != "erp-api" && producer != "ecommerce-api" {
		return ErrInvalidEnvelope
	}
	switch eventType {
	case EventCatalogUpserted, EventStockUpdated, EventRestockEta,
		EventOrderPaid, EventOrderCancelled, EventOrderConfirmed, EventOrderRejected:
		return nil
	default:
		return ErrInvalidEnvelope
	}
}
