package traveler

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// One error for every failure, so Sign In doesn't say which part was wrong.
var ErrInvalidCredentials = errors.New("invalid credentials")

type SignInRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Service) SignIn(ctx context.Context, req SignInRequest) (TokenPair, error) {
	if !validPassword(req.Password) {
		return TokenPair{}, ErrInvalidCredentials
	}
	var id int64
	var hash string
	err := s.db.QueryRowContext(ctx,
		`SELECT id, password_hash FROM travelers WHERE email = ?`, normalizeEmail(req.Email)).Scan(&id, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return TokenPair{}, ErrInvalidCredentials
	}
	if err != nil {
		return TokenPair{}, fmt.Errorf("sign in: %w", err)
	}
	ok, err := VerifyPassword(hash, req.Password)
	if err != nil {
		return TokenPair{}, fmt.Errorf("sign in traveler %d: %w", id, err)
	}
	if !ok {
		return TokenPair{}, ErrInvalidCredentials
	}
	tokens, err := s.issueTokens(ctx, s.db, id, randomString())
	if errors.Is(err, ErrNotFound) {
		return TokenPair{}, ErrInvalidCredentials
	}
	if err != nil {
		return TokenPair{}, fmt.Errorf("sign in: %w", err)
	}
	return tokens, nil
}
