package traveler

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var ErrNotFound = errors.New("traveler not found")

type Traveler struct {
	ID            int64  `json:"-"`
	Email         string `json:"email"`
	GuideLanguage string `json:"guideLanguage"`
}

type Service struct {
	db     *sql.DB
	access *AccessTokens
	now    func() time.Time
}

func NewService(conn *sql.DB, access *AccessTokens, now func() time.Time) *Service {
	return &Service{db: conn, access: access, now: now}
}

func (s *Service) VerifyAccessToken(accessToken string) (int64, error) {
	return s.access.Verify(accessToken, s.now())
}

func (s *Service) Get(ctx context.Context, id int64) (Traveler, error) {
	t := Traveler{ID: id}
	err := s.db.QueryRowContext(ctx,
		`SELECT email, guide_language FROM travelers WHERE id = ?`, id).Scan(&t.Email, &t.GuideLanguage)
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
