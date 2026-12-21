package application_test

import (
	"errors"
	"testing"

	shippingapp "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/shipping/application"
)

func TestServiceEstimate(t *testing.T) {
	t.Parallel()
	svc := shippingapp.NewService()

	resp, err := svc.Estimate("quito_cuenca", 32900)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Currency != "USD" || !resp.Estimate.FreeShippingApplied || resp.Estimate.CostCents != 0 {
		t.Fatalf("unexpected free-shipping response: %+v", resp.Estimate)
	}
	if len(resp.Zones) != 4 {
		t.Fatalf("expected 4 Ecuador zones, got %d", len(resp.Zones))
	}

	if _, err := svc.Estimate("mars", 1000); !errors.Is(err, shippingapp.ErrInvalidRequest) {
		t.Fatalf("invalid zone: expected ErrInvalidRequest, got %v", err)
	}
	if _, err := svc.Estimate("guayaquil_urban", -10); !errors.Is(err, shippingapp.ErrInvalidRequest) {
		t.Fatalf("negative subtotal: expected ErrInvalidRequest, got %v", err)
	}
}
