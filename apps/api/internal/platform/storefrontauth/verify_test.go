package storefrontauth

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestVerifyStorefrontCredential(t *testing.T) {
	secret := strings.Repeat("s", 48)
	verify, err := New(secret)
	if err != nil {
		t.Fatal(err)
	}
	issued := time.Now().Truncate(time.Second).Add(-time.Second)
	for _, tc := range []struct {
		name   string
		edit   func(*jwt.RegisteredClaims)
		method jwt.SigningMethod
		key    string
		want   string
	}{
		{name: "valid", want: "demo-shopper"},
		{name: "valid other owner", edit: func(c *jwt.RegisteredClaims) { c.Subject = "demo-other" }, want: "demo-other"},
		{name: "wrong key", key: strings.Repeat("x", 48)},
		{name: "wrong algorithm", method: jwt.SigningMethodHS512},
		{name: "wrong subject", edit: func(c *jwt.RegisteredClaims) { c.Subject = "unknown" }},
		{name: "wrong issuer", edit: func(c *jwt.RegisteredClaims) { c.Issuer = "elsewhere" }},
		{name: "wrong audience", edit: func(c *jwt.RegisteredClaims) { c.Audience = jwt.ClaimStrings{"elsewhere"} }},
		{name: "missing issued at", edit: func(c *jwt.RegisteredClaims) { c.IssuedAt = nil }},
		{name: "missing expiry", edit: func(c *jwt.RegisteredClaims) { c.ExpiresAt = nil }},
		{name: "expired", edit: func(c *jwt.RegisteredClaims) { c.ExpiresAt = jwt.NewNumericDate(issued.Add(-time.Second)) }},
		{name: "future", edit: func(c *jwt.RegisteredClaims) { c.IssuedAt = jwt.NewNumericDate(issued.Add(30 * time.Second)) }},
		{name: "overlong lifetime", edit: func(c *jwt.RegisteredClaims) { c.ExpiresAt = jwt.NewNumericDate(issued.Add(61 * time.Second)) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claims := jwt.RegisteredClaims{
				Issuer: "pcmasterpiece-web", Subject: "demo-shopper", Audience: jwt.ClaimStrings{"pcmasterpiece-api"},
				IssuedAt: jwt.NewNumericDate(issued), ExpiresAt: jwt.NewNumericDate(issued.Add(time.Minute)),
			}
			if tc.edit != nil {
				tc.edit(&claims)
			}
			method, key := tc.method, tc.key
			if method == nil {
				method = jwt.SigningMethodHS256
			}
			if key == "" {
				key = secret
			}
			credential, err := jwt.NewWithClaims(method, claims).SignedString([]byte(key))
			if err != nil {
				t.Fatal(err)
			}
			owner, err := verify.Verify(t.Context(), credential)
			if owner != tc.want || (err == nil) != (tc.want != "") {
				t.Errorf("got owner %q, err %v, want owner %q", owner, err, tc.want)
			}
		})
	}
	t.Run("unverified data is not an identity", func(t *testing.T) {
		if owner, err := verify.Verify(t.Context(), "demo-shopper"); owner != "" || err == nil {
			t.Fatal("accepted unsigned identity")
		}
	})
}

func TestRequiresStrongConfiguredKey(t *testing.T) {
	if verify, err := New("short"); err == nil || verify != nil {
		t.Fatal("accepted a short signing key")
	}
}

func TestCustomerCredentialIsolation(t *testing.T) {
	key := strings.Repeat("s", 48)
	customer := "customer-71aa1feb-0241-4d33-a241-d093ed7cf553"
	provider := "social-linkedin-" + strings.Repeat("a", 64)
	for _, tc := range []struct {
		name, subject              string
		social, fixtures, accepted bool
	}{
		{name: "customer", subject: customer, accepted: true},
		{name: "different customer keeps their own subject", subject: "customer-71aa1feb-0241-4d33-a241-d093ed7cf554", accepted: true},
		{name: "malformed id is not a customer", subject: "customer-not-a-uuid"},
		{name: "fixture cannot use normal mode", subject: "demo-shopper"},
		{name: "fixture is explicit", subject: "demo-shopper", fixtures: true, accepted: true},
		{name: "social is explicit", subject: provider, social: true, accepted: true},
		{name: "social cannot use unconfigured mode", subject: provider},
		{name: "email is not a subject", subject: "customer@example.invalid"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			verifier, err := NewCustomer(key, tc.social, tc.fixtures)
			if err != nil {
				t.Fatal(err)
			}
			now := time.Now()
			token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
				Issuer: issuer, Audience: jwt.ClaimStrings{audience}, Subject: tc.subject,
				IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(maxLifetime)),
			}).SignedString([]byte(key))
			if err != nil {
				t.Fatal(err)
			}
			owner, err := verifier.Verify(t.Context(), token)
			if tc.accepted && (err != nil || owner != tc.subject) || !tc.accepted && (err == nil || owner != "") {
				t.Fatalf("owner = %q, err = %v, accepted = %t", owner, err, tc.accepted)
			}
		})
	}
}

func TestVerifyIsolatesSocialAndDemoCredentials(t *testing.T) {
	key := strings.Repeat("s", 48)
	demo, err := New(key)
	if err != nil {
		t.Fatal(err)
	}
	social, err := NewSocial(key)
	if err != nil {
		t.Fatal(err)
	}
	googleOwner := "social-google-" + strings.Repeat("a", 64)
	linkedinOwner := "social-linkedin-" + strings.Repeat("b", 64)
	facebookOwner := "social-facebook-" + strings.Repeat("c", 64)
	for _, tc := range []struct {
		name, subject, want string
		verifier            *Verifier
	}{
		{"google social owner", googleOwner, googleOwner, social},
		{"linkedin social owner", linkedinOwner, linkedinOwner, social},
		{"facebook social owner", facebookOwner, facebookOwner, social},
		{"unrecognized provider", "social-other-" + strings.Repeat("a", 64), "", social},
		{"default mode rejects social", googleOwner, "", demo},
		{"social mode rejects demo", "demo-shopper", "", social},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now()
			claims := jwt.RegisteredClaims{
				Subject: tc.subject, Issuer: issuer, Audience: jwt.ClaimStrings{audience},
				IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute)),
			}
			token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(key))
			if err != nil {
				t.Fatal(err)
			}
			got, err := tc.verifier.Verify(t.Context(), token)
			if got != tc.want || (err == nil) != (tc.want != "") {
				t.Fatalf("got owner %q, err %v, want owner %q", got, err, tc.want)
			}
		})
	}
}
