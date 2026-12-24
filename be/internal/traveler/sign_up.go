package traveler

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"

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

// Deliberately loose: an email is only really checked by sending to it. Spaces
// and control characters are refused because the address goes into an email
// header, where a line break would start a new header.
func validEmail(email string) bool {
	return strings.Contains(email, "@") &&
		!strings.ContainsFunc(email, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) })
}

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

	// An Unverified Traveler may not own the email, so a new Sign Up with it
	// replaces them; their refresh tokens and Verification Links go with them.
	var existingID, newestID int64
	var verified bool
	// nil lets sqlite choose, which gives a new row max(id)+1. A replacement
	// gets an id above the Traveler it replaces instead: otherwise it would
	// reuse the deleted newest id, and that Traveler's access tokens would
	// work for the new one.
	var newID any
	err = tx.QueryRowContext(ctx,
		`SELECT id, verified_at IS NOT NULL, (SELECT max(id) FROM travelers) FROM travelers WHERE email = ?`,
		email).Scan(&existingID, &verified, &newestID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return TokenPair{}, fmt.Errorf("sign up: %w", err)
	case verified:
		return TokenPair{}, ErrEmailTaken
	default:
		newID = newestID + 1
		if _, err := tx.ExecContext(ctx, `DELETE FROM travelers WHERE id = ?`, existingID); err != nil {
			return TokenPair{}, fmt.Errorf("sign up: replace unverified traveler %d: %w", existingID, err)
		}
	}

	var id int64
	err = tx.QueryRowContext(ctx,
		`INSERT INTO travelers (id, email, password_hash, guide_language, created_at) VALUES (?, ?, ?, ?, ?) RETURNING id`,
		newID, email, hash, req.GuideLanguage, formatTime(s.now())).Scan(&id)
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
	if err := s.sendVerificationLink(ctx, tx, id, email); err != nil {
		return TokenPair{}, fmt.Errorf("sign up: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return TokenPair{}, fmt.Errorf("sign up: %w", err)
	}
	return tokens, nil
}
