package traveler

// "Token" is not a glossary term: refresh tokens are the auth mechanism of
// ADR-0007, not a domain concept.

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"time"
)

const (
	refreshTokenTTL = 30 * 24 * time.Hour
	// How long an Unverified Traveler is kept before the cleanup deletes them.
	unverifiedTTL = 7 * 24 * time.Hour
)

type TokenPair struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

// Refresh tokens and Verification Link secrets have 256 random bits, so a
// plain SHA-256 is enough to store them: unlike a password, they can't be guessed.
func hashSecret(secret string) []byte {
	h := sha256.Sum256([]byte(secret))
	return h[:]
}

func randomString() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // crypto/rand.Read never returns an error
	return base64.RawURLEncoding.EncodeToString(b)
}

// *sql.DB or *sql.Tx.
type querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func endChain(ctx context.Context, q querier, chainID string) error {
	if _, err := q.ExecContext(ctx, `DELETE FROM refresh_tokens WHERE chain_id = ?`, chainID); err != nil {
		return fmt.Errorf("end refresh token chain: %w", err)
	}
	return nil
}

// Returns ErrNotFound when the Traveler is gone, which the cleanup here can
// itself cause for an Unverified Traveler older than 7 days.
func (s *Service) issueTokens(ctx context.Context, q querier, travelerID int64, chainID string) (TokenPair, error) {
	now := s.now()
	// Expiry only moves forward along a chain, so this removes every expired
	// chain whole, and from live chains only used tokens too old to matter.
	if _, err := q.ExecContext(ctx, `DELETE FROM refresh_tokens WHERE expires_at <= ?`, formatTime(now)); err != nil {
		return TokenPair{}, fmt.Errorf("delete expired refresh tokens: %w", err)
	}
	if _, err := q.ExecContext(ctx,
		`DELETE FROM travelers WHERE verified_at IS NULL AND created_at <= ?`, formatTime(now.Add(-unverifiedTTL))); err != nil {
		return TokenPair{}, fmt.Errorf("delete unverified travelers: %w", err)
	}
	var verified bool
	err := q.QueryRowContext(ctx,
		`SELECT verified_at IS NOT NULL FROM travelers WHERE id = ?`, travelerID).Scan(&verified)
	if errors.Is(err, sql.ErrNoRows) {
		return TokenPair{}, ErrNotFound
	}
	if err != nil {
		return TokenPair{}, fmt.Errorf("read traveler %d: %w", travelerID, err)
	}
	refresh := randomString()
	_, err = q.ExecContext(ctx,
		`INSERT INTO refresh_tokens (token_hash, traveler_id, chain_id, expires_at, created_at) VALUES (?, ?, ?, ?, ?)`,
		hashSecret(refresh), travelerID, chainID, formatTime(now.Add(refreshTokenTTL)), formatTime(now))
	if err != nil {
		return TokenPair{}, fmt.Errorf("store refresh token: %w", err)
	}
	return TokenPair{AccessToken: s.access.Issue(travelerID, verified, now), RefreshToken: refresh}, nil
}
