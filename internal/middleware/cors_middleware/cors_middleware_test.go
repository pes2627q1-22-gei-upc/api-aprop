package cors_middleware

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestParseOrigins(t *testing.T) {
	got, wildcard := ParseOrigins(" https://app.aprop.cat/ ,http://localhost:3000", "", "https://Admin.aprop.cat, https://app.aprop.cat")
	want := []string{"https://app.aprop.cat", "http://localhost:3000", "https://admin.aprop.cat"}
	if !slices.Equal(got, want) {
		t.Fatalf("origins = %v, want %v", got, want)
	}
	if wildcard {
		t.Fatal("wildcard reported without *")
	}
}

func TestParseOriginsDropsTheWildcard(t *testing.T) {
	got, wildcard := ParseOrigins("*", "https://*.aprop.cat, https://admin.aprop.cat")
	if want := []string{"https://admin.aprop.cat"}; !slices.Equal(got, want) {
		t.Fatalf("origins = %v, want %v", got, want)
	}
	if !wildcard {
		t.Fatal("ignored wildcard not reported")
	}
}

// Without origins no browser origin is allowed (rs/cors reads an empty AllowedOrigins as "any origin").
func TestNoOriginsAllowsNoBrowserOrigin(t *testing.T) {
	origins, _ := ParseOrigins("*", "")
	h := New(origins)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))

	if got := preflight(h, "https://evil.example").Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("preflight Access-Control-Allow-Origin = %q, want none", got)
	}
	req := httptest.NewRequest(http.MethodGet, "/events", nil)
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want none", got)
	}
}

// The mobile app and curl send no Origin header: CORS does not touch them.
func TestRequestWithoutOriginIsServed(t *testing.T) {
	h := New(nil)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/events", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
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
	origins, _ := ParseOrigins("http://localhost:3000", "https://admin.aprop.cat")
	h := New(origins)(protected)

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
	origins, _ := ParseOrigins("", "https://admin.aprop.cat")
	h := New(origins)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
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
