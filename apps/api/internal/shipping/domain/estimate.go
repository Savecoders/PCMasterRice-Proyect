// Package domain calculates referential Ecuador delivery quotes and warranty coverage
// with zero infrastructure, transport, or serialization dependencies.
package domain

import "errors"

// Zone identifies one supported Ecuador fulfillment region or pickup method.
type Zone string

const (
	ZoneGuayaquilPickup Zone = "guayaquil_pickup"
	ZoneGuayaquilUrban  Zone = "guayaquil_urban"
	ZoneQuitoCuenca     Zone = "quito_cuenca"
	ZoneNationalOther   Zone = "national_other"

	// FreeShippingThresholdCents waives standard Ecuador shipping at or above $300 USD.
	FreeShippingThresholdCents int64 = 30000
	// MaxSubtotalCents bounds accepted subtotal estimates ($1,000,000 USD).
	MaxSubtotalCents int64 = 100_000_000
	// WarrantyMonths is the standard direct hardware warranty period.
	WarrantyMonths = 12
)

var ErrInvalidRequest = errors.New("shipping: invalid estimate parameters")

// ZoneRule describes one Ecuador delivery option.
type ZoneRule struct {
	Zone           Zone
	Label          string
	EtaLabel       string
	BaseCostCents  int64
	Pickup         bool
	FreeAboveCents int64
}

// Quote is the evaluated shipping and warranty summary for a given zone and subtotal.
type Quote struct {
	Zone                Zone
	Label               string
	EtaLabel            string
	CostCents           int64
	FreeShippingApplied bool
	FreeAboveCents      int64
	WarrantyMonths      int
	WarrantySummary     string
}

var zoneRules = []ZoneRule{
	{
		Zone:           ZoneGuayaquilPickup,
		Label:          "Retiro local en Guayaquil",
		EtaLabel:       "Listo en 2 a 4 horas hábiles",
		BaseCostCents:  0,
		Pickup:         true,
		FreeAboveCents: 0,
	},
	{
		Zone:           ZoneGuayaquilUrban,
		Label:          "Envío urbano Guayaquil",
		EtaLabel:       "Entrega estimada en 24 h hábiles",
		BaseCostCents:  400,
		Pickup:         false,
		FreeAboveCents: FreeShippingThresholdCents,
	},
	{
		Zone:           ZoneQuitoCuenca,
		Label:          "Quito, Cuenca y capitales provinciales",
		EtaLabel:       "Entrega estimada en 24 a 48 h hábiles",
		BaseCostCents:  800,
		Pickup:         false,
		FreeAboveCents: FreeShippingThresholdCents,
	},
	{
		Zone:           ZoneNationalOther,
		Label:          "Resto del Ecuador (Courier asegurado)",
		EtaLabel:       "Entrega estimada en 48 a 72 h hábiles",
		BaseCostCents:  1200,
		Pickup:         false,
		FreeAboveCents: FreeShippingThresholdCents,
	},
}

// Rules returns a defensive copy of all supported Ecuador fulfillment zones.
func Rules() []ZoneRule {
	out := make([]ZoneRule, len(zoneRules))
	copy(out, zoneRules)
	return out
}

// Estimate computes a referential delivery cost and warranty summary for Ecuador.
func Estimate(zone Zone, subtotalCents int64) (Quote, error) {
	if subtotalCents < 0 || subtotalCents > MaxSubtotalCents {
		return Quote{}, ErrInvalidRequest
	}
	if zone == "" {
		zone = ZoneGuayaquilPickup
	}
	for _, r := range zoneRules {
		if r.Zone != zone {
			continue
		}
		cost := r.BaseCostCents
		freeApplied := false
		if !r.Pickup && r.FreeAboveCents > 0 && subtotalCents >= r.FreeAboveCents {
			cost = 0
			freeApplied = true
		}
		return Quote{
			Zone:                r.Zone,
			Label:               r.Label,
			EtaLabel:            r.EtaLabel,
			CostCents:           cost,
			FreeShippingApplied: freeApplied,
			FreeAboveCents:      r.FreeAboveCents,
			WarrantyMonths:      WarrantyMonths,
			WarrantySummary:     "Garantía directa de hasta 1 año con gestión RMA desde Guayaquil.",
		}, nil
	}
	return Quote{}, ErrInvalidRequest
}
