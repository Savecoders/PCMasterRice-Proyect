package domain_test

import (
	"errors"
	"testing"

	"github.com/Savecoders/PCMasterRice-Proyect/apps/api/internal/reviews/domain"
)

func TestValidateInputs(t *testing.T) {
	t.Parallel()
	title, body, err := domain.ValidateReviewInput("demo-shopper", "RAM-32G", 5, "  Excelente kit DDR5 ", "Estable a 5600 MT/s.\r\nSin errores en EXPO.")
	if err != nil || title != "Excelente kit DDR5" || body != "Estable a 5600 MT/s. Sin errores en EXPO." {
		t.Fatalf("valid review: %q %q (%v)", title, body, err)
	}
	if _, _, err := domain.ValidateReviewInput("demo-shopper", "RAM-32G", 6, "ok", "ok"); !errors.Is(err, domain.ErrInvalidRequest) {
		t.Fatalf("rating 6: %v", err)
	}
	if _, _, err := domain.ValidateReviewInput("demo-shopper", "RAM-32G", 5, "ok", "bad\x00byte"); !errors.Is(err, domain.ErrInvalidRequest) {
		t.Fatalf("nul control byte: %v", err)
	}
	if _, err := domain.ValidateQuestionInput("demo-shopper", "RAM-32G", "hola"); !errors.Is(err, domain.ErrInvalidRequest) {
		t.Fatalf("short question: %v", err)
	}
	q, err := domain.ValidateQuestionInput("demo-shopper", "RAM-32G", "¿Funciona con AMD EXPO\r\nen B650M?")
	if err != nil || q != "¿Funciona con AMD EXPO en B650M?" {
		t.Fatalf("valid question: %q (%v)", q, err)
	}
}
