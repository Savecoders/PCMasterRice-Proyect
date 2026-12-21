package application_test

import (
	"context"
	"errors"
	"testing"

	builder "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/builder/application"
	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/builder/domain"
	catalog "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/catalog/application"
)

type stubCatalog struct {
	products map[string]catalog.Product
}

func (s stubCatalog) List(_ context.Context, f catalog.Filter) (catalog.Listing, error) {
	items := make([]catalog.Product, 0, len(s.products))
	for _, p := range s.products {
		if f.AvailableOnly && p.AvailableQty <= 0 {
			continue
		}
		items = append(items, p)
	}
	return catalog.Listing{Items: items, Categories: []string{}, Brands: []string{}}, nil
}

func (s stubCatalog) Find(_ context.Context, skus []string) (map[string]catalog.Product, error) {
	out := make(map[string]catalog.Product, len(skus))
	for _, sku := range skus {
		if p, ok := s.products[sku]; ok {
			out[sku] = p
		}
	}
	return out, nil
}

func TestServiceEvaluate(t *testing.T) {
	eta := "2026-12-30"
	svc := builder.NewService(stubCatalog{
		products: map[string]catalog.Product{
			"CPU-7600": {
				SKU: "CPU-7600", Name: "AMD Ryzen 5 7600", Brand: "AMD", Category: "Procesadores",
				PriceCents: 21900, AvailableQty: 12, Specs: map[string]string{"socket": "AM5", "tdp": "65 W"},
			},
			"MB-B650M": {
				SKU: "MB-B650M", Name: "MSI PRO B650M-A WiFi", Brand: "MSI", Category: "Placas madre",
				PriceCents: 16900, AvailableQty: 8, Specs: map[string]string{"socket": "AM5", "memoria": "DDR5"},
			},
			"GPU-4070": {
				SKU: "GPU-4070", Name: "Gigabyte GeForce RTX 4070", Brand: "Gigabyte", Category: "Tarjetas gráficas",
				PriceCents: 54900, AvailableQty: 0, RestockETA: &eta, Alternatives: []string{"GPU-4060"},
				Specs: map[string]string{"consumo": "200 W", "psu_recomendada": "650 W"},
			},
			"GPU-4060": {
				SKU: "GPU-4060", Name: "ASUS Dual GeForce RTX 4060", Brand: "ASUS", Category: "Tarjetas gráficas",
				PriceCents: 32900, AvailableQty: 6,
				Specs: map[string]string{"consumo": "115 W", "psu_recomendada": "550 W"},
			},
		},
	})

	t.Run("hydrates alternative products and ordered slots", func(t *testing.T) {
		res, err := svc.Evaluate(context.Background(), map[string]string{
			"cpu":         "CPU-7600",
			"motherboard": "MB-B650M",
			"gpu":         "GPU-4070",
		})
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if !res.Compatible || res.AllInStock || len(res.Slots) != domain.MaxSlots {
			t.Fatalf("unexpected evaluation: %+v", res)
		}
		if len(res.Issues) != 1 || res.Issues[0].Code != string(domain.CodeOutOfStock) {
			t.Fatalf("unexpected issues: %+v", res.Issues)
		}
		if len(res.Issues[0].Alternatives) != 1 || res.Issues[0].Alternatives[0].SKU != "GPU-4060" {
			t.Fatalf("expected hydrated GPU-4060 alternative, got %+v", res.Issues[0].Alternatives)
		}
	})

	t.Run("rejects unknown slot", func(t *testing.T) {
		_, err := svc.Evaluate(context.Background(), map[string]string{"unknown": "CPU-7600"})
		if !errors.Is(err, domain.ErrInvalidSlot) {
			t.Fatalf("err = %v, want ErrInvalidSlot", err)
		}
	})

	t.Run("returns ErrNotFound when SKU is missing", func(t *testing.T) {
		_, err := svc.Evaluate(context.Background(), map[string]string{"cpu": "CPU-NOPE"})
		if !errors.Is(err, catalog.ErrNotFound) {
			t.Fatalf("err = %v, want catalog.ErrNotFound", err)
		}
	})
}
