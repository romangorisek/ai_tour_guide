package traveler

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// A Verified Traveler is sent nothing: their access token can still say
// Unverified until it is refreshed, so this is not an error.
func (s *Service) SendVerificationLink(ctx context.Context) error {
	id, ok := IDFromContext(ctx)
	if !ok {
		return ErrUnauthorized
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("send verification link: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var email string
	var verified bool
	err = tx.QueryRowContext(ctx,
		`SELECT email, verified_at IS NOT NULL FROM travelers WHERE id = ?`, id).Scan(&email, &verified)
	// A valid access token can outlive its Traveler by up to 15 minutes.
	if errors.Is(err, sql.ErrNoRows) {
		return ErrUnauthorized
	}
	if err != nil {
		return fmt.Errorf("send verification link: %w", err)
	}
	if verified {
		return nil
	}
	if err := s.sendVerificationLink(ctx, tx, id, email); err != nil {
		return fmt.Errorf("send verification link to traveler %d: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("send verification link: %w", err)
	}
	return nil
}
