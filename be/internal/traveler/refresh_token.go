package traveler

// "Token" is not a glossary term: refresh tokens are the auth mechanism of
// ADR-0007, not a domain concept.

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"fmt"
	"time"
)

const refreshTokenTTL = 30 * 24 * time.Hour

type TokenPair struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

// The token has 256 random bits, so a plain SHA-256 is enough to store it:
// unlike a password, it can't be guessed.
func hashRefreshToken(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

func randomString() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // crypto/rand.Read never returns an error
	return base64.RawURLEncoding.EncodeToString(b)
}

type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func endChain(ctx context.Context, q execer, chainID string) error {
	if _, err := q.ExecContext(ctx, `DELETE FROM refresh_tokens WHERE chain_id = ?`, chainID); err != nil {
		return fmt.Errorf("end refresh token chain: %w", err)
	}
	return nil
}

func (s *Service) issueTokens(ctx context.Context, q execer, travelerID int64, chainID string) (TokenPair, error) {
	now := s.now()
	// Expiry only moves forward along a chain, so this removes every expired
	// chain whole, and from live chains only used tokens too old to matter.
	if _, err := q.ExecContext(ctx, `DELETE FROM refresh_tokens WHERE expires_at <= ?`, formatTime(now)); err != nil {
		return TokenPair{}, fmt.Errorf("delete expired refresh tokens: %w", err)
	}
	refresh := randomString()
	_, err := q.ExecContext(ctx,
		`INSERT INTO refresh_tokens (token_hash, traveler_id, chain_id, expires_at, created_at) VALUES (?, ?, ?, ?, ?)`,
		hashRefreshToken(refresh), travelerID, chainID, formatTime(now.Add(refreshTokenTTL)), formatTime(now))
	if err != nil {
		return TokenPair{}, fmt.Errorf("store refresh token: %w", err)
	}
	return TokenPair{AccessToken: s.access.Issue(travelerID, now), RefreshToken: refresh}, nil
}
