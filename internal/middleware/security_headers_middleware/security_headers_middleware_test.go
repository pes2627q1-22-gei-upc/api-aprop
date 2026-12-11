package security_headers_middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"api-aprop/internal/handlers/response"
)

func serve(h http.Handler) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	New()(h).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/events", nil))
	return rec
}

func TestEveryResponseHasTheSecurityHeaders(t *testing.T) {
	handlers := map[string]http.Handler{
		"json": http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			response.WriteJSON(w, http.StatusOK, map[string]string{"ok": "yes"})
		}),
		"error": http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			response.WriteError(w, http.StatusUnauthorized, "unauthorized")
		}),
		"not found": http.NotFoundHandler(),
	}
	for name, h := range handlers {
		t.Run(name, func(t *testing.T) {
			rec := serve(h)
			for header, want := range Headers {
				if got := rec.Header().Get(header); got != want {
					t.Errorf("%s = %q, want %q", header, got, want)
				}
			}
		})
	}
}

func TestHandlerCanOverrideCacheControl(t *testing.T) {
	rec := serve(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=60")
		w.WriteHeader(http.StatusOK)
	}))
	if got := rec.Header().Get("Cache-Control"); got != "public, max-age=60" {
		t.Fatalf("Cache-Control = %q", got)
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q", got)
	}
}
