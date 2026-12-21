package domain_test

import (
	"errors"
	"testing"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/catalog/domain"
)

func TestValidSKUAndSort(t *testing.T) {
	t.Parallel()

	for _, valid := range []string{"GPU-4060", "CPU-7600", "A", "LIVE-RTX5070-1234"} {
		if !domain.ValidSKU(valid) {
			t.Fatalf("expected valid SKU %q", valid)
		}
	}
	for _, invalid := range []string{"", "gpu-4060", "BAD SKU", "TOO/SLASH"} {
		if domain.ValidSKU(invalid) {
			t.Fatalf("expected invalid SKU %q", invalid)
		}
	}

	for _, sort := range []string{"", domain.SortSKU, domain.SortPriceAsc, domain.SortPriceDesc, domain.SortAvailable} {
		if !domain.ValidSort(sort) {
			t.Fatalf("expected valid sort %q", sort)
		}
	}
	if domain.ValidSort("drop table") {
		t.Fatal("expected arbitrary sort to be rejected")
	}
}

func TestValidateFilter(t *testing.T) {
	t.Parallel()
	neg := int64(-1)
	low := int64(1000)
	high := int64(5000)
	huge := domain.MaxPriceCents + 1

	cases := []struct {
		name    string
		filter  domain.Filter
		wantErr bool
	}{
		{name: "valid empty filter", filter: domain.Filter{}},
		{name: "valid price range and sort", filter: domain.Filter{Sort: domain.SortPriceAsc, MinPriceCents: &low, MaxPriceCents: &high}},
		{name: "invalid sort", filter: domain.Filter{Sort: "random"}, wantErr: true},
		{name: "negative min price", filter: domain.Filter{MinPriceCents: &neg}, wantErr: true},
		{name: "min exceeds max", filter: domain.Filter{MinPriceCents: &high, MaxPriceCents: &low}, wantErr: true},
		{name: "exceeds max cents", filter: domain.Filter{MaxPriceCents: &huge}, wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := domain.ValidateFilter(tc.filter)
			if tc.wantErr && !errors.Is(err, domain.ErrInvalidFilter) {
				t.Fatalf("expected ErrInvalidFilter, got %v", err)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
		})
	}
}
