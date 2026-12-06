package server

import (
	"net/http"
	"strings"

	"aitourguide/internal/traveler"
)

func requireSignIn(travelers *traveler.Service, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			writeError(w, r, traveler.ErrUnauthorized)
			return
		}
		id, err := travelers.VerifyAccessToken(token)
		if err != nil {
			writeError(w, r, err)
			return
		}
		next(w, r.WithContext(traveler.ContextWithID(r.Context(), id)))
	}
}
