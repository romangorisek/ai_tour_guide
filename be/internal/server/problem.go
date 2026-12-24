package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"aitourguide/internal/traveler"
)

// Type is the frontend's i18n key, so a code never changes once shipped.
type problem struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail,omitempty"`
}

var internalError = problem{
	Type:   "internal-error",
	Title:  "Something went wrong on our side.",
	Status: http.StatusInternalServerError,
}

// Each sentinel error a handler can return needs an entry here: anything
// missing becomes a 500.
var knownErrors = []struct {
	err     error
	problem problem
}{
	{errInvalidRequest, problem{Type: "invalid-request", Title: "The request body is not valid JSON.", Status: http.StatusBadRequest}},
	{traveler.ErrInvalidEmail, problem{Type: "invalid-email", Title: "The email address is not valid.", Status: http.StatusBadRequest}},
	{traveler.ErrInvalidPassword, problem{Type: "invalid-password", Title: "The password must be 1 to 1,024 bytes long.", Status: http.StatusBadRequest}},
	{traveler.ErrInvalidGuideLanguage, problem{Type: "invalid-guide-language", Title: "The Guide Language is not a language code.", Status: http.StatusBadRequest}},
	{traveler.ErrEmailTaken, problem{Type: "email-taken", Title: "A Traveler with this email already exists.", Status: http.StatusConflict}},
	{traveler.ErrInvalidCredentials, problem{Type: "invalid-credentials", Title: "The email or password is wrong.", Status: http.StatusUnauthorized}},
	{traveler.ErrInvalidRefreshToken, problem{Type: "invalid-refresh-token", Title: "The refresh token is not valid.", Status: http.StatusUnauthorized}},
	{traveler.ErrUnauthorized, problem{Type: "unauthorized", Title: "Sign In is needed.", Status: http.StatusUnauthorized}},
	{traveler.ErrEmailNotVerified, problem{Type: "email-not-verified", Title: "Verify Email is needed.", Status: http.StatusForbidden}},
	{traveler.ErrEmailNotSent, problem{Type: "email-not-sent", Title: "The email could not be sent.", Status: http.StatusServiceUnavailable}},
}

func writeProblem(w http.ResponseWriter, p problem) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(p.Status)
	_ = json.NewEncoder(w).Encode(p)
}

// Unknown errors are logged and never sent, so internals don't leak to clients.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	for _, k := range knownErrors {
		if errors.Is(err, k.err) {
			// A known server-side failure still needs its cause in the logs.
			if k.problem.Status >= http.StatusInternalServerError {
				loggerFrom(r.Context()).Error("request failed", "err", err)
			}
			writeProblem(w, k.problem)
			return
		}
	}
	loggerFrom(r.Context()).Error("unexpected error", "err", err)
	writeProblem(w, internalError)
}
