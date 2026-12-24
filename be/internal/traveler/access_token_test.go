package traveler_test

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"aitourguide/internal/traveler"
)

var testSecret = []byte("0123456789abcdef0123456789abcdef")

func newAccessTokens(t *testing.T) *traveler.AccessTokens {
	t.Helper()
	a, err := traveler.NewAccessTokens(testSecret)
	if err != nil {
		t.Fatalf("new access tokens: %v", err)
	}
	return a
}

func TestNewAccessTokensRefusesASecretShorterThan32Bytes(t *testing.T) {
	for _, secret := range [][]byte{nil, []byte("short"), testSecret[:31]} {
		if _, err := traveler.NewAccessTokens(secret); err == nil {
			t.Errorf("secret of %d bytes accepted, want an error", len(secret))
		}
	}
}

func TestAccessTokenCarriesTheTravelerIDAndWhetherTheyAreVerified(t *testing.T) {
	a := newAccessTokens(t)
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)

	for _, verified := range []bool{true, false} {
		token := a.Issue(traveler.SignedIn{TravelerID: 42, Verified: verified}, now)

		got, err := a.Verify(token, now.Add(time.Minute))
		want := traveler.SignedIn{TravelerID: 42, Verified: verified}
		if err != nil || got != want {
			t.Fatalf("verify = %+v, %v; want %+v", got, err, want)
		}
	}
}

func TestAccessTokenWithoutAVerifiedClaimIsUnverified(t *testing.T) {
	a := newAccessTokens(t)
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	token := mustSign(t, jwt.MapClaims{"sub": "42", "exp": now.Add(time.Hour).Unix()})

	if got, err := a.Verify(token, now); err != nil || got.Verified {
		t.Fatalf("verify = %+v, %v; want an Unverified Traveler", got, err)
	}
}

func TestAccessTokenIsValidFor15Minutes(t *testing.T) {
	a := newAccessTokens(t)
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	token := a.Issue(traveler.SignedIn{TravelerID: 42, Verified: true}, now)

	if _, err := a.Verify(token, now.Add(15*time.Minute-time.Second)); err != nil {
		t.Fatalf("just before 15 minutes: %v, want valid", err)
	}
	if _, err := a.Verify(token, now.Add(15*time.Minute+time.Second)); !errors.Is(err, traveler.ErrUnauthorized) {
		t.Fatalf("after 15 minutes: %v, want ErrUnauthorized", err)
	}
}

func TestAccessTokenRejectsForgeries(t *testing.T) {
	a := newAccessTokens(t)
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	claims := jwt.MapClaims{"sub": "42", "iat": now.Unix(), "exp": now.Add(time.Hour).Unix()}

	sign := func(method jwt.SigningMethod, key any) string {
		s, err := jwt.NewWithClaims(method, claims).SignedString(key)
		if err != nil {
			t.Fatalf("sign: %v", err)
		}
		return s
	}
	other, err := traveler.NewAccessTokens([]byte("another-secret-another-secret-xx"))
	if err != nil {
		t.Fatal(err)
	}

	tests := map[string]string{
		"empty":                 "",
		"garbage":               "not.a.jwt",
		"another secret":        other.Issue(traveler.SignedIn{TravelerID: 42, Verified: true}, now),
		"alg none":              sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType),
		"HS512 with the secret": sign(jwt.SigningMethodHS512, testSecret),
		"no expiry":             mustSign(t, jwt.MapClaims{"sub": "42"}),
		"subject not an ID":     mustSign(t, jwt.MapClaims{"sub": "abc", "exp": now.Add(time.Hour).Unix()}),
	}
	for name, token := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := a.Verify(token, now); !errors.Is(err, traveler.ErrUnauthorized) {
				t.Fatalf("verify: %v, want ErrUnauthorized", err)
			}
		})
	}
}

func mustSign(t *testing.T, claims jwt.MapClaims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(testSecret)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return s
}
