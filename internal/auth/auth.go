// Package auth provides JWT-based authentication.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/tradekmv/gophkeeper.git/internal/crypto"
)

const tokenExpiry = 24 * time.Hour

// ContextKeyClaims is the context key for TokenClaims
var ContextKeyClaims = contextKey("claims")

type contextKey string

func (c contextKey) String() string { return string(c) }

// Errors

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token expired")
)

// Config holds auth configuration.
type Config struct {
	SecretKey []byte
	Issuer    string
	RunEnv    string // dev/prod
}

// TokenClaims represents JWT claims.
type TokenClaims struct {
	jwt.RegisteredClaims
	UserID uuid.UUID `json:"user_id"`
	Login  string    `json:"login"`
}

// Service handles authentication.
type Service struct {
	cfg Config
}

// New creates a new auth Service.
func New(cfg Config) *Service {
	return &Service{cfg: cfg}
}

// GenerateToken creates a new JWT token.
func (s *Service) GenerateToken(userID uuid.UUID, login string) (string, error) {
	claims := TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.cfg.Issuer,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(tokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        uuid.New().String(),
		},
		UserID: userID,
		Login:  login,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.cfg.SecretKey)
}

// ValidateToken parses and validates JWT token.
func (s *Service) ValidateToken(tokenString string) (*TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &TokenClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return s.cfg.SecretKey, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*TokenClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// ContextWithClaims adds claims to context
func ContextWithClaims(ctx context.Context, claims *TokenClaims) context.Context {
	return context.WithValue(ctx, ContextKeyClaims, claims)
}

// ClaimsFromContext extracts claims from context
func ClaimsFromContext(ctx context.Context) (*TokenClaims, bool) {
	claims, ok := ctx.Value(ContextKeyClaims).(*TokenClaims)
	return claims, ok
}

// HashPassword creates a password hash using scrypt.
func HashPassword(password, salt []byte) ([]byte, error) {
	return crypto.Scrypt(password, salt)
}

// VerifyPassword checks password against hash.
func VerifyPassword(password, salt, hash []byte) bool {
	expected, err := HashPassword(password, salt)
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(expected, hash) == 1
}

// GenerateSalt creates a random salt.
func GenerateSalt() ([]byte, error) {
	salt := make([]byte, 16)
	_, err := rand.Read(salt)
	return salt, err
}

// IsDev returns true if running in development mode.
func (s *Service) IsDev() bool {
	return s.cfg.RunEnv == "dev"
}
