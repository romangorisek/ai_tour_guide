package traveler

import (
	"context"
	"errors"
)

type idKey struct{}

// ContextWithID is how the auth middleware hands the signed-in Traveler to handlers.
func ContextWithID(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, idKey{}, id)
}

func IDFromContext(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(idKey{}).(int64)
	return id, ok
}

func (s *Service) Me(ctx context.Context) (Traveler, error) {
	id, ok := IDFromContext(ctx)
	if !ok {
		return Traveler{}, ErrUnauthorized
	}
	t, err := s.Get(ctx, id)
	// A valid access token can outlive its Traveler by up to 15 minutes.
	if errors.Is(err, ErrNotFound) {
		return Traveler{}, ErrUnauthorized
	}
	return t, err
}
