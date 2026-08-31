// Package middleware provides HTTP middleware for GophKeeper.
package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/tradekmv/gophkeeper.git/internal/auth"
)

// AuthMiddleware validates JWT tokens.
type AuthMiddleware struct {
	authSvc *auth.Service
}

// NewAuth creates a new AuthMiddleware with the given auth service.
func NewAuth(authSvc *auth.Service) *AuthMiddleware {
	return &AuthMiddleware{authSvc: authSvc}
}

type contextKey string

// ContextKeyUserID is the context key for user ID.
const ContextKeyUserID contextKey = "user_id"

// Middleware returns an HTTP handler that validates JWT tokens.
func (m *AuthMiddleware) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := m.extractToken(r)
		if token == "" {
			http.Error(w, `{"error":"UNAUTHORIZED","message":"missing token"}`, http.StatusUnauthorized)
			return
		}

		claims, err := m.authSvc.ValidateToken(token)
		if err != nil {
			http.Error(w, `{"error":"UNAUTHORIZED","message":"invalid token"}`, http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), ContextKeyUserID, claims.UserID.String())
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (m *AuthMiddleware) extractToken(r *http.Request) string {
	// Try Authorization header first
	if auth := r.Header.Get("Authorization"); auth != "" {
		if strings.HasPrefix(auth, "Bearer ") {
			return strings.TrimPrefix(auth, "Bearer ")
		}
	}

	// Try cookie
	if cookie, err := r.Cookie("auth_token"); err == nil {
		return cookie.Value
	}

	return ""
}

// GetUserID extracts user ID from context.
func GetUserID(ctx context.Context) string {
	if id, ok := ctx.Value(ContextKeyUserID).(string); ok {
		return id
	}
	return ""
}
