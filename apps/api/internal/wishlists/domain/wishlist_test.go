package domain_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/wishlists/domain"
)

func TestNormalizeName(t *testing.T) {
	t.Parallel()
	got, err := domain.NormalizeName("  Setup   oficina  2026 ")
	if err != nil || got != "Setup oficina 2026" {
		t.Fatalf("got %q (%v)", got, err)
	}
	for _, bad := range []string{"", "   ", "bad\nname", strings.Repeat("a", 61)} {
		if _, err := domain.NormalizeName(bad); !errors.Is(err, domain.ErrInvalidRequest) {
			t.Fatalf("expected ErrInvalidRequest for %q, got %v", bad, err)
		}
	}
}
