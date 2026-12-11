package router

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"api-aprop/internal/clients/firebase_client"
	"api-aprop/internal/middleware/auth_middleware"
	"api-aprop/internal/middleware/cors_middleware"
	"api-aprop/internal/middleware/rate_limit_middleware"
)

// The rate limit runs after the auth middleware, so it counts per user, and inside CORS, so browsers can read the 429.
func TestRouter_RateLimitCountsTheAuthenticatedUserAndKeepsCORS(t *testing.T) {
	const origin = "https://admin.aprop.cat"
	authAs := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := firebase_client.User{UID: r.Header.Get("X-Test-UID")}
			next.ServeHTTP(w, r.WithContext(auth_middleware.ContextWithUser(r.Context(), user)))
		})
	}
	limiter := rate_limit_middleware.NewLimiter(rate_limit_middleware.Policy{Name: "test", Burst: 1, Interval: time.Minute}, nil)
	routes := handlerFunc(func(mux *http.ServeMux) {
		mux.HandleFunc("GET /events", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	})
	h := NewRouter(
		cors_middleware.New([]string{origin}),
		authAs,
		rate_limit_middleware.New(limiter, rate_limit_middleware.UserOrIP(rate_limit_middleware.ClientIP(false))),
		routes,
	)
	get := func(uid string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/events", nil)
		req.Header.Set("Origin", origin)
		req.Header.Set("X-Test-UID", uid)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	if rec := get("uid-1"); rec.Code != http.StatusOK {
		t.Fatalf("first request = %d, want 200", rec.Code)
	}
	rec := get("uid-1")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("second request = %d, want 429", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != origin {
		t.Errorf("429 Access-Control-Allow-Origin = %q, want %q", got, origin)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Error("429 without Retry-After")
	}
	if got := rec.Header().Get("Access-Control-Expose-Headers"); got != "Retry-After" {
		t.Errorf("Access-Control-Expose-Headers = %q, want Retry-After", got)
	}
	// Same IP, another user: not limited.
	if rec := get("uid-2"); rec.Code != http.StatusOK {
		t.Errorf("another user = %d, want 200", rec.Code)
	}
}
