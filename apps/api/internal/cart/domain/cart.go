// Package domain enforces pure shopping-cart aggregate invariants with zero
// infrastructure, Redis, or serialization dependencies.
package domain

import (
	"errors"
	"maps"
	"regexp"
)

const (
	MaxQuantity = 10
	MaxItems    = 24
)

var (
	ErrConflict = errors.New("cart revision conflict")
	ErrLimit    = errors.New("cart limit exceeded")
	skuPattern  = regexp.MustCompile(`^[A-Z0-9-]{1,40}$`)
)

// Basket is the pure shopping-cart aggregate holding an owner's revisioned items.
type Basket struct {
	Revision string
	Items    map[string]int
}

// NewBasket constructs a Basket with a non-nil defensive copy of items.
func NewBasket(revision string, items map[string]int) Basket {
	cloned := make(map[string]int, len(items))
	maps.Copy(cloned, items)
	return Basket{
		Revision: revision,
		Items:    cloned,
	}
}

// ValidSKU reports whether sku matches the canonical storefront SKU format.
func ValidSKU(sku string) bool {
	return skuPattern.MatchString(sku)
}

// Set updates one SKU line quantity, deleting the line when qty is 0.
// It returns changed=false when the basket already matches qty.
func (b *Basket) Set(sku string, qty int) (bool, error) {
	if sku == "" || qty < 0 || qty > MaxQuantity {
		return false, ErrLimit
	}
	if b.Items == nil {
		b.Items = make(map[string]int)
	}
	old := b.Items[sku]
	if qty == old {
		return false, nil
	}
	if qty > 0 && old == 0 && len(b.Items) >= MaxItems {
		return false, ErrLimit
	}
	if qty == 0 {
		delete(b.Items, sku)
	} else {
		b.Items[sku] = qty
	}
	return true, nil
}

// Merge ensures every SKU in additions is present with at least the requested
// quantity without removing unrelated items or lowering higher existing counts.
func (b *Basket) Merge(additions map[string]int) (bool, error) {
	if len(additions) == 0 || len(additions) > MaxItems {
		return false, ErrLimit
	}
	for sku, qty := range additions {
		if sku == "" || qty < 1 || qty > MaxQuantity {
			return false, ErrLimit
		}
	}
	if b.Items == nil {
		b.Items = make(map[string]int)
	}
	added := 0
	for sku := range additions {
		if b.Items[sku] == 0 {
			added++
		}
	}
	if len(b.Items)+added > MaxItems {
		return false, ErrLimit
	}
	changed := false
	for sku, qty := range additions {
		if b.Items[sku] < qty {
			b.Items[sku] = qty
			changed = true
		}
	}
	return changed, nil
}

// ValidateItems enforces non-empty basket size, valid SKUs, and quantity bounds.
func ValidateItems(items map[string]int) error {
	if len(items) == 0 || len(items) > MaxItems {
		return ErrLimit
	}
	for sku, qty := range items {
		if !ValidSKU(sku) || qty < 1 || qty > MaxQuantity {
			return ErrLimit
		}
	}
	return nil
}
