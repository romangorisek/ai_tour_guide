package server

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"aitourguide/internal/db"
	"aitourguide/internal/mail"
	"aitourguide/internal/traveler"
)

var testSecret = []byte("0123456789abcdef0123456789abcdef")

// api is the whole backend on its own migrated in-memory database, with a clock
// the test controls.
type api struct {
	t         *testing.T
	router    http.Handler
	travelers *traveler.Service
	db        *sql.DB
	logs      *bytes.Buffer
	now       time.Time
	mailer    *fakeMailer
}

const testPublicURL = "https://api.example.com"

// fakeMailer records what it is given, so a test can open the link in an email.
type fakeMailer struct {
	sent []mail.Message
	fail error
}

func (m *fakeMailer) Send(_ context.Context, msg mail.Message) error {
	if m.fail != nil {
		return m.fail
	}
	m.sent = append(m.sent, msg)
	return nil
}

func newAPI(t *testing.T) *api {
	t.Helper()
	conn, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if _, err := db.Migrate(context.Background(), conn, db.Migrations); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	access, err := traveler.NewAccessTokens(testSecret)
	if err != nil {
		t.Fatal(err)
	}
	a := &api{t: t, db: conn, logs: &bytes.Buffer{}, now: time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC), mailer: &fakeMailer{}}
	a.travelers = traveler.NewService(conn, access, a.mailer, testPublicURL, func() time.Time { return a.now })
	a.router = NewRouter(slog.New(slog.NewTextHandler(a.logs, nil)), a.travelers)
	return a
}

func (a *api) do(method, path, accessToken, body string) *httptest.ResponseRecorder {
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

func expectStatus(t *testing.T, rec *httptest.ResponseRecorder, status int) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d (body %q)", rec.Code, status, rec.Body.String())
	}
}

func expectProblem(t *testing.T, rec *httptest.ResponseRecorder, status int, typ string) {
	t.Helper()
	expectStatus(t, rec, status)
	if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Fatalf("Content-Type = %q, want application/problem+json", got)
	}
	if p := decode[problem](t, rec); p.Type != typ || p.Status != status || p.Title == "" {
		t.Fatalf("problem = %+v, want type %q, status %d and a title", p, typ, status)
	}
}
