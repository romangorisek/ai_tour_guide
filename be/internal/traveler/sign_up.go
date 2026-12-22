package traveler

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

var (
	ErrInvalidEmail         = errors.New("invalid email")
	ErrInvalidPassword      = errors.New("invalid password")
	ErrInvalidGuideLanguage = errors.New("invalid guide language")
	ErrEmailTaken           = errors.New("email taken")
)

// The upper limit only stops oversized hashing work; there are no other rules.
const maxPasswordBytes = 1024

// A primary language subtag such as "sl", as the app sends it.
var guideLanguagePattern = regexp.MustCompile(`^[a-z]{2,3}$`)

func normalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

// Deliberately loose: an email is only really checked by sending to it.
func validEmail(email string) bool { return email != "" && strings.Contains(email, "@") }

func validPassword(password string) bool {
	return len(password) >= 1 && len(password) <= maxPasswordBytes
}

type SignUpRequest struct {
	Email         string `json:"email"`
	Password      string `json:"password"`
	GuideLanguage string `json:"guideLanguage"`
}

func (s *Service) SignUp(ctx context.Context, req SignUpRequest) (TokenPair, error) {
	email := normalizeEmail(req.Email)
	switch {
	case !validEmail(email):
		return TokenPair{}, ErrInvalidEmail
	case !validPassword(req.Password):
		return TokenPair{}, ErrInvalidPassword
	case !guideLanguagePattern.MatchString(req.GuideLanguage):
		return TokenPair{}, ErrInvalidGuideLanguage
	}
	hash := HashPassword(req.Password)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return TokenPair{}, fmt.Errorf("sign up: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var id int64
	err = tx.QueryRowContext(ctx,
		`INSERT INTO travelers (email, password_hash, guide_language, created_at) VALUES (?, ?, ?, ?) RETURNING id`,
		email, hash, req.GuideLanguage, formatTime(s.now())).Scan(&id)
	var sqliteErr *sqlite.Error
	if errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
		return TokenPair{}, ErrEmailTaken
	}
	if err != nil {
		return TokenPair{}, fmt.Errorf("sign up: insert traveler: %w", err)
	}
	tokens, err := s.issueTokens(ctx, tx, id, randomString())
	if err != nil {
		return TokenPair{}, fmt.Errorf("sign up: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return TokenPair{}, fmt.Errorf("sign up: %w", err)
	}
	return tokens, nil
}
