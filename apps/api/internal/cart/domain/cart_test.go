package domain_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/cart/domain"
)

func TestBasketSet(t *testing.T) {
	t.Parallel()

	t.Run("sets, detects no-op, and removes at zero", func(t *testing.T) {
		t.Parallel()
		b := domain.NewBasket("", nil)

		changed, err := b.Set("GPU-4060", 2)
		if err != nil || !changed || b.Items["GPU-4060"] != 2 {
			t.Fatalf("Set(2): changed=%v err=%v items=%v", changed, err, b.Items)
		}
		changed, err = b.Set("GPU-4060", 2)
		if err != nil || changed {
			t.Fatalf("no-op Set(2): changed=%v err=%v", changed, err)
		}
		changed, err = b.Set("GPU-4060", 0)
		if err != nil || !changed || len(b.Items) != 0 {
			t.Fatalf("Set(0): changed=%v err=%v items=%v", changed, err, b.Items)
		}
	})

	t.Run("enforces quantity and max items bounds", func(t *testing.T) {
		t.Parallel()
		b := domain.NewBasket("", nil)

		if _, err := b.Set("GPU-4060", -1); !errors.Is(err, domain.ErrLimit) {
			t.Fatalf("negative qty: expected ErrLimit, got %v", err)
		}
		if _, err := b.Set("GPU-4060", domain.MaxQuantity+1); !errors.Is(err, domain.ErrLimit) {
			t.Fatalf("excess qty: expected ErrLimit, got %v", err)
		}
		for i := range domain.MaxItems {
			if _, err := b.Set(fmt.Sprintf("SKU-%02d", i), 1); err != nil {
				t.Fatalf("item %d failed: %v", i, err)
			}
		}
		if _, err := b.Set("SKU-OVERFLOW", 1); !errors.Is(err, domain.ErrLimit) {
			t.Fatalf("max items overflow: expected ErrLimit, got %v", err)
		}
	})
}

func TestBasketMergeAndValidateItems(t *testing.T) {
	t.Parallel()

	b := domain.NewBasket("rev", map[string]int{"CPU-7600": 3, "RAM-32G": 1})
	changed, err := b.Merge(map[string]int{"CPU-7600": 1, "RAM-32G": 2, "GPU-4060": 1})
	if err != nil || !changed {
		t.Fatalf("Merge: changed=%v err=%v", changed, err)
	}
	if b.Items["CPU-7600"] != 3 || b.Items["RAM-32G"] != 2 || b.Items["GPU-4060"] != 1 {
		t.Fatalf("unexpected merged basket: %v", b.Items)
	}

	changed, err = b.Merge(map[string]int{"CPU-7600": 2})
	if err != nil || changed {
		t.Fatalf("non-increasing merge should be no-op: changed=%v err=%v", changed, err)
	}

	if err := domain.ValidateItems(b.Items); err != nil {
		t.Fatalf("expected valid items, got %v", err)
	}
	if err := domain.ValidateItems(map[string]int{"bad sku": 1}); !errors.Is(err, domain.ErrLimit) {
		t.Fatalf("invalid sku: expected ErrLimit, got %v", err)
	}
	if err := domain.ValidateItems(map[string]int{}); !errors.Is(err, domain.ErrLimit) {
		t.Fatalf("empty items: expected ErrLimit, got %v", err)
	}
}
