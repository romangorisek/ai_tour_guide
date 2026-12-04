package server

import (
	"encoding/json"
	"errors"
	"net/http"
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
}{}

func writeProblem(w http.ResponseWriter, p problem) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(p.Status)
	_ = json.NewEncoder(w).Encode(p)
}

// Unknown errors are logged and never sent, so internals don't leak to clients.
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
