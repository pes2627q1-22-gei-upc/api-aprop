package admin_handler

import (
	"errors"
	"net/http"
	"testing"

	"api-aprop/internal/services/moderation_service"
)

const userPath = "/admin/users/7c9e6679-7425-40de-944b-e07fc1f90ae7"

func TestUserModerationStatusCodes(t *testing.T) {
	cases := []struct {
		name, method, path, body string
		svcErr                   error
		want                     int
	}{
		{"users", http.MethodGet, "/admin/users", "", nil, http.StatusOK},
		{"users invalid state", http.MethodGet, "/admin/users?state=banned", "", nil, http.StatusBadRequest},
		{"users invalid reported", http.MethodGet, "/admin/users?reported=x", "", nil, http.StatusBadRequest},
		{"users invalid page", http.MethodGet, "/admin/users?pageNum=x", "", nil, http.StatusBadRequest},
		{"user card", http.MethodGet, userPath, "", nil, http.StatusOK},
		{"user card invalid id", http.MethodGet, "/admin/users/x", "", moderation_service.ErrInvalidUserID, http.StatusBadRequest},
		{"user card unknown", http.MethodGet, userPath, "", moderation_service.ErrUserNotFound, http.StatusNotFound},
		{"deactivate", http.MethodPost, userPath + "/deactivate", `{"reason":"spam"}`, nil, http.StatusOK},
		{"deactivate without reason", http.MethodPost, userPath + "/deactivate", `{}`, nil, http.StatusBadRequest},
		{"deactivate empty reason", http.MethodPost, userPath + "/deactivate", `{"reason":""}`, moderation_service.ErrInvalidReason, http.StatusBadRequest},
		{"deactivate R14 self", http.MethodPost, userPath + "/deactivate", `{"reason":"x"}`, moderation_service.ErrSelfModeration, http.StatusForbidden},
		{"deactivate moderator", http.MethodPost, userPath + "/deactivate", `{"reason":"x"}`, moderation_service.ErrTargetIsAdmin, http.StatusForbidden},
		{"deactivate twice", http.MethodPost, userPath + "/deactivate", `{"reason":"x"}`, moderation_service.ErrUserDeactivated, http.StatusConflict},
		{"deactivate unknown", http.MethodPost, userPath + "/deactivate", `{"reason":"x"}`, moderation_service.ErrUserNotFound, http.StatusNotFound},
		{"reactivate", http.MethodPost, userPath + "/reactivate", "", nil, http.StatusOK},
		{"reactivate active user", http.MethodPost, userPath + "/reactivate", "", moderation_service.ErrUserNotDeactivated, http.StatusConflict},
		{"resolve", http.MethodPost, "/admin/reports/3/resolve", `{"decision":"accept","resolution":"ok"}`, nil, http.StatusOK},
		{"resolve invalid id", http.MethodPost, "/admin/reports/x/resolve", `{"decision":"accept","resolution":"ok"}`, nil, http.StatusBadRequest},
		{"resolve without decision", http.MethodPost, "/admin/reports/3/resolve", `{"resolution":"ok"}`, nil, http.StatusBadRequest},
		{"resolve without resolution", http.MethodPost, "/admin/reports/3/resolve", `{"decision":"reject"}`, nil, http.StatusBadRequest},
		{"resolve invalid decision", http.MethodPost, "/admin/reports/3/resolve", `{"decision":"maybe","resolution":"ok"}`, moderation_service.ErrInvalidDecision, http.StatusBadRequest},
		{"resolve R14", http.MethodPost, "/admin/reports/3/resolve", `{"decision":"accept","resolution":"ok"}`, moderation_service.ErrOwnReport, http.StatusForbidden},
		{"resolve R15 resolved", http.MethodPost, "/admin/reports/3/resolve", `{"decision":"accept","resolution":"ok"}`, moderation_service.ErrReportResolved, http.StatusConflict},
		{"resolve unknown", http.MethodPost, "/admin/reports/3/resolve", `{"decision":"accept","resolution":"ok"}`, moderation_service.ErrReportNotFound, http.StatusNotFound},
		{"internal error", http.MethodGet, "/admin/users", "", errors.New("db down"), http.StatusInternalServerError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := serve(NewAdminHandler(&fakeModeration{err: c.svcErr}), asModerator(c.method, c.path, c.body))
			if rec.Code != c.want {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, c.want, rec.Body.String())
			}
		})
	}
}

func TestUserFilters(t *testing.T) {
	svc := &fakeModeration{}
	rec := serve(NewAdminHandler(svc), asModerator(http.MethodGet, "/admin/users?q=anna&state=deactivated&reported=true&pageNum=2&pageSize=10", ""))
	f := svc.gotUserFilter
	if rec.Code != http.StatusOK || f.Query != "anna" || f.AccountState != "Deactivated" || !f.OnlyReported || f.PageNum != 2 || f.PageSize != 10 {
		t.Fatalf("status %d, filter %+v", rec.Code, f)
	}
	svc = &fakeModeration{}
	serve(NewAdminHandler(svc), asModerator(http.MethodGet, "/admin/users?state=all", ""))
	if svc.gotUserFilter.AccountState != "" || svc.gotUserFilter.OnlyReported {
		t.Fatalf("filter = %+v, want every user", svc.gotUserFilter)
	}
}

func TestDeactivateAndResolvePassTheModerator(t *testing.T) {
	svc := &fakeModeration{}
	rec := serve(NewAdminHandler(svc), asModerator(http.MethodPost, userPath+"/deactivate", `{"reason":"insults"}`))
	if rec.Code != http.StatusOK || svc.gotAdmin.Username != "mod" || svc.gotUserID != "7c9e6679-7425-40de-944b-e07fc1f90ae7" || svc.gotReason != "insults" {
		t.Fatalf("status %d, admin %+v, user %q, reason %q", rec.Code, svc.gotAdmin, svc.gotUserID, svc.gotReason)
	}
	svc = &fakeModeration{}
	rec = serve(NewAdminHandler(svc), asModerator(http.MethodPost, "/admin/reports/9/resolve", `{"decision":"reject","resolution":"no hi ha prou proves"}`))
	if rec.Code != http.StatusOK || svc.gotID != 9 || svc.gotDecision != "reject" || svc.gotReason != "no hi ha prou proves" {
		t.Fatalf("status %d, id %d, decision %q, resolution %q", rec.Code, svc.gotID, svc.gotDecision, svc.gotReason)
	}
}

func TestUserModerationWithoutRequireAdminIsForbidden(t *testing.T) {
	for _, path := range []string{userPath + "/deactivate", userPath + "/reactivate", "/admin/reports/1/resolve"} {
		rec := serve(NewAdminHandler(&fakeModeration{}), asModerator(http.MethodPost, path, `{}`).WithContext(t.Context()))
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s: status = %d, want 403", path, rec.Code)
		}
	}
}
