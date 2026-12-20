// Package application orchestrates authenticated saved wishlist use cases.
package application

import (
	"context"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/wishlists/domain"
)

// Item is a resolved catalog product stored inside a user's saved wishlist.
type Item struct {
	SKU          string  `json:"sku"`
	Name         string  `json:"name"`
	Brand        string  `json:"brand"`
	Category     string  `json:"category"`
	PriceCents   int64   `json:"priceCents"`
	AvailableQty int     `json:"availableQty"`
	RestockETA   *string `json:"restockEta"`
	AddedAt      string  `json:"addedAt"`
}

// Wishlist is the server-calculated view of an authenticated shopper's saved list.
type Wishlist struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Items        []Item `json:"items"`
	TotalCents   int64  `json:"totalCents"`
	InStockCount int    `json:"inStockCount"`
	Currency     string `json:"currency"`
	CreatedAt    string `json:"createdAt"`
}

// Repository persists and queries wishlists with strict per-owner isolation.
type Repository interface {
	Create(ctx context.Context, owner, name string) (Wishlist, error)
	Delete(ctx context.Context, owner, id string) error
	ListByOwner(ctx context.Context, owner string) ([]Wishlist, error)
	Get(ctx context.Context, owner, id string) (Wishlist, error)
	AddItem(ctx context.Context, owner, id, sku string) (Wishlist, bool, error)
	RemoveItem(ctx context.Context, owner, id, sku string) error
}

// Service validates wishlist invariants and delegates persistence to Repository.
type Service struct {
	repo Repository
}

// NewService constructs a wishlist application service.
func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) Create(ctx context.Context, owner, rawName string) (Wishlist, error) {
	if !domain.ValidOwner(owner) {
		return Wishlist{}, domain.ErrInvalidRequest
	}
	name, err := domain.NormalizeName(rawName)
	if err != nil {
		return Wishlist{}, err
	}
	return s.repo.Create(ctx, owner, name)
}

func (s *Service) Delete(ctx context.Context, owner, id string) error {
	if !domain.ValidOwner(owner) || !domain.ValidID(id) {
		return domain.ErrInvalidRequest
	}
	return s.repo.Delete(ctx, owner, id)
}

func (s *Service) List(ctx context.Context, owner string) ([]Wishlist, error) {
	if !domain.ValidOwner(owner) {
		return nil, domain.ErrInvalidRequest
	}
	lists, err := s.repo.ListByOwner(ctx, owner)
	if err != nil {
		return nil, err
	}
	if lists == nil {
		lists = []Wishlist{}
	}
	return lists, nil
}

func (s *Service) Get(ctx context.Context, owner, id string) (Wishlist, error) {
	if !domain.ValidOwner(owner) || !domain.ValidID(id) {
		return Wishlist{}, domain.ErrInvalidRequest
	}
	return s.repo.Get(ctx, owner, id)
}

func (s *Service) AddItem(ctx context.Context, owner, id, sku string) (Wishlist, bool, error) {
	if !domain.ValidOwner(owner) || !domain.ValidID(id) || !domain.ValidSKU(sku) {
		return Wishlist{}, false, domain.ErrInvalidRequest
	}
	return s.repo.AddItem(ctx, owner, id, sku)
}

func (s *Service) RemoveItem(ctx context.Context, owner, id, sku string) error {
	if !domain.ValidOwner(owner) || !domain.ValidID(id) || !domain.ValidSKU(sku) {
		return domain.ErrInvalidRequest
	}
	return s.repo.RemoveItem(ctx, owner, id, sku)
}
