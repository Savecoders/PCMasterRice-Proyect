package application_test

import (
	"encoding/json"
	"testing"

	catalog "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/catalog/application"
)

func TestCatalogJSONContract(t *testing.T) {
	t.Parallel()
	p := catalog.Product{
		SKU:          "CPU-1",
		Name:         "CPU",
		Brand:        "AMD",
		Category:     "processors",
		Description:  "Demo",
		PriceCents:   100,
		AvailableQty: 2,
		Alternatives: []string{},
		Specs:        map[string]string{"socket": "AM5"},
	}
	raw, err := json.Marshal(catalog.Listing{
		Items:      []catalog.Product{p},
		Categories: []string{"processors"},
		Brands:     []string{"AMD"},
		Page:       1,
	})
	want := `{"items":[{"sku":"CPU-1","name":"CPU","brand":"AMD","category":"processors","description":"Demo","priceCents":100,"availableQty":2,"restockEta":null,"alternatives":[],"specs":{"socket":"AM5"}}],"categories":["processors"],"brands":["AMD"],"page":1,"hasMore":false}`
	if err != nil || string(raw) != want {
		t.Fatalf("JSON = %s, %v; want %s", raw, err, want)
	}
}

func TestValidSort(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		value string
		want  bool
	}{
		{"empty default", "", true},
		{"sku", catalog.SortSKU, true},
		{"price asc", catalog.SortPriceAsc, true},
		{"price desc", catalog.SortPriceDesc, true},
		{"available", catalog.SortAvailable, true},
		{"unknown", "popular", false},
		{"sql injection attempt", "price_cents; DROP TABLE catalog_products", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := catalog.ValidSort(tc.value); got != tc.want {
				t.Fatalf("ValidSort(%q) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}
