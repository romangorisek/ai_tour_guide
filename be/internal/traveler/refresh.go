package traveler

// "Token" is not a glossary term: refresh is the auth mechanism of ADR-0007.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var ErrInvalidRefreshToken = errors.New("invalid refresh token")

type RefreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

func (s *Service) Refresh(ctx context.Context, req RefreshRequest) (TokenPair, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return TokenPair{}, fmt.Errorf("refresh: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	now := formatTime(s.now())
	var id, travelerID int64
	var chainID, expiresAt string
	err = tx.QueryRowContext(ctx,
		`SELECT id, traveler_id, chain_id, expires_at FROM refresh_tokens WHERE token_hash = ?`,
		hashSecret(req.RefreshToken)).Scan(&id, &travelerID, &chainID, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && expiresAt <= now) {
		return TokenPair{}, ErrInvalidRefreshToken
	}
	if err != nil {
		return TokenPair{}, fmt.Errorf("refresh: %w", err)
	}

	// Conditional, so of two refreshes racing with one token only one wins.
	res, err := tx.ExecContext(ctx,
		`UPDATE refresh_tokens SET used_at = ? WHERE id = ? AND used_at IS NULL`, now, id)
	if err != nil {
		return TokenPair{}, fmt.Errorf("refresh: mark used: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return TokenPair{}, fmt.Errorf("refresh: mark used: %w", err)
	} else if n == 0 {
		// A used token came back, so it was copied: end this device's chain,
		// whoever holds its newest token. Other devices stay signed in.
		if err := endChain(ctx, tx, chainID); err != nil {
			return TokenPair{}, fmt.Errorf("refresh: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return TokenPair{}, fmt.Errorf("refresh: %w", err)
		}
		return TokenPair{}, ErrInvalidRefreshToken
	}

	tokens, err := s.issueTokens(ctx, tx, travelerID, chainID)
	if errors.Is(err, ErrNotFound) {
		return TokenPair{}, ErrInvalidRefreshToken
	}
	if err != nil {
		return TokenPair{}, fmt.Errorf("refresh: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return TokenPair{}, fmt.Errorf("refresh: %w", err)
	}
	return tokens, nil
}
