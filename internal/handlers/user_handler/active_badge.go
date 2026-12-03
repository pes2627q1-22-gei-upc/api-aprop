package user_handler

import (
	"bytes"
	"encoding/json"
	"net/http"

	"api-aprop/internal/handlers/requester"
	"api-aprop/internal/handlers/response"
)

const maxActiveBadgeBodyBytes = 4096

type activeBadgeResponse struct {
	ActiveBadge *int `json:"active-badge"`
}

// SetActiveBadge handles PUT /users/me/active-badge (US #67, Taiga #217).
// Request body: {"level": <int 1..5 | null>} (null clears the active badge).
// Response 200: {"active-badge": <int | null>}.
func (h *UserHandler) SetActiveBadge(w http.ResponseWriter, r *http.Request) {
	requesterID, ok := requester.ID(w, r, h.resolver)
	if !ok {
		return
	}

	var raw map[string]json.RawMessage
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxActiveBadgeBodyBytes)).Decode(&raw); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid json payload: "+err.Error())
		return
	}

	rawLevel, exists := raw["level"]
	if !exists {
		response.WriteError(w, http.StatusBadRequest, "missing level field")
		return
	}

	var level *int
	if !bytes.Equal(bytes.TrimSpace(rawLevel), []byte("null")) {
		var parsed int
		if err := json.Unmarshal(rawLevel, &parsed); err != nil {
			response.WriteError(w, http.StatusBadRequest, "invalid level: must be an integer between 1 and 5 or null")
			return
		}
		level = &parsed
	}

	activeBadge, err := h.userService.SetActiveBadge(r.Context(), requesterID, level)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	response.WriteJSON(w, http.StatusOK, activeBadgeResponse{ActiveBadge: activeBadge})
}
