package application_test

import (
	"encoding/json"
	"testing"

	catalog "github.com/Savecoders/PCMasterRice-Proyect/apps/ecommerce-api/internal/catalog/application"
)

func TestCatalogJSONContract(t *testing.T) {
	p := catalog.Product{SKU: "CPU-1", Name: "CPU", Category: "processors", Description: "Demo", PriceCents: 100, AvailableQty: 2, Alternatives: []string{}}
	raw, err := json.Marshal(catalog.Listing{Items: []catalog.Product{p}, Categories: []string{"processors"}, Page: 1})
	want := `{"items":[{"sku":"CPU-1","name":"CPU","category":"processors","description":"Demo","priceCents":100,"availableQty":2,"restockEta":null,"alternatives":[]}],"categories":["processors"],"page":1,"hasMore":false}`
	if err != nil || string(raw) != want {
		t.Fatalf("JSON = %s, %v; want %s", raw, err, want)
	}
}
