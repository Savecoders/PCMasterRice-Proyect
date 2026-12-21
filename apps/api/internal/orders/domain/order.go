// Package domain defines the pure WebOrder aggregate, canonical Saga statuses,
// state transitions, and order identifier validators with zero infrastructure
// or serialization dependencies.
package domain

import (
	"errors"
	"regexp"
	"strings"
)

const (
	PaymentProcessing      = "PAYMENT_PROCESSING"
	PaidPendingFulfillment = "PAID_PENDING_FULFILLMENT"
	Confirmed              = "CONFIRMED"
	OutOfStockCompensated  = "OUT_OF_STOCK_COMPENSATED"
)

var (
	ErrInvalidOrder   = errors.New("invalid order identity or state")
	ErrStaleCart      = errors.New("orders: stale cart")
	ErrNotFound       = errors.New("orders: order not found")
	ErrInvalidRequest = errors.New("orders: invalid checkout request")

	revisionPattern = regexp.MustCompile(`^[A-Z2-7]{26}$`)
	skuPattern      = regexp.MustCompile(`^[A-Z0-9-]{1,40}$`)
	orderIDPattern  = regexp.MustCompile(`^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$`)
)

// ValidRevision reports whether s is a valid base32 cart revision token.
func ValidRevision(s string) bool { return revisionPattern.MatchString(s) }

// ValidSKU reports whether s matches the canonical storefront SKU format.
func ValidSKU(s string) bool { return skuPattern.MatchString(s) }

// ValidOrderID reports whether s is a valid UUID order identifier.
func ValidOrderID(s string) bool { return orderIDPattern.MatchString(s) }

// ValidStatus reports whether status is one of the four canonical order Saga states.
func ValidStatus(status string) bool {
	switch status {
	case PaymentProcessing, PaidPendingFulfillment, Confirmed, OutOfStockCompensated:
		return true
	default:
		return false
	}
}

// IsFinalized reports whether the order has already passed initial payment recording
// (awaiting fulfillment, confirmed, or compensated out-of-stock).
func IsFinalized(status string) bool {
	return status == PaidPendingFulfillment || status == Confirmed || status == OutOfStockCompensated
}

// WebOrder exposes only validated state transitions for payment and Saga lifecycle.
type WebOrder struct{ id, status string }

// NewWebOrder constructs a WebOrder eligible for payment recording
// (PAYMENT_PROCESSING or idempotent PAID_PENDING_FULFILLMENT).
func NewWebOrder(id, status string) (*WebOrder, error) {
	if strings.TrimSpace(id) == "" || (status != PaymentProcessing && status != PaidPendingFulfillment) {
		return nil, ErrInvalidOrder
	}
	return &WebOrder{id: id, status: status}, nil
}

func (o *WebOrder) ID() string     { return o.id }
func (o *WebOrder) Status() string { return o.status }

// MarkPaid transitions PAYMENT_PROCESSING -> PAID_PENDING_FULFILLMENT and is
// idempotent once already awaiting fulfillment.
func (o *WebOrder) MarkPaid() (bool, error) {
	if o == nil || o.id == "" {
		return false, ErrInvalidOrder
	}
	switch o.status {
	case PaidPendingFulfillment:
		return false, nil
	case PaymentProcessing:
		o.status = PaidPendingFulfillment
		return true, nil
	default:
		return false, ErrInvalidOrder
	}
}

// Confirm transitions PAID_PENDING_FULFILLMENT -> CONFIRMED and is idempotent
// once already confirmed.
func (o *WebOrder) Confirm() (bool, error) {
	if o == nil || o.id == "" {
		return false, ErrInvalidOrder
	}
	switch o.status {
	case Confirmed:
		return false, nil
	case PaidPendingFulfillment:
		o.status = Confirmed
		return true, nil
	default:
		return false, ErrInvalidOrder
	}
}

// Compensate transitions PAID_PENDING_FULFILLMENT -> OUT_OF_STOCK_COMPENSATED
// and is idempotent once already compensated.
func (o *WebOrder) Compensate() (bool, error) {
	if o == nil || o.id == "" {
		return false, ErrInvalidOrder
	}
	switch o.status {
	case OutOfStockCompensated:
		return false, nil
	case PaidPendingFulfillment:
		o.status = OutOfStockCompensated
		return true, nil
	default:
		return false, ErrInvalidOrder
	}
}
