package server

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"aitourguide/internal/traveler"
)

const (
	anaSignUp = `{"email":"ana@example.com","password":"secret","guideLanguage":"sl"}`
	anaSignIn = `{"email":"ana@example.com","password":"secret"}`
)

func (a *api) signUp() traveler.TokenPair {
	a.t.Helper()
	rec := a.do("POST", "/travelers", "", anaSignUp)
	expectStatus(a.t, rec, http.StatusCreated)
	return decode[traveler.TokenPair](a.t, rec)
}

func (a *api) signIn() traveler.TokenPair {
	a.t.Helper()
	rec := a.do("POST", "/tokens", "", anaSignIn)
	expectStatus(a.t, rec, http.StatusCreated)
	return decode[traveler.TokenPair](a.t, rec)
}

func refreshBody(tokens traveler.TokenPair) string {
	return `{"refreshToken":"` + tokens.RefreshToken + `"}`
}

func (a *api) refresh(tokens traveler.TokenPair) traveler.TokenPair {
	a.t.Helper()
	rec := a.do("POST", "/tokens/refresh", "", refreshBody(tokens))
	expectStatus(a.t, rec, http.StatusOK)
	return decode[traveler.TokenPair](a.t, rec)
}

func (a *api) expectRefreshRejected(tokens traveler.TokenPair) {
	a.t.Helper()
	rec := a.do("POST", "/tokens/refresh", "", refreshBody(tokens))
	expectProblem(a.t, rec, http.StatusUnauthorized, "invalid-refresh-token")
}

func (a *api) expectSignedInAsAna(tokens traveler.TokenPair) {
	a.t.Helper()
	rec := a.do("GET", "/travelers/me", tokens.AccessToken, "")
	expectStatus(a.t, rec, http.StatusOK)
	if got, want := rec.Body.String(), "{\"email\":\"ana@example.com\",\"guideLanguage\":\"sl\"}\n"; got != want {
		a.t.Fatalf("me = %q, want %q", got, want)
	}
}

// POST /travelers

func TestSignUpSignsTheTravelerIn(t *testing.T) {
	a := newAPI(t)

	rec := a.do("POST", "/travelers", "", `{"email":" Ana@Example.COM ","password":"secret","guideLanguage":"sl"}`)

	expectStatus(t, rec, http.StatusCreated)
	tokens := decode[traveler.TokenPair](t, rec)
	a.expectSignedInAsAna(tokens)
	a.refresh(tokens)
}

func TestSignUpProblems(t *testing.T) {
	a := newAPI(t)
	a.signUp()

	tests := []struct {
		name, body string
		status     int
		typ        string
	}{
		{"malformed JSON", `{"email":`, http.StatusBadRequest, "invalid-request"},
		{"invalid email", `{"email":"nope","password":"x","guideLanguage":"sl"}`, http.StatusBadRequest, "invalid-email"},
		{"empty password", `{"email":"bob@example.com","password":"","guideLanguage":"sl"}`, http.StatusBadRequest, "invalid-password"},
		{"password over 1024 bytes", `{"email":"bob@example.com","password":"` + strings.Repeat("é", 513) + `","guideLanguage":"sl"}`, http.StatusBadRequest, "invalid-password"},
		{"invalid Guide Language", `{"email":"bob@example.com","password":"x","guideLanguage":"Slovenian"}`, http.StatusBadRequest, "invalid-guide-language"},
		{"email taken, in any case", `{"email":"ANA@example.com","password":"x","guideLanguage":"sl"}`, http.StatusConflict, "email-taken"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expectProblem(t, a.do("POST", "/travelers", "", tt.body), tt.status, tt.typ)
		})
	}
}

// GET /travelers/me

func TestMeReturnsTheSignedInTraveler(t *testing.T) {
	a := newAPI(t)
	a.expectSignedInAsAna(a.signUp())
}

func TestMeNeedsAValidAccessToken(t *testing.T) {
	a := newAPI(t)
	a.signUp()

	sign := func(method jwt.SigningMethod, key any, claims jwt.MapClaims) string {
		s, err := jwt.NewWithClaims(method, claims).SignedString(key)
		if err != nil {
			t.Fatalf("sign: %v", err)
		}
		return s
	}
	exp := a.now.Add(time.Hour).Unix()
	ana := jwt.MapClaims{"sub": "1", "exp": exp}

	// Shows that the forgeries below fail for being forged, not for bad claims.
	a.expectSignedInAsAna(traveler.TokenPair{AccessToken: sign(jwt.SigningMethodHS256, testSecret, ana)})

	for name, token := range map[string]string{
		"no token":              "",
		"garbage":               "not.a.jwt",
		"another secret":        sign(jwt.SigningMethodHS256, []byte("another-secret-another-secret-xx"), ana),
		"alg none":              sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, ana),
		"HS512 with the secret": sign(jwt.SigningMethodHS512, testSecret, ana),
		"no expiry":             sign(jwt.SigningMethodHS256, testSecret, jwt.MapClaims{"sub": "1"}),
		"subject not an ID":     sign(jwt.SigningMethodHS256, testSecret, jwt.MapClaims{"sub": "abc", "exp": exp}),
		"unknown Traveler":      sign(jwt.SigningMethodHS256, testSecret, jwt.MapClaims{"sub": "999", "exp": exp}),
	} {
		t.Run(name, func(t *testing.T) {
			expectProblem(t, a.do("GET", "/travelers/me", token, ""), http.StatusUnauthorized, "unauthorized")
		})
	}
}

func TestAccessTokenIsValidFor15Minutes(t *testing.T) {
	a := newAPI(t)
	tokens := a.signUp()

	a.now = a.now.Add(15*time.Minute - time.Second)
	a.expectSignedInAsAna(tokens)

	a.now = a.now.Add(2 * time.Second)
	expectProblem(t, a.do("GET", "/travelers/me", tokens.AccessToken, ""), http.StatusUnauthorized, "unauthorized")
}

// POST /tokens

func TestSignIn(t *testing.T) {
	a := newAPI(t)
	a.signUp()

	rec := a.do("POST", "/tokens", "", `{"email":" Ana@Example.com","password":"secret"}`)

	expectStatus(t, rec, http.StatusCreated)
	tokens := decode[traveler.TokenPair](t, rec)
	a.expectSignedInAsAna(tokens)
	a.refresh(tokens)
}

func TestSignInWithAPasswordHashedUnderOlderParameters(t *testing.T) {
	a := newAPI(t)
	// Raising the parameters must not lock out Travelers who signed up before.
	// Made by argon2-cffi from "password" with m=8192,t=1,p=1.
	if _, err := a.db.Exec(`INSERT INTO travelers (email, password_hash, guide_language, created_at) VALUES (?, ?, ?, ?)`,
		"ana@example.com", "$argon2id$v=19$m=8192,t=1,p=1$c2FsdHNhbHRzYWx0c2FsdA$gr2igq8kIMaGG2q4HuAOXTQvjon0oR+6cq80E334fGQ",
		"sl", "2026-12-01T00:00:00Z"); err != nil {
		t.Fatal(err)
	}

	rec := a.do("POST", "/tokens", "", `{"email":"ana@example.com","password":"password"}`)

	expectStatus(t, rec, http.StatusCreated)
}

func TestSignInProblems(t *testing.T) {
	a := newAPI(t)
	a.signUp()

	tests := []struct {
		name, body string
		status     int
		typ        string
	}{
		{"malformed JSON", `{"email":`, http.StatusBadRequest, "invalid-request"},
		{"wrong password", `{"email":"ana@example.com","password":"Secret"}`, http.StatusUnauthorized, "invalid-credentials"},
		{"unknown email", `{"email":"bob@example.com","password":"secret"}`, http.StatusUnauthorized, "invalid-credentials"},
		{"empty password", `{"email":"ana@example.com","password":""}`, http.StatusUnauthorized, "invalid-credentials"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expectProblem(t, a.do("POST", "/tokens", "", tt.body), tt.status, tt.typ)
		})
	}
}

// POST /tokens/refresh

func TestRefreshReplacesBothTokens(t *testing.T) {
	a := newAPI(t)
	first := a.signUp()

	second := a.refresh(first)

	if second.RefreshToken == first.RefreshToken {
		t.Fatal("refresh returned the same refresh token")
	}
	a.expectSignedInAsAna(second)
	a.refresh(second)
}

func TestRefreshProblems(t *testing.T) {
	a := newAPI(t)
	expectProblem(t, a.do("POST", "/tokens/refresh", "", `{"refreshToken":`), http.StatusBadRequest, "invalid-request")
	a.expectRefreshRejected(traveler.TokenPair{RefreshToken: "made-up"})
}

func TestACopiedRefreshTokenEndsThatDevicesSignInOnly(t *testing.T) {
	a := newAPI(t)
	phone := a.signUp()
	tablet := a.signIn()
	refreshed := a.refresh(phone)

	// The old token comes back: someone copied it.
	a.expectRefreshRejected(phone)

	a.expectRefreshRejected(refreshed)
	a.refresh(tablet)
}

func TestRefreshTokenIsValidFor30DaysFromWhenItWasIssued(t *testing.T) {
	a := newAPI(t)
	tokens := a.signUp()

	a.now = a.now.Add(30*24*time.Hour - time.Second)
	tokens = a.refresh(tokens)

	a.now = a.now.Add(30*24*time.Hour + time.Second)
	a.expectRefreshRejected(tokens)
}

// DELETE /tokens/current

func TestSignOutEndsTheSignInOnThisDeviceOnly(t *testing.T) {
	a := newAPI(t)
	phone := a.signUp()
	tablet := a.signIn()

	rec := a.do("DELETE", "/tokens/current", "", refreshBody(phone))

	expectStatus(t, rec, http.StatusNoContent)
	if rec.Body.Len() != 0 {
		t.Fatalf("body = %q, want none", rec.Body.String())
	}
	a.expectRefreshRejected(phone)
	a.refresh(tablet)
}

func TestSignOutWithAnUnknownTokenSucceeds(t *testing.T) {
	a := newAPI(t)
	// So a retried Sign Out is harmless.
	expectStatus(t, a.do("DELETE", "/tokens/current", "", `{"refreshToken":"made-up"}`), http.StatusNoContent)
}

func TestSignOutProblems(t *testing.T) {
	a := newAPI(t)
	expectProblem(t, a.do("DELETE", "/tokens/current", "", `{"refreshToken":`), http.StatusBadRequest, "invalid-request")
}
