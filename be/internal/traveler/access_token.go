package traveler

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// "Token" is not a glossary term: access and refresh tokens are the auth
// mechanism of ADR-0007, not a domain concept.

const accessTokenTTL = 15 * time.Minute

var ErrUnauthorized = errors.New("unauthorized")

type AccessTokens struct {
	secret []byte
}

func NewAccessTokens(secret []byte) (*AccessTokens, error) {
	if len(secret) < 32 {
		return nil, fmt.Errorf("access token secret is %d bytes, want at least 32", len(secret))
	}
	return &AccessTokens{secret: secret}, nil
}

// Verified rides in the token so that routes closed to Unverified Travelers
// still need no database read.
type accessClaims struct {
	jwt.RegisteredClaims
	Verified bool `json:"verified"`
}

type SignedIn struct {
	TravelerID int64
	Verified   bool
}

func (a *AccessTokens) Issue(signedIn SignedIn, now time.Time) string {
	claims := accessClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(signedIn.TravelerID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTokenTTL)),
		},
		Verified: signedIn.Verified,
	}
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(a.secret)
	if err != nil {
		// HS256 signing with a []byte key has no failure path.
		panic(fmt.Sprintf("sign access token: %v", err))
	}
	return s
}

// Checked without a database read (ADR-0007).
func (a *AccessTokens) Verify(token string, now time.Time) (SignedIn, error) {
	var claims accessClaims
	_, err := jwt.ParseWithClaims(token, &claims,
		func(*jwt.Token) (any, error) { return a.secret, nil },
		// Pinning the algorithm stops a token from choosing its own, such as "none".
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(func() time.Time { return now }),
	)
	if err != nil {
		return SignedIn{}, fmt.Errorf("%w: %w", ErrUnauthorized, err)
	}
	id, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil {
		return SignedIn{}, fmt.Errorf("%w: subject %q is not a Traveler ID", ErrUnauthorized, claims.Subject)
	}
	return SignedIn{TravelerID: id, Verified: claims.Verified}, nil
}
