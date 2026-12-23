package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api-new/internal/user"
)

const (
	Issuer          = "addis-eats-api"
	Audience        = "addis-eats-clients"
	AccessTokenTTL  = 15 * time.Minute
	RefreshTokenTTL = 7 * 24 * time.Hour
)

// ErrInvalidToken is returned for every token failure (missing, expired, bad signature, bad alg).
var ErrInvalidToken = errors.New("invalid token")

// Claims holds the verified identity extracted from an access token.
type Claims struct {
	Sub  string
	Role user.Role
}

// TokenPair matches the OAuth-style login/refresh response shape (Day 61).
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
}

// Auth signs and verifies HS256 JWTs using a required secret from the environment.
type Auth struct {
	secret []byte
}

// New constructs an Auth helper. Refuses empty secrets.
func New(secret string) (*Auth, error) {
	if secret == "" {
		return nil, errors.New("JWT secret is required")
	}
	return &Auth{secret: []byte(secret)}, nil
}

// NewAccessToken creates a 15-minute HS256 JWT carrying only sub and role (Day 61).
func (a *Auth) NewAccessToken(u user.User) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":  u.ID,
		"role": string(u.Role),
		"iss":  Issuer,
		"aud":  Audience,
		"iat":  now.Unix(),
		"exp":  now.Add(AccessTokenTTL).Unix(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tok.SignedString(a.secret)
}

// Verify parses and validates an access token with algorithm, issuer, audience,
// and expiry pinned (Day 61).
func (a *Auth) Verify(raw string) (Claims, error) {
	tok, err := jwt.Parse(raw, func(t *jwt.Token) (any, error) {
		return a.secret, nil
	},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer(Issuer),
		jwt.WithAudience(Audience),
		jwt.WithExpirationRequired(),
	)
	if err != nil || !tok.Valid {
		return Claims{}, ErrInvalidToken
	}

	mapClaims, ok := tok.Claims.(jwt.MapClaims)
	if !ok {
		return Claims{}, ErrInvalidToken
	}

	sub, err := mapClaims.GetSubject()
	if err != nil || sub == "" {
		return Claims{}, ErrInvalidToken
	}

	roleStr, _ := mapClaims["role"].(string)
	if roleStr == "" {
		return Claims{}, ErrInvalidToken
	}

	return Claims{
		Sub:  sub,
		Role: user.Role(roleStr),
	}, nil
}

// NewRefreshToken generates an opaque cryptographically random refresh token.
func NewRefreshToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate refresh token: %w", err)
	}
	return "rt_" + hex.EncodeToString(buf), nil
}

// HashToken hashes a raw refresh token with SHA-256 before storing or looking up.
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
