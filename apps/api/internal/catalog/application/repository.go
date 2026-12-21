// Package application defines the read-only catalog boundary and transport projections.
package application

import (
	"context"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/catalog/domain"
)

const (
	SortSKU       = domain.SortSKU
	SortPriceAsc  = domain.SortPriceAsc
	SortPriceDesc = domain.SortPriceDesc
	SortAvailable = domain.SortAvailable

	MaxCompareSKUs = domain.MaxCompareSKUs
	MaxPriceCents  = domain.MaxPriceCents
)

var (
	ErrNotFound      = domain.ErrNotFound
	ErrInvalidFilter = domain.ErrInvalidFilter
)

type Filter = domain.Filter

type Product struct {
	SKU          string            `json:"sku"`
	Name         string            `json:"name"`
	Brand        string            `json:"brand"`
	Category     string            `json:"category"`
	Description  string            `json:"description"`
	PriceCents   int64             `json:"priceCents"`
	AvailableQty int               `json:"availableQty"`
	RestockETA   *string           `json:"restockEta"`
	Alternatives []string          `json:"alternatives"`
	Specs        map[string]string `json:"specs"`
}

type Listing struct {
	Items      []Product `json:"items"`
	Categories []string  `json:"categories"`
	Brands     []string  `json:"brands"`
	Page       int       `json:"page"`
	HasMore    bool      `json:"hasMore"`
}

type Repository interface {
	List(context.Context, Filter) (Listing, error)
	Get(context.Context, string) (Product, error)
	Find(context.Context, []string) (map[string]Product, error)
}

// ValidSort checks whether value is an allowlisted catalog sort order.
func ValidSort(value string) bool {
	return domain.ValidSort(value)
}

// ValidSKU checks whether sku matches the canonical catalog SKU pattern.
func ValidSKU(sku string) bool {
	return domain.ValidSKU(sku)
}
