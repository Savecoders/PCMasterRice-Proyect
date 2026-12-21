package domain_test

import (
	"errors"
	"testing"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/shipping/domain"
)

func TestEstimate(t *testing.T) {
	t.Parallel()
	pickup, err := domain.Estimate(domain.ZoneGuayaquilPickup, 8900)
	if err != nil || pickup.CostCents != 0 || pickup.WarrantyMonths != 12 {
		t.Fatalf("pickup: %+v (%v)", pickup, err)
	}
	urbanPaid, err := domain.Estimate(domain.ZoneGuayaquilUrban, 14900)
	if err != nil || urbanPaid.CostCents != 400 || urbanPaid.FreeShippingApplied {
		t.Fatalf("urban paid: %+v (%v)", urbanPaid, err)
	}
	nationalFree, err := domain.Estimate(domain.ZoneQuitoCuenca, 32900)
	if err != nil || nationalFree.CostCents != 0 || !nationalFree.FreeShippingApplied {
		t.Fatalf("national free: %+v (%v)", nationalFree, err)
	}
	if _, err := domain.Estimate("mars", 1000); !errors.Is(err, domain.ErrInvalidRequest) {
		t.Fatalf("unknown zone: %v", err)
	}
	if _, err := domain.Estimate(domain.ZoneGuayaquilUrban, -1); !errors.Is(err, domain.ErrInvalidRequest) {
		t.Fatalf("negative subtotal: %v", err)
	}
}
