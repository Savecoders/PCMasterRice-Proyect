package storefronthttp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	cart "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/cart/application"
	catalog "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/catalog/application"
	orders "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/orders/application"
)

type fakeCatalog struct {
	err   error
	calls int
}

func (c *fakeCatalog) List(context.Context, catalog.Filter) (catalog.Listing, error) {
	c.calls++
	return catalog.Listing{Page: 1}, c.err
}
func (c *fakeCatalog) Get(context.Context, string) (catalog.Product, error) {
	c.calls++
	return catalog.Product{SKU: "SKU", Name: "Product", PriceCents: 125, AvailableQty: 2}, c.err
}
func (c *fakeCatalog) Find(context.Context, []string) (map[string]catalog.Product, error) {
	c.calls++
	return map[string]catalog.Product{"SKU": {SKU: "SKU", Name: "Product", PriceCents: 125}}, c.err
}

type fakeCart struct {
	calls    int
	quantity int
	state    cart.State
	err      error
}

func (c *fakeCart) Get(context.Context, string) (cart.State, error) { c.calls++; return c.state, c.err }
func (c *fakeCart) Set(_ context.Context, _, _ string, q int) (cart.State, error) {
	c.calls++
	c.quantity = q
	return c.state, c.err
}
func (c *fakeCart) Clear(context.Context, string, string) error { panic("HTTP must not clear cart") }

type fakeCheckout struct {
	calls   int
	owner   string
	err     error
	created bool
}

func (c *fakeCheckout) Create(_ context.Context, owner, _ string, _ int64) (orders.Order, bool, error) {
	c.calls++
	c.owner = owner
	return orders.Order{ID: "id", Status: "PAYMENT_PROCESSING", Items: []orders.Line{}, Currency: "USD"}, c.created, c.err
}
func (c *fakeCheckout) Get(_ context.Context, owner, _ string) (orders.Order, error) {
	c.calls++
	c.owner = owner
	return orders.Order{}, c.err
}
func (c *fakeCheckout) List(_ context.Context, owner string) ([]orders.Order, error) {
	c.calls++
	c.owner = owner
	return nil, c.err
}
func request(h http.Handler, method, path, body, auth string) *httptest.ResponseRecorder {
	r := httptest.NewRequestWithContext(context.Background(), method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	if auth != "" {
		r.Header.Set("Authorization", auth)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func verifier(ctx context.Context, token string) (string, error) {
	if _, ok := ctx.Deadline(); !ok {
		panic("unbounded context")
	}
	if token != "token" {
		return "", errors.New("SECRET")
	}
	return "shopper", nil
}
func TestRejectsHaveNoEffects(t *testing.T) {
	for _, tc := range []struct {
		name, method, path, body, auth, code string
		status                               int
	}{
		{"no auth", "GET", "/v1/cart", "", "", "unauthorized", 401},
		{"invalid auth", "GET", "/v1/orders", "", "Bearer wrong", "unauthorized", 401},
		{"bad sku", "PUT", "/v1/cart/lower", `{"quantity":1}`, "Bearer token", "invalid_request", 400},
		{"too many", "PUT", "/v1/cart/SKU", `{"quantity":11}`, "Bearer token", "invalid_request", 400},
		{"negative", "PUT", "/v1/cart/SKU", `{"quantity":-1}`, "Bearer token", "invalid_request", 400},
		{"fraction", "PUT", "/v1/cart/SKU", `{"quantity":1.5}`, "Bearer token", "invalid_request", 400},
		{"missing", "PUT", "/v1/cart/SKU", `{}`, "Bearer token", "invalid_request", 400},
		{"null", "PUT", "/v1/cart/SKU", `{"quantity":null}`, "Bearer token", "invalid_request", 400},
		{"unknown field", "PUT", "/v1/cart/SKU", `{"quantity":1,"owner":"other"}`, "Bearer token", "invalid_request", 400},
		{"duplicate", "PUT", "/v1/cart/SKU", `{"quantity":1,"quantity":0}`, "Bearer token", "invalid_request", 400},
		{"case", "PUT", "/v1/cart/SKU", `{"Quantity":1}`, "Bearer token", "invalid_request", 400},
		{"trailing", "PUT", "/v1/cart/SKU", `{"quantity":1} {}`, "Bearer token", "invalid_request", 400},
		{"oversize", "PUT", "/v1/cart/SKU", `{"quantity":1}` + strings.Repeat(" ", 4096), "Bearer token", "invalid_request", 400},
		{"revision", "POST", "/v1/orders", `{"revision":"bad","expectedTotalCents":0}`, "Bearer token", "invalid_request", 400},
		{"negative quote", "POST", "/v1/orders", `{"revision":"ABCDEFGHIJKLMNOPQRSTUVWXYZ","expectedTotalCents":-1}`, "Bearer token", "invalid_request", 400},
		{"page", "GET", "/v1/catalog?page=10001", "", "", "invalid_request", 400},
		{"duplicate query", "GET", "/v1/catalog?page=1&page=2", "", "", "invalid_request", 400},
		{"tokens", "GET", "/v1/catalog?q=a+b+c+d+e+f+g+h+i", "", "", "invalid_request", 400},
		{"unknown query", "GET", "/v1/catalog?owner=other", "", "", "invalid_request", 400},
		{"bad sort", "GET", "/v1/catalog?sort=popular", "", "", "invalid_request", 400},
		{"negative minPrice", "GET", "/v1/catalog?minPrice=-1", "", "", "invalid_request", 400},
		{"inverted price range", "GET", "/v1/catalog?minPrice=50000&maxPrice=10000", "", "", "invalid_request", 400},
		{"compare missing query", "GET", "/v1/catalog/compare", "", "", "invalid_request", 400},
		{"compare too many skus", "GET", "/v1/catalog/compare?skus=A,B,C,D,E", "", "", "invalid_request", 400},
		{"compare duplicate sku", "GET", "/v1/catalog/compare?skus=SKU,SKU", "", "", "invalid_request", 400},
		{"compare invalid sku", "GET", "/v1/catalog/compare?skus=SKU,bad", "", "", "invalid_request", 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cat := &fakeCatalog{}
			ca := &fakeCart{}
			co := &fakeCheckout{}
			w := request(New(cat, ca, co, verifier), tc.method, tc.path, tc.body, tc.auth)
			if w.Code != tc.status || w.Body.String() != `{"error":"`+tc.code+`"}`+"\n" || cat.calls+ca.calls+co.calls != 0 {
				t.Fatalf("status=%d body=%s calls=%d", w.Code, w.Body.String(), cat.calls+ca.calls+co.calls)
			}
			if strings.Contains(tc.path, "/cart") || strings.Contains(tc.path, "/orders") {
				if w.Header().Get("Cache-Control") != "no-store" {
					t.Fatal("private response cached")
				}
			}
		})
	}
}
func TestRoutesAndRepricing(t *testing.T) {
	for _, tc := range []struct {
		method, path, body string
		status             int
		contains           string
	}{
		{"GET", "/v1/catalog", "", 200, `"brands":[]`},
		{"GET", "/v1/catalog?brand=HyperX&sort=price_asc&minPrice=5000&maxPrice=30000", "", 200, `"items":[]`},
		{"GET", "/v1/catalog/compare?skus=SKU", "", 200, `"specs":{}`},
		{"GET", "/v1/catalog/SKU", "", 200, `"alternatives":[]`},
		{"GET", "/v1/cart", "", 200, `"totalCents":250`},
		{"PUT", "/v1/cart/SKU", `{"quantity":2}`, 200, `"totalCents":250`},
		{"POST", "/v1/orders", `{"revision":"ABCDEFGHIJKLMNOPQRSTUVWXYZ","expectedTotalCents":250}`, 201, `"status":"PAYMENT_PROCESSING"`},
		{"GET", "/v1/orders", "", 200, `[]`},
	} {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			cat := &fakeCatalog{}
			ca := &fakeCart{state: cart.State{Revision: "ABCDEFGHIJKLMNOPQRSTUVWXYZ", Items: map[string]int{"SKU": 2}}}
			co := &fakeCheckout{created: true}
			w := request(New(cat, ca, co, verifier), tc.method, tc.path, tc.body, "Bearer token")
			if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.contains) {
				t.Fatalf("%d %s", w.Code, w.Body.String())
			}
			if co.calls > 0 && co.owner != "shopper" {
				t.Fatal(co.owner)
			}
		})
	}
}
func TestErrorsSanitized(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"other owner", orders.ErrNotFound, 404, "not_found"},
		{"quote", orders.ErrStaleCart, 409, "stale_cart"},
		{"database", errors.New("SQL SECRET credentials"), 503, "unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			co := &fakeCheckout{err: tc.err}
			w := request(New(&fakeCatalog{}, &fakeCart{}, co, verifier), "GET", "/v1/orders/11111111-1111-4111-8111-111111111111", "", "Bearer token")
			if w.Code != tc.status || w.Body.String() != `{"error":"`+tc.code+`"}`+"\n" || co.owner != "shopper" {
				t.Fatalf("%d %s %s", w.Code, w.Body.String(), co.owner)
			}
		})
	}
}
func TestAvailabilityRemovalAndReplay(t *testing.T) {
	for _, qty := range []int{0, 3} {
		t.Run(strconv.Itoa(qty), func(t *testing.T) {
			ca := &fakeCart{}
			cat := &fakeCatalog{}
			w := request(New(cat, ca, &fakeCheckout{}, verifier), "PUT", "/v1/cart/SKU", `{"quantity":`+strconv.Itoa(qty)+`}`, "Bearer token")
			if qty == 0 {
				if w.Code != 200 || cat.calls != 0 || ca.calls != 1 || !strings.Contains(w.Body.String(), `"items":[]`) {
					t.Fatalf("%d %s", w.Code, w.Body.String())
				}
			} else if w.Code != 409 || ca.calls != 0 {
				t.Fatalf("%d %s", w.Code, w.Body.String())
			}
		})
	}
	co := &fakeCheckout{}
	w := request(New(&fakeCatalog{}, &fakeCart{}, co, verifier), "POST", "/v1/orders", `{"revision":"ABCDEFGHIJKLMNOPQRSTUVWXYZ","expectedTotalCents":0}`, "Bearer token")
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}

func TestUnexpectedErrorsLogStructuredContextWithoutPII(t *testing.T) {
	t.Parallel()
	const rawID = "11111111-1111-4111-8111-111111111111"
	for _, tc := range []struct {
		name    string
		err     error
		status  int
		wantLog bool
	}{
		{"unavailable logs low-cardinality route and error", errors.New("postgres dial refused"), 503, true},
		{"not found stays silent", orders.ErrNotFound, 404, false},
		{"stale cart stays silent", orders.ErrStaleCart, 409, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var buf bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&buf, nil))
			co := &fakeCheckout{err: tc.err}
			h := New(&fakeCatalog{}, &fakeCart{}, co, verifier, WithLogger(logger))
			w := request(h, "GET", "/v1/orders/"+rawID, "", "Bearer token")
			if w.Code != tc.status {
				t.Fatalf("status=%d want=%d", w.Code, tc.status)
			}
			logged := buf.String()
			if !tc.wantLog {
				if logged != "" {
					t.Fatalf("expected no error log for %d, got %q", tc.status, logged)
				}
				return
			}
			var entry map[string]any
			if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
				t.Fatalf("invalid json log %q: %v", logged, err)
			}
			if entry["msg"] != "storefront request failed" || entry["method"] != "GET" || entry["route"] != "/v1/orders/{id}" || entry["error"] != "postgres dial refused" {
				t.Fatalf("unexpected log entry: %+v", entry)
			}
			if strings.Contains(logged, "shopper") || strings.Contains(logged, "token") || strings.Contains(logged, rawID) {
				t.Fatalf("log leaked PII or high-cardinality identifier: %s", logged)
			}
		})
	}
}
