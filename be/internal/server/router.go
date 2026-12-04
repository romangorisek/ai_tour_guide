package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// request and response are there for the spec test (ADR-0006), which compares
// their json tags with openapi.json.
type route struct {
	method   string
	path     string
	handler  http.HandlerFunc
	request  any
	response any
}

func routes() []route {
	return []route{
		{method: http.MethodGet, path: "/health", handler: handleHealth, response: healthResponse{}},
	}
}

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
