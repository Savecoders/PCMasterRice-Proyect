package domain_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/waitlist/domain"
)

func TestValidateSubscriptionRequest(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		owner string
		sku   string
		want  error
	}{
		{name: "valid demo owner and sku", owner: "demo-shopper", sku: "GPU-4070", want: nil},
		{name: "valid social owner", owner: "google:12345", sku: "PSU-750", want: nil},
		{name: "empty owner", owner: "", sku: "GPU-4070", want: domain.ErrInvalidRequest},
		{name: "whitespace owner", owner: "demo shopper", sku: "GPU-4070", want: domain.ErrInvalidRequest},
		{name: "control char owner", owner: "demo\nshopper", sku: "GPU-4070", want: domain.ErrInvalidRequest},
		{name: "oversize owner", owner: strings.Repeat("a", 129), sku: "GPU-4070", want: domain.ErrInvalidRequest},
		{name: "lowercase sku rejected", owner: "demo-shopper", sku: "gpu-4070", want: domain.ErrInvalidRequest},
		{name: "empty sku rejected", owner: "demo-shopper", sku: "", want: domain.ErrInvalidRequest},
		{name: "oversize sku rejected", owner: "demo-shopper", sku: strings.Repeat("A", 41), want: domain.ErrInvalidRequest},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := domain.ValidateSubscriptionRequest(tc.owner, tc.sku)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}
