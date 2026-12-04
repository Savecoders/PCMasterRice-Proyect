package application_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/ecommerce-api/internal/orders/application"
)

type store struct {
	calls   int
	event   application.PaidEvent
	order   string
	changed bool
	err     error
}

func (s *store) RecordPaid(_ context.Context, id string, event application.PaidEvent) (bool, error) {
	s.calls++
	s.order = id
	s.event = event
	return s.changed, s.err
}
func payment() application.Payment {
	return application.Payment{OrderID: "order", EventID: "event", CorrelationID: "trace", OccurredAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("offset", 3600)), Payload: json.RawMessage(`{"fixture":true}`)}
}
func TestEnvelopeBeforeStore(t *testing.T) {
	s := &store{changed: true}
	p := payment()
	var validated []byte
	r := application.NewRecorder(s, func(body []byte) error {
		if s.calls != 0 {
			t.Fatal("store called before validation")
		}
		validated = append([]byte(nil), body...)
		var got map[string]any
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatal(err)
		}
		want := map[string]any{"event_id": "event", "event_type": application.PaidEventType, "version": float64(1), "occurred_at": "2026-01-02T02:04:05Z", "correlation_id": "trace", "producer": "ecommerce-api", "payload": map[string]any{"fixture": true}}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("envelope: %#v", got)
		}
		return nil
	})
	changed, err := r.RecordPaid(t.Context(), p)
	if err != nil || !changed || s.calls != 1 || s.order != p.OrderID || s.event.ID != p.EventID || !s.event.OccurredAt.Equal(p.OccurredAt) || s.event.OccurredAt.Location() != time.UTC || string(s.event.Body) != string(validated) {
		t.Fatalf("stored: %+v changed=%t err=%v", s, changed, err)
	}
}
func TestRejectedPaymentNeverCallsStore(t *testing.T) {
	for _, name := range []string{"order", "event", "trace", "time", "array", "null", "malformed", "schema", "validator"} {
		t.Run(name, func(t *testing.T) {
			p := payment()
			validate := func([]byte) error { return nil }
			switch name {
			case "order":
				p.OrderID = " "
			case "event":
				p.EventID = ""
			case "trace":
				p.CorrelationID = ""
			case "time":
				p.OccurredAt = time.Time{}
			case "array":
				p.Payload = json.RawMessage(`[]`)
			case "null":
				p.Payload = json.RawMessage(`null`)
			case "malformed":
				p.Payload = json.RawMessage(`{`)
			case "schema":
				validate = func([]byte) error { return errors.New("invalid v1") }
			case "validator":
				validate = nil
			}
			s := &store{}
			changed, err := application.NewRecorder(s, validate).RecordPaid(t.Context(), p)
			if err == nil || changed || s.calls != 0 {
				t.Fatalf("rejection: changed=%t err=%v calls=%d", changed, err, s.calls)
			}
		})
	}
}
func TestStoreOutcomes(t *testing.T) {
	failure := errors.New("database unavailable")
	for _, result := range []struct {
		name    string
		changed bool
		err     error
	}{{"paid", true, nil}, {"duplicate", false, nil}, {"error", false, failure}} {
		t.Run(result.name, func(t *testing.T) {
			s := &store{changed: result.changed, err: result.err}
			changed, err := application.NewRecorder(s, func([]byte) error { return nil }).RecordPaid(t.Context(), payment())
			if changed != result.changed || !errors.Is(err, result.err) || s.calls != 1 {
				t.Fatalf("outcome: %t %v calls=%d", changed, err, s.calls)
			}
		})
	}
}
