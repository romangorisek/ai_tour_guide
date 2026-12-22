package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"aitourguide/internal/db"
	"aitourguide/internal/traveler"
)

type api struct {
	t      *testing.T
	router http.Handler
}

func newAPI(t *testing.T) api {
	t.Helper()
	conn, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if _, err := db.Migrate(context.Background(), conn, db.Migrations); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	access, err := traveler.NewAccessTokens([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	return api{t: t, router: NewRouter(discardLogger(), traveler.NewService(conn, access, time.Now))}
}

func (a api) do(method, path, accessToken, body string) *httptest.ResponseRecorder {
	a.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+accessToken)
	}
	rec := httptest.NewRecorder()
	a.router.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	return v
}

func expectProblem(t *testing.T, rec *httptest.ResponseRecorder, status int, typ string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d (body %q)", rec.Code, status, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Fatalf("Content-Type = %q, want application/problem+json", got)
	}
	if p := decode[problem](t, rec); p.Type != typ || p.Status != status {
		t.Fatalf("problem = %+v, want type %q and status %d", p, typ, status)
	}
}

const anaSignUp = `{"email":"Ana@Example.com","password":"secret","guideLanguage":"sl"}`

func TestSignUpRefreshAndSignOutOverHTTP(t *testing.T) {
	a := newAPI(t)

	rec := a.do("POST", "/travelers", "", anaSignUp)
	if rec.Code != http.StatusCreated {
		t.Fatalf("sign up: status %d, want 201 (body %q)", rec.Code, rec.Body.String())
	}
	tokens := decode[traveler.TokenPair](t, rec)

	rec = a.do("GET", "/travelers/me", tokens.AccessToken, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("me: status %d, want 200 (body %q)", rec.Code, rec.Body.String())
	}
	if got := rec.Body.String(); got != "{\"email\":\"ana@example.com\",\"guideLanguage\":\"sl\"}\n" {
		t.Fatalf("me: body %q", got)
	}

	rec = a.do("POST", "/tokens/refresh", "", `{"refreshToken":"`+tokens.RefreshToken+`"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("refresh: status %d, want 200 (body %q)", rec.Code, rec.Body.String())
	}
	tokens = decode[traveler.TokenPair](t, rec)

	rec = a.do("DELETE", "/tokens/current", tokens.AccessToken, `{"refreshToken":"`+tokens.RefreshToken+`"}`)
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("sign out: status %d body %q, want 204 and no body", rec.Code, rec.Body.String())
	}

	rec = a.do("POST", "/tokens/refresh", "", `{"refreshToken":"`+tokens.RefreshToken+`"}`)
	expectProblem(t, rec, http.StatusUnauthorized, "invalid-refresh-token")
}

func TestSignInOverHTTP(t *testing.T) {
	a := newAPI(t)
	a.do("POST", "/travelers", "", anaSignUp)

	rec := a.do("POST", "/tokens", "", `{"email":"ana@example.com","password":"secret"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("sign in: status %d, want 201 (body %q)", rec.Code, rec.Body.String())
	}
	if tokens := decode[traveler.TokenPair](t, rec); tokens.AccessToken == "" || tokens.RefreshToken == "" {
		t.Fatalf("sign in: tokens %+v, want both", tokens)
	}

	rec = a.do("POST", "/tokens", "", `{"email":"ana@example.com","password":"wrong"}`)
	expectProblem(t, rec, http.StatusUnauthorized, "invalid-credentials")
}

func TestSignUpProblemsOverHTTP(t *testing.T) {
	a := newAPI(t)
	a.do("POST", "/travelers", "", anaSignUp)

	tests := []struct {
		name, body string
		status     int
		typ        string
	}{
		{"email taken", anaSignUp, http.StatusConflict, "email-taken"},
		{"invalid email", `{"email":"nope","password":"secret","guideLanguage":"sl"}`, http.StatusBadRequest, "invalid-email"},
		{"invalid password", `{"email":"bob@example.com","password":"","guideLanguage":"sl"}`, http.StatusBadRequest, "invalid-password"},
		{"invalid Guide Language", `{"email":"bob@example.com","password":"x","guideLanguage":""}`, http.StatusBadRequest, "invalid-guide-language"},
		{"malformed JSON", `{"email":`, http.StatusBadRequest, "invalid-request"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expectProblem(t, a.do("POST", "/travelers", "", tt.body), tt.status, tt.typ)
		})
	}
}

func TestMeNeedsAValidAccessToken(t *testing.T) {
	a := newAPI(t)
	for name, token := range map[string]string{"no token": "", "bad token": "not-a-jwt"} {
		t.Run(name, func(t *testing.T) {
			expectProblem(t, a.do("GET", "/travelers/me", token, ""), http.StatusUnauthorized, "unauthorized")
		})
	}
}
