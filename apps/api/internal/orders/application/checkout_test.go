package application

import (
	"context"
	"errors"
	"testing"

	cart "github.com/Savecoders/PCMasterRice-Proyect/apps/ecommerce-api/internal/cart/application"
)

const revision = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"

type checkoutCart struct {
	state         cart.State
	err           error
	reads, clears int
	cleared       string
}

func (c *checkoutCart) Get(context.Context, string) (cart.State, error) {
	c.reads++
	return c.state, c.err
}
func (c *checkoutCart) Clear(_ context.Context, _ string, r string) error {
	c.clears++
	c.cleared = r
	return c.err
}

type checkoutOrders struct {
	existing       Order
	appear         bool
	reads, inserts int
	insertErr      error
	owner          string
}

func (s *checkoutOrders) ByRevision(_ context.Context, owner, _ string) (Order, error) {
	s.reads++
	s.owner = owner
	if s.existing.ID != "" && (!s.appear || s.reads > 1) {
		return s.existing, nil
	}
	return Order{}, ErrNotFound
}
func (s *checkoutOrders) Insert(_ context.Context, owner, _ string, _ map[string]int, _ int64) (Order, bool, error) {
	s.inserts++
	s.owner = owner
	return Order{ID: "new", Status: "PAYMENT_PROCESSING", Items: []Line{{SKU: "SKU", Quantity: 1, UnitPriceCents: 100}}, TotalCents: 100, Currency: "USD"}, true, s.insertErr
}
func (s *checkoutOrders) Get(_ context.Context, owner, _ string) (Order, error) {
	s.owner = owner
	return Order{}, ErrNotFound
}
func (s *checkoutOrders) List(_ context.Context, owner string) ([]Order, error) {
	s.owner = owner
	return nil, nil
}

func TestCheckoutRejectsWithoutEffects(t *testing.T) {
	for _, tc := range []struct {
		name, owner, rev string
		total            int64
		state            cart.State
		want             error
		reads            int
	}{
		{"missing owner", "", revision, 100, cart.State{}, ErrInvalidRequest, 0},
		{"bad revision", "user", "abc", 100, cart.State{}, ErrInvalidRequest, 0},
		{"negative quote", "user", revision, -1, cart.State{}, ErrInvalidRequest, 0},
		{"empty cart", "user", revision, 100, cart.State{Revision: revision}, ErrStaleCart, 1},
		{"advanced cart", "user", revision, 100, cart.State{Revision: "22222222222222222222222222", Items: map[string]int{"SKU": 1}}, ErrStaleCart, 1},
		{"invalid quantity", "user", revision, 100, cart.State{Revision: revision, Items: map[string]int{"SKU": 11}}, ErrStaleCart, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &checkoutOrders{}
			c := &checkoutCart{state: tc.state}
			_, created, err := NewCheckout(s, c).Create(context.Background(), tc.owner, tc.rev, tc.total)
			if !errors.Is(err, tc.want) || created || s.inserts != 0 || c.clears != 0 || c.reads != tc.reads {
				t.Fatalf("err=%v created=%v store=%+v cart=%+v", err, created, s, c)
			}
		})
	}
}
func TestCheckoutReplayAndConcurrentReplay(t *testing.T) {
	for _, race := range []bool{false, true} {
		t.Run(map[bool]string{false: "existing before cart", true: "appears after advanced cart"}[race], func(t *testing.T) {
			s := &checkoutOrders{existing: Order{ID: "existing"}, appear: race}
			c := &checkoutCart{state: cart.State{Revision: "new"}}
			o, created, err := NewCheckout(s, c).Create(context.Background(), "user", revision, 100)
			if err != nil || created || o.ID != "existing" || s.inserts != 0 || c.clears != 1 || c.cleared != revision || (!race && c.reads != 0) {
				t.Fatalf("order=%+v created=%v err=%v store=%+v cart=%+v", o, created, err, s, c)
			}
		})
	}
}
func TestCheckoutCreateAndStoreReject(t *testing.T) {
	for _, reject := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "snapshot rejects quote"}[reject], func(t *testing.T) {
			s := &checkoutOrders{}
			if reject {
				s.insertErr = ErrStaleCart
			}
			c := &checkoutCart{state: cart.State{Revision: revision, Items: map[string]int{"SKU": 1}}}
			o, created, err := NewCheckout(s, c).Create(context.Background(), "user", revision, 100)
			if reject {
				if !errors.Is(err, ErrStaleCart) || created || c.clears != 0 {
					t.Fatalf("err=%v created=%v clears=%d", err, created, c.clears)
				}
			} else if err != nil || !created || o.TotalCents != 100 || c.clears != 1 || c.cleared != revision {
				t.Fatalf("order=%+v created=%v err=%v", o, created, err)
			}
			if s.inserts != 1 || s.owner != "user" {
				t.Fatalf("store=%+v", s)
			}
		})
	}
}
func TestCheckoutDoesNotRetryTimeout(t *testing.T) {
	for _, timeout := range []error{context.Canceled, context.DeadlineExceeded} {
		t.Run(timeout.Error(), func(t *testing.T) {
			s := &checkoutOrders{}
			c := &checkoutCart{err: timeout}
			_, created, err := NewCheckout(s, c).Create(context.Background(), "user", revision, 100)
			if !errors.Is(err, timeout) || created || s.reads != 1 || s.inserts != 0 || c.clears != 0 {
				t.Fatalf("err=%v created=%v orders=%+v cart=%+v", err, created, s, c)
			}
		})
	}
}

func TestCheckoutReadsKeepOwnerAndEmptyArrays(t *testing.T) {
	s := &checkoutOrders{}
	service := NewCheckout(s, &checkoutCart{})
	if _, err := service.Get(context.Background(), "other", "id"); !errors.Is(err, ErrNotFound) || s.owner != "other" {
		t.Fatal(err, s.owner)
	}
	orders, err := service.List(context.Background(), "other")
	if err != nil || orders == nil || s.owner != "other" {
		t.Fatal(orders, err, s.owner)
	}
}
