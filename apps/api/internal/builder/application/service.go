// Package application orchestrates PC build compatibility evaluation over the catalog port.
package application

import (
	"context"
	"fmt"
	"sort"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/builder/domain"
	catalog "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/catalog/application"
)

// CatalogReader is the read-only catalog port required by the builder service.
type CatalogReader interface {
	List(context.Context, catalog.Filter) (catalog.Listing, error)
	Find(context.Context, []string) (map[string]catalog.Product, error)
}

// SlotResult binds one builder slot definition to its resolved catalog product, if chosen.
type SlotResult struct {
	Slot     string           `json:"slot"`
	Required bool             `json:"required"`
	Product  *catalog.Product `json:"product"`
}

// IssueResult is the transport-ready compatibility or availability finding.
type IssueResult struct {
	Code         string            `json:"code"`
	Severity     string            `json:"severity"`
	Slots        []string          `json:"slots"`
	Message      string            `json:"message"`
	Alternatives []catalog.Product `json:"alternatives"`
}

// Evaluation is the authoritative server response for a PC build configuration.
type Evaluation struct {
	Compatible          bool          `json:"compatible"`
	CompleteCore        bool          `json:"completeCore"`
	AllInStock          bool          `json:"allInStock"`
	TotalCents          int64         `json:"totalCents"`
	Currency            string        `json:"currency"`
	EstimatedWatts      int           `json:"estimatedWatts"`
	RecommendedPSUWatts int           `json:"recommendedPsuWatts"`
	SelectedPSUWatts    int           `json:"selectedPsuWatts"`
	Slots               []SlotResult  `json:"slots"`
	Issues              []IssueResult `json:"issues"`
}

// Service evaluates PC build selections using authoritative catalog data.
type Service struct {
	catalog CatalogReader
}

// NewService constructs a builder evaluation service.
func NewService(catalog CatalogReader) *Service {
	return &Service{catalog: catalog}
}

// Evaluate validates all selected slot SKUs against the catalog and pure domain rules.
func (s *Service) Evaluate(ctx context.Context, selections map[string]string) (Evaluation, error) {
	selectedSKUs := make([]string, 0, len(selections))
	seen := make(map[string]struct{}, len(selections))
	parsedSlots := make(map[domain.Slot]string, len(selections))

	for rawSlot, sku := range selections {
		slot := domain.Slot(rawSlot)
		if !domain.ValidSlot(slot) {
			return Evaluation{}, domain.ErrInvalidSlot
		}
		if sku == "" {
			continue
		}
		parsedSlots[slot] = sku
		if _, ok := seen[sku]; !ok {
			seen[sku] = struct{}{}
			selectedSKUs = append(selectedSKUs, sku)
		}
	}
	sort.Strings(selectedSKUs)

	found := map[string]catalog.Product{}
	if len(selectedSKUs) > 0 {
		var err error
		found, err = s.catalog.Find(ctx, selectedSKUs)
		if err != nil {
			return Evaluation{}, fmt.Errorf("builder: lookup selected products: %w", err)
		}
		for _, sku := range selectedSKUs {
			if _, ok := found[sku]; !ok {
				return Evaluation{}, catalog.ErrNotFound
			}
		}
	}

	// Collect declared alternatives plus in-stock catalog candidates for suggestions.
	altSKUs := make([]string, 0)
	altSeen := make(map[string]struct{})
	for _, p := range found {
		for _, alt := range p.Alternatives {
			if _, ok := found[alt]; ok {
				continue
			}
			if _, ok := altSeen[alt]; !ok {
				altSeen[alt] = struct{}{}
				altSKUs = append(altSKUs, alt)
			}
		}
	}
	poolBySKU := make(map[string]catalog.Product, len(found)+len(altSKUs))
	for sku, p := range found {
		poolBySKU[sku] = normalizeProduct(p)
	}
	if len(altSKUs) > 0 {
		altFound, err := s.catalog.Find(ctx, altSKUs)
		if err != nil {
			return Evaluation{}, fmt.Errorf("builder: lookup alternative products: %w", err)
		}
		for sku, p := range altFound {
			poolBySKU[sku] = normalizeProduct(p)
		}
	}
	if len(selectedSKUs) > 0 {
		avail, err := s.catalog.List(ctx, catalog.Filter{AvailableOnly: true, Page: 1})
		if err != nil {
			return Evaluation{}, fmt.Errorf("builder: list available candidates: %w", err)
		}
		for _, p := range avail.Items {
			poolBySKU[p.SKU] = normalizeProduct(p)
		}
	}

	selectedDomain := make(map[domain.Slot]domain.Component, len(parsedSlots))
	for slot, sku := range parsedSlots {
		selectedDomain[slot] = toComponent(poolBySKU[sku])
	}
	poolDomain := make([]domain.Component, 0, len(poolBySKU))
	for _, p := range poolBySKU {
		poolDomain = append(poolDomain, toComponent(p))
	}

	assessment, err := domain.Evaluate(selectedDomain, poolDomain)
	if err != nil {
		return Evaluation{}, err
	}

	ordered := domain.OrderedSlots()
	slotResults := make([]SlotResult, 0, len(ordered))
	for _, spec := range ordered {
		var prodPtr *catalog.Product
		if sku, ok := parsedSlots[spec.Slot]; ok {
			p := poolBySKU[sku]
			prodPtr = &p
		}
		slotResults = append(slotResults, SlotResult{
			Slot:     string(spec.Slot),
			Required: spec.Required,
			Product:  prodPtr,
		})
	}

	issueResults := make([]IssueResult, 0, len(assessment.Issues))
	for _, issue := range assessment.Issues {
		slots := make([]string, len(issue.Slots))
		for i, sl := range issue.Slots {
			slots[i] = string(sl)
		}
		alts := make([]catalog.Product, 0, len(issue.AlternativeSKUs))
		for _, sku := range issue.AlternativeSKUs {
			if p, ok := poolBySKU[sku]; ok {
				alts = append(alts, p)
			}
		}
		issueResults = append(issueResults, IssueResult{
			Code:         string(issue.Code),
			Severity:     string(issue.Severity),
			Slots:        slots,
			Message:      issue.Message,
			Alternatives: alts,
		})
	}

	return Evaluation{
		Compatible:          assessment.Compatible,
		CompleteCore:        assessment.CompleteCore,
		AllInStock:          assessment.AllInStock,
		TotalCents:          assessment.TotalCents,
		Currency:            "USD",
		EstimatedWatts:      assessment.EstimatedWatts,
		RecommendedPSUWatts: assessment.RecommendedPSUWatts,
		SelectedPSUWatts:    assessment.SelectedPSUWatts,
		Slots:               slotResults,
		Issues:              issueResults,
	}, nil
}

func normalizeProduct(p catalog.Product) catalog.Product {
	if p.Alternatives == nil {
		p.Alternatives = []string{}
	}
	if p.Specs == nil {
		p.Specs = map[string]string{}
	}
	return p
}

func toComponent(p catalog.Product) domain.Component {
	return domain.Component{
		SKU:          p.SKU,
		Name:         p.Name,
		Brand:        p.Brand,
		Category:     p.Category,
		PriceCents:   p.PriceCents,
		AvailableQty: p.AvailableQty,
		RestockETA:   p.RestockETA,
		Alternatives: p.Alternatives,
		Specs:        p.Specs,
	}
}
