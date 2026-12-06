// Package storefrontauth verifies the local storefront's server credential.
package storefrontauth

import (
	"context"
	"errors"
	"regexp"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	maxLifetime = time.Minute
	issuer      = "pcmasterpiece-web"
	audience    = "pcmasterpiece-api"
)

var ErrUnauthorized = errors.New("invalid storefront credential")
var socialSubject = regexp.MustCompile(`^social-(google|linkedin|facebook)-[a-f0-9]{64}$`)
var customerSubject = regexp.MustCompile(`^customer-[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$`)

type Verifier struct {
	key      []byte
	parser   *jwt.Parser
	customer bool
	social   bool
	fixtures bool
}

func New(secret string) (*Verifier, error) {
	return newVerifier(secret, Verifier{fixtures: true})
}

// NewSocial accepts provider-scoped identities instead of the fixture users.
func NewSocial(secret string) (*Verifier, error) {
	return newVerifier(secret, Verifier{social: true})
}

// NewCustomer recognizes stable storefront accounts, not email addresses.
// Provider and fixture identities each require their own runtime opt-in.
func NewCustomer(secret string, social, fixtures bool) (*Verifier, error) {
	return newVerifier(secret, Verifier{customer: true, social: social, fixtures: fixtures})
}

func newVerifier(secret string, verifier Verifier) (*Verifier, error) {
	if len(secret) < 32 {
		return nil, errors.New("COMMERCE_API_SECRET must contain at least 32 bytes")
	}
	verifier.key = []byte(secret)
	verifier.parser = jwt.NewParser(jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer), jwt.WithAudience(audience), jwt.WithIssuedAt(), jwt.WithExpirationRequired(), jwt.WithStrictDecoding())
	return &verifier, nil
}

func (v *Verifier) Verify(ctx context.Context, credential string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if len(credential) > 2048 {
		return "", ErrUnauthorized
	}
	var claims jwt.RegisteredClaims
	token, err := v.parser.ParseWithClaims(credential, &claims, func(_ *jwt.Token) (any, error) { return v.key, nil })
	if err != nil || !token.Valid || claims.IssuedAt == nil || claims.ExpiresAt == nil {
		return "", ErrUnauthorized
	}
	if lifetime := claims.ExpiresAt.Sub(claims.IssuedAt.Time); lifetime <= 0 || lifetime > maxLifetime {
		return "", ErrUnauthorized
	}
	subject := claims.Subject
	if (v.customer && customerSubject.MatchString(subject)) ||
		(v.social && socialSubject.MatchString(subject)) ||
		(v.fixtures && (subject == "demo-shopper" || subject == "demo-other")) {
		return subject, nil
	}
	return "", ErrUnauthorized
}
