// Package storefrontauth verifies the local storefront's server credential.
package storefrontauth

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	maxLifetime = time.Minute
	issuer      = "pcmasterpiece-web"
	audience    = "pcmasterpiece-api"
)

var ErrUnauthorized = errors.New("invalid storefront credential")

type Verifier struct {
	key    []byte
	parser *jwt.Parser
}

func New(secret string) (*Verifier, error) {
	if len(secret) < 32 {
		return nil, errors.New("COMMERCE_API_SECRET must contain at least 32 bytes")
	}
	return &Verifier{
		key: []byte(secret),
		parser: jwt.NewParser(jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
			jwt.WithIssuer(issuer), jwt.WithAudience(audience), jwt.WithIssuedAt(), jwt.WithExpirationRequired(), jwt.WithStrictDecoding()),
	}, nil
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
	switch claims.Subject {
	case "demo-shopper", "demo-other":
		return claims.Subject, nil
	default:
		return "", ErrUnauthorized
	}
}
