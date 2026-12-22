package server

import (
	"log/slog"
	"net/http"

	"aitourguide/internal/traveler"
)

// request and response are there for the spec test (ADR-0006), which compares
// their json tags with openapi.json.
type route struct {
	method   string
	path     string
	handler  http.HandlerFunc
	signedIn bool
	request  any
	response any
}

// "tokens" is not a glossary term: the token routes are the auth mechanism of
// ADR-0007, not a domain concept.
func routes(t *traveler.Service) []route {
	return []route{
		{method: http.MethodGet, path: "/health", handler: handleHealth, response: healthResponse{}},
		{method: http.MethodPost, path: "/travelers", handler: withBody(http.StatusCreated, t.SignUp),
			request: traveler.SignUpRequest{}, response: traveler.TokenPair{}},
		{method: http.MethodGet, path: "/travelers/me", handler: noBody(t.Me), signedIn: true,
			response: traveler.Traveler{}},
		{method: http.MethodPost, path: "/tokens", handler: withBody(http.StatusCreated, t.SignIn),
			request: traveler.SignInRequest{}, response: traveler.TokenPair{}},
		{method: http.MethodPost, path: "/tokens/refresh", handler: withBody(http.StatusOK, t.Refresh),
			request: traveler.RefreshRequest{}, response: traveler.TokenPair{}},
		{method: http.MethodDelete, path: "/tokens/current", handler: noContent(t.SignOut),
			request: traveler.SignOutRequest{}},
	}
}

func NewRouter(logger *slog.Logger, travelers *traveler.Service) http.Handler {
	mux := http.NewServeMux()
	for _, r := range routes(travelers) {
		h := r.handler
		if r.signedIn {
			h = requireSignIn(travelers, h)
		}
		mux.HandleFunc(r.method+" "+r.path, h)
	}
	return withRequestID(logger, mux)
}
