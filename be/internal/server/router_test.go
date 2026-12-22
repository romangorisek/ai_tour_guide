package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func discardLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	NewRouter(discardLogger(), nil).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got, want := rec.Body.String(), "{\"status\":\"ok\"}\n"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

func TestHealthWrongMethod(t *testing.T) {
	rec := httptest.NewRecorder()
	NewRouter(discardLogger(), nil).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/health", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestEveryRequestGetsAnIDInTheHeaderAndTheLogs(t *testing.T) {
	var logs bytes.Buffer
	router := NewRouter(slog.New(slog.NewTextHandler(&logs, nil)), nil)

	first, second := httptest.NewRecorder(), httptest.NewRecorder()
	router.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/health", nil))
	router.ServeHTTP(second, httptest.NewRequest(http.MethodGet, "/health", nil))

	id := first.Header().Get("X-Request-ID")
	if id == "" {
		t.Fatal("X-Request-ID header is empty")
	}
	if id == second.Header().Get("X-Request-ID") {
		t.Fatalf("two requests share the ID %q", id)
	}
	if !strings.Contains(logs.String(), "requestId="+id) {
		t.Fatalf("logs %q do not mention requestId=%s", logs.String(), id)
	}
}

func TestUnknownErrorBecomesAGeneric500AndIsOnlyLogged(t *testing.T) {
	var logs bytes.Buffer
	handler := withRequestID(slog.New(slog.NewTextHandler(&logs, nil)),
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			writeError(w, r, errors.New("disk on fire at /var/secret"))
		}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/anything", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Fatalf("Content-Type = %q, want application/problem+json", got)
	}
	var p problem
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("decode problem: %v", err)
	}
	if p.Type != "internal-error" || p.Status != 500 || p.Title == "" {
		t.Fatalf("problem = %+v, want type internal-error, status 500 and a title", p)
	}
	if strings.Contains(rec.Body.String(), "disk on fire") {
		t.Fatalf("response %q leaks the internal error", rec.Body.String())
	}
	if !strings.Contains(logs.String(), "disk on fire") {
		t.Fatalf("logs %q do not record the internal error", logs.String())
	}
}
