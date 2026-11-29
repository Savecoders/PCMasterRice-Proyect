package application

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

const PaidEventType = "ecommerce.order.paid"

var (
	ErrInvalidPayment    = errors.New("invalid payment metadata or payload")
	ErrValidatorRequired = errors.New("paid event validator required")
)

type Payment struct {
	OrderID, EventID, CorrelationID string
	OccurredAt                      time.Time
	Payload                         json.RawMessage
}
type PaidEvent struct {
	ID         string
	OccurredAt time.Time
	Body       []byte
}

// PaidStore atomically transitions the order and inserts its immutable event.
// Already-paid orders return false without replacing any existing event.
type PaidStore interface {
	RecordPaid(context.Context, string, PaidEvent) (bool, error)
}
type Recorder struct {
	store    PaidStore
	validate func([]byte) error
}

func NewRecorder(store PaidStore, validate func([]byte) error) *Recorder {
	return &Recorder{store: store, validate: validate}
}

// RecordPaid accepts only payments already verified by its caller. Validation
// covers the complete v1 envelope before acquiring any database resources.
func (r *Recorder) RecordPaid(ctx context.Context, p Payment) (bool, error) {
	if r.validate == nil {
		return false, ErrValidatorRequired
	}
	payload := bytes.TrimSpace(p.Payload)
	if strings.TrimSpace(p.OrderID) == "" || strings.TrimSpace(p.EventID) == "" || strings.TrimSpace(p.CorrelationID) == "" || p.OccurredAt.IsZero() || len(payload) == 0 || payload[0] != '{' || !json.Valid(payload) {
		return false, ErrInvalidPayment
	}
	occurred := p.OccurredAt.UTC()
	body, err := json.Marshal(struct {
		ID          string          `json:"event_id"`
		Type        string          `json:"event_type"`
		Version     int             `json:"version"`
		Occurred    time.Time       `json:"occurred_at"`
		Correlation string          `json:"correlation_id"`
		Producer    string          `json:"producer"`
		Payload     json.RawMessage `json:"payload"`
	}{p.EventID, PaidEventType, 1, occurred, p.CorrelationID, "ecommerce-api", p.Payload})
	if err != nil {
		return false, err
	}
	if err := r.validate(body); err != nil {
		return false, err
	}
	return r.store.RecordPaid(ctx, p.OrderID, PaidEvent{ID: p.EventID, OccurredAt: occurred, Body: body})
}
