// Package application resolves server-priced bundles against the live catalog port.
package application

import (
	"context"
	"fmt"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/bundles/domain"
	catalog "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/catalog/application"
)

// CatalogFinder looks up products by SKU.
type CatalogFinder interface {
	Find(context.Context, []string) (map[string]catalog.Product, error)
}

// Bundle is the server-calculated bundle response with resolved live products.
type Bundle struct {
	Code              string            `json:"code"`
	Title             string            `json:"title"`
	Subtitle          string            `json:"subtitle"`
	DiscountPct       int               `json:"discountPct"`
	RegularTotalCents int64             `json:"regularTotalCents"`
	DiscountCents     int64             `json:"discountCents"`
	BundleTotalCents  int64             `json:"bundleTotalCents"`
	Currency          string            `json:"currency"`
	AllInStock        bool              `json:"allInStock"`
	Items             []catalog.Product `json:"items"`
}

// Service computes server-side bundle totals from authoritative catalog records.
type Service struct {
	catalog CatalogFinder
}

// NewService constructs a bundle pricing service.
func NewService(catalog CatalogFinder) *Service { return &Service{catalog: catalog} }

// List returns all resolvable bundles, optionally filtered to those containing filterSKU.
func (s *Service) List(ctx context.Context, filterSKU string) ([]Bundle, error) {
	defs := domain.Definitions()
	selected := make([]domain.Definition, 0, len(defs))
	skuSet := map[string]struct{}{}
	allSKUs := make([]string, 0)
	for _, d := range defs {
		if filterSKU != "" && !d.ContainsSKU(filterSKU) {
			continue
		}
		selected = append(selected, d)
		for _, sku := range d.SKUs {
			if _, seen := skuSet[sku]; !seen {
				skuSet[sku] = struct{}{}
				allSKUs = append(allSKUs, sku)
			}
		}
	}
	if len(selected) == 0 {
		return []Bundle{}, nil
	}

	found, err := s.catalog.Find(ctx, allSKUs)
	if err != nil {
		return nil, fmt.Errorf("bundles: lookup catalog products: %w", err)
	}

	out := make([]Bundle, 0, len(selected))
	for _, d := range selected {
		b, ok, err := buildBundle(d, found)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, b)
		}
	}
	return out, nil
}

// Get resolves one bundle by code or returns domain.ErrNotFound.
func (s *Service) Get(ctx context.Context, code string) (Bundle, error) {
	if !domain.ValidCode(code) {
		return Bundle{}, domain.ErrInvalidRequest
	}
	def, ok := domain.FindDefinition(code)
	if !ok {
		return Bundle{}, domain.ErrNotFound
	}
	found, err := s.catalog.Find(ctx, def.SKUs)
	if err != nil {
		return Bundle{}, fmt.Errorf("bundles: lookup bundle %s: %w", code, err)
	}
	b, resolved, err := buildBundle(def, found)
	if err != nil {
		return Bundle{}, err
	}
	if !resolved {
		return Bundle{}, domain.ErrNotFound
	}
	return b, nil
}

func buildBundle(def domain.Definition, found map[string]catalog.Product) (Bundle, bool, error) {
	items := make([]catalog.Product, 0, len(def.SKUs))
	comps := make([]domain.Component, 0, len(def.SKUs))
	for _, sku := range def.SKUs {
		p, ok := found[sku]
		if !ok {
			return Bundle{}, false, nil
		}
		if p.Alternatives == nil {
			p.Alternatives = []string{}
		}
		if p.Specs == nil {
			p.Specs = map[string]string{}
		}
		items = append(items, p)
		comps = append(comps, domain.Component{
			SKU:          p.SKU,
			PriceCents:   p.PriceCents,
			AvailableQty: p.AvailableQty,
		})
	}
	quote, err := domain.Price(def, comps)
	if err != nil {
		return Bundle{}, false, err
	}
	return Bundle{
		Code:              def.Code,
		Title:             def.Title,
		Subtitle:          def.Subtitle,
		DiscountPct:       quote.DiscountPct,
		RegularTotalCents: quote.RegularTotalCents,
		DiscountCents:     quote.DiscountCents,
		BundleTotalCents:  quote.BundleTotalCents,
		Currency:          "USD",
		AllInStock:        quote.AllInStock,
		Items:             items,
	}, true, nil
}
