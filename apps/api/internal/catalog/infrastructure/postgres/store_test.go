package postgres

import (
	"context"
	"math"
	"strings"
	"testing"

	catalog "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/catalog/application"
)

func TestPageWindow(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		input, page int
		offset      int64
	}{{-1, 1, 0}, {0, 1, 0}, {1, 1, 0}, {2, 2, 24}, {3, 3, 48}, {math.MaxInt, math.MaxInt, math.MaxInt64}} {
		page, offset := pageWindow(tc.input)
		if page != tc.page || offset != tc.offset {
			t.Fatalf("pageWindow(%d) = %d,%d; want %d,%d", tc.input, page, offset, tc.page, tc.offset)
		}
	}
}

func TestFindEmptyDoesNotRequireDatabase(t *testing.T) {
	t.Parallel()
	for _, skus := range [][]string{nil, {}} {
		got, err := New(nil).Find(context.Background(), skus)
		if err != nil || got == nil || len(got) != 0 {
			t.Fatalf("Find empty: %v %v", got, err)
		}
	}
}

func TestOrderByClauseAllowlist(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		sort     string
		contains string
	}{
		{"default", "", `ORDER BY sku COLLATE "C" ASC`},
		{"sku", catalog.SortSKU, `ORDER BY sku COLLATE "C" ASC`},
		{"price asc", catalog.SortPriceAsc, `ORDER BY price_cents ASC`},
		{"price desc", catalog.SortPriceDesc, `ORDER BY price_cents DESC`},
		{"available", catalog.SortAvailable, `ORDER BY (available_qty > 0) DESC`},
		{"unknown falls back safely", "drop table", `ORDER BY sku COLLATE "C" ASC`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := orderByClause(tc.sort)
			if !strings.Contains(got, tc.contains) {
				t.Fatalf("orderByClause(%q) = %q, want substring %q", tc.sort, got, tc.contains)
			}
		})
	}
}

type fakeProductRow struct {
	specs []byte
}

func (r fakeProductRow) Scan(dst ...any) error {
	*dst[0].(*string) = "AUD-CLOUD3"
	*dst[1].(*string) = "HyperX Cloud III Wireless"
	*dst[2].(*string) = "HyperX"
	*dst[3].(*string) = "Audio y headsets"
	*dst[4].(*string) = "Headset"
	*dst[5].(*int64) = 14900
	*dst[6].(*int) = 9
	*dst[7].(**string) = nil
	*dst[8].(*[]string) = nil
	*dst[9].(*[]byte) = r.specs
	return nil
}

func TestScanProductNormalizesSpecsAndAlternatives(t *testing.T) {
	t.Parallel()
	t.Run("valid specs json", func(t *testing.T) {
		t.Parallel()
		p, err := scanProduct(fakeProductRow{specs: []byte(`{"drivers":"53 mm","peso":"342 g"}`)})
		if err != nil {
			t.Fatal(err)
		}
		if p.Brand != "HyperX" || p.Alternatives == nil || len(p.Alternatives) != 0 || p.Specs["drivers"] != "53 mm" {
			t.Fatalf("unexpected product: %+v", p)
		}
	})

	t.Run("empty specs becomes empty map", func(t *testing.T) {
		t.Parallel()
		p, err := scanProduct(fakeProductRow{specs: nil})
		if err != nil || p.Specs == nil || len(p.Specs) != 0 {
			t.Fatalf("unexpected empty specs: %+v, %v", p, err)
		}
	})

	t.Run("malformed specs returns error", func(t *testing.T) {
		t.Parallel()
		if _, err := scanProduct(fakeProductRow{specs: []byte(`not-json`)}); err == nil {
			t.Fatal("expected error on malformed specs")
		}
	})
}
