package server

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"aitourguide/internal/traveler"
)

const (
	anaSignUp = `{"email":"ana@example.com","password":"secret","guideLanguage":"sl"}`
	anaSignIn = `{"email":"ana@example.com","password":"secret"}`
)

func (a *api) signUpUnverified() traveler.TokenPair {
	a.t.Helper()
	rec := a.do("POST", "/travelers", "", anaSignUp)
	expectStatus(a.t, rec, http.StatusCreated)
	return decode[traveler.TokenPair](a.t, rec)
}

// Ana Signs Up and opens her Verification Link. The tokens are the ones Sign Up
// returned, from before she was Verified.
func (a *api) signUp() traveler.TokenPair {
	a.t.Helper()
	tokens := a.signUpUnverified()
	expectStatus(a.t, a.do("GET", a.verificationLink("ana@example.com"), "", ""), http.StatusOK)
	return tokens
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

func (a *api) me(tokens traveler.TokenPair) traveler.Traveler {
	a.t.Helper()
	rec := a.do("GET", "/travelers/me", tokens.AccessToken, "")
	expectStatus(a.t, rec, http.StatusOK)
	return decode[traveler.Traveler](a.t, rec)
}

func (a *api) expectSignedInAsAna(tokens traveler.TokenPair) {
	a.t.Helper()
	if me := a.me(tokens); me.Email != "ana@example.com" || me.GuideLanguage != "sl" {
		a.t.Fatalf("me = %+v, want ana@example.com with Guide Language sl", me)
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
		{"email with a line break", `{"email":"bob@example.com\r\nBcc: eve@example.com","password":"x","guideLanguage":"sl"}`, http.StatusBadRequest, "invalid-email"},
		{"email of a Verified Traveler, in any case", `{"email":"ANA@example.com","password":"x","guideLanguage":"sl"}`, http.StatusConflict, "email-taken"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expectProblem(t, a.do("POST", "/travelers", "", tt.body), tt.status, tt.typ)
		})
	}
}

func TestSignUpWithAnUnverifiedTravelersEmailReplacesThatTraveler(t *testing.T) {
	a := newAPI(t)
	old := a.signUpUnverified()
	oldLink := a.verificationLink("ana@example.com")

	rec := a.do("POST", "/travelers", "", `{"email":"ana@example.com","password":"new secret","guideLanguage":"en"}`)

	expectStatus(t, rec, http.StatusCreated)
	a.expectRefreshRejected(old)
	expectProblem(t, a.do("GET", "/travelers/me", old.AccessToken, ""), http.StatusUnauthorized, "unauthorized")
	a.expectPage(oldLink, http.StatusGone, "This link has expired")
	expectProblem(t, a.do("POST", "/tokens", "", anaSignIn), http.StatusUnauthorized, "invalid-credentials")
	expectStatus(t, a.do("POST", "/tokens", "", `{"email":"ana@example.com","password":"new secret"}`), http.StatusCreated)
	a.expectPage(a.verificationLink("ana@example.com"), http.StatusOK, "Your email is verified")
	if me := a.me(a.refresh(decode[traveler.TokenPair](t, rec))); me.GuideLanguage != "en" || !me.Verified {
		t.Fatalf("me = %+v, want the new, Verified Traveler", me)
	}
}

func TestSignUpThatCantSendTheEmailSavesNothing(t *testing.T) {
	a := newAPI(t)
	ana := a.signUpUnverified()
	a.mailer.fail = errors.New("smtp: connection refused")

	expectProblem(t, a.do("POST", "/travelers", "", `{"email":"ana@example.com","password":"new secret","guideLanguage":"en"}`),
		http.StatusServiceUnavailable, "email-not-sent")
	expectProblem(t, a.do("POST", "/travelers", "", `{"email":"bob@example.com","password":"secret","guideLanguage":"en"}`),
		http.StatusServiceUnavailable, "email-not-sent")

	a.mailer.fail = nil
	a.expectSignedInAsAna(a.refresh(ana))
	expectProblem(t, a.do("POST", "/tokens", "", `{"email":"bob@example.com","password":"secret"}`), http.StatusUnauthorized, "invalid-credentials")
}

// GET /travelers/me

func TestMeReturnsTheSignedInTraveler(t *testing.T) {
	a := newAPI(t)
	a.expectSignedInAsAna(a.signUp())
}

func TestMeNeedsAValidAccessToken(t *testing.T) {
	a := newAPI(t)
	tokens := a.signUp()

	for name, token := range map[string]string{"no token": "", "invalid token": "not.a.jwt"} {
		t.Run(name, func(t *testing.T) {
			expectProblem(t, a.do("GET", "/travelers/me", token, ""), http.StatusUnauthorized, "unauthorized")
		})
	}
	t.Run("expired token", func(t *testing.T) {
		a.now = a.now.Add(15*time.Minute + time.Second)
		expectProblem(t, a.do("GET", "/travelers/me", tokens.AccessToken, ""), http.StatusUnauthorized, "unauthorized")
	})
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

// Counts rows because no endpoint shows them: an expired token is rejected
// whether or not its row was deleted.
func TestExpiredRefreshTokensAreDeletedWhenTokensAreIssued(t *testing.T) {
	a := newAPI(t)
	a.refresh(a.signUp())

	a.now = a.now.Add(30*24*time.Hour + time.Second)
	a.signIn()

	var rows int
	if err := a.db.QueryRow(`SELECT count(*) FROM refresh_tokens`).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 1 {
		t.Fatalf("refresh_tokens has %d rows, want only the new Sign In's", rows)
	}
}

// Counts rows like the test above, and for the same reason: an Unverified
// Traveler's data is gone from no endpoint's point of view.
func TestUnverifiedTravelersAreDeletedAfter7DaysWhenTokensAreIssued(t *testing.T) {
	a := newAPI(t)
	a.signUpUnverified()
	a.now = a.now.Add(time.Hour)
	bob := `{"email":"bob@example.com","password":"secret","guideLanguage":"sl"}`
	expectStatus(t, a.do("POST", "/travelers", "", bob), http.StatusCreated)
	expectStatus(t, a.do("POST", "/travelers", "", `{"email":"cleo@example.com","password":"secret","guideLanguage":"sl"}`), http.StatusCreated)
	a.expectPage(a.verificationLink("cleo@example.com"), http.StatusOK, "Your email is verified")

	a.now = a.now.Add(7*24*time.Hour - time.Hour)
	expectStatus(t, a.do("POST", "/tokens", "", `{"email":"bob@example.com","password":"secret"}`), http.StatusCreated)

	var travelers, links int
	if err := a.db.QueryRow(`SELECT count(*), (SELECT count(*) FROM verification_links) FROM travelers`).Scan(&travelers, &links); err != nil {
		t.Fatal(err)
	}
	if travelers != 2 || links != 2 {
		t.Fatalf("%d travelers and %d verification links, want Bob and Cleo with one each", travelers, links)
	}
	expectProblem(t, a.do("POST", "/tokens", "", anaSignIn), http.StatusUnauthorized, "invalid-credentials")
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
