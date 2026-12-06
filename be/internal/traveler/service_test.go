package traveler_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"aitourguide/internal/db"
	"aitourguide/internal/traveler"
)

type clock struct{ now time.Time }

func (c *clock) Now() time.Time          { return c.now }
func (c *clock) Advance(d time.Duration) { c.now = c.now.Add(d) }

func newService(t *testing.T) (*traveler.Service, *clock) {
	t.Helper()
	conn, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if _, err := db.Migrate(context.Background(), conn, db.Migrations); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	c := &clock{now: time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)}
	return traveler.NewService(conn, newAccessTokens(t), c.Now), c
}

func signUp(t *testing.T, s *traveler.Service, email, password string) traveler.TokenPair {
	t.Helper()
	tokens, err := s.SignUp(context.Background(), traveler.SignUpRequest{Email: email, Password: password, GuideLanguage: "sl"})
	if err != nil {
		t.Fatalf("sign up %s: %v", email, err)
	}
	return tokens
}

func me(t *testing.T, s *traveler.Service, tokens traveler.TokenPair) traveler.Traveler {
	t.Helper()
	id, err := s.VerifyAccessToken(tokens.AccessToken)
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	tr, err := s.Get(context.Background(), id)
	if err != nil {
		t.Fatalf("get traveler: %v", err)
	}
	return tr
}

func TestSignUpSignsTheTravelerInStraightAway(t *testing.T) {
	s, _ := newService(t)

	tokens := signUp(t, s, "  Ana@Example.COM ", "secret")

	if tokens.RefreshToken == "" {
		t.Fatal("no refresh token")
	}
	got := me(t, s, tokens)
	if got.Email != "ana@example.com" || got.GuideLanguage != "sl" {
		t.Fatalf("traveler = %+v, want email ana@example.com and Guide Language sl", got)
	}
}

func TestSignUpRejects(t *testing.T) {
	tests := []struct {
		name string
		req  traveler.SignUpRequest
		want error
	}{
		{"an empty email", traveler.SignUpRequest{Email: "  ", Password: "pw", GuideLanguage: "en"}, traveler.ErrInvalidEmail},
		{"an email without @", traveler.SignUpRequest{Email: "ana.example.com", Password: "pw", GuideLanguage: "en"}, traveler.ErrInvalidEmail},
		{"an empty password", traveler.SignUpRequest{Email: "ana@example.com", Password: "", GuideLanguage: "en"}, traveler.ErrInvalidPassword},
		{"a password over 1024 bytes", traveler.SignUpRequest{Email: "ana@example.com", Password: strings.Repeat("é", 513), GuideLanguage: "en"}, traveler.ErrInvalidPassword},
		{"an empty Guide Language", traveler.SignUpRequest{Email: "ana@example.com", Password: "pw", GuideLanguage: ""}, traveler.ErrInvalidGuideLanguage},
		{"a Guide Language that is not a language code", traveler.SignUpRequest{Email: "ana@example.com", Password: "pw", GuideLanguage: "Slovenian"}, traveler.ErrInvalidGuideLanguage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newService(t)
			if _, err := s.SignUp(context.Background(), tt.req); !errors.Is(err, tt.want) {
				t.Fatalf("sign up: %v, want %v", err, tt.want)
			}
		})
	}
}

func TestSignUpAcceptsAnyPasswordUpTo1024Bytes(t *testing.T) {
	s, _ := newService(t)
	signUp(t, s, "a@example.com", "x")
	signUp(t, s, "b@example.com", strings.Repeat("x", 1024))
}

func TestSignUpRejectsAnEmailAlreadyUsedInAnyCase(t *testing.T) {
	s, _ := newService(t)
	signUp(t, s, "ana@example.com", "secret")

	_, err := s.SignUp(context.Background(), traveler.SignUpRequest{Email: "ANA@example.com ", Password: "other", GuideLanguage: "en"})
	if !errors.Is(err, traveler.ErrEmailTaken) {
		t.Fatalf("sign up again: %v, want ErrEmailTaken", err)
	}
}

func signIn(t *testing.T, s *traveler.Service, email, password string) traveler.TokenPair {
	t.Helper()
	tokens, err := s.SignIn(context.Background(), traveler.SignInRequest{Email: email, Password: password})
	if err != nil {
		t.Fatalf("sign in %s: %v", email, err)
	}
	return tokens
}

func TestSignInWithTheRightPasswordInAnyEmailCase(t *testing.T) {
	s, _ := newService(t)
	signUp(t, s, "ana@example.com", "secret")

	tokens := signIn(t, s, " Ana@Example.com", "secret")

	if got := me(t, s, tokens); got.Email != "ana@example.com" {
		t.Fatalf("signed in as %q, want ana@example.com", got.Email)
	}
}

func TestSignInFailsWithTheSameGenericError(t *testing.T) {
	s, _ := newService(t)
	signUp(t, s, "ana@example.com", "secret")

	for name, req := range map[string]traveler.SignInRequest{
		"wrong password":      {Email: "ana@example.com", Password: "Secret"},
		"unknown email":       {Email: "bob@example.com", Password: "secret"},
		"empty password":      {Email: "ana@example.com", Password: ""},
		"oversized password":  {Email: "ana@example.com", Password: strings.Repeat("x", 1025)},
		"not an email at all": {Email: "", Password: "secret"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := s.SignIn(context.Background(), req); !errors.Is(err, traveler.ErrInvalidCredentials) {
				t.Fatalf("sign in: %v, want ErrInvalidCredentials", err)
			}
		})
	}
}

func refresh(s *traveler.Service, tokens traveler.TokenPair) (traveler.TokenPair, error) {
	return s.Refresh(context.Background(), traveler.RefreshRequest{RefreshToken: tokens.RefreshToken})
}

func TestRefreshReplacesTheRefreshTokenWithANewOne(t *testing.T) {
	s, _ := newService(t)
	first := signUp(t, s, "ana@example.com", "secret")

	second, err := refresh(s, first)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if second.RefreshToken == first.RefreshToken {
		t.Fatal("refresh returned the same refresh token")
	}
	if got := me(t, s, second); got.Email != "ana@example.com" {
		t.Fatalf("refreshed as %q, want ana@example.com", got.Email)
	}
	if _, err := refresh(s, second); err != nil {
		t.Fatalf("refresh with the new token: %v", err)
	}
}

func TestRefreshRejectsAnUnknownToken(t *testing.T) {
	s, _ := newService(t)
	signUp(t, s, "ana@example.com", "secret")

	if _, err := refresh(s, traveler.TokenPair{RefreshToken: "made-up"}); !errors.Is(err, traveler.ErrInvalidRefreshToken) {
		t.Fatalf("refresh: %v, want ErrInvalidRefreshToken", err)
	}
}

func TestACopiedRefreshTokenEndsThatDevicesSignInOnly(t *testing.T) {
	s, _ := newService(t)
	phone := signUp(t, s, "ana@example.com", "secret")
	tablet := signIn(t, s, "ana@example.com", "secret")

	refreshed, err := refresh(s, phone)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}

	// The old token comes back: someone copied it.
	if _, err := refresh(s, phone); !errors.Is(err, traveler.ErrInvalidRefreshToken) {
		t.Fatalf("refresh with the used token: %v, want ErrInvalidRefreshToken", err)
	}
	if _, err := refresh(s, refreshed); !errors.Is(err, traveler.ErrInvalidRefreshToken) {
		t.Fatalf("refresh with the newest token of the copied chain: %v, want ErrInvalidRefreshToken", err)
	}
	if _, err := refresh(s, tablet); err != nil {
		t.Fatalf("refresh on another device: %v, want it still signed in", err)
	}
}

func TestRefreshTokenIsValidFor30DaysFromWhenItWasIssued(t *testing.T) {
	s, c := newService(t)
	tokens := signUp(t, s, "ana@example.com", "secret")

	c.Advance(30*24*time.Hour - time.Second)
	tokens, err := refresh(s, tokens)
	if err != nil {
		t.Fatalf("refresh just before 30 days: %v", err)
	}

	c.Advance(30*24*time.Hour + time.Second)
	if _, err := refresh(s, tokens); !errors.Is(err, traveler.ErrInvalidRefreshToken) {
		t.Fatalf("refresh after 30 days: %v, want ErrInvalidRefreshToken", err)
	}
}

func TestSignOutEndsTheSignInOnThisDeviceOnly(t *testing.T) {
	s, _ := newService(t)
	phone := signUp(t, s, "ana@example.com", "secret")
	tablet := signIn(t, s, "ana@example.com", "secret")
	phone, err := refresh(s, phone)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}

	if err := s.SignOut(context.Background(), traveler.SignOutRequest{RefreshToken: phone.RefreshToken}); err != nil {
		t.Fatalf("sign out: %v", err)
	}

	if _, err := refresh(s, phone); !errors.Is(err, traveler.ErrInvalidRefreshToken) {
		t.Fatalf("refresh after Sign Out: %v, want ErrInvalidRefreshToken", err)
	}
	if _, err := refresh(s, tablet); err != nil {
		t.Fatalf("refresh on another device: %v, want it still signed in", err)
	}
}

func TestSignOutWithAnUnknownTokenSucceeds(t *testing.T) {
	s, _ := newService(t)
	if err := s.SignOut(context.Background(), traveler.SignOutRequest{RefreshToken: "made-up"}); err != nil {
		t.Fatalf("sign out: %v, want nil so a retried Sign Out is harmless", err)
	}
}
