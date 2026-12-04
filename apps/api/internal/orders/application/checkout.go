package application

import (
	"context"
	"errors"
	"regexp"

	cart "github.com/Savecoders/PCMasterRice-Proyect/apps/ecommerce-api/internal/cart/application"
)

var (
	ErrStaleCart      = errors.New("stale cart")
	ErrNotFound       = errors.New("order not found")
	ErrInvalidRequest = errors.New("invalid checkout request")
	revisionPattern   = regexp.MustCompile(`^[A-Z2-7]{26}$`)
	skuPattern        = regexp.MustCompile(`^[A-Z0-9-]{1,40}$`)
)

type Line struct {
	SKU            string `json:"sku"`
	Name           string `json:"name"`
	Quantity       int    `json:"quantity"`
	UnitPriceCents int64  `json:"unitPriceCents"`
}
type Order struct {
	ID         string `json:"id"`
	Status     string `json:"status"`
	Items      []Line `json:"items"`
	TotalCents int64  `json:"totalCents"`
	Currency   string `json:"currency"`
}

// CheckoutCart is the consumer-owned versioned cart boundary. Clearing must
// compare the revision, never remove a newer basket.
type CheckoutCart interface {
	Get(context.Context, string) (cart.State, error)
	Clear(context.Context, string, string) error
}

// CheckoutStore reprices and checks availability in its database snapshot.
// Insert deduplicates owner/revision and never emits payment events.
type CheckoutStore interface {
	ByRevision(context.Context, string, string) (Order, error)
	Insert(context.Context, string, string, map[string]int, int64) (Order, bool, error)
	Get(context.Context, string, string) (Order, error)
	List(context.Context, string) ([]Order, error)
}
type Checkout struct {
	orders CheckoutStore
	cart   CheckoutCart
}

func NewCheckout(orders CheckoutStore, cart CheckoutCart) *Checkout {
	return &Checkout{orders: orders, cart: cart}
}
func ValidRevision(s string) bool { return revisionPattern.MatchString(s) }
func ValidSKU(s string) bool      { return skuPattern.MatchString(s) }
func (s *Checkout) replay(ctx context.Context, owner, revision string) (Order, bool, error) {
	o, err := s.orders.ByRevision(ctx, owner, revision)
	if err != nil {
		return Order{}, false, err
	}
	_ = s.cart.Clear(ctx, owner, revision)
	return o, false, nil
}
func (s *Checkout) Create(ctx context.Context, owner, revision string, expectedTotal int64) (Order, bool, error) {
	if owner == "" || !ValidRevision(revision) || expectedTotal < 0 {
		return Order{}, false, ErrInvalidRequest
	}
	o, created, err := s.replay(ctx, owner, revision)
	if err == nil {
		return o, created, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return Order{}, false, err
	}
	state, err := s.cart.Get(ctx, owner)
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil {
		if err != nil {
			return Order{}, false, err
		}
		return Order{}, false, ctx.Err()
	}
	// A concurrent checkout may already have cleared or advanced this cart.
	if err != nil || state.Revision != revision || len(state.Items) == 0 {
		o, created, lookupErr := s.replay(ctx, owner, revision)
		if lookupErr == nil {
			return o, created, nil
		}
		if !errors.Is(lookupErr, ErrNotFound) {
			return Order{}, false, lookupErr
		}
		if err != nil {
			return Order{}, false, err
		}
		return Order{}, false, ErrStaleCart
	}
	if len(state.Items) > cart.MaxItems {
		return Order{}, false, ErrStaleCart
	}
	for sku, qty := range state.Items {
		if !ValidSKU(sku) || qty < 1 || qty > cart.MaxQuantity {
			return Order{}, false, ErrStaleCart
		}
	}
	o, created, err = s.orders.Insert(ctx, owner, revision, state.Items, expectedTotal)
	if err != nil {
		return Order{}, false, err
	}
	_ = s.cart.Clear(ctx, owner, revision)
	return o, created, nil
}
func (s *Checkout) Get(ctx context.Context, owner, id string) (Order, error) {
	if owner == "" {
		return Order{}, ErrInvalidRequest
	}
	return s.orders.Get(ctx, owner, id)
}
func (s *Checkout) List(ctx context.Context, owner string) ([]Order, error) {
	if owner == "" {
		return nil, ErrInvalidRequest
	}
	orders, err := s.orders.List(ctx, owner)
	if orders == nil && err == nil {
		orders = []Order{}
	}
	return orders, err
}
