package domain_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/sync/domain"
)

func TestValidateEnvelopeMetaAndPrimitives(t *testing.T) {
	t.Parallel()
	const validID = "11111111-1111-4111-8111-111111111111"

	cases := []struct {
		name          string
		eventID       string
		eventType     string
		version       int
		correlationID string
		producer      string
		wantErr       bool
	}{
		{
			name:          "valid ERP catalog event",
			eventID:       validID,
			eventType:     domain.EventCatalogUpserted,
			version:       1,
			correlationID: "corr-1",
			producer:      "erp-api",
		},
		{
			name:          "valid ecommerce paid event",
			eventID:       validID,
			eventType:     domain.EventOrderPaid,
			version:       1,
			correlationID: validID,
			producer:      "ecommerce-api",
		},
		{
			name:          "invalid UUID",
			eventID:       "not-a-uuid",
			eventType:     domain.EventStockUpdated,
			version:       1,
			correlationID: "corr-1",
			producer:      "erp-api",
			wantErr:       true,
		},
		{
			name:          "unsupported version v2",
			eventID:       validID,
			eventType:     domain.EventStockUpdated,
			version:       2,
			correlationID: "corr-1",
			producer:      "erp-api",
			wantErr:       true,
		},
		{
			name:          "unknown event type",
			eventID:       validID,
			eventType:     "inventory.unknown",
			version:       1,
			correlationID: "corr-1",
			producer:      "erp-api",
			wantErr:       true,
		},
		{
			name:          "untrusted producer",
			eventID:       validID,
			eventType:     domain.EventStockUpdated,
			version:       1,
			correlationID: "corr-1",
			producer:      "external-bot",
			wantErr:       true,
		},
		{
			name:          "overlong correlation ID",
			eventID:       validID,
			eventType:     domain.EventStockUpdated,
			version:       1,
			correlationID: strings.Repeat("x", 129),
			producer:      "erp-api",
			wantErr:       true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := domain.ValidateEnvelopeMeta(tc.eventID, tc.eventType, tc.version, tc.correlationID, tc.producer)
			if tc.wantErr && !errors.Is(err, domain.ErrInvalidEnvelope) {
				t.Fatalf("expected ErrInvalidEnvelope, got %v", err)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
		})
	}

	if !domain.ValidSKU("GPU-4070") || domain.ValidSKU("bad sku") {
		t.Fatal("unexpected ValidSKU behavior")
	}
	if !domain.ValidUUID(validID) || domain.ValidUUID("1234") {
		t.Fatal("unexpected ValidUUID behavior")
	}
	if !domain.ValidBillingDoc("CONSUMIDOR_FINAL") || !domain.ValidBillingDoc("RUC") || !domain.ValidBillingDoc("CEDULA") || domain.ValidBillingDoc("PASSPORT") {
		t.Fatal("unexpected ValidBillingDoc behavior")
	}
}
