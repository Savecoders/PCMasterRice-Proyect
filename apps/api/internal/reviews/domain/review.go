// Package domain defines verified-purchase review and product Q&A invariants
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
	MaxTitleRunes           = 120
	MaxBodyRunes            = 1000
	MinQuestionRunes        = 5
	MaxQuestionRunes        = 500
	MaxQuestionsPerSKUOwner = 5
	maxOwnerLen             = 128
)

var (
	ErrInvalidRequest     = errors.New("reviews: invalid request")
	ErrNotFound           = errors.New("reviews: not found")
	ErrUnverifiedPurchase = errors.New("reviews: confirmed order required to review")
	ErrAlreadyReviewed    = errors.New("reviews: product already reviewed by account")
	ErrLimit              = errors.New("reviews: question limit reached")

	skuPattern = regexp.MustCompile(`^[A-Z0-9-]{1,40}$`)
)

func ValidSKU(sku string) bool { return skuPattern.MatchString(sku) }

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

func NormalizeText(raw string, minRunes, maxRunes int) (string, error) {
	if !utf8.ValidString(raw) {
		return "", ErrInvalidRequest
	}
	for _, r := range raw {
		if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
			return "", ErrInvalidRequest
		}
	}
	cleaned := strings.Join(strings.Fields(raw), " ")
	n := utf8.RuneCountInString(cleaned)
	if n < minRunes || n > maxRunes {
		return "", ErrInvalidRequest
	}
	return cleaned, nil
}

func ValidateReviewInput(owner, sku string, rating int, rawTitle, rawBody string) (string, string, error) {
	if !ValidOwner(owner) || !ValidSKU(sku) || rating < 1 || rating > 5 {
		return "", "", ErrInvalidRequest
	}
	title, err := NormalizeText(rawTitle, 1, MaxTitleRunes)
	if err != nil {
		return "", "", err
	}
	body, err := NormalizeText(rawBody, 1, MaxBodyRunes)
	if err != nil {
		return "", "", err
	}
	return title, body, nil
}

func ValidateQuestionInput(owner, sku, rawQuestion string) (string, error) {
	if !ValidOwner(owner) || !ValidSKU(sku) {
		return "", ErrInvalidRequest
	}
	return NormalizeText(rawQuestion, MinQuestionRunes, MaxQuestionRunes)
}
