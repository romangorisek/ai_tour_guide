// Package server wires the domain packages into HTTP routes, adds the
// middleware and maps errors to RFC 9457 problem responses.
package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// route is one registered endpoint. request and response are zero values of
// its JSON body types, or nil when it has none; the spec test compares them
// with be/openapi.json (ADR-0006).
type route struct {
	method   string
	path     string
	handler  http.HandlerFunc
	request  any
	response any
}

// routes is the route table that NewRouter registers.
func routes() []route {
	return []route{
		{method: http.MethodGet, path: "/health", handler: handleHealth, response: healthResponse{}},
	}
}

// NewRouter registers all API routes behind the request-ID middleware, which
// logs to logger.
func NewRouter(logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	for _, r := range routes() {
		mux.HandleFunc(r.method+" "+r.path, r.handler)
	}
	return withRequestID(logger, mux)
}

type healthResponse struct {
	Status string `json:"status"`
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
