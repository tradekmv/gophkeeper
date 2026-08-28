package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/tradekmv/gophkeeper.git/internal/model"
)

// GetSync returns all secret changes since the given timestamp.
// @Summary Get sync changes
// @Tags sync
// @Security BearerAuth
// @Param since query string false "ISO8601 timestamp"
// @Success 200 {object} model.SyncResponse
// @Router /api/sync [get]
func (h *Handler) GetSync(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.parseUserID(w, r)
	if !ok {
		return
	}

	sinceStr := r.URL.Query().Get("since")
	var since time.Time
	if sinceStr != "" {
		var err error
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
// @Tags sync
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body model.SyncRequest true "Sync request"
// @Success 200 {object} model.SyncResult
// @Router /api/sync [post]
func (h *Handler) PostSync(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.parseUserID(w, r)
	if !ok {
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
// @Tags health
// @Success 200 {string} string "ok"
// @Router /ping [get]
func (h *Handler) Ping(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}
