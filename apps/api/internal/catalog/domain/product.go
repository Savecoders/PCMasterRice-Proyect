// Package domain defines pure catalog domain models, sorting rules, and filter
// invariants with zero infrastructure, transport, or serialization dependencies.
package domain

import (
	"errors"
	"regexp"
)

const (
	SortSKU       = "sku"
	SortPriceAsc  = "price_asc"
	SortPriceDesc = "price_desc"
	SortAvailable = "available"

	MaxCompareSKUs       = 4
	MaxPriceCents  int64 = 100_000_000
)

var (
	ErrNotFound      = errors.New("catalog: product not found")
	ErrInvalidFilter = errors.New("catalog: invalid filter")
	skuPattern       = regexp.MustCompile(`^[A-Z0-9-]{1,40}$`)
)

// Product represents a catalog item in the pure domain layer.
type Product struct {
	SKU          string
	Name         string
	Brand        string
	Category     string
	Description  string
	PriceCents   int64
	AvailableQty int
	RestockETA   *string
	Alternatives []string
	Specs        map[string]string
}

// Filter describes catalog search, facet, price-range, sort, and pagination parameters.
type Filter struct {
	Query         string
	Category      string
	Brand         string
	Sort          string
	AvailableOnly bool
	MinPriceCents *int64
	MaxPriceCents *int64
	Page          int
}

// Listing holds a page of catalog products alongside available facet values.
type Listing struct {
	Items      []Product
	Categories []string
	Brands     []string
	Page       int
	HasMore    bool
}

// ValidSKU reports whether sku conforms to the canonical catalog SKU pattern.
func ValidSKU(sku string) bool {
	return skuPattern.MatchString(sku)
}

// ValidSort reports whether value is an allowlisted catalog sort order.
func ValidSort(value string) bool {
	switch value {
	case "", SortSKU, SortPriceAsc, SortPriceDesc, SortAvailable:
		return true
	default:
		return false
	}
}

// ValidateFilter enforces sort allowlisting and valid USD-cent price bounds.
func ValidateFilter(f Filter) error {
	if !ValidSort(f.Sort) {
		return ErrInvalidFilter
	}
	if f.MinPriceCents != nil && (*f.MinPriceCents < 0 || *f.MinPriceCents > MaxPriceCents) {
		return ErrInvalidFilter
	}
	if f.MaxPriceCents != nil && (*f.MaxPriceCents < 0 || *f.MaxPriceCents > MaxPriceCents) {
		return ErrInvalidFilter
	}
	if f.MinPriceCents != nil && f.MaxPriceCents != nil && *f.MinPriceCents > *f.MaxPriceCents {
		return ErrInvalidFilter
	}
	return nil
}
