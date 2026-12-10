package admin_handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"api-aprop/internal/handlers/response"
	"api-aprop/internal/models/moderation_model"
	"api-aprop/internal/services/moderation_service"
)

// ListUsers handles GET /admin/users?q=&state=&reported=&pageNum=&pageSize=: the users for the moderators (US #338).
// state is Active, Deactivated or all (default); reported=true keeps the users with pending reports, most reported first.
func (h *AdminHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	filter := moderation_model.UserFilter{Query: query.Get("q")}
	if state := query.Get("state"); state != "" && state != "all" {
		parsed, ok := moderation_service.ParseAccountState(state)
		if !ok {
			response.WriteError(w, http.StatusBadRequest, "invalid state: use Active, Deactivated or all")
			return
		}
		filter.AccountState = parsed
	}
	var ok bool
	if filter.OnlyReported, ok = boolQueryParam(w, query.Get("reported"), "reported"); !ok {
		return
	}
	if filter.PageNum, ok = intQueryParam(w, query.Get("pageNum"), "pageNum"); !ok {
		return
	}
	if filter.PageSize, ok = intQueryParam(w, query.Get("pageSize"), "pageSize"); !ok {
		return
	}
	page, err := h.moderation.ListUsers(r.Context(), filter)
	if err != nil {
		writeModerationError(w, err)
		return
	}
	response.WriteJSON(w, http.StatusOK, page)
}

// GetUser handles GET /admin/users/{id}: the moderation card of a user, with their unofficial events and the reports
// against them or their events.
func (h *AdminHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	detail, err := h.moderation.GetUser(r.Context(), r.PathValue("id"))
	if err != nil {
		writeModerationError(w, err)
		return
	}
	response.WriteJSON(w, http.StatusOK, detail)
}

// DeactivateUser handles POST /admin/users/{id}/deactivate with body {"reason": "..."}: the account is deactivated
// with an ex officio report, the unofficial events of the user are withdrawn and the Firebase account is disabled
// (US #42; R6, R7, R14).
func (h *AdminHandler) DeactivateUser(w http.ResponseWriter, r *http.Request) {
	admin, ok := currentAdmin(w, r)
	if !ok {
		return
	}
	var body struct {
		Reason *string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Reason == nil {
		response.WriteError(w, http.StatusBadRequest, `invalid body, expected {"reason": "..."}`)
		return
	}
	deactivation, err := h.moderation.DeactivateUser(r.Context(), admin, r.PathValue("id"), *body.Reason)
	if err != nil {
		writeModerationError(w, err)
		return
	}
	response.WriteJSON(w, http.StatusOK, deactivation)
}

// ReactivateUser handles POST /admin/users/{id}/reactivate: the account is active again and the events withdrawn by the
// deactivation are restored.
func (h *AdminHandler) ReactivateUser(w http.ResponseWriter, r *http.Request) {
	admin, ok := currentAdmin(w, r)
	if !ok {
		return
	}
	reactivation, err := h.moderation.ReactivateUser(r.Context(), admin, r.PathValue("id"))
	if err != nil {
		writeModerationError(w, err)
		return
	}
	response.WriteJSON(w, http.StatusOK, reactivation)
}

// ResolveReport handles POST /admin/reports/{id}/resolve with body {"decision": "accept|reject", "resolution": "..."}
// (US #44; R14, R15). Accepting a report about a user deactivates them and accepting one about an event withdraws it.
func (h *AdminHandler) ResolveReport(w http.ResponseWriter, r *http.Request) {
	admin, ok := currentAdmin(w, r)
	if !ok {
		return
	}
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		response.WriteError(w, http.StatusBadRequest, "invalid report id")
		return
	}
	var body struct {
		Decision   *string `json:"decision"`
		Resolution *string `json:"resolution"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Decision == nil || body.Resolution == nil {
		response.WriteError(w, http.StatusBadRequest, `invalid body, expected {"decision": "accept|reject", "resolution": "..."}`)
		return
	}
	resolution, err := h.moderation.ResolveReport(r.Context(), admin, id, *body.Decision, *body.Resolution)
	if err != nil {
		writeModerationError(w, err)
		return
	}
	response.WriteJSON(w, http.StatusOK, resolution)
}
