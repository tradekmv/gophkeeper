package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/tradekmv/gophkeeper.git/internal/auth"
	"github.com/tradekmv/gophkeeper.git/internal/model"
)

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
