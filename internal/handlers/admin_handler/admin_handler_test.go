package admin_handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"api-aprop/internal/middleware/admin_middleware"
	"api-aprop/internal/models/admin_model"
)

func serve(h *AdminHandler, req *http.Request) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestMeReturnsTheModerator(t *testing.T) {
	admin := admin_model.Admin{Username: "mod", Email: "mod@aprop.cat", IsAdmin: true, AccountState: admin_model.AccountStateActive}
	req := httptest.NewRequest(http.MethodGet, "/admin/me", nil)
	req = req.WithContext(admin_middleware.ContextWithAdmin(req.Context(), admin))

	rec := serve(NewAdminHandler(nil), req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["username"] != "mod" || body["is-admin"] != true || body["account-state"] != "Active" || body["email"] != "mod@aprop.cat" {
		t.Fatalf("body = %v", body)
	}
}

func TestMeWithoutRequireAdminIsForbidden(t *testing.T) {
	rec := serve(NewAdminHandler(nil), httptest.NewRequest(http.MethodGet, "/admin/me", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
}
