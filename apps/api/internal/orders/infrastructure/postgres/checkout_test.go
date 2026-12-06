package postgres

import (
	"context"
	"errors"
	"fmt"
	"testing"

	cart "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/cart/application"
	app "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/orders/application"
	"github.com/jackc/pgx/v5"
)

func TestCheckoutInvalidBasketNeverUsesDatabase(t *testing.T) {
	t.Parallel()
	tooMany := make(map[string]int, cart.MaxItems+1)
	for i := range cart.MaxItems + 1 {
		tooMany[fmt.Sprintf("SKU-%02d", i)] = 1
	}
	for _, tc := range []struct {
		name, owner, revision string
		items                 map[string]int
		total                 int64
	}{
		{"no owner", "", "ABCDEFGHIJKLMNOPQRSTUVWXYZ", map[string]int{"SKU": 1}, 100},
		{"bad revision", "user", "bad", map[string]int{"SKU": 1}, 100},
		{"negative quote", "user", "ABCDEFGHIJKLMNOPQRSTUVWXYZ", map[string]int{"SKU": 1}, -1},
		{"empty basket", "user", "ABCDEFGHIJKLMNOPQRSTUVWXYZ", nil, 0},
		{"too many items", "user", "ABCDEFGHIJKLMNOPQRSTUVWXYZ", tooMany, 100},
		{"lowercase sku", "user", "ABCDEFGHIJKLMNOPQRSTUVWXYZ", map[string]int{"sku": 1}, 100},
		{"zero quantity", "user", "ABCDEFGHIJKLMNOPQRSTUVWXYZ", map[string]int{"SKU": 0}, 100},
		{"quantity limit", "user", "ABCDEFGHIJKLMNOPQRSTUVWXYZ", map[string]int{"SKU": 11}, 100},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			o, created, err := NewCheckoutStore(nil).Insert(t.Context(), tc.owner, tc.revision, tc.items, tc.total)
			if !errors.Is(err, app.ErrStaleCart) || created || o.ID != "" {
				t.Fatalf("order=%+v created=%v err=%v", o, created, err)
			}
		})
	}
}

func TestCheckoutGetInvalidIDNeverUsesDatabase(t *testing.T) {
	t.Parallel()
	for _, id := range []string{"", "not-a-uuid", "10000000-0000-4000-8000-00000000000g"} {
		t.Run("id_"+id, func(t *testing.T) {
			t.Parallel()
			o, err := NewCheckoutStore(nil).Get(context.Background(), "user", id)
			if !errors.Is(err, app.ErrNotFound) || o.ID != "" {
				t.Fatalf("order=%+v err=%v", o, err)
			}
		})
	}
}

type checkoutRow struct {
	err  error
	body string
}

func (r checkoutRow) Scan(dst ...any) error {
	if r.err != nil {
		return r.err
	}
	*dst[0].(*string) = "id"
	*dst[1].(*string) = "PAYMENT_PROCESSING"
	*dst[2].(*[]byte) = []byte(r.body)
	*dst[3].(*int64) = 100
	return nil
}
func TestCheckoutReadDecoding(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		err        error
		wantErr    error
	}{
		{"missing", "", pgx.ErrNoRows, app.ErrNotFound},
		{"null array", "null", nil, nil},
		{"empty array", "[]", nil, nil},
		{"snapshot", `[{"sku":"SKU","name":"Product","quantity":1,"unitPriceCents":100}]`, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o, err := scanCheckout(checkoutRow{err: tc.err, body: tc.body})
			if !errors.Is(err, tc.wantErr) {
				t.Fatal(err)
			}
			if err == nil && (o.Items == nil || o.Currency != "USD" || o.TotalCents != 100) {
				t.Fatalf("%+v", o)
			}
		})
	}
}
