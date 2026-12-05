// Package admin_handler has the endpoints of the admin webapp (/admin/*). They are registered behind RequireAdmin
// (see router.NewAdminGroup), so every handler can read the moderator with admin_middleware.AdminFromContext.
package admin_handler

import (
	"net/http"

	"api-aprop/internal/handlers/response"
	"api-aprop/internal/middleware/admin_middleware"
	"api-aprop/internal/models/admin_model"
)

// AdminHandler serves the session of the moderators (US #332).
type AdminHandler struct{}

func NewAdminHandler() *AdminHandler {
	return &AdminHandler{}
}

// RegisterRoutes registers the endpoints of the moderators. Use it through router.NewAdminGroup.
func (h *AdminHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /admin/me", h.Me)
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
