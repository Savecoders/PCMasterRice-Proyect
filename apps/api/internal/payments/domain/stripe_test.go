package domain_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/payments/domain"
)

func TestVerifyStripeSignature(t *testing.T) {
	t.Parallel()
	signingKey := strings.Repeat("k", 32)
	now := time.Date(2026, 12, 20, 18, 0, 0, 0, time.UTC)
	payload := []byte(`{"id":"evt_1","type":"checkout.session.completed"}`)

	sig := domain.ComputeStripeSignature(signingKey, now, payload)
	if err := domain.VerifyStripeSignature(signingKey, sig, payload, now.Add(30*time.Second)); err != nil {
		t.Fatalf("expected valid signature, got %v", err)
	}
	if err := domain.VerifyStripeSignature(signingKey, sig, []byte(`{"tampered":true}`), now); !errors.Is(err, domain.ErrInvalidSignature) {
		t.Fatalf("tampered payload: expected ErrInvalidSignature, got %v", err)
	}
	if err := domain.VerifyStripeSignature(signingKey, sig, payload, now.Add(10*time.Minute)); !errors.Is(err, domain.ErrInvalidSignature) {
		t.Fatalf("expired replay window: expected ErrInvalidSignature, got %v", err)
	}
}

func TestValidateRedirectURL(t *testing.T) {
	t.Parallel()
	const origin = "https://tecnosmart.ec"
	cases := []struct {
		name    string
		raw     string
		origin  string
		wantErr bool
	}{
		{name: "same origin order path", raw: "https://tecnosmart.ec/orders/123", origin: origin},
		{name: "local loopback exact port", raw: "http://127.0.0.1:3000/checkout", origin: "http://127.0.0.1:3000"},
		{name: "origin prefix spoof rejected", raw: "https://tecnosmart.ec.evil.com/phish", origin: origin, wantErr: true},
		{name: "javascript scheme rejected", raw: "javascript:alert(1)", origin: origin, wantErr: true},
		{name: "userinfo bypass rejected", raw: "https://tecnosmart.ec@evil.com/p", origin: origin, wantErr: true},
		{name: "port mismatch rejected", raw: "http://127.0.0.1:3001/checkout", origin: "http://127.0.0.1:3000", wantErr: true},
		{name: "scheme downgrade rejected", raw: "http://tecnosmart.ec/orders/1", origin: origin, wantErr: true},
		{name: "control char rejected", raw: "https://tecnosmart.ec/orders/1\r\nX-Test: 1", origin: origin, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := domain.ValidateRedirectURL(tc.raw, tc.origin)
			if tc.wantErr && !errors.Is(err, domain.ErrInvalidRequest) {
				t.Fatalf("expected ErrInvalidRequest, got %v", err)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("expected nil, got %v", err)
			}
		})
	}
}
