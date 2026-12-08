// Package admin_handler has the endpoints of the admin webapp (/admin/*). They are registered behind RequireAdmin
// (see router.NewAdminGroup), so every handler can read the moderator with admin_middleware.AdminFromContext.
package admin_handler

import (
	"net/http"

	"api-aprop/internal/handlers/response"
	"api-aprop/internal/middleware/admin_middleware"
	"api-aprop/internal/models/admin_model"
	"api-aprop/internal/services/moderation_service"
)

// AdminHandler serves the session of the moderators (US #332), the moderation of the unofficial events (US #335, #43),
// the alerts of illicit content (US #306, #307), the moderation of users (US #338, #42) and the resolution of reports
// (US #44).
type AdminHandler struct {
	moderation moderation_service.Service
}

func NewAdminHandler(moderation moderation_service.Service) *AdminHandler {
	return &AdminHandler{moderation: moderation}
}

// RegisterRoutes registers the endpoints of the moderators. Use it through router.NewAdminGroup.
func (h *AdminHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /admin/me", h.Me)
	mux.HandleFunc("GET /admin/events/unofficial", h.ListUnofficialEvents)
	mux.HandleFunc("GET /admin/events/{id}", h.GetUnofficialEvent)
	mux.HandleFunc("POST /admin/events/{id}/approve", h.ApproveEvent)
	mux.HandleFunc("POST /admin/events/{id}/withdraw", h.WithdrawEvent)
	mux.HandleFunc("POST /admin/events/{id}/image-scan", h.ScanImage)
	mux.HandleFunc("GET /admin/users", h.ListUsers)
	mux.HandleFunc("GET /admin/users/{id}", h.GetUser)
	mux.HandleFunc("POST /admin/users/{id}/deactivate", h.DeactivateUser)
	mux.HandleFunc("POST /admin/users/{id}/reactivate", h.ReactivateUser)
	mux.HandleFunc("POST /admin/reports/{id}/resolve", h.ResolveReport)
}

// Me handles GET /admin/me: the webapp calls it after signing in with Firebase to know whether the user is a moderator.
// RequireAdmin already answered 401/403 to anyone else, so it responds 200 with the moderator.
func (h *AdminHandler) Me(w http.ResponseWriter, r *http.Request) {
	admin, ok := currentAdmin(w, r)
	if !ok {
		return
	}
	response.WriteJSON(w, http.StatusOK, admin)
}

// currentAdmin returns the moderator authorized by RequireAdmin. It answers 403 if the route was registered without it.
func currentAdmin(w http.ResponseWriter, r *http.Request) (admin_model.Admin, bool) {
	admin, ok := admin_middleware.AdminFromContext(r.Context())
	if !ok {
		response.WriteError(w, http.StatusForbidden, "admin role required")
		return admin_model.Admin{}, false
	}
	return admin, true
}
