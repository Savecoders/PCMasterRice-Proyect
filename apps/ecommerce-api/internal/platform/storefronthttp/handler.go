// Package storefronthttp exposes only the opt-in demo storefront contract.
// Binding, credentials, and service composition belong to the caller.
package storefronthttp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	cart "github.com/Savecoders/PCMasterRice-Proyect/apps/ecommerce-api/internal/cart/application"
	catalog "github.com/Savecoders/PCMasterRice-Proyect/apps/ecommerce-api/internal/catalog/application"
	orders "github.com/Savecoders/PCMasterRice-Proyect/apps/ecommerce-api/internal/orders/application"
)

type Catalog interface {
	List(context.Context, catalog.Filter) (catalog.Listing, error)
	Get(context.Context, string) (catalog.Product, error)
	Find(context.Context, []string) (map[string]catalog.Product, error)
}
type Cart interface {
	Get(context.Context, string) (cart.State, error)
	Set(context.Context, string, string, int) (cart.State, error)
}
type Checkout interface {
	Create(context.Context, string, string, int64) (orders.Order, bool, error)
	Get(context.Context, string, string) (orders.Order, error)
	List(context.Context, string) ([]orders.Order, error)
}
type handler struct {
	catalog  Catalog
	cart     Cart
	checkout Checkout
	verify   func(context.Context, string) (string, error)
}

func New(catalog Catalog, cart Cart, checkout Checkout, verify func(context.Context, string) (string, error)) http.Handler {
	return &handler{catalog, cart, checkout, verify}
}
func send(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func fail(w http.ResponseWriter, status int, code string) {
	send(w, status, struct {
		Error string `json:"error"`
	}{code})
}
func failure(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, orders.ErrInvalidRequest):
		fail(w, 400, "invalid_request")
	case errors.Is(err, catalog.ErrNotFound), errors.Is(err, orders.ErrNotFound):
		fail(w, 404, "not_found")
	case errors.Is(err, orders.ErrStaleCart), errors.Is(err, cart.ErrConflict), errors.Is(err, cart.ErrLimit):
		fail(w, 409, "stale_cart")
	default:
		fail(w, 503, "unavailable")
	}
}

// decode rejects duplicate, unknown, case-variant, missing and trailing fields.
// MaxBytesReader includes trailing whitespace in the 4 KiB budget.
func decode(w http.ResponseWriter, r *http.Request, dst any, fields ...string) bool {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	tok, err := d.Token()
	if err != nil || tok != json.Delim('{') {
		return false
	}
	values := map[string]json.RawMessage{}
	allowed := map[string]bool{}
	for _, k := range fields {
		allowed[k] = true
	}
	for d.More() {
		tok, err := d.Token()
		if err != nil {
			return false
		}
		k, ok := tok.(string)
		if !ok || !allowed[k] {
			return false
		}
		if _, ok := values[k]; ok {
			return false
		}
		var v json.RawMessage
		if d.Decode(&v) != nil || string(v) == "null" {
			return false
		}
		values[k] = v
	}
	if tok, err = d.Token(); err != nil || tok != json.Delim('}') || len(values) != len(fields) {
		return false
	}
	if d.Decode(new(any)) != io.EOF {
		return false
	}
	body, err := json.Marshal(values)
	return err == nil && json.Unmarshal(body, dst) == nil
}
func clean(s string, max int) (string, bool) {
	if !utf8.ValidString(s) || len(s) > max {
		return "", false
	}
	for _, c := range s {
		if unicode.IsControl(c) {
			return "", false
		}
	}
	return strings.Join(strings.Fields(s), " "), true
}
func filter(raw string) (catalog.Filter, bool) {
	f := catalog.Filter{Page: 1}
	if len(raw) > 1024 {
		return f, false
	}
	q, err := url.ParseQuery(raw)
	if err != nil {
		return f, false
	}
	for k, v := range q {
		if len(v) != 1 || (k != "q" && k != "category" && k != "available" && k != "page") {
			return f, false
		}
	}
	var ok bool
	f.Query, ok = clean(q.Get("q"), 120)
	if !ok || len(strings.Fields(f.Query)) > 8 {
		return f, false
	}
	f.Category, ok = clean(q.Get("category"), 60)
	if !ok {
		return f, false
	}
	if v, exists := q["available"]; exists {
		if v[0] != "true" && v[0] != "false" {
			return f, false
		}
		f.AvailableOnly = v[0] == "true"
	}
	if v, exists := q["page"]; exists {
		n, err := strconv.Atoi(v[0])
		if err != nil || n < 1 || n > 10000 {
			return f, false
		}
		f.Page = n
	}
	return f, true
}

var orderID = regexp.MustCompile(`^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$`)

func normalizeProduct(p catalog.Product) catalog.Product {
	if p.Alternatives == nil {
		p.Alternatives = []string{}
	}
	return p
}
func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	r = r.WithContext(ctx)
	path := r.URL.Path
	private := path == "/v1/cart" || strings.HasPrefix(path, "/v1/cart/") || path == "/v1/orders" || strings.HasPrefix(path, "/v1/orders/")
	owner := ""
	if private {
		w.Header().Set("Cache-Control", "no-store")
		auth := strings.Fields(r.Header.Get("Authorization"))
		if len(r.Header.Values("Authorization")) != 1 || len(auth) != 2 || !strings.EqualFold(auth[0], "Bearer") || len(auth[1]) > 2048 || h.verify == nil {
			fail(w, 401, "unauthorized")
			return
		}
		var err error
		owner, err = h.verify(ctx, auth[1])
		if err != nil || owner == "" {
			fail(w, 401, "unauthorized")
			return
		}
	}
	if path == "/v1/catalog" && r.Method == http.MethodGet {
		f, ok := filter(r.URL.RawQuery)
		if !ok {
			fail(w, 400, "invalid_request")
			return
		}
		v, err := h.catalog.List(ctx, f)
		if err != nil {
			failure(w, err)
			return
		}
		if v.Items == nil {
			v.Items = []catalog.Product{}
		}
		if v.Categories == nil {
			v.Categories = []string{}
		}
		for i, p := range v.Items {
			v.Items[i] = normalizeProduct(p)
		}
		send(w, 200, v)
		return
	}
	if strings.HasPrefix(path, "/v1/catalog/") && r.Method == http.MethodGet {
		sku := strings.TrimPrefix(path, "/v1/catalog/")
		if !orders.ValidSKU(sku) || r.URL.RawQuery != "" {
			fail(w, 400, "invalid_request")
			return
		}
		p, err := h.catalog.Get(ctx, sku)
		if err != nil {
			failure(w, err)
			return
		}
		send(w, 200, normalizeProduct(p))
		return
	}
	if private && r.URL.RawQuery != "" {
		fail(w, 400, "invalid_request")
		return
	}
	if path == "/v1/cart" && r.Method == http.MethodGet {
		state, err := h.cart.Get(ctx, owner)
		if err != nil {
			failure(w, err)
			return
		}
		h.cartResponse(w, r, state)
		return
	}
	if strings.HasPrefix(path, "/v1/cart/") && r.Method == http.MethodPut {
		sku := strings.TrimPrefix(path, "/v1/cart/")
		var body struct {
			Quantity int `json:"quantity"`
		}
		if !orders.ValidSKU(sku) || !decode(w, r, &body, "quantity") || body.Quantity < 0 || body.Quantity > cart.MaxQuantity {
			fail(w, 400, "invalid_request")
			return
		}
		if body.Quantity > 0 {
			p, err := h.catalog.Get(ctx, sku)
			if err != nil {
				failure(w, err)
				return
			}
			if p.AvailableQty < body.Quantity {
				fail(w, 409, "stale_cart")
				return
			}
		}
		state, err := h.cart.Set(ctx, owner, sku, body.Quantity)
		if err != nil {
			failure(w, err)
			return
		}
		h.cartResponse(w, r, state)
		return
	}
	if path == "/v1/orders" && r.Method == http.MethodPost {
		var body struct {
			Revision           string `json:"revision"`
			ExpectedTotalCents int64  `json:"expectedTotalCents"`
		}
		if !decode(w, r, &body, "revision", "expectedTotalCents") || !orders.ValidRevision(body.Revision) || body.ExpectedTotalCents < 0 {
			fail(w, 400, "invalid_request")
			return
		}
		o, created, err := h.checkout.Create(ctx, owner, body.Revision, body.ExpectedTotalCents)
		if err != nil {
			failure(w, err)
			return
		}
		if o.Items == nil {
			o.Items = []orders.Line{}
		}
		status := 200
		if created {
			status = 201
		}
		send(w, status, o)
		return
	}
	if path == "/v1/orders" && r.Method == http.MethodGet {
		v, err := h.checkout.List(ctx, owner)
		if err != nil {
			failure(w, err)
			return
		}
		if v == nil {
			v = []orders.Order{}
		}
		for i := range v {
			if v[i].Items == nil {
				v[i].Items = []orders.Line{}
			}
		}
		send(w, 200, v)
		return
	}
	if strings.HasPrefix(path, "/v1/orders/") && r.Method == http.MethodGet {
		id := strings.TrimPrefix(path, "/v1/orders/")
		if !orderID.MatchString(id) {
			fail(w, 404, "not_found")
			return
		}
		o, err := h.checkout.Get(ctx, owner, id)
		if err != nil {
			failure(w, err)
			return
		}
		if o.Items == nil {
			o.Items = []orders.Line{}
		}
		send(w, 200, o)
		return
	}
	fail(w, 404, "not_found")
}
func (h *handler) cartResponse(w http.ResponseWriter, r *http.Request, state cart.State) {
	skus := make([]string, 0, len(state.Items))
	for sku := range state.Items {
		skus = append(skus, sku)
	}
	sort.Strings(skus)
	lines := []orders.Line{}
	var total int64
	if len(skus) > 0 {
		products, err := h.catalog.Find(r.Context(), skus)
		if err != nil {
			failure(w, err)
			return
		}
		for _, sku := range skus {
			p, ok := products[sku]
			qty := state.Items[sku]
			if !ok || qty < 1 || qty > cart.MaxQuantity || p.PriceCents < 0 || p.PriceCents > (math.MaxInt64-total)/int64(qty) {
				fail(w, 409, "stale_cart")
				return
			}
			lines = append(lines, orders.Line{SKU: sku, Name: p.Name, Quantity: qty, UnitPriceCents: p.PriceCents})
			total += p.PriceCents * int64(qty)
		}
	}
	send(w, 200, struct {
		Revision   string        `json:"revision"`
		Items      []orders.Line `json:"items"`
		TotalCents int64         `json:"totalCents"`
		Currency   string        `json:"currency"`
	}{state.Revision, lines, total, "USD"})
}
