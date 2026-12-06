package application

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	cart "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/cart/application"
)

const revision = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"

type checkoutCart struct {
	state         cart.State
	err           error
	clearErr      error
	reads, clears int
	cleared       string
	clearCtxErr   error
	clearDeadline bool
}

func (c *checkoutCart) Get(context.Context, string) (cart.State, error) {
	c.reads++
	return c.state, c.err
}
func (c *checkoutCart) Clear(ctx context.Context, _ string, r string) error {
	c.clears++
	c.cleared = r
	c.clearCtxErr = ctx.Err()
	_, c.clearDeadline = ctx.Deadline()
	if c.clearErr != nil {
		return c.clearErr
	}
	return c.err
}

type checkoutOrders struct {
	existing       Order
	appear         bool
	reads, inserts int
	byRevErr       error
	insertErr      error
	onInsert       func()
	owner          string
}

func (s *checkoutOrders) ByRevision(_ context.Context, owner, _ string) (Order, error) {
	s.reads++
	s.owner = owner
	if s.byRevErr != nil {
		return Order{}, s.byRevErr
	}
	if s.existing.ID != "" && (!s.appear || s.reads > 1) {
		return s.existing, nil
	}
	return Order{}, ErrNotFound
}
func (s *checkoutOrders) Insert(_ context.Context, owner, _ string, _ map[string]int, _ int64) (Order, bool, error) {
	s.inserts++
	s.owner = owner
	if s.onInsert != nil {
		s.onInsert()
	}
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
	t.Parallel()
	s := &checkoutOrders{}
	service := NewCheckout(s, &checkoutCart{})
	if _, err := service.Get(t.Context(), "other", "id"); !errors.Is(err, ErrNotFound) || s.owner != "other" {
		t.Fatal(err, s.owner)
	}
	orders, err := service.List(t.Context(), "other")
	if err != nil || orders == nil || s.owner != "other" {
		t.Fatal(orders, err, s.owner)
	}
}

func TestCheckoutCartErrorSkipsRedundantReplay(t *testing.T) {
	t.Parallel()
	redisErr := errors.New("redis connection refused")
	s := &checkoutOrders{}
	c := &checkoutCart{err: redisErr}
	_, created, err := NewCheckout(s, c).Create(t.Context(), "user", revision, 100)
	if !errors.Is(err, redisErr) || created || s.reads != 1 || s.inserts != 0 || c.clears != 0 {
		t.Fatalf("err=%v created=%v orders=%+v cart=%+v", err, created, s, c)
	}
}

func TestCheckoutByRevisionErrorStopsImmediately(t *testing.T) {
	t.Parallel()
	dbErr := errors.New("db unavailable")
	s := &checkoutOrders{byRevErr: dbErr}
	c := &checkoutCart{}
	_, created, err := NewCheckout(s, c).Create(t.Context(), "user", revision, 100)
	if !errors.Is(err, dbErr) || created || s.reads != 1 || c.reads != 0 || s.inserts != 0 {
		t.Fatalf("err=%v created=%v orders=%+v cart=%+v", err, created, s, c)
	}
}

func TestCheckoutRejectsOversizeAndInvalidCartItems(t *testing.T) {
	t.Parallel()
	tooMany := make(map[string]int, cart.MaxItems+1)
	for i := range cart.MaxItems + 1 {
		tooMany[fmt.Sprintf("SKU-%02d", i)] = 1
	}
	for _, tc := range []struct {
		name  string
		items map[string]int
	}{
		{"too many items", tooMany},
		{"invalid sku", map[string]int{"bad_sku": 1}},
		{"zero quantity", map[string]int{"SKU": 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := &checkoutOrders{}
			c := &checkoutCart{state: cart.State{Revision: revision, Items: tc.items}}
			_, created, err := NewCheckout(s, c).Create(t.Context(), "user", revision, 100)
			if !errors.Is(err, ErrStaleCart) || created || s.inserts != 0 || c.clears != 0 {
				t.Fatalf("err=%v created=%v store=%+v cart=%+v", err, created, s, c)
			}
		})
	}
}

func TestCheckoutClearUsesUncanceledBoundedContextAndLogsUnexpectedError(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		clearErr error
		wantLog  bool
	}{
		{"unexpected redis error logs warning", errors.New("redis timeout"), true},
		{"expected revision conflict stays silent", cart.ErrConflict, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(t.Context())
			var logs bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logs, nil))
			s := &checkoutOrders{onInsert: cancel}
			c := &checkoutCart{
				state:    cart.State{Revision: revision, Items: map[string]int{"SKU": 1}},
				clearErr: tc.clearErr,
			}
			o, created, err := NewCheckout(s, c, WithCheckoutLogger(logger)).Create(ctx, "user", revision, 100)
			if err != nil || !created || o.ID != "new" {
				t.Fatalf("order=%+v created=%v err=%v", o, created, err)
			}
			if c.clears != 1 || c.clearCtxErr != nil || !c.clearDeadline {
				t.Fatalf("clear should use uncanceled bounded ctx: clears=%d ctxErr=%v deadline=%v", c.clears, c.clearCtxErr, c.clearDeadline)
			}
			hasLog := strings.Contains(logs.String(), "checkout cart clear failed")
			if hasLog != tc.wantLog {
				t.Fatalf("hasLog=%v want=%v logs=%q", hasLog, tc.wantLog, logs.String())
			}
		})
	}
}

func TestValidOrderID(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		id   string
		want bool
	}{
		{"valid lowercase uuid", "10000000-0000-4000-8000-000000000001", true},
		{"valid uppercase uuid", "10000000-0000-4000-8000-ABCDEFABCDEF", true},
		{"empty", "", false},
		{"not uuid", "not-a-uuid", false},
		{"extra suffix", "10000000-0000-4000-8000-000000000001x", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := ValidOrderID(tc.id); got != tc.want {
				t.Fatalf("ValidOrderID(%q) = %v, want %v", tc.id, got, tc.want)
			}
		})
	}
}
