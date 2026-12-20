// Package domain defines pure saved-wishlist invariants and errors
// with zero infrastructure, transport, or serialization dependencies.
package domain

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// MaxListsPerOwner bounds the number of named wishlists per account.
	MaxListsPerOwner = 10
	// MaxItemsPerList bounds the number of SKUs per wishlist.
	MaxItemsPerList = 20
	// MaxNameRunes bounds the normalized length of a wishlist title.
	MaxNameRunes = 60
	maxOwnerLen  = 128
)

var (
	ErrInvalidRequest = errors.New("wishlists: invalid request")
	ErrNotFound       = errors.New("wishlists: wishlist or item not found")
	ErrDuplicateName  = errors.New("wishlists: list name already exists")
	ErrLimit          = errors.New("wishlists: limit reached")
	ErrNoInStockItems = errors.New("wishlists: no in-stock items to add")

	uuidPattern = regexp.MustCompile(`^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$`)
	skuPattern  = regexp.MustCompile(`^[A-Z0-9-]{1,40}$`)
)

// ValidID reports whether id is a canonical UUID string.
func ValidID(id string) bool { return uuidPattern.MatchString(id) }

// ValidSKU reports whether sku conforms to the canonical storefront SKU format.
func ValidSKU(sku string) bool { return skuPattern.MatchString(sku) }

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

// NormalizeName trims and collapses whitespace and validates printable length bounds.
func NormalizeName(raw string) (string, error) {
	if !utf8.ValidString(raw) {
		return "", ErrInvalidRequest
	}
	for _, r := range raw {
		if unicode.IsControl(r) {
			return "", ErrInvalidRequest
		}
	}
	cleaned := strings.Join(strings.Fields(raw), " ")
	n := utf8.RuneCountInString(cleaned)
	if n == 0 || n > MaxNameRunes {
		return "", ErrInvalidRequest
	}
	return cleaned, nil
}
