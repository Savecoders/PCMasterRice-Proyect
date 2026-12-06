package application

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"time"

	cart "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/cart/application"
)

const cartClearTimeout = 2 * time.Second

var (
	ErrStaleCart      = errors.New("orders: stale cart")
	ErrNotFound       = errors.New("orders: order not found")
	ErrInvalidRequest = errors.New("orders: invalid checkout request")
	revisionPattern   = regexp.MustCompile(`^[A-Z2-7]{26}$`)
	skuPattern        = regexp.MustCompile(`^[A-Z0-9-]{1,40}$`)
	orderIDPattern    = regexp.MustCompile(`^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$`)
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

// CheckoutOption configures optional Checkout dependencies.
type CheckoutOption func(*Checkout)

// WithCheckoutLogger sets the structured logger for non-fatal checkout warnings.
func WithCheckoutLogger(logger *slog.Logger) CheckoutOption {
	return func(c *Checkout) {
		if logger != nil {
			c.logger = logger
		}
	}
}

type Checkout struct {
	orders CheckoutStore
	cart   CheckoutCart
	logger *slog.Logger
}

func NewCheckout(orders CheckoutStore, cart CheckoutCart, opts ...CheckoutOption) *Checkout {
	if orders == nil || cart == nil {
		panic("orders: nil checkout dependency")
	}
	c := &Checkout{
		orders: orders,
		cart:   cart,
		logger: slog.New(slog.DiscardHandler),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c
}

func ValidRevision(s string) bool { return revisionPattern.MatchString(s) }
func ValidSKU(s string) bool      { return skuPattern.MatchString(s) }
func ValidOrderID(s string) bool  { return orderIDPattern.MatchString(s) }

// ValidateCartItems enforces cart size, SKU format, and per-line quantity bounds.
func ValidateCartItems(items map[string]int) error {
	if len(items) == 0 || len(items) > cart.MaxItems {
		return ErrStaleCart
	}
	for sku, qty := range items {
		if !ValidSKU(sku) || qty < 1 || qty > cart.MaxQuantity {
			return ErrStaleCart
		}
	}
	return nil
}

func (s *Checkout) tryReplay(ctx context.Context, owner, revision string) (Order, bool, error) {
	o, err := s.orders.ByRevision(ctx, owner, revision)
	if errors.Is(err, ErrNotFound) {
		return Order{}, false, nil
	}
	if err != nil {
		return Order{}, false, fmt.Errorf("checkout replay lookup: %w", err)
	}
	s.clearCartBestEffort(ctx, owner, revision)
	return o, true, nil
}

func (s *Checkout) clearCartBestEffort(ctx context.Context, owner, revision string) {
	clearCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cartClearTimeout)
	defer cancel()

	err := s.cart.Clear(clearCtx, owner, revision)
	if err != nil && !errors.Is(err, cart.ErrConflict) {
		s.logger.WarnContext(clearCtx, "checkout cart clear failed",
			slog.String("revision", revision),
			slog.Any("error", err),
		)
	}
}

func (s *Checkout) Create(ctx context.Context, owner, revision string, expectedTotal int64) (Order, bool, error) {
	invalidInput := owner == "" || !ValidRevision(revision) || expectedTotal < 0
	if invalidInput {
		return Order{}, false, ErrInvalidRequest
	}

	o, replayed, err := s.tryReplay(ctx, owner, revision)
	if err != nil {
		return Order{}, false, err
	}
	if replayed {
		return o, false, nil
	}

	state, err := s.cart.Get(ctx, owner)
	if err != nil {
		if ctxErr := contextErr(ctx, err); ctxErr != nil {
			return Order{}, false, fmt.Errorf("checkout get cart: %w", ctxErr)
		}
		return Order{}, false, fmt.Errorf("checkout get cart: %w", err)
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return Order{}, false, fmt.Errorf("checkout context: %w", ctxErr)
	}

	// A concurrent checkout may already have cleared or advanced this cart.
	cartAdvanced := state.Revision != revision || len(state.Items) == 0
	if cartAdvanced {
		o, replayed, err := s.tryReplay(ctx, owner, revision)
		if err != nil {
			return Order{}, false, err
		}
		if replayed {
			return o, false, nil
		}
		return Order{}, false, ErrStaleCart
	}

	if err := ValidateCartItems(state.Items); err != nil {
		return Order{}, false, err
	}

	o, created, err := s.orders.Insert(ctx, owner, revision, state.Items, expectedTotal)
	if err != nil {
		return Order{}, false, fmt.Errorf("checkout insert order: %w", err)
	}

	s.clearCartBestEffort(ctx, owner, revision)
	return o, created, nil
}

func contextErr(ctx context.Context, err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return ctx.Err()
}

func (s *Checkout) Get(ctx context.Context, owner, id string) (Order, error) {
	if owner == "" {
		return Order{}, ErrInvalidRequest
	}
	o, err := s.orders.Get(ctx, owner, id)
	if err != nil {
		return Order{}, fmt.Errorf("checkout get order: %w", err)
	}
	return o, nil
}

func (s *Checkout) List(ctx context.Context, owner string) ([]Order, error) {
	if owner == "" {
		return nil, ErrInvalidRequest
	}
	orders, err := s.orders.List(ctx, owner)
	if err != nil {
		return nil, fmt.Errorf("checkout list orders: %w", err)
	}
	if orders == nil {
		orders = []Order{}
	}
	return orders, nil
}
