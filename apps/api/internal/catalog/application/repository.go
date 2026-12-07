// Package application defines the read-only catalog boundary.
package application

import (
	"context"
	"errors"
)

const (
	SortSKU       = "sku"
	SortPriceAsc  = "price_asc"
	SortPriceDesc = "price_desc"
	SortAvailable = "available"

	MaxCompareSKUs       = 4
	MaxPriceCents  int64 = 100_000_000
)

var ErrNotFound = errors.New("catalog: product not found")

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
	switch value {
	case "", SortSKU, SortPriceAsc, SortPriceDesc, SortAvailable:
		return true
	default:
		return false
	}
}
