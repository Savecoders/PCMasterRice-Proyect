// Package application orchestrates Ecuador delivery and warranty estimates over
// the pure shipping domain layer.
package application

import (
	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/shipping/domain"
)

var ErrInvalidRequest = domain.ErrInvalidRequest

// ZoneOption is the transport projection of a supported Ecuador fulfillment zone.
type ZoneOption struct {
	Zone           string `json:"zone"`
	Label          string `json:"label"`
	EtaLabel       string `json:"etaLabel"`
	BaseCostCents  int64  `json:"baseCostCents"`
	Pickup         bool   `json:"pickup"`
	FreeAboveCents int64  `json:"freeAboveCents"`
}

// Quote is the evaluated shipping and warranty summary for transport responses.
type Quote struct {
	Zone                string `json:"zone"`
	Label               string `json:"label"`
	EtaLabel            string `json:"etaLabel"`
	CostCents           int64  `json:"costCents"`
	FreeShippingApplied bool   `json:"freeShippingApplied"`
	FreeAboveCents      int64  `json:"freeAboveCents"`
	WarrantyMonths      int    `json:"warrantyMonths"`
	WarrantySummary     string `json:"warrantySummary"`
}

// EstimateResponse combines the computed quote with all available Ecuador zones.
type EstimateResponse struct {
	Estimate Quote        `json:"estimate"`
	Zones    []ZoneOption `json:"zones"`
	Currency string       `json:"currency"`
}

// Service evaluates shipping quotes and exposes supported Ecuador delivery zones.
type Service struct{}

// NewService constructs a shipping application service.
func NewService() *Service { return &Service{} }

// Estimate evaluates a delivery quote and returns the complete Ecuador zone catalog.
func (s *Service) Estimate(zone string, subtotalCents int64) (EstimateResponse, error) {
	quote, err := domain.Estimate(domain.Zone(zone), subtotalCents)
	if err != nil {
		return EstimateResponse{}, err
	}
	rules := domain.Rules()
	zones := make([]ZoneOption, len(rules))
	for i, rule := range rules {
		zones[i] = ZoneOption{
			Zone:           string(rule.Zone),
			Label:          rule.Label,
			EtaLabel:       rule.EtaLabel,
			BaseCostCents:  rule.BaseCostCents,
			Pickup:         rule.Pickup,
			FreeAboveCents: rule.FreeAboveCents,
		}
	}
	return EstimateResponse{
		Estimate: Quote{
			Zone:                string(quote.Zone),
			Label:               quote.Label,
			EtaLabel:            quote.EtaLabel,
			CostCents:           quote.CostCents,
			FreeShippingApplied: quote.FreeShippingApplied,
			FreeAboveCents:      quote.FreeAboveCents,
			WarrantyMonths:      quote.WarrantyMonths,
			WarrantySummary:     quote.WarrantySummary,
		},
		Zones:    zones,
		Currency: "USD",
	}, nil
}
