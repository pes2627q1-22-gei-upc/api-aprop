package router

import (
	"net/http"
)

// Handler is implemented by every handler of the API. Each handler registers its own chunk of endpoints,
// so adding a new one only needs passing it to NewRouter.
type Handler interface {
	RegisterRoutes(mux *http.ServeMux)
}

// NewRouter registers the endpoints of every handler.
// Every endpoint goes through authMiddleware, so only signed in users can use the API.
// corsMiddleware wraps it because browsers send the CORS preflight request without the token.
// rateLimitMiddleware goes after authMiddleware so it counts the requests of each user (issue #290), and inside
// corsMiddleware so browsers can read its 429.
func NewRouter(corsMiddleware, authMiddleware, rateLimitMiddleware func(http.Handler) http.Handler, handlers ...Handler) http.Handler {
	mux := http.NewServeMux()
	for _, handler := range handlers {
		handler.RegisterRoutes(mux)
	}
	return corsMiddleware(authMiddleware(rateLimitMiddleware(mux)))
}

// adminGroup registers the endpoints of the admin webapp behind requireAdmin.
type adminGroup struct {
	requireAdmin func(http.Handler) http.Handler
	handlers     []Handler
}

// NewAdminGroup groups the endpoints of the admin webapp (/admin/*, US #332). Its handlers register their routes in a
// mux of their own that is only reachable through requireAdmin, so no /admin/* endpoint can skip it, and any other path
// under /admin/ also answers 401/403 before 404. Pass the result to NewRouter like any other handler.
func NewAdminGroup(requireAdmin func(http.Handler) http.Handler, handlers ...Handler) Handler {
	return adminGroup{requireAdmin: requireAdmin, handlers: handlers}
}

func (g adminGroup) RegisterRoutes(mux *http.ServeMux) {
	adminMux := http.NewServeMux()
	for _, handler := range g.handlers {
		handler.RegisterRoutes(adminMux)
	}
	mux.Handle("/admin/", g.requireAdmin(adminMux))
}
