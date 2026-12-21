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
	reviewsapp "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/reviews/application"
	reviewsdomain "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/reviews/domain"
	waitlistapp "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/waitlist/application"
	waitlistdomain "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/waitlist/domain"
	wishlistsapp "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/wishlists/application"
	wishlistsdomain "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/wishlists/domain"
)

type fakeCatalog struct {
	err      error
	calls    int
	products map[string]catalog.Product
}

func (c *fakeCatalog) List(_ context.Context, f catalog.Filter) (catalog.Listing, error) {
	c.calls++
	if len(c.products) == 0 {
		return catalog.Listing{Page: 1}, c.err
	}
	items := make([]catalog.Product, 0, len(c.products))
	for _, p := range c.products {
		if f.AvailableOnly && p.AvailableQty <= 0 {
			continue
		}
		items = append(items, p)
	}
	return catalog.Listing{Items: items, Page: 1}, c.err
}
func (c *fakeCatalog) Get(_ context.Context, sku string) (catalog.Product, error) {
	c.calls++
	if p, ok := c.products[sku]; ok {
		return p, c.err
	}
	return catalog.Product{SKU: "SKU", Name: "Product", PriceCents: 125, AvailableQty: 2}, c.err
}
func (c *fakeCatalog) Find(_ context.Context, skus []string) (map[string]catalog.Product, error) {
	c.calls++
	if len(c.products) > 0 {
		out := make(map[string]catalog.Product, len(skus))
		for _, sku := range skus {
			if p, ok := c.products[sku]; ok {
				out[sku] = p
			}
		}
		return out, c.err
	}
	return map[string]catalog.Product{"SKU": {SKU: "SKU", Name: "Product", PriceCents: 125}}, c.err
}

type fakeCart struct {
	calls    int
	quantity int
	merged   map[string]int
	state    cart.State
	err      error
}

func (c *fakeCart) Get(context.Context, string) (cart.State, error) { c.calls++; return c.state, c.err }
func (c *fakeCart) Set(_ context.Context, _, _ string, q int) (cart.State, error) {
	c.calls++
	c.quantity = q
	return c.state, c.err
}
func (c *fakeCart) Merge(_ context.Context, _ string, items map[string]int) (cart.State, error) {
	c.calls++
	c.merged = items
	if c.state.Items == nil {
		c.state.Items = map[string]int{}
	}
	for sku, qty := range items {
		if c.state.Items[sku] < qty {
			c.state.Items[sku] = qty
		}
	}
	if c.state.Revision == "" {
		c.state.Revision = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	}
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
		{"builder query rejected", "POST", "/v1/builder/evaluate?x=1", `{"slots":{}}`, "", "invalid_request", 400},
		{"builder unknown slot", "POST", "/v1/builder/evaluate", `{"slots":{"toaster":"SKU"}}`, "", "invalid_request", 400},
		{"builder duplicate nested slot", "POST", "/v1/builder/evaluate", `{"slots":{"cpu":"SKU","cpu":"SKU"}}`, "", "invalid_request", 400},
		{"builder bad sku", "POST", "/v1/builder/evaluate", `{"slots":{"cpu":"lower"}}`, "", "invalid_request", 400},
		{"builder null slot value", "POST", "/v1/builder/evaluate", `{"slots":{"cpu":null}}`, "", "invalid_request", 400},
		{"cart batch no auth", "POST", "/v1/cart/batch", `{"slots":{"cpu":"SKU"}}`, "", "unauthorized", 401},
		{"cart batch empty slots", "POST", "/v1/cart/batch", `{"slots":{}}`, "Bearer token", "invalid_request", 400},
		{"cart batch query rejected", "POST", "/v1/cart/batch?x=1", `{"slots":{"cpu":"SKU"}}`, "Bearer token", "invalid_request", 400},
		{"waitlist list no auth", "GET", "/v1/waitlist", "", "", "unauthorized", 401},
		{"waitlist put no auth", "PUT", "/v1/waitlist/GPU-4070", "", "", "unauthorized", 401},
		{"waitlist bad sku", "PUT", "/v1/waitlist/lower", "", "Bearer token", "invalid_request", 400},
		{"waitlist put rejects body", "PUT", "/v1/waitlist/GPU-4070", `{"x":1}`, "Bearer token", "invalid_request", 400},
		{"waitlist delete rejects body", "DELETE", "/v1/waitlist/GPU-4070", `{"x":1}`, "Bearer token", "invalid_request", 400},
		{"waitlist query rejected", "GET", "/v1/waitlist?x=1", "", "Bearer token", "invalid_request", 400},
		{"bundles bad sku filter", "GET", "/v1/bundles?sku=bad", "", "", "invalid_request", 400},
		{"bundles unknown param", "GET", "/v1/bundles?x=1", "", "", "invalid_request", 400},
		{"bundle cart no auth", "POST", "/v1/bundles/BUNDLE-AM5-CORE/cart", "", "", "unauthorized", 401},
		{"wishlists no auth", "GET", "/v1/wishlists", "", "", "unauthorized", 401},
		{"wishlists blank name", "POST", "/v1/wishlists", `{"name":"   "}`, "Bearer token", "invalid_request", 400},
		{"wishlists item bad sku", "PUT", "/v1/wishlists/11111111-1111-4111-8111-111111111111/items/bad", "", "Bearer token", "invalid_request", 400},
		{"shipping unknown zone", "GET", "/v1/shipping/estimate?zone=invalid", "", "", "invalid_request", 400},
		{"shipping bad subtotal", "GET", "/v1/shipping/estimate?subtotalCents=-5", "", "", "invalid_request", 400},
		{"review no auth", "POST", "/v1/catalog/RAM-32G/reviews", `{"rating":5,"title":"ok","body":"ok"}`, "", "unauthorized", 401},
		{"review bad rating", "POST", "/v1/catalog/RAM-32G/reviews", `{"rating":9,"title":"ok","body":"ok"}`, "Bearer token", "invalid_request", 400},
		{"question too short", "POST", "/v1/catalog/RAM-32G/questions", `{"question":"ok"}`, "Bearer token", "invalid_request", 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cat := &fakeCatalog{}
			ca := &fakeCart{}
			co := &fakeCheckout{}
			w := request(New(cat, ca, co, verifier), tc.method, tc.path, tc.body, tc.auth)
			if w.Code != tc.status || w.Body.String() != `{"error":"`+tc.code+`"}`+"\n" || cat.calls+ca.calls+co.calls != 0 {
				t.Fatalf("status=%d body=%s calls=%d", w.Code, w.Body.String(), cat.calls+ca.calls+co.calls)
			}
			if strings.Contains(tc.path, "/cart") || strings.Contains(tc.path, "/orders") || strings.Contains(tc.path, "/waitlist") || strings.Contains(tc.path, "/wishlists") {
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

func TestBuilderEvaluateAndBatchCart(t *testing.T) {
	products := map[string]catalog.Product{
		"CPU-7600": {
			SKU: "CPU-7600", Name: "AMD Ryzen 5 7600", Brand: "AMD", Category: "Procesadores",
			PriceCents: 21900, AvailableQty: 12, Specs: map[string]string{"socket": "AM5", "tdp": "65 W"},
		},
		"MB-B650M": {
			SKU: "MB-B650M", Name: "MSI PRO B650M-A WiFi", Brand: "MSI", Category: "Placas madre",
			PriceCents: 16900, AvailableQty: 8, Specs: map[string]string{"socket": "AM5", "memoria": "DDR5"},
		},
		"MB-B760M": {
			SKU: "MB-B760M", Name: "ASUS Prime B760M-A D4", Brand: "ASUS", Category: "Placas madre",
			PriceCents: 13900, AvailableQty: 6, Specs: map[string]string{"socket": "LGA1700", "memoria": "DDR4"},
		},
		"GPU-4070": {
			SKU: "GPU-4070", Name: "Gigabyte GeForce RTX 4070", Brand: "Gigabyte", Category: "Tarjetas gráficas",
			PriceCents: 54900, AvailableQty: 0, Specs: map[string]string{"consumo": "200 W", "psu_recomendada": "650 W"},
		},
	}

	t.Run("evaluate compatible partial build", func(t *testing.T) {
		cat := &fakeCatalog{products: products}
		w := request(New(cat, &fakeCart{}, &fakeCheckout{}, verifier), "POST", "/v1/builder/evaluate", `{"slots":{"cpu":"CPU-7600","motherboard":"MB-B650M"}}`, "")
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"compatible":true`) || !strings.Contains(w.Body.String(), `"totalCents":38800`) {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
	})

	t.Run("batch cart blocks incompatible build before touching cart", func(t *testing.T) {
		cat := &fakeCatalog{products: products}
		ca := &fakeCart{}
		w := request(New(cat, ca, &fakeCheckout{}, verifier), "POST", "/v1/cart/batch", `{"slots":{"cpu":"CPU-7600","motherboard":"MB-B760M"}}`, "Bearer token")
		if w.Code != 409 || w.Body.String() != `{"error":"incompatible_build"}`+"\n" || ca.calls != 0 || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("status=%d body=%s cartCalls=%d", w.Code, w.Body.String(), ca.calls)
		}
	})

	t.Run("batch cart blocks out-of-stock build before touching cart", func(t *testing.T) {
		cat := &fakeCatalog{products: products}
		ca := &fakeCart{}
		w := request(New(cat, ca, &fakeCheckout{}, verifier), "POST", "/v1/cart/batch", `{"slots":{"cpu":"CPU-7600","gpu":"GPU-4070"}}`, "Bearer token")
		if w.Code != 409 || w.Body.String() != `{"error":"stale_cart"}`+"\n" || ca.calls != 0 {
			t.Fatalf("status=%d body=%s cartCalls=%d", w.Code, w.Body.String(), ca.calls)
		}
	})

	t.Run("batch cart merges valid build and returns priced cart", func(t *testing.T) {
		cat := &fakeCatalog{products: products}
		ca := &fakeCart{}
		w := request(New(cat, ca, &fakeCheckout{}, verifier), "POST", "/v1/cart/batch", `{"slots":{"cpu":"CPU-7600","motherboard":"MB-B650M"}}`, "Bearer token")
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"totalCents":38800`) || ca.calls != 1 || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("status=%d body=%s cartCalls=%d", w.Code, w.Body.String(), ca.calls)
		}
	})
}

type fakeWaitlist struct {
	calls   int
	owner   string
	sub     waitlistapp.Subscription
	created bool
	items   []waitlistapp.Subscription
	err     error
}

func (f *fakeWaitlist) Subscribe(_ context.Context, owner, _ string) (waitlistapp.Subscription, bool, error) {
	f.calls++
	f.owner = owner
	return f.sub, f.created, f.err
}
func (f *fakeWaitlist) Cancel(_ context.Context, owner, _ string) error {
	f.calls++
	f.owner = owner
	return f.err
}
func (f *fakeWaitlist) Get(_ context.Context, owner, _ string) (waitlistapp.Subscription, error) {
	f.calls++
	f.owner = owner
	return f.sub, f.err
}
func (f *fakeWaitlist) List(_ context.Context, owner string) ([]waitlistapp.Subscription, error) {
	f.calls++
	f.owner = owner
	return f.items, f.err
}

func TestWaitlistRoutesAndErrors(t *testing.T) {
	sample := waitlistapp.Subscription{
		SKU: "GPU-4070", ProductName: "Gigabyte GeForce RTX 4070", Brand: "Gigabyte",
		Category: "Tarjetas gráficas", PriceCents: 54900, AvailableQty: 0,
		Status: "WAITING", Position: 1, QueueLength: 2, CreatedAt: "2026-12-20T15:00:00Z",
	}

	t.Run("subscribe created and replay", func(t *testing.T) {
		wl := &fakeWaitlist{sub: sample, created: true}
		h := New(&fakeCatalog{}, &fakeCart{}, &fakeCheckout{}, verifier, WithWaitlist(wl))
		w := request(h, "PUT", "/v1/waitlist/GPU-4070", "", "Bearer token")
		if w.Code != 201 || w.Header().Get("Cache-Control") != "no-store" || !strings.Contains(w.Body.String(), `"position":1`) {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
		wl.created = false
		w = request(h, "PUT", "/v1/waitlist/GPU-4070", "", "Bearer token")
		if w.Code != 200 || wl.owner != "shopper" {
			t.Fatalf("replay status=%d owner=%s", w.Code, wl.owner)
		}
	})

	t.Run("maps domain conflicts and not found", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			err    error
			status int
			code   string
		}{
			{"in stock", waitlistdomain.ErrAlreadyInStock, 409, "already_in_stock"},
			{"limit", waitlistdomain.ErrLimit, 409, "waitlist_limit"},
			{"not found", waitlistdomain.ErrNotFound, 404, "not_found"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				wl := &fakeWaitlist{err: tc.err}
				h := New(&fakeCatalog{}, &fakeCart{}, &fakeCheckout{}, verifier, WithWaitlist(wl))
				w := request(h, "PUT", "/v1/waitlist/GPU-4070", "", "Bearer token")
				if w.Code != tc.status || w.Body.String() != `{"error":"`+tc.code+`"}`+"\n" {
					t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
				}
			})
		}
	})

	t.Run("list, get, and delete", func(t *testing.T) {
		wl := &fakeWaitlist{sub: sample, items: []waitlistapp.Subscription{sample}}
		h := New(&fakeCatalog{}, &fakeCart{}, &fakeCheckout{}, verifier, WithWaitlist(wl))
		if w := request(h, "GET", "/v1/waitlist", "", "Bearer token"); w.Code != 200 || !strings.Contains(w.Body.String(), `"items":[{`) {
			t.Fatalf("list: %d %s", w.Code, w.Body.String())
		}
		if w := request(h, "GET", "/v1/waitlist/GPU-4070", "", "Bearer token"); w.Code != 200 || !strings.Contains(w.Body.String(), `"queueLength":2`) {
			t.Fatalf("get: %d %s", w.Code, w.Body.String())
		}
		if w := request(h, "DELETE", "/v1/waitlist/GPU-4070", "", "Bearer token"); w.Code != 200 || w.Body.String() != `{"removed":true}`+"\n" {
			t.Fatalf("delete: %d %s", w.Code, w.Body.String())
		}
	})

	t.Run("unwired waitlist fails closed with 503", func(t *testing.T) {
		h := New(&fakeCatalog{}, &fakeCart{}, &fakeCheckout{}, verifier)
		if w := request(h, "GET", "/v1/waitlist", "", "Bearer token"); w.Code != 503 {
			t.Fatalf("expected 503, got %d", w.Code)
		}
	})
}

type fakeWishlists struct {
	calls   int
	owner   string
	wl      wishlistsapp.Wishlist
	lists   []wishlistsapp.Wishlist
	created bool
	err     error
}

func (f *fakeWishlists) Create(_ context.Context, owner, _ string) (wishlistsapp.Wishlist, error) {
	f.calls++
	f.owner = owner
	return f.wl, f.err
}
func (f *fakeWishlists) Delete(_ context.Context, owner, _ string) error {
	f.calls++
	f.owner = owner
	return f.err
}
func (f *fakeWishlists) List(_ context.Context, owner string) ([]wishlistsapp.Wishlist, error) {
	f.calls++
	f.owner = owner
	return f.lists, f.err
}
func (f *fakeWishlists) Get(_ context.Context, owner, _ string) (wishlistsapp.Wishlist, error) {
	f.calls++
	f.owner = owner
	return f.wl, f.err
}
func (f *fakeWishlists) AddItem(_ context.Context, owner, _, _ string) (wishlistsapp.Wishlist, bool, error) {
	f.calls++
	f.owner = owner
	return f.wl, f.created, f.err
}
func (f *fakeWishlists) RemoveItem(_ context.Context, owner, _, _ string) error {
	f.calls++
	f.owner = owner
	return f.err
}

func TestBundlesAndWishlistsRoutes(t *testing.T) {
	am5Products := map[string]catalog.Product{
		"CPU-7600": {SKU: "CPU-7600", Name: "AMD Ryzen 5 7600", PriceCents: 21900, AvailableQty: 12},
		"MB-B650M": {SKU: "MB-B650M", Name: "MSI PRO B650M-A WiFi", PriceCents: 16900, AvailableQty: 8},
		"RAM-32G":  {SKU: "RAM-32G", Name: "Kingston Fury Beast 32 GB", PriceCents: 8900, AvailableQty: 15},
	}

	t.Run("lists server-priced bundles and adds bundle to cart", func(t *testing.T) {
		cat := &fakeCatalog{products: am5Products}
		ca := &fakeCart{}
		h := New(cat, ca, &fakeCheckout{}, verifier)
		w := request(h, "GET", "/v1/bundles?sku=CPU-7600", "", "")
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"bundleTotalCents":45315`) {
			t.Fatalf("bundles list: %d %s", w.Code, w.Body.String())
		}
		w = request(h, "POST", "/v1/bundles/BUNDLE-AM5-CORE/cart", "", "Bearer token")
		if w.Code != 200 || ca.calls != 1 || w.Header().Get("Cache-Control") != "no-store" || !strings.Contains(w.Body.String(), `"totalCents":47700`) {
			t.Fatalf("bundle add cart: %d %s calls=%d", w.Code, w.Body.String(), ca.calls)
		}
	})

	t.Run("wishlists create, duplicate conflict, add item, and move in-stock to cart", func(t *testing.T) {
		const id = "11111111-1111-4111-8111-111111111111"
		wl := wishlistsapp.Wishlist{
			ID: id, Name: "Setup oficina", Currency: "USD", TotalCents: 21900, InStockCount: 1,
			CreatedAt: "2026-12-20T15:00:00Z",
			Items:     []wishlistsapp.Item{{SKU: "CPU-7600", Name: "AMD Ryzen 5 7600", PriceCents: 21900, AvailableQty: 12}},
		}
		fw := &fakeWishlists{wl: wl, lists: []wishlistsapp.Wishlist{wl}, created: true}
		ca := &fakeCart{}
		h := New(&fakeCatalog{products: am5Products}, ca, &fakeCheckout{}, verifier, WithWishlists(fw))
		if w := request(h, "POST", "/v1/wishlists", `{"name":"Setup oficina"}`, "Bearer token"); w.Code != 201 {
			t.Fatalf("create: %d %s", w.Code, w.Body.String())
		}
		if w := request(h, "PUT", "/v1/wishlists/"+id+"/items/CPU-7600", "", "Bearer token"); w.Code != 201 {
			t.Fatalf("add item: %d %s", w.Code, w.Body.String())
		}
		if w := request(h, "POST", "/v1/wishlists/"+id+"/cart", "", "Bearer token"); w.Code != 200 || ca.calls != 1 {
			t.Fatalf("wishlist to cart: %d %s calls=%d", w.Code, w.Body.String(), ca.calls)
		}
		fw.err = wishlistsdomain.ErrDuplicateName
		if w := request(h, "POST", "/v1/wishlists", `{"name":"setup oficina"}`, "Bearer token"); w.Code != 409 || w.Body.String() != `{"error":"duplicate_name"}`+"\n" {
			t.Fatalf("duplicate: %d %s", w.Code, w.Body.String())
		}
	})
}

type fakeReviews struct {
	comm reviewsapp.Community
	rev  reviewsapp.Review
	q    reviewsapp.Question
	err  error
}

func (f *fakeReviews) GetCommunity(context.Context, string, string) (reviewsapp.Community, error) {
	return f.comm, f.err
}
func (f *fakeReviews) CreateReview(context.Context, string, string, int, string, string) (reviewsapp.Review, error) {
	return f.rev, f.err
}
func (f *fakeReviews) DeleteReview(context.Context, string, string) error {
	return f.err
}
func (f *fakeReviews) CreateQuestion(context.Context, string, string, string) (reviewsapp.Question, error) {
	return f.q, f.err
}

func TestShippingAndVerifiedCommunityRoutes(t *testing.T) {
	t.Run("shipping estimate calculates Ecuador zones and free threshold", func(t *testing.T) {
		h := New(&fakeCatalog{}, &fakeCart{}, &fakeCheckout{}, verifier)
		w := request(h, "GET", "/v1/shipping/estimate?zone=quito_cuenca&subtotalCents=32900", "", "")
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"freeShippingApplied":true`) || !strings.Contains(w.Body.String(), `"warrantyMonths":12`) {
			t.Fatalf("shipping: %d %s", w.Code, w.Body.String())
		}
	})

	t.Run("reviews require verified purchase, enforce uniqueness, and allow owner removal", func(t *testing.T) {
		fr := &fakeReviews{err: reviewsdomain.ErrUnverifiedPurchase}
		h := New(&fakeCatalog{}, &fakeCart{}, &fakeCheckout{}, verifier, WithReviews(fr))
		w := request(h, "POST", "/v1/catalog/GPU-4060/reviews", `{"rating":5,"title":"Buena","body":"Funciona bien"}`, "Bearer token")
		if w.Code != 403 || w.Body.String() != `{"error":"unverified_purchase"}`+"\n" || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("unverified: %d %s", w.Code, w.Body.String())
		}
		fr.err = nil
		fr.rev = reviewsapp.Review{ID: 1, Rating: 5, Title: "Buena", Body: "Funciona bien", AuthorLabel: "Comprador verificado", VerifiedPurchase: true, CreatedAt: "2026-12-20T15:00:00Z"}
		w = request(h, "POST", "/v1/catalog/RAM-32G/reviews", `{"rating":5,"title":"Buena","body":"Funciona bien"}`, "Bearer token")
		if w.Code != 201 || !strings.Contains(w.Body.String(), `"verifiedPurchase":true`) {
			t.Fatalf("created review: %d %s", w.Code, w.Body.String())
		}
		w = request(h, "DELETE", "/v1/catalog/RAM-32G/reviews", "", "Bearer token")
		if w.Code != 200 || w.Body.String() != `{"removed":true}`+"\n" {
			t.Fatalf("delete review: %d %s", w.Code, w.Body.String())
		}
		fr.err = reviewsdomain.ErrNotFound
		w = request(h, "DELETE", "/v1/catalog/RAM-32G/reviews", "", "Bearer token")
		if w.Code != 404 {
			t.Fatalf("delete missing review: %d %s", w.Code, w.Body.String())
		}
	})
}
