package server

import (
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
