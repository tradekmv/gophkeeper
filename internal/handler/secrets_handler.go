package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/tradekmv/gophkeeper.git/internal/model"
)

// ListSecrets returns all secrets for the authenticated user.
// @Summary List secrets
// @Tags secrets
// @Security BearerAuth
// @Success 200 {array} model.SecretResponse
// @Router /api/secrets [get]
func (h *Handler) ListSecrets(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.parseUserID(w, r)
	if !ok {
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
// @Tags secrets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body model.SecretRequest true "Secret data"
// @Success 201 {object} model.SecretResponse
// @Router /api/secrets [post]
func (h *Handler) CreateSecret(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.parseUserID(w, r)
	if !ok {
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
// @Tags secrets
// @Security BearerAuth
// @Param id path string true "Secret ID"
// @Success 200 {object} model.SecretResponse
// @Router /api/secrets/{id} [get]
func (h *Handler) GetSecret(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.parseUserID(w, r)
	if !ok {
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
// @Tags secrets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Secret ID"
// @Param request body model.SecretRequest true "Secret data"
// @Success 200 {object} model.SecretResponse
// @Router /api/secrets/{id} [put]
func (h *Handler) UpdateSecret(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.parseUserID(w, r)
	if !ok {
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
// @Tags secrets
// @Security BearerAuth
// @Param id path string true "Secret ID"
// @Success 204 "No Content"
// @Router /api/secrets/{id} [delete]
func (h *Handler) DeleteSecret(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.parseUserID(w, r)
	if !ok {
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
