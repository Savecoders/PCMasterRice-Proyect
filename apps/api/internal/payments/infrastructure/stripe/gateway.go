// Package stripe implements the PaymentGateway port for hosted Stripe Checkout and Refunds,
// with a deterministic sandbox adapter when running without live Stripe API credentials.
package stripe

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	app "github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/payments/application"
)

type HTTPAdapter struct {
	secretKey string
	baseURL   string
	client    *http.Client
}

var _ app.Gateway = (*HTTPAdapter)(nil)

func NewHTTPAdapter(secretKey string) *HTTPAdapter {
	return &HTTPAdapter{
		secretKey: secretKey,
		baseURL:   "https://api.stripe.com",
		client:    &http.Client{Timeout: 8 * time.Second},
	}
}

func (a *HTTPAdapter) CreateCheckoutSession(
	ctx context.Context,
	order app.PayableOrder,
	successURL, cancelURL string,
) (app.CheckoutSession, error) {
	form := url.Values{}
	form.Set("mode", "payment")
	form.Set("client_reference_id", order.ID)
	form.Set("metadata[order_id]", order.ID)
	form.Set("metadata[billing_doc_type]", order.BillingDocType)
	form.Set("success_url", successURL)
	form.Set("cancel_url", cancelURL)
	for i, item := range order.Items {
		prefix := fmt.Sprintf("line_items[%d]", i)
		form.Set(prefix+"[price_data][currency]", "usd")
		form.Set(prefix+"[price_data][unit_amount]", strconv.FormatInt(item.UnitPriceCents, 10))
		name := item.Name
		if name == "" {
			name = item.SKU
		}
		form.Set(prefix+"[price_data][product_data][name]", name)
		form.Set(prefix+"[quantity]", strconv.Itoa(item.Quantity))
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		a.baseURL+"/v1/checkout/sessions",
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		return app.CheckoutSession{}, err
	}
	req.Header.Set("Authorization", "Bearer "+a.secretKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Idempotency-Key", "checkout-session-"+order.ID)

	resp, err := a.client.Do(req)
	if err != nil {
		return app.CheckoutSession{}, fmt.Errorf("stripe create session: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return app.CheckoutSession{}, fmt.Errorf("stripe create session status %d", resp.StatusCode)
	}
	var body struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || body.ID == "" || body.URL == "" {
		return app.CheckoutSession{}, fmt.Errorf("stripe invalid session response")
	}
	return app.CheckoutSession{SessionID: body.ID, CheckoutURL: body.URL}, nil
}

func (a *HTTPAdapter) Refund(
	ctx context.Context,
	paymentIntentID, orderID string,
	amountCents int64,
) (string, error) {
	form := url.Values{}
	form.Set("payment_intent", paymentIntentID)
	if amountCents > 0 {
		form.Set("amount", strconv.FormatInt(amountCents, 10))
	}
	form.Set("reason", "requested_by_customer")

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		a.baseURL+"/v1/refunds",
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+a.secretKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Idempotency-Key", "saga-refund-"+orderID)

	resp, err := a.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("stripe refund: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("stripe refund status %d", resp.StatusCode)
	}
	var body struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || body.ID == "" {
		return "", fmt.Errorf("stripe invalid refund response")
	}
	return body.ID, nil
}

// SandboxAdapter provides deterministic hosted checkout session URLs and refund IDs
// for local Phase 4/5 integration tests without hitting external Stripe endpoints.
type SandboxAdapter struct {
	publicBaseURL string
}

var _ app.Gateway = (*SandboxAdapter)(nil)

func NewSandboxAdapter(publicBaseURL string) *SandboxAdapter {
	return &SandboxAdapter{publicBaseURL: strings.TrimRight(publicBaseURL, "/")}
}

func (s *SandboxAdapter) CreateCheckoutSession(
	_ context.Context,
	order app.PayableOrder,
	successURL, _ string,
) (app.CheckoutSession, error) {
	id := "cs_sandbox_" + strings.ReplaceAll(order.ID, "-", "")[:16]
	target := successURL
	if target == "" {
		target = s.publicBaseURL + "/orders/" + order.ID
	}
	return app.CheckoutSession{
		SessionID:   id,
		CheckoutURL: target,
	}, nil
}

func (s *SandboxAdapter) Refund(
	_ context.Context,
	_, orderID string,
	_ int64,
) (string, error) {
	return "re_sandbox_" + strings.ReplaceAll(orderID, "-", "")[:16], nil
}
