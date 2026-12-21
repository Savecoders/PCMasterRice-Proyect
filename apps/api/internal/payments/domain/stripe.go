// Package domain implements pure Stripe webhook HMAC-SHA256 signature verification
// and Ecuador SRI billing document validation with zero infrastructure imports.
package domain

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const MaxWebhookAge = 5 * time.Minute

var (
	ErrInvalidRequest   = errors.New("payments: invalid request")
	ErrInvalidSignature = errors.New("payments: invalid webhook signature")
	ErrNotFound         = errors.New("payments: order not found")
	ErrInvalidState     = errors.New("payments: order cannot initiate payment")
)

func ValidBillingDocType(docType string) bool {
	return docType == "CONSUMIDOR_FINAL" || docType == "RUC" || docType == "CEDULA"
}

// ValidateRedirectURL enforces exact scheme+host origin matching against the configured
// storefront origin and rejects control characters, userinfo, or foreign hosts.
func ValidateRedirectURL(raw, allowedOrigin string) error {
	if raw == "" || allowedOrigin == "" {
		return ErrInvalidRequest
	}
	if strings.IndexFunc(raw, func(r rune) bool { return r < 0x20 || r == 0x7f }) >= 0 {
		return ErrInvalidRequest
	}
	target, err := url.Parse(raw)
	if err != nil || target.User != nil || target.Host == "" {
		return ErrInvalidRequest
	}
	if target.Scheme != "http" && target.Scheme != "https" {
		return ErrInvalidRequest
	}
	allowed, err := url.Parse(allowedOrigin)
	if err != nil || allowed.User != nil || allowed.Host == "" {
		return ErrInvalidRequest
	}
	if !strings.EqualFold(target.Scheme, allowed.Scheme) || !strings.EqualFold(target.Host, allowed.Host) {
		return ErrInvalidRequest
	}
	return nil
}

// ComputeStripeSignature builds a standard Stripe v1 HMAC-SHA256 signature header.
func ComputeStripeSignature(secret string, ts time.Time, payload []byte) string {
	unix := strconv.FormatInt(ts.UTC().Unix(), 10)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(unix))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write(payload)
	sig := hex.EncodeToString(mac.Sum(nil))
	return fmt.Sprintf("t=%s,v1=%s", unix, sig)
}

// VerifyStripeSignature validates a Stripe-Signature header in constant time
// and rejects timestamps outside the replay tolerance window.
func VerifyStripeSignature(secret, header string, payload []byte, now time.Time) error {
	if len(secret) < 16 || strings.TrimSpace(header) == "" {
		return ErrInvalidSignature
	}
	var (
		tsRaw string
		sigs  []string
	)
	for part := range strings.SplitSeq(header, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			continue
		}
		switch k {
		case "t":
			tsRaw = v
		case "v1":
			sigs = append(sigs, v)
		}
	}
	if tsRaw == "" || len(sigs) == 0 {
		return ErrInvalidSignature
	}
	tsSec, err := strconv.ParseInt(tsRaw, 10, 64)
	if err != nil || tsSec <= 0 {
		return ErrInvalidSignature
	}
	delta := now.UTC().Sub(time.Unix(tsSec, 0).UTC())
	if delta < -MaxWebhookAge || delta > MaxWebhookAge {
		return ErrInvalidSignature
	}

	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(tsRaw))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write(payload)
	expected := mac.Sum(nil)

	for _, candidateHex := range sigs {
		candidate, err := hex.DecodeString(candidateHex)
		if err != nil {
			continue
		}
		if hmac.Equal(candidate, expected) {
			return nil
		}
	}
	return ErrInvalidSignature
}
