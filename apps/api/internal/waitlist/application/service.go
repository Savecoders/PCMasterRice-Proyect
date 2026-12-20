// Package application orchestrates authenticated FIFO restock waitlist operations.
package application

import (
	"context"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/waitlist/domain"
)

// Subscription is the transport-ready projection of an active FIFO waitlist entry.
type Subscription struct {
	SKU          string  `json:"sku"`
	ProductName  string  `json:"productName"`
	Brand        string  `json:"brand"`
	Category     string  `json:"category"`
	PriceCents   int64   `json:"priceCents"`
	AvailableQty int     `json:"availableQty"`
	RestockETA   *string `json:"restockEta"`
	Status       string  `json:"status"`
	Position     int     `json:"position"`
	QueueLength  int     `json:"queueLength"`
	CreatedAt    string  `json:"createdAt"`
}

// Repository persists and queries FIFO restock waitlist entries.
type Repository interface {
	Subscribe(ctx context.Context, owner, sku string) (Subscription, bool, error)
	Cancel(ctx context.Context, owner, sku string) error
	GetBySKU(ctx context.Context, owner, sku string) (Subscription, error)
	ListByOwner(ctx context.Context, owner string) ([]Subscription, error)
}

// Service validates input invariants and delegates waitlist mutations/reads to Repository.
type Service struct {
	repo Repository
}

// NewService constructs a waitlist application service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// Subscribe idempotently enqueues owner into the FIFO waitlist for an out-of-stock SKU.
func (s *Service) Subscribe(ctx context.Context, owner, sku string) (Subscription, bool, error) {
	if err := domain.ValidateSubscriptionRequest(owner, sku); err != nil {
		return Subscription{}, false, err
	}
	return s.repo.Subscribe(ctx, owner, sku)
}

// Cancel removes owner's active FIFO subscription for sku.
func (s *Service) Cancel(ctx context.Context, owner, sku string) error {
	if err := domain.ValidateSubscriptionRequest(owner, sku); err != nil {
		return err
	}
	return s.repo.Cancel(ctx, owner, sku)
}

// Get returns owner's active FIFO subscription for sku, or domain.ErrNotFound.
func (s *Service) Get(ctx context.Context, owner, sku string) (Subscription, error) {
	if err := domain.ValidateSubscriptionRequest(owner, sku); err != nil {
		return Subscription{}, err
	}
	return s.repo.GetBySKU(ctx, owner, sku)
}

// List returns all active FIFO subscriptions owned by owner.
func (s *Service) List(ctx context.Context, owner string) ([]Subscription, error) {
	if !domain.ValidOwner(owner) {
		return nil, domain.ErrInvalidRequest
	}
	items, err := s.repo.ListByOwner(ctx, owner)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []Subscription{}
	}
	return items, nil
}
