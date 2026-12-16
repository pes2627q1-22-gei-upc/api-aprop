package router

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type handlerFunc func(mux *http.ServeMux)

func (f handlerFunc) RegisterRoutes(mux *http.ServeMux) { f(mux) }

func TestAdminGroupOnlyServesThroughRequireAdmin(t *testing.T) {
	requireAdmin := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Admin") != "yes" {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
	adminRoutes := handlerFunc(func(mux *http.ServeMux) {
		mux.HandleFunc("GET /admin/me", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	})
	publicRoutes := handlerFunc(func(mux *http.ServeMux) {
		mux.HandleFunc("GET /events", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	})
	passThrough := func(next http.Handler) http.Handler { return next }
	h := NewRouter(passThrough, passThrough, passThrough, publicRoutes, NewAdminGroup(requireAdmin, adminRoutes))

	cases := []struct {
		name, path string
		admin      bool
		want       int
	}{
		{"admin endpoint as moderator", "/admin/me", true, http.StatusOK},
		{"admin endpoint as normal user", "/admin/me", false, http.StatusForbidden},
		{"unknown admin path as normal user", "/admin/secret", false, http.StatusForbidden},
		{"unknown admin path as moderator", "/admin/secret", true, http.StatusNotFound},
		{"public endpoint is not affected", "/events", false, http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, c.path, nil)
			if c.admin {
				req.Header.Set("X-Admin", "yes")
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != c.want {
				t.Fatalf("status = %d, want %d", rec.Code, c.want)
			}
		})
	}
}
