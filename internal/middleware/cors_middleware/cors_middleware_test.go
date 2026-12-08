package cors_middleware

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestParseOrigins(t *testing.T) {
	got := ParseOrigins(" https://app.aprop.cat/ ,http://localhost:3000", "", "https://admin.aprop.cat, https://app.aprop.cat")
	want := []string{"https://app.aprop.cat", "http://localhost:3000", "https://admin.aprop.cat"}
	if !slices.Equal(got, want) {
		t.Fatalf("origins = %v, want %v", got, want)
	}
}

func preflight(h http.Handler, origin string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodOptions, "/admin/me", nil)
	req.Header.Set("Origin", origin)
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	req.Header.Set("Access-Control-Request-Headers", "authorization,content-type")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestAdminWebappOriginPassesThePreflight(t *testing.T) {
	protected := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) })
	h := New(ParseOrigins("http://localhost:3000", "https://admin.aprop.cat"))(protected)

	rec := preflight(h, "https://admin.aprop.cat")
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://admin.aprop.cat" {
		t.Fatalf("Access-Control-Allow-Origin = %q", got)
	}
	if rec.Code == http.StatusUnauthorized {
		t.Fatal("the preflight reached the auth middleware")
	}

	if got := preflight(h, "https://evil.example").Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("unknown origin allowed: %q", got)
	}
}

func TestActualRequestFromTheAdminWebappGetsTheHeader(t *testing.T) {
	h := New(ParseOrigins("", "https://admin.aprop.cat"))(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/admin/me", nil)
	req.Header.Set("Origin", "https://admin.aprop.cat")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://admin.aprop.cat" {
		t.Fatalf("Access-Control-Allow-Origin = %q", got)
	}
}
