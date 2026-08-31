// Package handler provides HTTP handlers for GophKeeper.
package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/tradekmv/gophkeeper.git/internal/auth"
	"github.com/tradekmv/gophkeeper.git/internal/service"
	"github.com/tradekmv/gophkeeper.git/pkg/logger"
	"github.com/tradekmv/gophkeeper.git/pkg/middleware"
)

// Handler provides HTTP handlers for GophKeeper API.
type Handler struct {
	svc       *service.Service
	syncSvc   *service.SyncService
	authSvc   *auth.Service
	log       *logger.Logger
	authMw    *middleware.AuthMiddleware
	rateLimit *middleware.RateLimiter
}

// New creates a new Handler with the given services.
func New(svc *service.Service, syncSvc *service.SyncService, authSvc *auth.Service, log *logger.Logger) *Handler {
	return &Handler{
		svc:       svc,
		syncSvc:   syncSvc,
		authSvc:   authSvc,
		log:       log.WithComponent("handler"),
		authMw:    middleware.NewAuth(authSvc),
		rateLimit: middleware.NewRateLimiter(5, 20), // 5 req/sec, burst 20
	}
}

// Routes returns router with all routes configured.
func (h *Handler) Routes() *chi.Mux {
	r := chi.NewRouter()

	// Global middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(middleware.CORS("*"))

	// Auth routes with rate limiting
	r.Group(func(r chi.Router) {
		r.Use(middleware.RateLimit(h.rateLimit))
		r.Post("/api/auth/register", h.Register)
		r.Post("/api/auth/login", h.Login)
	})

	// Public routes without rate limit
	r.Post("/api/auth/logout", h.Logout)

	// Protected routes
	r.Group(func(r chi.Router) {
		r.Use(h.authMw.Middleware)

		r.Get("/api/secrets", h.ListSecrets)
		r.Post("/api/secrets", h.CreateSecret)
		r.Get("/api/secrets/{id}", h.GetSecret)
		r.Put("/api/secrets/{id}", h.UpdateSecret)
		r.Delete("/api/secrets/{id}", h.DeleteSecret)

		r.Get("/api/sync", h.GetSync)
		r.Post("/api/sync", h.PostSync)
	})

	// Health
	r.Get("/ping", h.Ping)

	return r
}

// Helpers

func (h *Handler) writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (h *Handler) writeError(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": code, "message": msg})
}

func (h *Handler) setAuthCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    token,
		Path:     "/",
		MaxAge:   86400 * 7,
		HttpOnly: true,
		Secure:   !h.authSvc.IsDev(),
		SameSite: http.SameSiteStrictMode,
	})
}

// parseUserID is a common helper for handlers that need userID from context.
func (h *Handler) parseUserID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	userID, err := uuid.Parse(middleware.GetUserID(r.Context()))
	if err != nil {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid user id")
		return uuid.Nil, false
	}
	return userID, true
}
