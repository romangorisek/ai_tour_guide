package traveler

import (
	"context"
	"errors"
	"fmt"
	"time"

	"aitourguide/internal/mail"
)

const verificationLinkTTL = 24 * time.Hour

var (
	ErrEmailNotVerified = errors.New("email not verified")
	ErrEmailNotSent     = errors.New("email not sent")
)

// Sent inside the caller's transaction and before its commit, so a Sign Up
// whose email can't be sent saves nothing.
func (s *Service) sendVerificationLink(ctx context.Context, q querier, travelerID int64, email string) error {
	now := s.now()
	// A new link makes the earlier ones invalid. Used ones stay, so that
	// opening one again says it was used.
	if _, err := q.ExecContext(ctx,
		`DELETE FROM verification_links WHERE traveler_id = ? AND used_at IS NULL`, travelerID); err != nil {
		return fmt.Errorf("delete earlier verification links: %w", err)
	}
	secret := randomString()
	if _, err := q.ExecContext(ctx,
		`INSERT INTO verification_links (secret_hash, traveler_id, expires_at, created_at) VALUES (?, ?, ?, ?)`,
		hashSecret(secret), travelerID, formatTime(now.Add(verificationLinkTTL)), formatTime(now)); err != nil {
		return fmt.Errorf("store verification link: %w", err)
	}
	if err := s.mailer.Send(ctx, verificationEmail(email, s.publicURL+"/verification-links/"+secret)); err != nil {
		return fmt.Errorf("%w: %w", ErrEmailNotSent, err)
	}
	return nil
}

func verificationEmail(to, link string) mail.Message {
	return mail.Message{
		To:      to,
		Subject: "Verify your email for AI Tour Guide",
		Body: "Hello,\n\n" +
			"Open this link to verify your email for AI Tour Guide:\n\n" +
			link + "\n\n" +
			"The link works once, for 24 hours. If you didn't sign up for AI Tour Guide, you can ignore this email.\n",
	}
}
