package traveler

// "Token" is not a glossary term: Sign Out ends a refresh token chain (ADR-0007).

import (
	"context"
	"fmt"
)

type SignOutRequest struct {
	RefreshToken string `json:"refreshToken"`
}

// Ends the device's whole chain, so a used token from it is also dead. An
// unknown token is not an error: the device is signed out either way.
func (s *Service) SignOut(ctx context.Context, req SignOutRequest) error {
	_, err := s.db.ExecContext(ctx,
		`DELETE FROM refresh_tokens WHERE chain_id = (SELECT chain_id FROM refresh_tokens WHERE token_hash = ?)`,
		hashRefreshToken(req.RefreshToken))
	if err != nil {
		return fmt.Errorf("sign out: %w", err)
	}
	return nil
}
