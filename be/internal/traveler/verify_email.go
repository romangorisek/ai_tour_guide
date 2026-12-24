package traveler

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type VerifyEmailOutcome int

const (
	EmailVerified VerifyEmailOutcome = iota
	VerificationLinkUsed
	// Also an unknown link, such as one replaced by a newer link.
	VerificationLinkExpired
)

func (s *Service) VerifyEmail(ctx context.Context, secret string) (VerifyEmailOutcome, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("verify email: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	now := formatTime(s.now())
	var id, travelerID int64
	var used bool
	var expiresAt string
	err = tx.QueryRowContext(ctx,
		`SELECT id, traveler_id, used_at IS NOT NULL, expires_at FROM verification_links WHERE secret_hash = ?`,
		hashSecret(secret)).Scan(&id, &travelerID, &used, &expiresAt)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return VerificationLinkExpired, nil
	case err != nil:
		return 0, fmt.Errorf("verify email: %w", err)
	case used:
		return VerificationLinkUsed, nil
	case expiresAt <= now:
		return VerificationLinkExpired, nil
	}

	// Conditional, so of two requests racing with one link only one wins.
	res, err := tx.ExecContext(ctx,
		`UPDATE verification_links SET used_at = ? WHERE id = ? AND used_at IS NULL`, now, id)
	if err != nil {
		return 0, fmt.Errorf("verify email: mark used: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return 0, fmt.Errorf("verify email: mark used: %w", err)
	} else if n == 0 {
		return VerificationLinkUsed, nil
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE travelers SET verified_at = ? WHERE id = ? AND verified_at IS NULL`, now, travelerID); err != nil {
		return 0, fmt.Errorf("verify email: traveler %d: %w", travelerID, err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("verify email: %w", err)
	}
	return EmailVerified, nil
}
