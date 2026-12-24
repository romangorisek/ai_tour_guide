package traveler

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"aitourguide/internal/mail"
)

var ErrNotFound = errors.New("traveler not found")

type Traveler struct {
	ID            int64  `json:"-"`
	Email         string `json:"email"`
	GuideLanguage string `json:"guideLanguage"`
	Verified      bool   `json:"verified"`
}

type Service struct {
	db     *sql.DB
	access *AccessTokens
	mailer mail.Mailer
	// The API's public address, which Verification Links start with.
	publicURL string
	now       func() time.Time
}

func NewService(conn *sql.DB, access *AccessTokens, mailer mail.Mailer, publicURL string, now func() time.Time) *Service {
	return &Service{db: conn, access: access, mailer: mailer, publicURL: publicURL, now: now}
}

func (s *Service) VerifyAccessToken(accessToken string) (SignedIn, error) {
	return s.access.Verify(accessToken, s.now())
}

func (s *Service) Get(ctx context.Context, id int64) (Traveler, error) {
	t := Traveler{ID: id}
	err := s.db.QueryRowContext(ctx,
		`SELECT email, guide_language, verified_at IS NOT NULL FROM travelers WHERE id = ?`, id).Scan(&t.Email, &t.GuideLanguage, &t.Verified)
	if errors.Is(err, sql.ErrNoRows) {
		return Traveler{}, ErrNotFound
	}
	if err != nil {
		return Traveler{}, fmt.Errorf("get traveler %d: %w", id, err)
	}
	return t, nil
}

// One fixed width, so stored times compare correctly as strings.
const timeFormat = "2006-01-02T15:04:05Z"

func formatTime(t time.Time) string { return t.UTC().Format(timeFormat) }
