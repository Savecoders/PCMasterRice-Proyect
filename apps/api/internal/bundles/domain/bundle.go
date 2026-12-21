// Package domain implements pure server-side bundle definitions and integer-cent
// pricing rules with zero infrastructure, transport, or serialization dependencies.
package domain

import (
	"errors"
	"math"
	"regexp"
	"slices"
)

var (
	ErrNotFound       = errors.New("bundles: bundle not found")
	ErrInvalidRequest = errors.New("bundles: invalid bundle request")
	ErrOverflow       = errors.New("bundles: price calculation overflow")

	codePattern = regexp.MustCompile(`^BUNDLE-[A-Z0-9-]{1,32}$`)
)

// Definition declares one curated hardware/peripheral bundle priced in Go.
type Definition struct {
	Code        string
	Title       string
	Subtitle    string
	DiscountPct int
	SKUs        []string
}

// Component is the pure pricing and availability projection of a catalog product.
type Component struct {
	SKU          string
	PriceCents   int64
	AvailableQty int
}

// Quote holds the authoritative server-side bundle calculation in USD cents.
type Quote struct {
	RegularTotalCents int64
	DiscountCents     int64
	BundleTotalCents  int64
	DiscountPct       int
	AllInStock        bool
}

var catalogBundles = []Definition{
	{
		Code:        "BUNDLE-AM5-CORE",
		Title:       "Kit base AM5 (CPU + Placa + 32 GB DDR5)",
		Subtitle:    "Plataforma Ryzen 5 7600 verificada con placa B650M Wi-Fi y 32 GB DDR5.",
		DiscountPct: 5,
		SKUs:        []string{"CPU-7600", "MB-B650M", "RAM-32G"},
	},
	{
		Code:        "BUNDLE-AUDIO-PERIF",
		Title:       "Pack escritorio inalámbrico",
		Subtitle:    "Headset HyperX Cloud III, teclado mecánico 75% K65 Plus y mouse G Pro X.",
		DiscountPct: 6,
		SKUs:        []string{"AUD-CLOUD3", "KEY-K65", "MOU-GPX2"},
	},
	{
		Code:        "BUNDLE-WORKSTATION",
		Title:       "Estación productiva QHD",
		Subtitle:    "Monitor IPS 27\" 1440p 144 Hz, hub USB-C 8 en 1 PD 100 W y teclado K65 Plus.",
		DiscountPct: 5,
		SKUs:        []string{"MON-G27Q", "GAD-DOCK7", "KEY-K65"},
	},
}

// ValidCode reports whether code conforms to the canonical bundle identifier format.
func ValidCode(code string) bool { return codePattern.MatchString(code) }

// Definitions returns defensive copies of all server-curated bundles.
func Definitions() []Definition {
	out := make([]Definition, len(catalogBundles))
	for i, d := range catalogBundles {
		skus := make([]string, len(d.SKUs))
		copy(skus, d.SKUs)
		out[i] = Definition{
			Code:        d.Code,
			Title:       d.Title,
			Subtitle:    d.Subtitle,
			DiscountPct: d.DiscountPct,
			SKUs:        skus,
		}
	}
	return out
}

// FindDefinition looks up a curated bundle definition by exact code.
func FindDefinition(code string) (Definition, bool) {
	for _, d := range catalogBundles {
		if d.Code == code {
			skus := make([]string, len(d.SKUs))
			copy(skus, d.SKUs)
			return Definition{
				Code:        d.Code,
				Title:       d.Title,
				Subtitle:    d.Subtitle,
				DiscountPct: d.DiscountPct,
				SKUs:        skus,
			}, true
		}
	}
	return Definition{}, false
}

// ContainsSKU reports whether def includes sku.
func (d Definition) ContainsSKU(sku string) bool {
	return slices.Contains(d.SKUs, sku)
}

// Price computes exact integer-cent totals and availability for def over components.
func Price(def Definition, components []Component) (Quote, error) {
	if def.DiscountPct < 0 || def.DiscountPct > 50 || len(components) == 0 {
		return Quote{}, ErrInvalidRequest
	}
	var regular int64
	allInStock := true
	for _, c := range components {
		if c.PriceCents < 0 || c.PriceCents > math.MaxInt64-regular {
			return Quote{}, ErrOverflow
		}
		regular += c.PriceCents
		if c.AvailableQty <= 0 {
			allInStock = false
		}
	}
	if def.DiscountPct > 0 && regular > math.MaxInt64/int64(def.DiscountPct) {
		return Quote{}, ErrOverflow
	}
	discount := (regular * int64(def.DiscountPct)) / 100
	return Quote{
		RegularTotalCents: regular,
		DiscountCents:     discount,
		BundleTotalCents:  regular - discount,
		DiscountPct:       def.DiscountPct,
		AllInStock:        allInStock,
	}, nil
}
