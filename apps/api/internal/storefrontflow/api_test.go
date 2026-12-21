package storefrontflow_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type response struct {
	status int
	header http.Header
	body   []byte
}

type summary struct {
	ID         string `json:"id"`
	Status     string `json:"status"`
	Revision   string `json:"revision"`
	TotalCents int64  `json:"totalCents"`
	Currency   string `json:"currency"`
	Items      []struct {
		SKU        string `json:"sku"`
		Quantity   int    `json:"quantity"`
		PriceCents int64  `json:"unitPriceCents"`
	} `json:"items"`
}

func TestStorefrontAPI(t *testing.T) {
	base := os.Getenv("COMMERCE_TEST_HTTP_URL")
	if testing.Short() || base == "" {
		t.Skip("use the disposable storefront demo runner")
	}
	u, err := url.Parse(base)
	if err != nil || u.Scheme != "http" || u.Hostname() != "127.0.0.1" || u.Port() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" {
		t.Fatal("test endpoint must be disposable loopback HTTP")
	}
	client := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	buyer := credential(t, "demo-shopper")
	other := credential(t, "demo-other")
	call := func(method, path, token string, input any) (response, error) {
		var body io.Reader
		if input != nil {
			encoded, encodeErr := json.Marshal(input)
			if encodeErr != nil {
				return response{}, encodeErr
			}
			body = bytes.NewReader(encoded)
		}
		req, requestErr := http.NewRequestWithContext(t.Context(), method, base+path, body)
		if requestErr != nil {
			return response{}, requestErr
		}
		if input != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res, requestErr := client.Do(req)
		if requestErr != nil {
			return response{}, requestErr
		}
		defer func() { _ = res.Body.Close() }()
		data, readErr := io.ReadAll(io.LimitReader(res.Body, 64<<10))
		return response{res.StatusCode, res.Header, data}, readErr
	}
	check := func(method, path, token string, payload any, status int) response {
		t.Helper()
		res, err := call(method, path, token, payload)
		if err != nil || res.status != status {
			t.Fatalf("%s %s: status=%d body=%s error=%v, want %d", method, path, res.status, res.body, err, status)
		}
		if token != "" && res.header.Get("Cache-Control") != "no-store" {
			t.Fatalf("private response can be cached: %q", res.header.Get("Cache-Control"))
		}
		return res
	}

	listed := check("GET", "/v1/catalog?q=rtx&category=Tarjetas+gr%C3%A1ficas&available=true", "", nil, 200)
	var listing struct {
		Items []struct{ SKU string }
	}
	if err := json.Unmarshal(listed.body, &listing); err != nil || len(listing.Items) != 1 || listing.Items[0].SKU != "GPU-4060" {
		t.Fatalf("catalog filters: %s (%v)", listed.body, err)
	}
	detail := check("GET", "/v1/catalog/GPU-4070", "", nil, 200)
	var product struct {
		Brand        string            `json:"brand"`
		RestockETA   *string           `json:"restockEta"`
		Alternatives []string          `json:"alternatives"`
		Specs        map[string]string `json:"specs"`
	}
	if err := json.Unmarshal(detail.body, &product); err != nil || product.Brand != "Gigabyte" || product.RestockETA == nil || len(product.Alternatives) != 1 || product.Alternatives[0] != "GPU-4060" || product.Specs["vram"] == "" {
		t.Fatalf("expected ETA, brand, specs, and alternative: %s (%v)", detail.body, err)
	}
	faceted := check("GET", "/v1/catalog?brand=HyperX&sort=price_asc&minPrice=10000&maxPrice=20000", "", nil, 200)
	var facetedRes struct {
		Items  []struct{ SKU string } `json:"items"`
		Brands []string               `json:"brands"`
	}
	if err := json.Unmarshal(faceted.body, &facetedRes); err != nil || len(facetedRes.Items) != 1 || facetedRes.Items[0].SKU != "AUD-CLOUD3" || len(facetedRes.Brands) < 5 {
		t.Fatalf("catalog faceted filter: %s (%v)", faceted.body, err)
	}
	compared := check("GET", "/v1/catalog/compare?skus=GPU-4060,AUD-CLOUD3", "", nil, 200)
	var compareRes struct {
		Items []struct{ SKU string } `json:"items"`
	}
	if err := json.Unmarshal(compared.body, &compareRes); err != nil || len(compareRes.Items) != 2 || compareRes.Items[0].SKU != "GPU-4060" || compareRes.Items[1].SKU != "AUD-CLOUD3" {
		t.Fatalf("catalog compare order: %s (%v)", compared.body, err)
	}
	check("GET", "/v1/cart", "", nil, 401)
	check("PUT", "/v1/cart/GPU-4060", buyer, map[string]int{"quantity": 2, "priceCents": 1}, 400)
	assertEmpty(t, check("GET", "/v1/cart", buyer, nil, 200))
	var cart summary
	updated := check("PUT", "/v1/cart/GPU-4060", buyer, map[string]int{"quantity": 2}, 200)
	if err := json.Unmarshal(updated.body, &cart); err != nil || cart.TotalCents != 65800 || cart.Revision == "" || len(cart.Items) != 1 || cart.Items[0].Quantity != 2 {
		t.Fatalf("cart must be priced by Go: %s (%v)", updated.body, err)
	}
	if actual := check("GET", "/v1/cart", buyer, nil, 200); !bytes.Equal(actual.body, updated.body) {
		t.Fatalf("persisted quote drift: %s vs %s", actual.body, updated.body)
	}
	assertEmpty(t, check("GET", "/v1/cart", other, nil, 200))
	before := check("GET", "/v1/orders", buyer, nil, 200)
	check("POST", "/v1/orders", buyer, map[string]any{"revision": cart.Revision, "expectedTotalCents": 1}, 409)
	if after := check("GET", "/v1/orders", buyer, nil, 200); !bytes.Equal(before.body, after.body) {
		t.Fatal("rejected quote changed the order list")
	}

	type attempt struct {
		res response
		err error
	}
	outcomes := make(chan attempt, 2)
	quote := map[string]any{"revision": cart.Revision, "expectedTotalCents": cart.TotalCents}
	for range 2 {
		go func() { res, err := call("POST", "/v1/orders", buyer, quote); outcomes <- attempt{res, err} }()
	}
	var id string
	created := 0
	for range 2 {
		got := <-outcomes
		if got.err != nil || (got.res.status != 201 && got.res.status != 200) || got.res.header.Get("Cache-Control") != "no-store" {
			t.Fatalf("concurrent checkout: %d %s %v", got.res.status, got.res.body, got.err)
		}
		if got.res.status == 201 {
			created++
		}
		var order summary
		if err := json.Unmarshal(got.res.body, &order); err != nil || order.ID == "" || order.Status != "PAYMENT_PROCESSING" || order.TotalCents != cart.TotalCents || order.Currency != "USD" {
			t.Fatalf("expected a persisted unpaid quote: %s (%v)", got.res.body, err)
		}
		if id != "" && id != order.ID {
			t.Fatal("same cart revision produced two distinct orders")
		}
		id = order.ID
	}
	if created != 1 {
		t.Fatalf("%d orders created, want 1", created)
	}
	check("GET", "/v1/orders/"+id, buyer, nil, 200)
	check("GET", "/v1/orders/"+id, other, nil, 404)
	assertEmpty(t, check("GET", "/v1/cart", buyer, nil, 200))

	// Builder compatibility validation and atomic batch add-to-cart (isolated to demo-other).
	badBuild := map[string]any{
		"slots": map[string]string{
			"cpu":         "CPU-7600",
			"motherboard": "MB-B760M",
			"ram":         "RAM-32G",
			"gpu":         "GPU-4060",
			"psu":         "PSU-450",
		},
	}
	badEvalRes := check("POST", "/v1/builder/evaluate", "", badBuild, 200)
	var badEval struct {
		Compatible bool `json:"compatible"`
		Issues     []struct {
			Code         string                 `json:"code"`
			Alternatives []struct{ SKU string } `json:"alternatives"`
		} `json:"issues"`
	}
	if err := json.Unmarshal(badEvalRes.body, &badEval); err != nil || badEval.Compatible || len(badEval.Issues) < 3 {
		t.Fatalf("expected incompatible build report: %s (%v)", badEvalRes.body, err)
	}
	check("POST", "/v1/cart/batch", other, badBuild, 409)
	assertEmpty(t, check("GET", "/v1/cart", other, nil, 200))

	goodBuild := map[string]any{
		"slots": map[string]string{
			"cpu":         "CPU-7600",
			"motherboard": "MB-B650M",
			"ram":         "RAM-32G",
			"gpu":         "GPU-4060",
			"storage":     "SSD-1TB",
			"psu":         "PSU-650",
			"case":        "CASE-4000D",
		},
	}
	goodEvalRes := check("POST", "/v1/builder/evaluate", "", goodBuild, 200)
	var goodEval struct {
		Compatible          bool  `json:"compatible"`
		CompleteCore        bool  `json:"completeCore"`
		AllInStock          bool  `json:"allInStock"`
		TotalCents          int64 `json:"totalCents"`
		EstimatedWatts      int   `json:"estimatedWatts"`
		RecommendedPSUWatts int   `json:"recommendedPsuWatts"`
		SelectedPSUWatts    int   `json:"selectedPsuWatts"`
	}
	if err := json.Unmarshal(goodEvalRes.body, &goodEval); err != nil ||
		!goodEval.Compatible || !goodEval.CompleteCore || !goodEval.AllInStock ||
		goodEval.TotalCents != 109800 || goodEval.EstimatedWatts != 255 ||
		goodEval.RecommendedPSUWatts != 550 || goodEval.SelectedPSUWatts != 650 {
		t.Fatalf("unexpected valid build eval: %s (%v)", goodEvalRes.body, err)
	}
	firstBatch := check("POST", "/v1/cart/batch", other, goodBuild, 200)
	var otherCart summary
	if err := json.Unmarshal(firstBatch.body, &otherCart); err != nil || otherCart.TotalCents != 109800 || len(otherCart.Items) != 7 {
		t.Fatalf("batch cart add: %s (%v)", firstBatch.body, err)
	}
	// Repeating the identical build add must be idempotent (same revision & quantities).
	if secondBatch := check("POST", "/v1/cart/batch", other, goodBuild, 200); !bytes.Equal(firstBatch.body, secondBatch.body) {
		t.Fatalf("batch cart not idempotent: %s vs %s", firstBatch.body, secondBatch.body)
	}

	// FIFO restock waitlist: reject in-stock SKU, enforce idempotency and multi-account FIFO order.
	check("GET", "/v1/waitlist", "", nil, 401)
	check("PUT", "/v1/waitlist/GPU-4060", buyer, nil, 409)
	check("PUT", "/v1/waitlist/SKU-NOPE", buyer, nil, 404)
	type waitlistSub struct {
		SKU         string `json:"sku"`
		Status      string `json:"status"`
		Position    int    `json:"position"`
		QueueLength int    `json:"queueLength"`
		CreatedAt   string `json:"createdAt"`
	}
	sub1Res := check("PUT", "/v1/waitlist/GPU-4070", buyer, nil, 201)
	var sub1 waitlistSub
	if err := json.Unmarshal(sub1Res.body, &sub1); err != nil || sub1.SKU != "GPU-4070" || sub1.Status != "WAITING" || sub1.Position != 1 || sub1.QueueLength != 1 {
		t.Fatalf("waitlist subscribe buyer: %s (%v)", sub1Res.body, err)
	}
	replayRes := check("PUT", "/v1/waitlist/GPU-4070", buyer, nil, 200)
	var replay waitlistSub
	if err := json.Unmarshal(replayRes.body, &replay); err != nil || replay.Position != 1 || replay.CreatedAt != sub1.CreatedAt {
		t.Fatalf("waitlist idempotent replay drifted: %s vs %s", replayRes.body, sub1Res.body)
	}
	sub2Res := check("PUT", "/v1/waitlist/GPU-4070", other, nil, 201)
	var sub2 waitlistSub
	if err := json.Unmarshal(sub2Res.body, &sub2); err != nil || sub2.Position != 2 || sub2.QueueLength != 2 {
		t.Fatalf("waitlist FIFO second buyer: %s (%v)", sub2Res.body, err)
	}
	listRes := check("GET", "/v1/waitlist", buyer, nil, 200)
	var listBody struct {
		Items []waitlistSub `json:"items"`
	}
	if err := json.Unmarshal(listRes.body, &listBody); err != nil || len(listBody.Items) != 1 || listBody.Items[0].Position != 1 || listBody.Items[0].QueueLength != 2 {
		t.Fatalf("waitlist list buyer: %s (%v)", listRes.body, err)
	}
	check("DELETE", "/v1/waitlist/GPU-4070", buyer, nil, 200)
	check("DELETE", "/v1/waitlist/GPU-4070", buyer, nil, 404)
	promotedRes := check("GET", "/v1/waitlist/GPU-4070", other, nil, 200)
	var promoted waitlistSub
	if err := json.Unmarshal(promotedRes.body, &promoted); err != nil || promoted.Position != 1 || promoted.QueueLength != 1 {
		t.Fatalf("waitlist FIFO promotion: %s (%v)", promotedRes.body, err)
	}
	check("DELETE", "/v1/waitlist/GPU-4070", other, nil, 200)

	// Server-priced bundles and authenticated saved wishlists with account isolation.
	bundlesRes := check("GET", "/v1/bundles?sku=CPU-7600", "", nil, 200)
	var bundlesBody struct {
		Items []struct {
			Code              string `json:"code"`
			RegularTotalCents int64  `json:"regularTotalCents"`
			BundleTotalCents  int64  `json:"bundleTotalCents"`
			AllInStock        bool   `json:"allInStock"`
		} `json:"items"`
	}
	if err := json.Unmarshal(bundlesRes.body, &bundlesBody); err != nil || len(bundlesBody.Items) != 1 ||
		bundlesBody.Items[0].Code != "BUNDLE-AM5-CORE" || bundlesBody.Items[0].RegularTotalCents != 47700 ||
		bundlesBody.Items[0].BundleTotalCents != 45315 || !bundlesBody.Items[0].AllInStock {
		t.Fatalf("unexpected bundles response: %s (%v)", bundlesRes.body, err)
	}

	check("GET", "/v1/wishlists", "", nil, 401)
	createdWL := check("POST", "/v1/wishlists", buyer, map[string]string{"name": "Setup oficina"}, 201)
	var wl struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		TotalCents int64  `json:"totalCents"`
	}
	if err := json.Unmarshal(createdWL.body, &wl); err != nil || wl.ID == "" || wl.Name != "Setup oficina" {
		t.Fatalf("create wishlist: %s (%v)", createdWL.body, err)
	}
	check("POST", "/v1/wishlists", buyer, map[string]string{"name": "setup oficina"}, 409)
	check("PUT", "/v1/wishlists/"+wl.ID+"/items/AUD-CLOUD3", buyer, nil, 201)
	check("PUT", "/v1/wishlists/"+wl.ID+"/items/AUD-CLOUD3", buyer, nil, 200)
	check("PUT", "/v1/wishlists/"+wl.ID+"/items/KEY-K65", other, nil, 404)
	check("DELETE", "/v1/wishlists/"+wl.ID, other, nil, 404)
	wlCartRes := check("POST", "/v1/wishlists/"+wl.ID+"/cart", buyer, nil, 200)
	var wlCart summary
	if err := json.Unmarshal(wlCartRes.body, &wlCart); err != nil || wlCart.TotalCents != 14900 {
		t.Fatalf("wishlist to cart: %s (%v)", wlCartRes.body, err)
	}
	check("PUT", "/v1/cart/AUD-CLOUD3", buyer, map[string]int{"quantity": 0}, 200)
	check("DELETE", "/v1/wishlists/"+wl.ID, buyer, nil, 200)

	// Ecuador shipping/warranty estimator and verified-buyer reviews (CONFIRMED orders only).
	shipRes := check("GET", "/v1/shipping/estimate?zone=guayaquil_urban&subtotalCents=14900", "", nil, 200)
	var shipBody struct {
		Estimate struct {
			CostCents      int64 `json:"costCents"`
			WarrantyMonths int   `json:"warrantyMonths"`
		} `json:"estimate"`
	}
	if err := json.Unmarshal(shipRes.body, &shipBody); err != nil || shipBody.Estimate.CostCents != 400 || shipBody.Estimate.WarrantyMonths != 12 {
		t.Fatalf("shipping estimate: %s (%v)", shipRes.body, err)
	}

	// Zero seeded reviews; buyer has CONFIRMED order for RAM-32G, NOT for GPU-4060; other has none.
	commEmpty := check("GET", "/v1/catalog/RAM-32G/community", buyer, nil, 200)
	var comm struct {
		ReviewCount       int  `json:"reviewCount"`
		ViewerCanReview   bool `json:"viewerCanReview"`
		ViewerHasReviewed bool `json:"viewerHasReviewed"`
	}
	if err := json.Unmarshal(commEmpty.body, &comm); err != nil || comm.ReviewCount != 0 || !comm.ViewerCanReview || comm.ViewerHasReviewed {
		t.Fatalf("expected empty verified eligibility for demo-shopper on RAM-32G: %s (%v)", commEmpty.body, err)
	}
	check("POST", "/v1/catalog/GPU-4060/reviews", buyer, map[string]any{"rating": 5, "title": "No comprada", "body": "Debe rechazarse"}, 403)
	check("POST", "/v1/catalog/RAM-32G/reviews", other, map[string]any{"rating": 5, "title": "Ajeno", "body": "Debe rechazarse"}, 403)
	check("POST", "/v1/catalog/RAM-32G/reviews", buyer, map[string]any{"rating": 5, "title": "Estable con EXPO", "body": "Arrancó a 5600 MT/s con perfil EXPO sin ajustes extra."}, 201)
	check("POST", "/v1/catalog/RAM-32G/reviews", buyer, map[string]any{"rating": 4, "title": "Duplicada", "body": "Debe rechazarse"}, 409)
	check("DELETE", "/v1/catalog/RAM-32G/reviews", other, nil, 404)
	check("DELETE", "/v1/catalog/RAM-32G/reviews", buyer, nil, 200)
	check("DELETE", "/v1/catalog/RAM-32G/reviews", buyer, nil, 404)
	check("POST", "/v1/catalog/GPU-4060/questions", other, map[string]any{"question": "¿Incluye adaptador de corriente PCIe?"}, 201)
}

func credential(t *testing.T, subject string) string {
	t.Helper()
	secret := os.Getenv("COMMERCE_API_SECRET")
	if len(secret) < 32 {
		t.Fatal("need the disposable storefront runner")
	}
	now := time.Now()
	claims := jwt.RegisteredClaims{Issuer: "pcmasterpiece-web", Audience: jwt.ClaimStrings{"pcmasterpiece-api"}, Subject: subject,
		IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute))}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func assertEmpty(t *testing.T, r response) {
	t.Helper()
	var cart summary
	if err := json.Unmarshal(r.body, &cart); err != nil || cart.Items == nil || len(cart.Items) != 0 || cart.TotalCents != 0 {
		t.Fatalf("expected empty cart: %s (%v)", r.body, err)
	}
}
