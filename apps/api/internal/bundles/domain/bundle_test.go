package domain_test

import (
	"errors"
	"math"
	"testing"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/bundles/domain"
)

func TestPriceCalculation(t *testing.T) {
	t.Parallel()
	def, ok := domain.FindDefinition("BUNDLE-AM5-CORE")
	if !ok {
		t.Fatal("missing BUNDLE-AM5-CORE")
	}
	quote, err := domain.Price(def, []domain.Component{
		{SKU: "CPU-7600", PriceCents: 21900, AvailableQty: 12},
		{SKU: "MB-B650M", PriceCents: 16900, AvailableQty: 8},
		{SKU: "RAM-32G", PriceCents: 8900, AvailableQty: 15},
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if quote.RegularTotalCents != 47700 || quote.DiscountCents != 2385 || quote.BundleTotalCents != 45315 || !quote.AllInStock {
		t.Fatalf("unexpected quote: %+v", quote)
	}

	outOfStock, err := domain.Price(def, []domain.Component{
		{SKU: "CPU-7600", PriceCents: 21900, AvailableQty: 0},
	})
	if err != nil || outOfStock.AllInStock {
		t.Fatalf("expected allInStock=false, got %+v (%v)", outOfStock, err)
	}

	if _, err := domain.Price(def, []domain.Component{
		{SKU: "A", PriceCents: math.MaxInt64, AvailableQty: 1},
		{SKU: "B", PriceCents: 1, AvailableQty: 1},
	}); !errors.Is(err, domain.ErrOverflow) {
		t.Fatalf("expected ErrOverflow, got %v", err)
	}
}
