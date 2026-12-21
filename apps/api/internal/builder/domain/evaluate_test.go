package domain_test

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/builder/domain"
)

func samplePool() []domain.Component {
	eta := "2026-12-30"
	return []domain.Component{
		{
			SKU: "CPU-7600", Name: "AMD Ryzen 5 7600", Brand: "AMD", Category: "Procesadores",
			PriceCents: 21900, AvailableQty: 12,
			Specs: map[string]string{"socket": "AM5", "tdp": "65 W", "memoria": "DDR5 hasta 5200 MT/s"},
		},
		{
			SKU: "MB-B650M", Name: "MSI PRO B650M-A WiFi", Brand: "MSI", Category: "Placas madre",
			PriceCents: 16900, AvailableQty: 8,
			Specs: map[string]string{"socket": "AM5", "memoria": "DDR5 (hasta 6400 MT/s)", "formato": "Micro-ATX"},
		},
		{
			SKU: "MB-B760M", Name: "ASUS Prime B760M-A D4", Brand: "ASUS", Category: "Placas madre",
			PriceCents: 13900, AvailableQty: 6,
			Specs: map[string]string{"socket": "LGA1700", "memoria": "DDR4 (hasta 5333 MT/s)", "formato": "Micro-ATX"},
		},
		{
			SKU: "RAM-32G", Name: "Kingston Fury Beast 32 GB", Brand: "Kingston", Category: "Memorias",
			PriceCents: 8900, AvailableQty: 15,
			Specs: map[string]string{"tipo": "DDR5 UDIMM"},
		},
		{
			SKU: "GPU-4060", Name: "ASUS Dual GeForce RTX 4060", Brand: "ASUS", Category: "Tarjetas gráficas",
			PriceCents: 32900, AvailableQty: 6,
			Specs: map[string]string{"consumo": "115 W", "psu_recomendada": "550 W"},
		},
		{
			SKU: "GPU-4070", Name: "Gigabyte GeForce RTX 4070", Brand: "Gigabyte", Category: "Tarjetas gráficas",
			PriceCents: 54900, AvailableQty: 0, RestockETA: &eta, Alternatives: []string{"GPU-4060"},
			Specs: map[string]string{"consumo": "200 W", "psu_recomendada": "650 W"},
		},
		{
			SKU: "SSD-1TB", Name: "Samsung 990 EVO 1 TB", Brand: "Samsung", Category: "Almacenamiento",
			PriceCents: 9900, AvailableQty: 12,
			Specs: map[string]string{"formato": "M.2 2280"},
		},
		{
			SKU: "PSU-650", Name: "Seasonic Focus GX-650", Brand: "Seasonic", Category: "Fuentes",
			PriceCents: 9900, AvailableQty: 10,
			Specs: map[string]string{"potencia": "650 W", "formato": "ATX"},
		},
		{
			SKU: "PSU-450", Name: "EVGA 450 BR", Brand: "EVGA", Category: "Fuentes",
			PriceCents: 4900, AvailableQty: 8,
			Specs: map[string]string{"potencia": "450 W", "formato": "ATX"},
		},
		{
			SKU: "CASE-4000D", Name: "Corsair 4000D Airflow", Brand: "Corsair", Category: "Gabinetes",
			PriceCents: 9400, AvailableQty: 9,
			Specs: map[string]string{"placas_compatibles": "ATX / Micro-ATX / Mini-ITX"},
		},
		{
			SKU: "AUD-CLOUD3", Name: "HyperX Cloud III Wireless", Brand: "HyperX", Category: "Audio y headsets",
			PriceCents: 14900, AvailableQty: 9,
			Specs: map[string]string{"peso": "342 g"},
		},
	}
}

func bySKU(pool []domain.Component) map[string]domain.Component {
	m := make(map[string]domain.Component, len(pool))
	for _, c := range pool {
		m[c.SKU] = c
	}
	return m
}

func TestEvaluate(t *testing.T) {
	pool := samplePool()
	items := bySKU(pool)

	tests := []struct {
		name           string
		selected       map[domain.Slot]domain.Component
		wantCompatible bool
		wantComplete   bool
		wantAllInStock bool
		wantTotal      int64
		wantEstWatts   int
		wantRecPSU     int
		wantCodes      []domain.IssueCode
		wantAltFor     map[domain.IssueCode]string
	}{
		{
			name:           "empty build",
			selected:       map[domain.Slot]domain.Component{},
			wantCompatible: true,
			wantComplete:   false,
			wantAllInStock: true,
			wantTotal:      0,
			wantEstWatts:   0,
			wantRecPSU:     0,
		},
		{
			name: "complete compatible in-stock AM5 build",
			selected: map[domain.Slot]domain.Component{
				domain.SlotCPU:         items["CPU-7600"],
				domain.SlotMotherboard: items["MB-B650M"],
				domain.SlotRAM:         items["RAM-32G"],
				domain.SlotGPU:         items["GPU-4060"],
				domain.SlotStorage:     items["SSD-1TB"],
				domain.SlotPSU:         items["PSU-650"],
				domain.SlotCase:        items["CASE-4000D"],
			},
			wantCompatible: true,
			wantComplete:   true,
			wantAllInStock: true,
			wantTotal:      109800,
			wantEstWatts:   255,
			wantRecPSU:     550,
		},
		{
			name: "socket and DDR mismatch suggests compatible AM5 DDR5 board",
			selected: map[domain.Slot]domain.Component{
				domain.SlotCPU:         items["CPU-7600"],
				domain.SlotMotherboard: items["MB-B760M"],
				domain.SlotRAM:         items["RAM-32G"],
			},
			wantCompatible: false,
			wantComplete:   false,
			wantAllInStock: true,
			wantTotal:      44700,
			wantEstWatts:   120,
			wantRecPSU:     350,
			wantCodes:      []domain.IssueCode{domain.CodeSocketMismatch, domain.CodeMemoryTypeMismatch},
			wantAltFor: map[domain.IssueCode]string{
				domain.CodeSocketMismatch:     "MB-B650M",
				domain.CodeMemoryTypeMismatch: "MB-B650M",
			},
		},
		{
			name: "underpowered PSU blocks build and suggests 650W unit",
			selected: map[domain.Slot]domain.Component{
				domain.SlotCPU: items["CPU-7600"],
				domain.SlotGPU: items["GPU-4060"],
				domain.SlotPSU: items["PSU-450"],
			},
			wantCompatible: false,
			wantComplete:   false,
			wantAllInStock: true,
			wantTotal:      59700,
			wantEstWatts:   180,
			wantRecPSU:     550,
			wantCodes:      []domain.IssueCode{domain.CodePSUUnderpowered},
			wantAltFor:     map[domain.IssueCode]string{domain.CodePSUUnderpowered: "PSU-650"},
		},
		{
			name: "out of stock GPU warns with alternative and tight PSU headroom",
			selected: map[domain.Slot]domain.Component{
				domain.SlotCPU: items["CPU-7600"],
				domain.SlotGPU: items["GPU-4070"],
				domain.SlotPSU: items["PSU-650"],
			},
			wantCompatible: true,
			wantComplete:   false,
			wantAllInStock: false,
			wantTotal:      86700,
			wantEstWatts:   265,
			wantRecPSU:     650,
			wantCodes:      []domain.IssueCode{domain.CodeOutOfStock, domain.CodePSUTightHeadroom},
			wantAltFor:     map[domain.IssueCode]string{domain.CodeOutOfStock: "GPU-4060"},
		},
		{
			name: "wrong category for slot returns error",
			selected: map[domain.Slot]domain.Component{
				domain.SlotCPU: items["AUD-CLOUD3"],
			},
			wantCompatible: false,
			wantComplete:   false,
			wantAllInStock: true,
			wantTotal:      14900,
			wantEstWatts:   0,
			wantRecPSU:     0,
			wantCodes:      []domain.IssueCode{domain.CodeSlotCategoryMismatch},
		},
		{
			name: "ERP-synced GPU with tdp and fuente_recomendada keys flags underpowered PSU",
			selected: map[domain.Slot]domain.Component{
				domain.SlotCPU: items["CPU-7600"],
				domain.SlotGPU: {
					SKU: "GPU-ERP", Name: "RTX 4070 ERP Sync", Category: "Tarjetas gráficas",
					PriceCents: 54900, AvailableQty: 5,
					Specs: map[string]string{"tdp": "200 W", "fuente_recomendada": "650 W"},
				},
				domain.SlotPSU: items["PSU-450"],
			},
			wantCompatible: false,
			wantComplete:   false,
			wantAllInStock: true,
			wantTotal:      81700,
			wantEstWatts:   265,
			wantRecPSU:     650,
			wantCodes:      []domain.IssueCode{domain.CodePSUUnderpowered},
			wantAltFor:     map[domain.IssueCode]string{domain.CodePSUUnderpowered: "PSU-650"},
		},
		{
			name: "form factor mismatch distinguishes ATX from Micro-ATX",
			selected: map[domain.Slot]domain.Component{
				domain.SlotMotherboard: {
					SKU: "MB-ATX", Name: "Full ATX Board", Category: "Placas madre",
					PriceCents: 18000, AvailableQty: 2, Specs: map[string]string{"formato": "ATX"},
				},
				domain.SlotCase: {
					SKU: "CASE-MINI", Name: "Compact Micro-ATX Case", Category: "Gabinetes",
					PriceCents: 6000, AvailableQty: 3, Specs: map[string]string{"placas_compatibles": "Micro-ATX / Mini-ITX"},
				},
			},
			wantCompatible: false,
			wantComplete:   false,
			wantAllInStock: true,
			wantTotal:      24000,
			wantEstWatts:   55,
			wantRecPSU:     350,
			wantCodes:      []domain.IssueCode{domain.CodeFormFactorMismatch},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := domain.Evaluate(tc.selected, pool)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Compatible != tc.wantCompatible || got.CompleteCore != tc.wantComplete || got.AllInStock != tc.wantAllInStock {
				t.Fatalf("flags = (compat:%v complete:%v stock:%v), want (%v %v %v); issues=%+v",
					got.Compatible, got.CompleteCore, got.AllInStock,
					tc.wantCompatible, tc.wantComplete, tc.wantAllInStock, got.Issues)
			}
			if got.TotalCents != tc.wantTotal || got.EstimatedWatts != tc.wantEstWatts || got.RecommendedPSUWatts != tc.wantRecPSU {
				t.Fatalf("metrics = (total:%d estW:%d recPSU:%d), want (%d %d %d)",
					got.TotalCents, got.EstimatedWatts, got.RecommendedPSUWatts,
					tc.wantTotal, tc.wantEstWatts, tc.wantRecPSU)
			}
			gotCodes := make([]domain.IssueCode, 0, len(got.Issues))
			for _, issue := range got.Issues {
				gotCodes = append(gotCodes, issue.Code)
			}
			if !slices.Equal(gotCodes, tc.wantCodes) {
				t.Fatalf("issue codes = %v, want %v (full: %+v)", gotCodes, tc.wantCodes, got.Issues)
			}
			for code, wantAlt := range tc.wantAltFor {
				found := false
				for _, issue := range got.Issues {
					if issue.Code == code && slices.Contains(issue.AlternativeSKUs, wantAlt) {
						found = true
					}
				}
				if !found {
					t.Fatalf("expected alternative %q for issue %s; got %+v", wantAlt, code, got.Issues)
				}
			}
		})
	}
}

func TestEvaluateErrors(t *testing.T) {
	t.Run("invalid slot", func(t *testing.T) {
		_, err := domain.Evaluate(map[domain.Slot]domain.Component{
			domain.Slot("toaster"): {SKU: "X", Category: "Procesadores"},
		}, nil)
		if !errors.Is(err, domain.ErrInvalidSlot) {
			t.Fatalf("err = %v, want ErrInvalidSlot", err)
		}
	})

	t.Run("price overflow", func(t *testing.T) {
		_, err := domain.Evaluate(map[domain.Slot]domain.Component{
			domain.SlotCPU: {SKU: "A", Category: "Procesadores", PriceCents: math.MaxInt64, AvailableQty: 1},
			domain.SlotRAM: {SKU: "B", Category: "Memorias", PriceCents: 1, AvailableQty: 1},
		}, nil)
		if !errors.Is(err, domain.ErrOverflow) {
			t.Fatalf("err = %v, want ErrOverflow", err)
		}
	})
}
