// Package domain defines pure FIFO restock waitlist invariants and errors
// with zero infrastructure, transport, or serialization dependencies.
package domain

import (
	"errors"
	"regexp"
	"time"
	"unicode"
)

// Status represents the lifecycle state of a restock waitlist reservation.
type Status string

const (
	StatusWaiting   Status = "WAITING"
	StatusNotified  Status = "NOTIFIED"
	StatusCancelled Status = "CANCELLED"
)

// MaxActivePerOwner bounds active FIFO subscriptions per authenticated account.
const MaxActivePerOwner = 20

const maxOwnerLen = 128

var (
	// ErrAlreadyInStock indicates the product currently has sellable inventory.
	ErrAlreadyInStock = errors.New("waitlist: product is already in stock")
	// ErrNotFound indicates no active waitlist entry exists for the caller and SKU.
	ErrNotFound = errors.New("waitlist: entry not found")
	// ErrLimit indicates the account reached MaxActivePerOwner active entries.
	ErrLimit = errors.New("waitlist: active subscription limit reached")
	// ErrInvalidRequest indicates a malformed owner identifier or SKU.
	ErrInvalidRequest = errors.New("waitlist: invalid request")

	skuPattern = regexp.MustCompile(`^[A-Z0-9-]{1,40}$`)
)

// Entry captures a single validated FIFO waitlist subscription in the domain.
type Entry struct {
	ID          int64
	SKU         string
	OwnerID     string
	Status      Status
	Position    int
	QueueLength int
	CreatedAt   time.Time
}

// ValidSKU reports whether sku conforms to the canonical storefront SKU format.
func ValidSKU(sku string) bool {
	return skuPattern.MatchString(sku)
}

// ValidOwner reports whether owner is a printable non-empty subject identifier.
func ValidOwner(owner string) bool {
	if owner == "" || len(owner) > maxOwnerLen {
		return false
	}
	for _, r := range owner {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

// ValidateSubscriptionRequest enforces owner and SKU invariants before persistence.
func ValidateSubscriptionRequest(owner, sku string) error {
	if !ValidOwner(owner) || !ValidSKU(sku) {
		return ErrInvalidRequest
	}
	return nil
}
