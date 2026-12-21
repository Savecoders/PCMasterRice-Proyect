// Package storefronthttp exposes only the opt-in demo storefront contract.
// Binding, credentials, and service composition belong to the caller.
package storefronthttp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math"
	"mime"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	builderapp "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/builder/application"
	builderdomain "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/builder/domain"
	bundlesapp "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/bundles/application"
	bundlesdomain "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/bundles/domain"
	cart "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/cart/application"
	catalog "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/catalog/application"
	orders "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/orders/application"
	paymentsapp "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/payments/application"
	paymentsdomain "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/payments/domain"
	reviewsapp "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/reviews/application"
	reviewsdomain "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/reviews/domain"
	shippingdomain "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/shipping/domain"
	waitlistapp "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/waitlist/application"
	waitlistdomain "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/waitlist/domain"
	wishlistsapp "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/wishlists/application"
	wishlistsdomain "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/wishlists/domain"
)

type Catalog interface {
	List(context.Context, catalog.Filter) (catalog.Listing, error)
	Get(context.Context, string) (catalog.Product, error)
	Find(context.Context, []string) (map[string]catalog.Product, error)
}
type Cart interface {
	Get(context.Context, string) (cart.State, error)
	Set(context.Context, string, string, int) (cart.State, error)
	Merge(context.Context, string, map[string]int) (cart.State, error)
}
type Checkout interface {
	Create(context.Context, string, string, int64) (orders.Order, bool, error)
	Get(context.Context, string, string) (orders.Order, error)
	List(context.Context, string) ([]orders.Order, error)
}
type Waitlist interface {
	Subscribe(context.Context, string, string) (waitlistapp.Subscription, bool, error)
	Cancel(context.Context, string, string) error
	Get(context.Context, string, string) (waitlistapp.Subscription, error)
	List(context.Context, string) ([]waitlistapp.Subscription, error)
}
type Wishlists interface {
	Create(context.Context, string, string) (wishlistsapp.Wishlist, error)
	Delete(context.Context, string, string) error
	List(context.Context, string) ([]wishlistsapp.Wishlist, error)
	Get(context.Context, string, string) (wishlistsapp.Wishlist, error)
	AddItem(context.Context, string, string, string) (wishlistsapp.Wishlist, bool, error)
	RemoveItem(context.Context, string, string, string) error
}
type Reviews interface {
	GetCommunity(context.Context, string, string) (reviewsapp.Community, error)
	CreateReview(context.Context, string, string, int, string, string) (reviewsapp.Review, error)
	DeleteReview(context.Context, string, string) error
	CreateQuestion(context.Context, string, string, string) (reviewsapp.Question, error)
}
type Payments interface {
	CreateSession(ctx context.Context, owner, orderID, billingDocType, successURL, cancelURL string) (paymentsapp.CheckoutSession, error)
	HandleWebhook(ctx context.Context, signatureHeader string, rawBody []byte) (bool, error)
}

// Option configures optional storefront HTTP handler settings.
type Option func(*handler)

// WithLogger sets the structured logger for server-side error diagnostics.
func WithLogger(logger *slog.Logger) Option {
	return func(h *handler) {
		if logger != nil {
			h.logger = logger
		}
	}
}

// WithWaitlist attaches the FIFO restock waitlist service to private waitlist routes.
func WithWaitlist(waitlist Waitlist) Option {
	return func(h *handler) {
		h.waitlist = waitlist
	}
}

// WithWishlists attaches the saved-wishlist service to private wishlist routes.
func WithWishlists(wishlists Wishlists) Option {
	return func(h *handler) {
		h.wishlists = wishlists
	}
}

// WithReviews attaches the verified-buyer reviews and product Q&A service.
func WithReviews(reviews Reviews) Option {
	return func(h *handler) {
		h.reviews = reviews
	}
}

// WithPayments attaches Stripe Checkout session creation and signed webhook handling.
func WithPayments(payments Payments) Option {
	return func(h *handler) {
		h.payments = payments
	}
}

type handler struct {
	catalog   Catalog
	builder   *builderapp.Service
	bundles   *bundlesapp.Service
	cart      Cart
	checkout  Checkout
	waitlist  Waitlist
	wishlists Wishlists
	reviews   Reviews
	payments  Payments
	verify    func(context.Context, string) (string, error)
	logger    *slog.Logger
}

func New(
	catalog Catalog,
	cart Cart,
	checkout Checkout,
	verify func(context.Context, string) (string, error),
	opts ...Option,
) http.Handler {
	h := &handler{
		catalog:  catalog,
		builder:  builderapp.NewService(catalog),
		bundles:  bundlesapp.NewService(catalog),
		cart:     cart,
		checkout: checkout,
		verify:   verify,
		logger:   slog.New(slog.DiscardHandler),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(h)
		}
	}
	return h
}

func (h *handler) send(w http.ResponseWriter, r *http.Request, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		h.logger.WarnContext(r.Context(), "storefront response write failed",
			slog.String("method", r.Method),
			slog.String("route", routePattern(r.URL.Path)),
			slog.Int("status", status),
			slog.Any("error", err),
		)
	}
}

func (h *handler) fail(w http.ResponseWriter, r *http.Request, status int, code string) {
	h.send(w, r, status, struct {
		Error string `json:"error"`
	}{Error: code})
}

func (h *handler) failure(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, orders.ErrInvalidRequest),
		errors.Is(err, builderdomain.ErrInvalidSlot),
		errors.Is(err, waitlistdomain.ErrInvalidRequest),
		errors.Is(err, wishlistsdomain.ErrInvalidRequest),
		errors.Is(err, bundlesdomain.ErrInvalidRequest),
		errors.Is(err, shippingdomain.ErrInvalidRequest),
		errors.Is(err, reviewsdomain.ErrInvalidRequest),
		errors.Is(err, paymentsdomain.ErrInvalidRequest),
		errors.Is(err, paymentsdomain.ErrInvalidSignature):
		h.fail(w, r, http.StatusBadRequest, "invalid_request")
	case errors.Is(err, reviewsdomain.ErrUnverifiedPurchase):
		h.fail(w, r, http.StatusForbidden, "unverified_purchase")
	case errors.Is(err, catalog.ErrNotFound),
		errors.Is(err, orders.ErrNotFound),
		errors.Is(err, waitlistdomain.ErrNotFound),
		errors.Is(err, wishlistsdomain.ErrNotFound),
		errors.Is(err, bundlesdomain.ErrNotFound),
		errors.Is(err, reviewsdomain.ErrNotFound),
		errors.Is(err, paymentsdomain.ErrNotFound):
		h.fail(w, r, http.StatusNotFound, "not_found")
	case errors.Is(err, waitlistdomain.ErrAlreadyInStock):
		h.fail(w, r, http.StatusConflict, "already_in_stock")
	case errors.Is(err, waitlistdomain.ErrLimit):
		h.fail(w, r, http.StatusConflict, "waitlist_limit")
	case errors.Is(err, wishlistsdomain.ErrDuplicateName):
		h.fail(w, r, http.StatusConflict, "duplicate_name")
	case errors.Is(err, wishlistsdomain.ErrLimit):
		h.fail(w, r, http.StatusConflict, "wishlist_limit")
	case errors.Is(err, reviewsdomain.ErrAlreadyReviewed):
		h.fail(w, r, http.StatusConflict, "already_reviewed")
	case errors.Is(err, reviewsdomain.ErrLimit):
		h.fail(w, r, http.StatusConflict, "question_limit")
	case errors.Is(err, orders.ErrStaleCart),
		errors.Is(err, cart.ErrConflict),
		errors.Is(err, cart.ErrLimit),
		errors.Is(err, builderdomain.ErrOverflow),
		errors.Is(err, bundlesdomain.ErrOverflow),
		errors.Is(err, wishlistsdomain.ErrNoInStockItems),
		errors.Is(err, paymentsdomain.ErrInvalidState):
		h.fail(w, r, http.StatusConflict, "stale_cart")
	default:
		h.logger.ErrorContext(r.Context(), "storefront request failed",
			slog.String("method", r.Method),
			slog.String("route", routePattern(r.URL.Path)),
			slog.Int("status", http.StatusServiceUnavailable),
			slog.Any("error", err),
		)
		h.fail(w, r, http.StatusServiceUnavailable, "unavailable")
	}
}

func routePattern(path string) string {
	switch {
	case path == "/v1/catalog":
		return "/v1/catalog"
	case path == "/v1/catalog/compare":
		return "/v1/catalog/compare"
	case strings.HasPrefix(path, "/v1/catalog/") && strings.HasSuffix(path, "/community"):
		return "/v1/catalog/{sku}/community"
	case strings.HasPrefix(path, "/v1/catalog/") && strings.HasSuffix(path, "/reviews"):
		return "/v1/catalog/{sku}/reviews"
	case strings.HasPrefix(path, "/v1/catalog/") && strings.HasSuffix(path, "/questions"):
		return "/v1/catalog/{sku}/questions"
	case strings.HasPrefix(path, "/v1/catalog/"):
		return "/v1/catalog/{sku}"
	case path == "/v1/shipping/estimate":
		return "/v1/shipping/estimate"
	case path == "/v1/builder/evaluate":
		return "/v1/builder/evaluate"
	case path == "/v1/bundles":
		return "/v1/bundles"
	case strings.HasPrefix(path, "/v1/bundles/") && strings.HasSuffix(path, "/cart"):
		return "/v1/bundles/{code}/cart"
	case path == "/v1/cart":
		return "/v1/cart"
	case path == "/v1/cart/batch":
		return "/v1/cart/batch"
	case strings.HasPrefix(path, "/v1/cart/"):
		return "/v1/cart/{sku}"
	case path == "/v1/orders":
		return "/v1/orders"
	case path == "/v1/webhooks/stripe":
		return "/v1/webhooks/stripe"
	case strings.HasPrefix(path, "/v1/orders/") && strings.HasSuffix(path, "/stripe-session"):
		return "/v1/orders/{id}/stripe-session"
	case strings.HasPrefix(path, "/v1/orders/"):
		return "/v1/orders/{id}"
	case path == "/v1/waitlist":
		return "/v1/waitlist"
	case strings.HasPrefix(path, "/v1/waitlist/"):
		return "/v1/waitlist/{sku}"
	case path == "/v1/wishlists":
		return "/v1/wishlists"
	case strings.HasPrefix(path, "/v1/wishlists/") && strings.Contains(path, "/items/"):
		return "/v1/wishlists/{id}/items/{sku}"
	case strings.HasPrefix(path, "/v1/wishlists/") && strings.HasSuffix(path, "/cart"):
		return "/v1/wishlists/{id}/cart"
	case strings.HasPrefix(path, "/v1/wishlists/"):
		return "/v1/wishlists/{id}"
	default:
		return "/v1/unknown"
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
func clean(s string, limit int) (string, bool) {
	if !utf8.ValidString(s) || len(s) > limit {
		return "", false
	}
	for _, c := range s {
		if unicode.IsControl(c) {
			return "", false
		}
	}
	return strings.Join(strings.Fields(s), " "), true
}
func parsePriceCents(raw string) (*int64, bool) {
	if raw == "" {
		return nil, true
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v < 0 || v > catalog.MaxPriceCents {
		return nil, false
	}
	return &v, true
}

func isAllowedCatalogParam(key string) bool {
	switch key {
	case "q", "category", "brand", "available", "sort", "minPrice", "maxPrice", "page":
		return true
	default:
		return false
	}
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
		if len(v) != 1 || !isAllowedCatalogParam(k) {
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
	f.Brand, ok = clean(q.Get("brand"), 60)
	if !ok {
		return f, false
	}
	if v, exists := q["sort"]; exists {
		if !catalog.ValidSort(v[0]) {
			return f, false
		}
		f.Sort = v[0]
	}
	if v, exists := q["available"]; exists {
		if v[0] != "true" && v[0] != "false" {
			return f, false
		}
		f.AvailableOnly = v[0] == "true"
	}
	if v, exists := q["minPrice"]; exists {
		f.MinPriceCents, ok = parsePriceCents(v[0])
		if !ok {
			return f, false
		}
	}
	if v, exists := q["maxPrice"]; exists {
		f.MaxPriceCents, ok = parsePriceCents(v[0])
		if !ok {
			return f, false
		}
	}
	if f.MinPriceCents != nil && f.MaxPriceCents != nil && *f.MinPriceCents > *f.MaxPriceCents {
		return f, false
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

func parseCompareSKUs(raw string) ([]string, bool) {
	if len(raw) == 0 || len(raw) > 256 {
		return nil, false
	}
	q, err := url.ParseQuery(raw)
	if err != nil || len(q) != 1 {
		return nil, false
	}
	values, exists := q["skus"]
	if !exists || len(values) != 1 || values[0] == "" {
		return nil, false
	}
	parts := strings.Split(values[0], ",")
	if len(parts) < 1 || len(parts) > catalog.MaxCompareSKUs {
		return nil, false
	}
	seen := make(map[string]struct{}, len(parts))
	skus := make([]string, 0, len(parts))
	for _, part := range parts {
		if !orders.ValidSKU(part) {
			return nil, false
		}
		if _, dup := seen[part]; dup {
			return nil, false
		}
		seen[part] = struct{}{}
		skus = append(skus, part)
	}
	return skus, true
}

func decodeSlotsBody(w http.ResponseWriter, r *http.Request, requireNonEmpty bool) (map[string]string, bool) {
	var raw struct {
		Slots json.RawMessage `json:"slots"`
	}
	if !decode(w, r, &raw, "slots") {
		return nil, false
	}
	dec := json.NewDecoder(strings.NewReader(string(raw.Slots)))
	tok, err := dec.Token()
	if err != nil || tok != json.Delim('{') {
		return nil, false
	}
	slots := make(map[string]string)
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, false
		}
		key, ok := keyTok.(string)
		if !ok || !builderdomain.ValidSlot(builderdomain.Slot(key)) {
			return nil, false
		}
		if _, dup := slots[key]; dup {
			return nil, false
		}
		valTok, err := dec.Token()
		if err != nil {
			return nil, false
		}
		sku, ok := valTok.(string)
		if !ok || !orders.ValidSKU(sku) {
			return nil, false
		}
		slots[key] = sku
		if len(slots) > builderdomain.MaxSlots {
			return nil, false
		}
	}
	if tok, err = dec.Token(); err != nil || tok != json.Delim('}') {
		return nil, false
	}
	if dec.Decode(new(any)) != io.EOF {
		return nil, false
	}
	if requireNonEmpty && len(slots) == 0 {
		return nil, false
	}
	return slots, true
}

func emptyBody(w http.ResponseWriter, r *http.Request) bool {
	if r.Body == nil {
		return true
	}
	var buf [1]byte
	n, err := http.MaxBytesReader(w, r.Body, 1).Read(buf[:])
	return n == 0 && errors.Is(err, io.EOF)
}

func normalizeProduct(p catalog.Product) catalog.Product {
	if p.Alternatives == nil {
		p.Alternatives = []string{}
	}
	if p.Specs == nil {
		p.Specs = map[string]string{}
	}
	return p
}
func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	r = r.WithContext(ctx)
	path := r.URL.Path
	isCatalogWrite := strings.HasPrefix(path, "/v1/catalog/") &&
		(strings.HasSuffix(path, "/reviews") || strings.HasSuffix(path, "/questions"))
	private := path == "/v1/cart" || strings.HasPrefix(path, "/v1/cart/") ||
		path == "/v1/orders" || strings.HasPrefix(path, "/v1/orders/") ||
		path == "/v1/waitlist" || strings.HasPrefix(path, "/v1/waitlist/") ||
		path == "/v1/wishlists" || strings.HasPrefix(path, "/v1/wishlists/") ||
		(strings.HasPrefix(path, "/v1/bundles/") && strings.HasSuffix(path, "/cart")) ||
		isCatalogWrite
	owner := ""
	if private {
		w.Header().Set("Cache-Control", "no-store")
		auth := strings.Fields(r.Header.Get("Authorization"))
		if len(r.Header.Values("Authorization")) != 1 || len(auth) != 2 || !strings.EqualFold(auth[0], "Bearer") || len(auth[1]) > 2048 || h.verify == nil {
			h.fail(w, r, 401, "unauthorized")
			return
		}
		var err error
		owner, err = h.verify(ctx, auth[1])
		if err != nil || owner == "" {
			h.fail(w, r, 401, "unauthorized")
			return
		}
	}
	if path == "/v1/catalog" && r.Method == http.MethodGet {
		f, ok := filter(r.URL.RawQuery)
		if !ok {
			h.fail(w, r, 400, "invalid_request")
			return
		}
		v, err := h.catalog.List(ctx, f)
		if err != nil {
			h.failure(w, r, err)
			return
		}
		if v.Items == nil {
			v.Items = []catalog.Product{}
		}
		if v.Categories == nil {
			v.Categories = []string{}
		}
		if v.Brands == nil {
			v.Brands = []string{}
		}
		for i, p := range v.Items {
			v.Items[i] = normalizeProduct(p)
		}
		h.send(w, r, 200, v)
		return
	}
	if path == "/v1/catalog/compare" && r.Method == http.MethodGet {
		skus, ok := parseCompareSKUs(r.URL.RawQuery)
		if !ok {
			h.fail(w, r, 400, "invalid_request")
			return
		}
		found, err := h.catalog.Find(ctx, skus)
		if err != nil {
			h.failure(w, r, err)
			return
		}
		items := make([]catalog.Product, 0, len(skus))
		for _, sku := range skus {
			if p, exists := found[sku]; exists {
				items = append(items, normalizeProduct(p))
			}
		}
		h.send(w, r, 200, struct {
			Items []catalog.Product `json:"items"`
		}{Items: items})
		return
	}
	if path == "/v1/webhooks/stripe" && r.Method == http.MethodPost {
		if h.payments == nil {
			h.fail(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		raw, err := io.ReadAll(io.LimitReader(r.Body, 65536))
		if err != nil || len(raw) == 0 {
			h.fail(w, r, 400, "invalid_request")
			return
		}
		processed, err := h.payments.HandleWebhook(ctx, r.Header.Get("Stripe-Signature"), raw)
		if err != nil {
			h.failure(w, r, err)
			return
		}
		h.send(w, r, 200, struct {
			Received  bool `json:"received"`
			Processed bool `json:"processed"`
		}{Received: true, Processed: processed})
		return
	}
	if path == "/v1/shipping/estimate" && r.Method == http.MethodGet {
		h.serveShippingEstimate(w, r)
		return
	}
	if path == "/v1/bundles" && r.Method == http.MethodGet {
		h.serveBundlesList(ctx, w, r)
		return
	}
	if path == "/v1/builder/evaluate" && r.Method == http.MethodPost {
		if r.URL.RawQuery != "" {
			h.fail(w, r, 400, "invalid_request")
			return
		}
		slots, ok := decodeSlotsBody(w, r, false)
		if !ok {
			h.fail(w, r, 400, "invalid_request")
			return
		}
		eval, err := h.builder.Evaluate(ctx, slots)
		if err != nil {
			h.failure(w, r, err)
			return
		}
		h.send(w, r, 200, eval)
		return
	}
	if strings.HasPrefix(path, "/v1/catalog/") && strings.HasSuffix(path, "/community") && r.Method == http.MethodGet {
		h.serveCatalogCommunity(ctx, w, r)
		return
	}
	if strings.HasPrefix(path, "/v1/catalog/") && r.Method == http.MethodGet {
		sku := strings.TrimPrefix(path, "/v1/catalog/")
		if !orders.ValidSKU(sku) || r.URL.RawQuery != "" {
			h.fail(w, r, 400, "invalid_request")
			return
		}
		p, err := h.catalog.Get(ctx, sku)
		if err != nil {
			h.failure(w, r, err)
			return
		}
		h.send(w, r, 200, normalizeProduct(p))
		return
	}
	if private && r.URL.RawQuery != "" {
		h.fail(w, r, 400, "invalid_request")
		return
	}
	if path == "/v1/cart" && r.Method == http.MethodGet {
		state, err := h.cart.Get(ctx, owner)
		if err != nil {
			h.failure(w, r, err)
			return
		}
		h.cartResponse(w, r, state)
		return
	}
	if path == "/v1/cart/batch" && r.Method == http.MethodPost {
		slots, ok := decodeSlotsBody(w, r, true)
		if !ok {
			h.fail(w, r, 400, "invalid_request")
			return
		}
		eval, err := h.builder.Evaluate(ctx, slots)
		if err != nil {
			h.failure(w, r, err)
			return
		}
		if !eval.Compatible {
			h.fail(w, r, http.StatusConflict, "incompatible_build")
			return
		}
		if !eval.AllInStock {
			h.fail(w, r, http.StatusConflict, "stale_cart")
			return
		}
		additions := make(map[string]int, len(slots))
		for _, sku := range slots {
			additions[sku] = 1
		}
		state, err := h.cart.Merge(ctx, owner, additions)
		if err != nil {
			h.failure(w, r, err)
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
			h.fail(w, r, 400, "invalid_request")
			return
		}
		if body.Quantity > 0 {
			p, err := h.catalog.Get(ctx, sku)
			if err != nil {
				h.failure(w, r, err)
				return
			}
			if p.AvailableQty < body.Quantity {
				h.fail(w, r, 409, "stale_cart")
				return
			}
		}
		state, err := h.cart.Set(ctx, owner, sku, body.Quantity)
		if err != nil {
			h.failure(w, r, err)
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
			h.fail(w, r, 400, "invalid_request")
			return
		}
		o, created, err := h.checkout.Create(ctx, owner, body.Revision, body.ExpectedTotalCents)
		if err != nil {
			h.failure(w, r, err)
			return
		}
		if o.Items == nil {
			o.Items = []orders.Line{}
		}
		status := 200
		if created {
			status = 201
		}
		h.send(w, r, status, o)
		return
	}
	if path == "/v1/orders" && r.Method == http.MethodGet {
		v, err := h.checkout.List(ctx, owner)
		if err != nil {
			h.failure(w, r, err)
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
		h.send(w, r, 200, v)
		return
	}
	if strings.HasPrefix(path, "/v1/orders/") && strings.HasSuffix(path, "/stripe-session") && r.Method == http.MethodPost {
		rest, _ := strings.CutPrefix(path, "/v1/orders/")
		id, _ := strings.CutSuffix(rest, "/stripe-session")
		if !orders.ValidOrderID(id) {
			h.fail(w, r, 404, "not_found")
			return
		}
		var body struct {
			BillingDocType string `json:"billingDocType"`
			SuccessURL     string `json:"successUrl"`
			CancelURL      string `json:"cancelUrl"`
		}
		if !decode(w, r, &body, "billingDocType", "successUrl", "cancelUrl") {
			h.fail(w, r, 400, "invalid_request")
			return
		}
		if h.payments == nil {
			h.fail(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		sess, err := h.payments.CreateSession(ctx, owner, id, body.BillingDocType, body.SuccessURL, body.CancelURL)
		if err != nil {
			h.failure(w, r, err)
			return
		}
		h.send(w, r, http.StatusCreated, sess)
		return
	}
	if strings.HasPrefix(path, "/v1/orders/") && r.Method == http.MethodGet {
		id := strings.TrimPrefix(path, "/v1/orders/")
		if !orders.ValidOrderID(id) {
			h.fail(w, r, 404, "not_found")
			return
		}
		o, err := h.checkout.Get(ctx, owner, id)
		if err != nil {
			h.failure(w, r, err)
			return
		}
		if o.Items == nil {
			o.Items = []orders.Line{}
		}
		h.send(w, r, 200, o)
		return
	}
	if path == "/v1/waitlist" && r.Method == http.MethodGet {
		if h.waitlist == nil {
			h.fail(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		items, err := h.waitlist.List(ctx, owner)
		if err != nil {
			h.failure(w, r, err)
			return
		}
		if items == nil {
			items = []waitlistapp.Subscription{}
		}
		h.send(w, r, 200, struct {
			Items []waitlistapp.Subscription `json:"items"`
		}{Items: items})
		return
	}
	if sku, ok := strings.CutPrefix(path, "/v1/waitlist/"); ok {
		if !orders.ValidSKU(sku) {
			h.fail(w, r, 400, "invalid_request")
			return
		}
		switch r.Method {
		case http.MethodGet:
			if h.waitlist == nil {
				h.fail(w, r, http.StatusServiceUnavailable, "unavailable")
				return
			}
			sub, err := h.waitlist.Get(ctx, owner, sku)
			if err != nil {
				h.failure(w, r, err)
				return
			}
			h.send(w, r, 200, sub)
			return
		case http.MethodPut:
			if !emptyBody(w, r) {
				h.fail(w, r, 400, "invalid_request")
				return
			}
			if h.waitlist == nil {
				h.fail(w, r, http.StatusServiceUnavailable, "unavailable")
				return
			}
			sub, created, err := h.waitlist.Subscribe(ctx, owner, sku)
			if err != nil {
				h.failure(w, r, err)
				return
			}
			status := http.StatusOK
			if created {
				status = http.StatusCreated
			}
			h.send(w, r, status, sub)
			return
		case http.MethodDelete:
			if !emptyBody(w, r) {
				h.fail(w, r, 400, "invalid_request")
				return
			}
			if h.waitlist == nil {
				h.fail(w, r, http.StatusServiceUnavailable, "unavailable")
				return
			}
			if err := h.waitlist.Cancel(ctx, owner, sku); err != nil {
				h.failure(w, r, err)
				return
			}
			h.send(w, r, 200, struct {
				Removed bool `json:"removed"`
			}{Removed: true})
			return
		}
	}
	if isCatalogWrite && (r.Method == http.MethodPost || r.Method == http.MethodDelete) {
		h.serveCatalogCommunityWrite(ctx, w, r, owner)
		return
	}
	if strings.HasPrefix(path, "/v1/bundles/") && r.Method == http.MethodPost {
		h.serveBundleAddToCart(ctx, w, r, owner)
		return
	}
	if path == "/v1/wishlists" || strings.HasPrefix(path, "/v1/wishlists/") {
		h.serveWishlists(ctx, w, r, owner)
		return
	}
	h.fail(w, r, 404, "not_found")
}

func (h *handler) serveShippingEstimate(w http.ResponseWriter, r *http.Request) {
	if len(r.URL.RawQuery) > 256 {
		h.fail(w, r, 400, "invalid_request")
		return
	}
	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		h.fail(w, r, 400, "invalid_request")
		return
	}
	for k, v := range q {
		if len(v) != 1 || (k != "zone" && k != "subtotalCents") {
			h.fail(w, r, 400, "invalid_request")
			return
		}
	}
	var subtotal int64
	if raw, ok := q["subtotalCents"]; ok {
		parsed, okPrice := parsePriceCents(raw[0])
		if !okPrice || parsed == nil {
			h.fail(w, r, 400, "invalid_request")
			return
		}
		subtotal = *parsed
	}
	quote, err := shippingdomain.Estimate(shippingdomain.Zone(q.Get("zone")), subtotal)
	if err != nil {
		h.failure(w, r, err)
		return
	}
	type zoneDTO struct {
		Zone           string `json:"zone"`
		Label          string `json:"label"`
		EtaLabel       string `json:"etaLabel"`
		BaseCostCents  int64  `json:"baseCostCents"`
		Pickup         bool   `json:"pickup"`
		FreeAboveCents int64  `json:"freeAboveCents"`
	}
	type quoteDTO struct {
		Zone                string `json:"zone"`
		Label               string `json:"label"`
		EtaLabel            string `json:"etaLabel"`
		CostCents           int64  `json:"costCents"`
		FreeShippingApplied bool   `json:"freeShippingApplied"`
		FreeAboveCents      int64  `json:"freeAboveCents"`
		WarrantyMonths      int    `json:"warrantyMonths"`
		WarrantySummary     string `json:"warrantySummary"`
	}
	rules := shippingdomain.Rules()
	zones := make([]zoneDTO, len(rules))
	for i, rule := range rules {
		zones[i] = zoneDTO{
			Zone:           string(rule.Zone),
			Label:          rule.Label,
			EtaLabel:       rule.EtaLabel,
			BaseCostCents:  rule.BaseCostCents,
			Pickup:         rule.Pickup,
			FreeAboveCents: rule.FreeAboveCents,
		}
	}
	h.send(w, r, 200, struct {
		Estimate quoteDTO  `json:"estimate"`
		Zones    []zoneDTO `json:"zones"`
		Currency string    `json:"currency"`
	}{
		Estimate: quoteDTO{
			Zone:                string(quote.Zone),
			Label:               quote.Label,
			EtaLabel:            quote.EtaLabel,
			CostCents:           quote.CostCents,
			FreeShippingApplied: quote.FreeShippingApplied,
			FreeAboveCents:      quote.FreeAboveCents,
			WarrantyMonths:      quote.WarrantyMonths,
			WarrantySummary:     quote.WarrantySummary,
		},
		Zones:    zones,
		Currency: "USD",
	})
}

func (h *handler) serveCatalogCommunity(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	if r.URL.RawQuery != "" {
		h.fail(w, r, 400, "invalid_request")
		return
	}
	rest, _ := strings.CutPrefix(r.URL.Path, "/v1/catalog/")
	sku, ok := strings.CutSuffix(rest, "/community")
	if !ok || !orders.ValidSKU(sku) {
		h.fail(w, r, 400, "invalid_request")
		return
	}
	w.Header().Add("Vary", "Authorization")
	viewer := ""
	if len(r.Header.Values("Authorization")) > 0 {
		w.Header().Set("Cache-Control", "no-store")
		auth := strings.Fields(r.Header.Get("Authorization"))
		if len(r.Header.Values("Authorization")) != 1 || len(auth) != 2 || !strings.EqualFold(auth[0], "Bearer") || len(auth[1]) > 2048 || h.verify == nil {
			h.fail(w, r, 401, "unauthorized")
			return
		}
		var err error
		viewer, err = h.verify(ctx, auth[1])
		if err != nil || viewer == "" {
			h.fail(w, r, 401, "unauthorized")
			return
		}
	}
	if h.reviews == nil {
		h.fail(w, r, http.StatusServiceUnavailable, "unavailable")
		return
	}
	comm, err := h.reviews.GetCommunity(ctx, sku, viewer)
	if err != nil {
		h.failure(w, r, err)
		return
	}
	h.send(w, r, 200, comm)
}

func (h *handler) serveCatalogCommunityWrite(ctx context.Context, w http.ResponseWriter, r *http.Request, owner string) {
	rest, _ := strings.CutPrefix(r.URL.Path, "/v1/catalog/")
	if sku, ok := strings.CutSuffix(rest, "/reviews"); ok {
		if !orders.ValidSKU(sku) {
			h.fail(w, r, 400, "invalid_request")
			return
		}
		if r.Method == http.MethodDelete {
			if !emptyBody(w, r) {
				h.fail(w, r, 400, "invalid_request")
				return
			}
			if h.reviews == nil {
				h.fail(w, r, http.StatusServiceUnavailable, "unavailable")
				return
			}
			if err := h.reviews.DeleteReview(ctx, owner, sku); err != nil {
				h.failure(w, r, err)
				return
			}
			h.send(w, r, 200, struct {
				Removed bool `json:"removed"`
			}{Removed: true})
			return
		}
		var body struct {
			Rating int    `json:"rating"`
			Title  string `json:"title"`
			Body   string `json:"body"`
		}
		if !decode(w, r, &body, "rating", "title", "body") {
			h.fail(w, r, 400, "invalid_request")
			return
		}
		if _, _, err := reviewsdomain.ValidateReviewInput(owner, sku, body.Rating, body.Title, body.Body); err != nil {
			h.fail(w, r, 400, "invalid_request")
			return
		}
		if h.reviews == nil {
			h.fail(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		rev, err := h.reviews.CreateReview(ctx, owner, sku, body.Rating, body.Title, body.Body)
		if err != nil {
			h.failure(w, r, err)
			return
		}
		h.send(w, r, http.StatusCreated, rev)
		return
	}
	if sku, ok := strings.CutSuffix(rest, "/questions"); ok && r.Method == http.MethodPost {
		if !orders.ValidSKU(sku) {
			h.fail(w, r, 400, "invalid_request")
			return
		}
		var body struct {
			Question string `json:"question"`
		}
		if !decode(w, r, &body, "question") {
			h.fail(w, r, 400, "invalid_request")
			return
		}
		if _, err := reviewsdomain.ValidateQuestionInput(owner, sku, body.Question); err != nil {
			h.fail(w, r, 400, "invalid_request")
			return
		}
		if h.reviews == nil {
			h.fail(w, r, http.StatusServiceUnavailable, "unavailable")
			return
		}
		q, err := h.reviews.CreateQuestion(ctx, owner, sku, body.Question)
		if err != nil {
			h.failure(w, r, err)
			return
		}
		h.send(w, r, http.StatusCreated, q)
		return
	}
	h.fail(w, r, 404, "not_found")
}

func (h *handler) serveBundlesList(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	skuFilter := ""
	if r.URL.RawQuery != "" {
		if len(r.URL.RawQuery) > 128 {
			h.fail(w, r, 400, "invalid_request")
			return
		}
		q, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil || len(q) != 1 {
			h.fail(w, r, 400, "invalid_request")
			return
		}
		vals, ok := q["sku"]
		if !ok || len(vals) != 1 || !orders.ValidSKU(vals[0]) {
			h.fail(w, r, 400, "invalid_request")
			return
		}
		skuFilter = vals[0]
	}
	items, err := h.bundles.List(ctx, skuFilter)
	if err != nil {
		h.failure(w, r, err)
		return
	}
	if items == nil {
		items = []bundlesapp.Bundle{}
	}
	h.send(w, r, 200, struct {
		Items []bundlesapp.Bundle `json:"items"`
	}{Items: items})
}

func (h *handler) serveBundleAddToCart(ctx context.Context, w http.ResponseWriter, r *http.Request, owner string) {
	rest, ok := strings.CutPrefix(r.URL.Path, "/v1/bundles/")
	if !ok {
		h.fail(w, r, 404, "not_found")
		return
	}
	code, hasCart := strings.CutSuffix(rest, "/cart")
	if !hasCart || !bundlesdomain.ValidCode(code) || !emptyBody(w, r) {
		h.fail(w, r, 400, "invalid_request")
		return
	}
	b, err := h.bundles.Get(ctx, code)
	if err != nil {
		h.failure(w, r, err)
		return
	}
	if !b.AllInStock {
		h.fail(w, r, http.StatusConflict, "stale_cart")
		return
	}
	additions := make(map[string]int, len(b.Items))
	for _, item := range b.Items {
		additions[item.SKU] = 1
	}
	state, err := h.cart.Merge(ctx, owner, additions)
	if err != nil {
		h.failure(w, r, err)
		return
	}
	h.cartResponse(w, r, state)
}

func (h *handler) serveWishlists(ctx context.Context, w http.ResponseWriter, r *http.Request, owner string) {
	path := r.URL.Path
	if path == "/v1/wishlists" {
		switch r.Method {
		case http.MethodGet:
			if h.wishlists == nil {
				h.fail(w, r, http.StatusServiceUnavailable, "unavailable")
				return
			}
			items, err := h.wishlists.List(ctx, owner)
			if err != nil {
				h.failure(w, r, err)
				return
			}
			if items == nil {
				items = []wishlistsapp.Wishlist{}
			}
			h.send(w, r, 200, struct {
				Items []wishlistsapp.Wishlist `json:"items"`
			}{Items: items})
			return
		case http.MethodPost:
			var body struct {
				Name string `json:"name"`
			}
			if !decode(w, r, &body, "name") {
				h.fail(w, r, 400, "invalid_request")
				return
			}
			if _, err := wishlistsdomain.NormalizeName(body.Name); err != nil {
				h.fail(w, r, 400, "invalid_request")
				return
			}
			if h.wishlists == nil {
				h.fail(w, r, http.StatusServiceUnavailable, "unavailable")
				return
			}
			wl, err := h.wishlists.Create(ctx, owner, body.Name)
			if err != nil {
				h.failure(w, r, err)
				return
			}
			h.send(w, r, http.StatusCreated, wl)
			return
		default:
			h.fail(w, r, 404, "not_found")
			return
		}
	}

	rest, ok := strings.CutPrefix(path, "/v1/wishlists/")
	if !ok {
		h.fail(w, r, 404, "not_found")
		return
	}
	parts := strings.Split(rest, "/")
	switch len(parts) {
	case 1:
		id := parts[0]
		if !wishlistsdomain.ValidID(id) {
			h.fail(w, r, 404, "not_found")
			return
		}
		if r.Method == http.MethodDelete {
			if !emptyBody(w, r) {
				h.fail(w, r, 400, "invalid_request")
				return
			}
			if h.wishlists == nil {
				h.fail(w, r, http.StatusServiceUnavailable, "unavailable")
				return
			}
			if err := h.wishlists.Delete(ctx, owner, id); err != nil {
				h.failure(w, r, err)
				return
			}
			h.send(w, r, 200, struct {
				Removed bool `json:"removed"`
			}{Removed: true})
			return
		}
	case 2:
		id, action := parts[0], parts[1]
		if action == "cart" && r.Method == http.MethodPost {
			if !wishlistsdomain.ValidID(id) {
				h.fail(w, r, 404, "not_found")
				return
			}
			if !emptyBody(w, r) {
				h.fail(w, r, 400, "invalid_request")
				return
			}
			if h.wishlists == nil {
				h.fail(w, r, http.StatusServiceUnavailable, "unavailable")
				return
			}
			wl, err := h.wishlists.Get(ctx, owner, id)
			if err != nil {
				h.failure(w, r, err)
				return
			}
			additions := make(map[string]int, len(wl.Items))
			for _, item := range wl.Items {
				if item.AvailableQty > 0 {
					additions[item.SKU] = 1
				}
			}
			if len(additions) == 0 {
				h.failure(w, r, wishlistsdomain.ErrNoInStockItems)
				return
			}
			state, err := h.cart.Merge(ctx, owner, additions)
			if err != nil {
				h.failure(w, r, err)
				return
			}
			h.cartResponse(w, r, state)
			return
		}
	case 3:
		id, seg, sku := parts[0], parts[1], parts[2]
		if seg == "items" {
			if !wishlistsdomain.ValidID(id) || !orders.ValidSKU(sku) {
				h.fail(w, r, 400, "invalid_request")
				return
			}
			switch r.Method {
			case http.MethodPut:
				if !emptyBody(w, r) {
					h.fail(w, r, 400, "invalid_request")
					return
				}
				if h.wishlists == nil {
					h.fail(w, r, http.StatusServiceUnavailable, "unavailable")
					return
				}
				wl, created, err := h.wishlists.AddItem(ctx, owner, id, sku)
				if err != nil {
					h.failure(w, r, err)
					return
				}
				status := http.StatusOK
				if created {
					status = http.StatusCreated
				}
				h.send(w, r, status, wl)
				return
			case http.MethodDelete:
				if !emptyBody(w, r) {
					h.fail(w, r, 400, "invalid_request")
					return
				}
				if h.wishlists == nil {
					h.fail(w, r, http.StatusServiceUnavailable, "unavailable")
					return
				}
				if err := h.wishlists.RemoveItem(ctx, owner, id, sku); err != nil {
					h.failure(w, r, err)
					return
				}
				h.send(w, r, 200, struct {
					Removed bool `json:"removed"`
				}{Removed: true})
				return
			}
		}
	}
	h.fail(w, r, 404, "not_found")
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
			h.failure(w, r, err)
			return
		}
		for _, sku := range skus {
			p, ok := products[sku]
			qty := state.Items[sku]
			if !ok || qty < 1 || qty > cart.MaxQuantity || p.PriceCents < 0 || p.PriceCents > (math.MaxInt64-total)/int64(qty) {
				h.fail(w, r, 409, "stale_cart")
				return
			}
			lines = append(lines, orders.Line{SKU: sku, Name: p.Name, Quantity: qty, UnitPriceCents: p.PriceCents})
			total += p.PriceCents * int64(qty)
		}
	}
	h.send(w, r, 200, struct {
		Revision   string        `json:"revision"`
		Items      []orders.Line `json:"items"`
		TotalCents int64         `json:"totalCents"`
		Currency   string        `json:"currency"`
	}{Revision: state.Revision, Items: lines, TotalCents: total, Currency: "USD"})
}
