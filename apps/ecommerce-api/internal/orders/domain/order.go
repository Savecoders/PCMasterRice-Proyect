package domain

import (
	"errors"
	"strings"
)

const (
	PaymentProcessing      = "PAYMENT_PROCESSING"
	PaidPendingFulfillment = "PAID_PENDING_FULFILLMENT"
)

var ErrInvalidOrder = errors.New("invalid order identity or state")

// WebOrder exposes only validated state transitions.
type WebOrder struct{ id, status string }

func NewWebOrder(id, status string) (*WebOrder, error) {
	if strings.TrimSpace(id) == "" || (status != PaymentProcessing && status != PaidPendingFulfillment) {
		return nil, ErrInvalidOrder
	}
	return &WebOrder{id: id, status: status}, nil
}
func (o *WebOrder) Status() string { return o.status }

// MarkPaid is idempotent once the order awaits fulfillment.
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
