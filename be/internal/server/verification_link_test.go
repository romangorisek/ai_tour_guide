package server

import (
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"aitourguide/internal/traveler"
)

var verificationLinkPattern = regexp.MustCompile(regexp.QuoteMeta(testPublicURL) + `(/verification-links/[A-Za-z0-9_-]+)`)

// The path of the Verification Link in the newest email sent to address.
func (a *api) verificationLink(address string) string {
	a.t.Helper()
	for i := len(a.mailer.sent) - 1; i >= 0; i-- {
		if m := a.mailer.sent[i]; m.To == address {
			match := verificationLinkPattern.FindStringSubmatch(m.Body)
			if match == nil {
				a.t.Fatalf("email to %s has no Verification Link: %q", address, m.Body)
			}
			return match[1]
		}
	}
	a.t.Fatalf("no email sent to %s", address)
	return ""
}

func (a *api) expectPage(path string, status int, text string) {
	a.t.Helper()
	rec := a.do("GET", path, "", "")
	expectStatus(a.t, rec, status)
	if got := rec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		a.t.Fatalf("Content-Type = %q, want text/html; charset=utf-8", got)
	}
	if !strings.Contains(rec.Body.String(), text) {
		a.t.Fatalf("page %q does not say %q", rec.Body.String(), text)
	}
}

func (a *api) expectVerified(tokens traveler.TokenPair, want bool) {
	a.t.Helper()
	if me := a.me(tokens); me.Verified != want {
		a.t.Fatalf("me.verified = %v, want %v", me.Verified, want)
	}
}

func TestSignUpEmailsAVerificationLinkThatVerifiesTheTraveler(t *testing.T) {
	a := newAPI(t)
	tokens := a.signUpUnverified()
	a.expectVerified(tokens, false)

	a.expectPage(a.verificationLink("ana@example.com"), http.StatusOK, "Your email is verified")

	a.expectVerified(a.refresh(tokens), true)
}

// GET /verification-links/{secret}

func TestAVerificationLinkWorksOnce(t *testing.T) {
	a := newAPI(t)
	a.signUpUnverified()
	link := a.verificationLink("ana@example.com")
	a.expectPage(link, http.StatusOK, "Your email is verified")

	a.expectPage(link, http.StatusConflict, "This link has already been used")
}

func TestAVerificationLinkIsValidFor24Hours(t *testing.T) {
	a := newAPI(t)
	a.signUpUnverified()
	a.do("POST", "/travelers", "", `{"email":"bob@example.com","password":"secret","guideLanguage":"sl"}`)

	a.now = a.now.Add(24*time.Hour - time.Second)
	a.expectPage(a.verificationLink("ana@example.com"), http.StatusOK, "Your email is verified")

	a.now = a.now.Add(2 * time.Second)
	a.expectPage(a.verificationLink("bob@example.com"), http.StatusGone, "This link has expired")
}

func TestAnUnknownVerificationLinkIsExpired(t *testing.T) {
	a := newAPI(t)
	a.expectPage("/verification-links/made-up", http.StatusGone, "This link has expired")
}

// POST /verification-links

func TestSendingAVerificationLinkAgainMakesTheEarlierOnesInvalid(t *testing.T) {
	a := newAPI(t)
	tokens := a.signUpUnverified()
	first := a.verificationLink("ana@example.com")

	rec := a.do("POST", "/verification-links", tokens.AccessToken, "")

	expectStatus(t, rec, http.StatusNoContent)
	second := a.verificationLink("ana@example.com")
	if second == first {
		t.Fatal("sent the same Verification Link again")
	}
	a.expectPage(first, http.StatusGone, "This link has expired")
	a.expectPage(second, http.StatusOK, "Your email is verified")
}

func TestAVerifiedTravelerIsSentNoVerificationLink(t *testing.T) {
	a := newAPI(t)
	tokens := a.refresh(a.signUp())
	sent := len(a.mailer.sent)

	expectStatus(t, a.do("POST", "/verification-links", tokens.AccessToken, ""), http.StatusNoContent)

	if len(a.mailer.sent) != sent {
		t.Fatalf("sent %d more emails, want none", len(a.mailer.sent)-sent)
	}
}

func TestSendingAVerificationLinkNeedsAValidAccessToken(t *testing.T) {
	a := newAPI(t)
	for name, token := range map[string]string{"no token": "", "invalid token": "not.a.jwt"} {
		t.Run(name, func(t *testing.T) {
			expectProblem(t, a.do("POST", "/verification-links", token, ""), http.StatusUnauthorized, "unauthorized")
		})
	}
}

func TestSendingAVerificationLinkThatCantBeSentKeepsTheEarlierOne(t *testing.T) {
	a := newAPI(t)
	tokens := a.signUpUnverified()
	first := a.verificationLink("ana@example.com")
	a.mailer.fail = errors.New("smtp: connection refused")

	expectProblem(t, a.do("POST", "/verification-links", tokens.AccessToken, ""), http.StatusServiceUnavailable, "email-not-sent")

	if !strings.Contains(a.logs.String(), "connection refused") {
		t.Fatalf("logs %q do not record why the email wasn't sent", a.logs.String())
	}
	a.expectPage(first, http.StatusOK, "Your email is verified")
}

// No route is closed to Unverified Travelers yet, so this adds one. Once a real
// one exists, test with that instead.
func (a *api) withRouteClosedToUnverifiedTravelers() {
	ok := func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }
	rs := append(routes(a.travelers), route{method: "GET", path: "/closed", handler: ok, signedIn: true})
	a.router = newRouter(slog.New(slog.NewTextHandler(a.logs, nil)), a.travelers, rs)
}

func TestAnUnverifiedTravelerIsRefusedRoutesThatNeedVerifyEmail(t *testing.T) {
	a := newAPI(t)
	a.withRouteClosedToUnverifiedTravelers()
	tokens := a.signUpUnverified()

	expectProblem(t, a.do("GET", "/closed", tokens.AccessToken, ""), http.StatusForbidden, "email-not-verified")
	expectProblem(t, a.do("GET", "/closed", "", ""), http.StatusUnauthorized, "unauthorized")
}

func TestAVerifiedTravelerGetsInOnceTheirTokensAreRefreshed(t *testing.T) {
	a := newAPI(t)
	a.withRouteClosedToUnverifiedTravelers()
	tokens := a.signUp()

	// Issued before Verify Email, so it still says Unverified.
	expectProblem(t, a.do("GET", "/closed", tokens.AccessToken, ""), http.StatusForbidden, "email-not-verified")

	expectStatus(t, a.do("GET", "/closed", a.refresh(tokens).AccessToken, ""), http.StatusOK)
	expectStatus(t, a.do("GET", "/closed", a.signIn().AccessToken, ""), http.StatusOK)
}

func TestAnUnverifiedTravelerCanSignInAndSeeThatTheyAreUnverified(t *testing.T) {
	a := newAPI(t)
	a.signUpUnverified()

	tokens := a.signIn()

	a.expectVerified(tokens, false)
	a.expectVerified(a.refresh(tokens), false)
}
