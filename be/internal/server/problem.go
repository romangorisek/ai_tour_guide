package server

import (
	"encoding/json"
	"errors"
	"net/http"
)

// problem is an RFC 9457 problem response. Type is a stable kebab-case code
// that the frontend uses as its i18n key.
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

// knownErrors maps the domain packages' sentinel errors to the problem each
// one becomes. Add an entry with each new sentinel error a handler returns.
var knownErrors = []struct {
	err     error
	problem problem
}{}

func writeProblem(w http.ResponseWriter, p problem) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(p.Status)
	_ = json.NewEncoder(w).Encode(p)
}

// writeError answers with the problem a known error maps to. Any other error
// becomes a generic 500, and the real error is only logged.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	for _, k := range knownErrors {
		if errors.Is(err, k.err) {
			writeProblem(w, k.problem)
			return
		}
	}
	loggerFrom(r.Context()).Error("unexpected error", "err", err)
	writeProblem(w, internalError)
}
