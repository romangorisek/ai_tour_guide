package server

import (
	"net/http"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	a := newAPI(t)

	rec := a.do("GET", "/health", "", "")
	expectStatus(t, rec, http.StatusOK)
	if got, want := rec.Body.String(), "{\"status\":\"ok\"}\n"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}

	expectStatus(t, a.do("POST", "/health", "", ""), http.StatusMethodNotAllowed)
}

func TestEveryRequestGetsAnIDInTheHeaderAndTheLogs(t *testing.T) {
	a := newAPI(t)

	id := a.do("GET", "/health", "", "").Header().Get("X-Request-ID")
	other := a.do("GET", "/health", "", "").Header().Get("X-Request-ID")

	if id == "" || id == other {
		t.Fatalf("request IDs = %q and %q, want two different IDs", id, other)
	}
	if !strings.Contains(a.logs.String(), "requestId="+id) {
		t.Fatalf("logs %q do not mention requestId=%s", a.logs.String(), id)
	}
}

func TestUnknownErrorBecomesAGeneric500AndIsOnlyLogged(t *testing.T) {
	a := newAPI(t)
	if err := a.db.Close(); err != nil {
		t.Fatal(err)
	}

	rec := a.do("POST", "/tokens", "", `{"email":"ana@example.com","password":"secret"}`)

	expectProblem(t, rec, http.StatusInternalServerError, "internal-error")
	const cause = "database is closed"
	if strings.Contains(rec.Body.String(), cause) {
		t.Fatalf("response %q leaks the internal error", rec.Body.String())
	}
	if !strings.Contains(a.logs.String(), cause) {
		t.Fatalf("logs %q do not record the internal error", a.logs.String())
	}
}
