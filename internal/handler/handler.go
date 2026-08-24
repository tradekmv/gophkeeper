// Package handler provides HTTP handlers for GophKeeper.
package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/tradekmv/gophkeeper.git/internal/auth"
	"github.com/tradekmv/gophkeeper.git/internal/model"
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

// Register creates a new user account.
// @Summary Register a new user
// @Description Create a new user account
// @Tags auth
// @Accept json
// @Produce json
// @Param request body model.RegisterRequest true "Registration data"
// @Success 201 {object} model.UserResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 409 {object} model.ErrorResponse
// @Router /api/auth/register [post]
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req model.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid request body")
		return
	}

	if req.Login == "" || req.Password == "" {
		h.writeError(w, http.StatusBadRequest, "BAD_REQUEST", "login and password required")
		return
	}

	salt, err := auth.GenerateSalt()
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to process password")
		return
	}

	passwordHash, err := auth.HashPassword([]byte(req.Password), salt)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to hash password")
		return
	}

	user, err := h.svc.CreateUser(r.Context(), req.Login, passwordHash, salt)
	if err != nil {
		if errors.Is(err, model.ErrUserExists) {
			h.writeError(w, http.StatusConflict, "USER_EXISTS", "user already exists")
			return
		}
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create user")
		return
	}

	token, err := h.authSvc.GenerateToken(user.ID, user.Login)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to generate token")
		return
	}

	h.setAuthCookie(w, token)
	h.writeJSON(w, http.StatusOK, user.ToResponse())
}

// Login handles user authentication and returns JWT token.
// @Summary Login user
// @Description Authenticate user with login/password and return JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body model.LoginRequest true "Login credentials"
// @Success 200 {object} model.UserResponse
// @Failure 401 {object} model.ErrorResponse
// @Router /api/auth/login [post]
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req model.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid request body")
		return
	}

	user, err := h.svc.Authenticate(r.Context(), req.Login, req.Password)
	if err != nil {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid credentials")
		return
	}

	token, err := h.authSvc.GenerateToken(user.ID, user.Login)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to generate token")
		return
	}

	h.setAuthCookie(w, token)
	h.writeJSON(w, http.StatusOK, user.ToResponse())
}

// Logout handles user logout by clearing the auth cookie.
// @Summary Logout user
// @Description Clear auth cookie and logout
// @Tags auth
// @Success 200 {string} string "ok"
// @Router /api/auth/logout [post]
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
	w.WriteHeader(http.StatusOK)
}

// ListSecrets returns all secrets for the authenticated user.
// @Summary List secrets
// @Description Get all secrets for authenticated user
// @Tags secrets
// @Produce json
// @Security BearerAuth
// @Success 200 {array} model.SecretResponse
// @Failure 401 {object} model.ErrorResponse
// @Router /api/secrets [get]
func (h *Handler) ListSecrets(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(middleware.GetUserID(r.Context()))
	if err != nil {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid user id")
		return
	}

	secrets, err := h.svc.ListSecrets(r.Context(), userID)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list secrets")
		return
	}

	responses := make([]model.SecretResponse, 0, len(secrets))
	for _, s := range secrets {
		data, err := model.MarshalSecretData(s)
		if err != nil {
			h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to marshal secret")
			return
		}
		responses = append(responses, model.SecretResponse{
			ID:        s.GetID(),
			ClientID:  s.GetClientID(),
			Type:      s.SecretType(),
			Metadata:  s.GetMetadata(),
			Data:      data,
			CreatedAt: s.GetCreatedAt(),
			UpdatedAt: s.GetUpdatedAt(),
		})
	}

	h.writeJSON(w, http.StatusOK, responses)
}

// CreateSecret creates a new secret for the authenticated user.
// @Summary Create secret
// @Description Create a new secret
// @Tags secrets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body model.SecretRequest true "Secret data"
// @Success 201 {object} model.SecretResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 401 {object} model.ErrorResponse
// @Router /api/secrets [post]
func (h *Handler) CreateSecret(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(middleware.GetUserID(r.Context()))
	if err != nil {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid user id")
		return
	}

	var req model.SecretRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid request body")
		return
	}

	secret, err := h.svc.CreateSecretFromRequest(r.Context(), userID, req)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create secret")
		return
	}

	data, _ := model.MarshalSecretData(secret)
	h.writeJSON(w, http.StatusCreated, model.SecretResponse{
		ID:        secret.GetID(),
		ClientID:  secret.GetClientID(),
		Type:      secret.SecretType(),
		Metadata:  secret.GetMetadata(),
		Data:      data,
		CreatedAt: secret.GetCreatedAt(),
		UpdatedAt: secret.GetUpdatedAt(),
	})
}

// GetSecret returns a specific secret by ID for the authenticated user.
// @Summary Get secret
// @Description Get a specific secret by ID
// @Tags secrets
// @Produce json
// @Security BearerAuth
// @Param id path string true "Secret ID"
// @Success 200 {object} model.SecretResponse
// @Failure 404 {object} model.ErrorResponse
// @Router /api/secrets/{id} [get]
func (h *Handler) GetSecret(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(middleware.GetUserID(r.Context()))
	if err != nil {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid user id")
		return
	}

	secretID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid secret id")
		return
	}

	secret, err := h.svc.GetSecret(r.Context(), userID, secretID)
	if err != nil {
		if errors.Is(err, model.ErrSecretNotFound) {
			h.writeError(w, http.StatusNotFound, "NOT_FOUND", "secret not found")
			return
		}
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to get secret")
		return
	}

	data, _ := model.MarshalSecretData(secret)
	h.writeJSON(w, http.StatusOK, model.SecretResponse{
		ID:        secret.GetID(),
		ClientID:  secret.GetClientID(),
		Type:      secret.SecretType(),
		Metadata:  secret.GetMetadata(),
		Data:      data,
		CreatedAt: secret.GetCreatedAt(),
		UpdatedAt: secret.GetUpdatedAt(),
	})
}

// UpdateSecret updates an existing secret for the authenticated user.
// @Summary Update secret
// @Description Update an existing secret
// @Tags secrets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Secret ID"
// @Param request body model.SecretRequest true "Secret data"
// @Success 200 {object} model.SecretResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Router /api/secrets/{id} [put]
func (h *Handler) UpdateSecret(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(middleware.GetUserID(r.Context()))
	if err != nil {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid user id")
		return
	}

	secretID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid secret id")
		return
	}

	var req model.SecretRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid request body")
		return
	}

	secret, err := h.svc.UpdateSecretFromRequest(r.Context(), userID, secretID, req)
	if err != nil {
		if errors.Is(err, model.ErrSecretNotFound) {
			h.writeError(w, http.StatusNotFound, "NOT_FOUND", "secret not found")
			return
		}
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update secret")
		return
	}

	data, _ := model.MarshalSecretData(secret)
	h.writeJSON(w, http.StatusOK, model.SecretResponse{
		ID:        secret.GetID(),
		ClientID:  secret.GetClientID(),
		Type:      secret.SecretType(),
		Metadata:  secret.GetMetadata(),
		Data:      data,
		CreatedAt: secret.GetCreatedAt(),
		UpdatedAt: secret.GetUpdatedAt(),
	})
}

// DeleteSecret soft-deletes a secret for the authenticated user.
// @Summary Delete secret
// @Description Soft-delete a secret
// @Tags secrets
// @Security BearerAuth
// @Param id path string true "Secret ID"
// @Success 204 "No Content"
// @Failure 404 {object} model.ErrorResponse
// @Router /api/secrets/{id} [delete]
func (h *Handler) DeleteSecret(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(middleware.GetUserID(r.Context()))
	if err != nil {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid user id")
		return
	}

	secretID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid secret id")
		return
	}

	if err := h.svc.DeleteSecret(r.Context(), userID, secretID); err != nil {
		if errors.Is(err, model.ErrSecretNotFound) {
			h.writeError(w, http.StatusNotFound, "NOT_FOUND", "secret not found")
			return
		}
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to delete secret")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetSync returns all secret changes since the given timestamp.
// @Summary Get sync changes
// @Description Get all changes since timestamp
// @Tags sync
// @Produce json
// @Security BearerAuth
// @Param since query string false "ISO8601 timestamp"
// @Success 200 {object} model.SyncResponse
// @Failure 401 {object} model.ErrorResponse
// @Router /api/sync [get]
func (h *Handler) GetSync(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(middleware.GetUserID(r.Context()))
	if err != nil {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid user id")
		return
	}

	sinceStr := r.URL.Query().Get("since")
	var since time.Time
	if sinceStr != "" {
		since, err = time.Parse(time.RFC3339, sinceStr)
		if err != nil {
			since = time.Time{}
		}
	}

	changes, err := h.syncSvc.GetChanges(r.Context(), userID, since)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to sync")
		return
	}

	h.writeJSON(w, http.StatusOK, changes)
}

// PostSync receives local changes and applies them to the server.
// @Summary Post sync changes
// @Description Send local changes to server
// @Tags sync
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body model.SyncRequest true "Sync request"
// @Success 200 {object} model.SyncResult
// @Failure 401 {object} model.ErrorResponse
// @Router /api/sync [post]
func (h *Handler) PostSync(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(middleware.GetUserID(r.Context()))
	if err != nil {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid user id")
		return
	}

	var req model.SyncRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid sync request")
		return
	}

	result, err := h.syncSvc.PostChanges(r.Context(), userID, req)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to process sync")
		return
	}

	h.writeJSON(w, http.StatusOK, result)
}

// Ping returns OK for health checks.
// @Summary Health check
// @Description Check if server is running
// @Tags health
// @Success 200 {string} string "ok"
// @Router /ping [get]
func (h *Handler) Ping(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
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
