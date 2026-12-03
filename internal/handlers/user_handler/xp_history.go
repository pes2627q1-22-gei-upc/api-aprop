package user_handler

import (
	"errors"
	"net/http"

	"api-aprop/internal/handlers/requester"
	"api-aprop/internal/handlers/response"
	"api-aprop/internal/services/xp_service"
)

// ListXPHistory returns the authenticated user's XP gains, newest first.
func (h *UserHandler) ListXPHistory(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	pageNum, ok := intQueryParam(w, query.Get("pageNum"), "pageNum")
	if !ok {
		return
	}
	pageSize, ok := intQueryParam(w, query.Get("pageSize"), "pageSize")
	if !ok {
		return
	}
	if pageNum < 0 {
		response.WriteError(w, http.StatusBadRequest, "invalid pageNum")
		return
	}
	if _, provided := query["pageSize"]; !provided {
		pageSize = xp_service.DefaultPageSize
	}
	if pageSize < 1 || pageSize > xp_service.MaxPageSize {
		response.WriteError(w, http.StatusBadRequest, "invalid pageSize")
		return
	}

	requesterID, ok := requester.ID(w, r, h.resolver)
	if !ok {
		return
	}

	page, err := h.xpService.ListXPGains(r.Context(), requesterID, pageNum, pageSize)
	if err != nil {
		if errors.Is(err, xp_service.ErrInvalidPagination) {
			response.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		response.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	response.WriteJSON(w, http.StatusOK, page)
}
