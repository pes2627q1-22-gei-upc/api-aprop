package admin_middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"api-aprop/internal/handlers/requester"
	"api-aprop/internal/models/admin_model"
	"api-aprop/internal/services/admin_service"
)

const userID = "3f2504e0-4f89-11d3-9a0c-0305e82c3301"

type fakeAuthorizer struct {
	admin admin_model.Admin
	err   error
	got   string
}

func (f *fakeAuthorizer) Authorize(_ context.Context, id string) (admin_model.Admin, error) {
	f.got = id
	return f.admin, f.err
}

func TestRequireAdmin(t *testing.T) {
	cases := []struct {
		name       string
		user       string
		err        error
		wantStatus int
		wantNext   bool
	}{
		{"moderator", userID, nil, http.StatusOK, true},
		{"without identity", "", nil, http.StatusUnauthorized, false},
		{"not a moderator", userID, admin_service.ErrNotAdmin, http.StatusForbidden, false},
		{"deactivated moderator", userID, admin_service.ErrAccountNotActive, http.StatusForbidden, false},
		{"unknown user", userID, admin_service.ErrUserNotFound, http.StatusUnauthorized, false},
		{"invalid id", "nope", admin_service.ErrInvalidUserID, http.StatusBadRequest, false},
		{"internal error", userID, errors.New("db down"), http.StatusInternalServerError, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			authorizer := &fakeAuthorizer{admin: admin_model.Admin{Username: "mod", IsAdmin: true}, err: c.err}
			nextCalled := false
			var gotAdmin admin_model.Admin
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				nextCalled = true
				gotAdmin, _ = AdminFromContext(r.Context())
				w.WriteHeader(http.StatusOK)
			})
			req := httptest.NewRequest(http.MethodGet, "/admin/me", nil)
			if c.user != "" {
				req.Header.Set(requester.UserIDHeader, c.user)
			}
			rec := httptest.NewRecorder()
			NewRequireAdmin(nil, authorizer)(next).ServeHTTP(rec, req)

			if rec.Code != c.wantStatus {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, c.wantStatus, rec.Body.String())
			}
			if nextCalled != c.wantNext {
				t.Fatalf("next called = %v, want %v", nextCalled, c.wantNext)
			}
			if c.wantNext && (gotAdmin.Username != "mod" || authorizer.got != c.user) {
				t.Fatalf("admin in context = %+v, authorized id = %q", gotAdmin, authorizer.got)
			}
		})
	}
}
