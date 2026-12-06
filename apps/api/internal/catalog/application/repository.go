// Package application defines the read-only catalog boundary.
package application

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("product not found")

type Product struct {
	SKU          string   `json:"sku"`
	Name         string   `json:"name"`
	Category     string   `json:"category"`
	Description  string   `json:"description"`
	PriceCents   int64    `json:"priceCents"`
	AvailableQty int      `json:"availableQty"`
	RestockETA   *string  `json:"restockEta"`
	Alternatives []string `json:"alternatives"`
}

type Filter struct {
	Query, Category string
	AvailableOnly   bool
	Page            int
}

type Listing struct {
	Items      []Product `json:"items"`
	Categories []string  `json:"categories"`
	Page       int       `json:"page"`
	HasMore    bool      `json:"hasMore"`
}

type Repository interface {
	List(context.Context, Filter) (Listing, error)
	Get(context.Context, string) (Product, error)
	Find(context.Context, []string) (map[string]Product, error)
}
