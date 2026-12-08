package admin_handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"api-aprop/internal/middleware/admin_middleware"
	"api-aprop/internal/models/admin_model"
	"api-aprop/internal/models/moderation_model"
	"api-aprop/internal/services/moderation_service"
)

type fakeModeration struct {
	err       error
	gotFilter moderation_model.EventFilter
	gotAdmin  admin_model.Admin
	gotID     int
	gotReason string
	gotScan   moderation_model.ImageScan
	// Users and reports
	gotUserFilter moderation_model.UserFilter
	gotUserID     string
	gotDecision   string
}

func (f *fakeModeration) ListUnofficialEvents(_ context.Context, filter moderation_model.EventFilter) (moderation_model.EventPage, error) {
	f.gotFilter = filter
	return moderation_model.EventPage{Events: []moderation_model.UnofficialEvent{}}, f.err
}

func (f *fakeModeration) GetUnofficialEvent(_ context.Context, id int) (moderation_model.UnofficialEventDetail, error) {
	f.gotID = id
	return moderation_model.UnofficialEventDetail{}, f.err
}

func (f *fakeModeration) ApproveEvent(_ context.Context, admin admin_model.Admin, id int) (moderation_model.UnofficialEvent, error) {
	f.gotAdmin, f.gotID = admin, id
	return moderation_model.UnofficialEvent{ID: id}, f.err
}

func (f *fakeModeration) WithdrawEvent(_ context.Context, admin admin_model.Admin, id int, reason string) (moderation_model.Withdrawal, error) {
	f.gotAdmin, f.gotID, f.gotReason = admin, id, reason
	return moderation_model.Withdrawal{}, f.err
}

func (f *fakeModeration) ScanImage(_ context.Context, admin admin_model.Admin, id int, scan moderation_model.ImageScan) (moderation_model.UnofficialEvent, error) {
	f.gotAdmin, f.gotID, f.gotScan = admin, id, scan
	return moderation_model.UnofficialEvent{ID: id}, f.err
}

func (f *fakeModeration) ListUsers(_ context.Context, filter moderation_model.UserFilter) (moderation_model.UserPage, error) {
	f.gotUserFilter = filter
	return moderation_model.UserPage{Users: []moderation_model.User{}}, f.err
}

func (f *fakeModeration) GetUser(_ context.Context, id string) (moderation_model.UserDetail, error) {
	f.gotUserID = id
	return moderation_model.UserDetail{}, f.err
}

func (f *fakeModeration) DeactivateUser(_ context.Context, admin admin_model.Admin, id, reason string) (moderation_model.Deactivation, error) {
	f.gotAdmin, f.gotUserID, f.gotReason = admin, id, reason
	return moderation_model.Deactivation{}, f.err
}

func (f *fakeModeration) ReactivateUser(_ context.Context, admin admin_model.Admin, id string) (moderation_model.Reactivation, error) {
	f.gotAdmin, f.gotUserID = admin, id
	return moderation_model.Reactivation{}, f.err
}

func (f *fakeModeration) ResolveReport(_ context.Context, admin admin_model.Admin, id int, decision, resolution string) (moderation_model.ReportResolution, error) {
	f.gotAdmin, f.gotID, f.gotDecision, f.gotReason = admin, id, decision, resolution
	return moderation_model.ReportResolution{}, f.err
}

func asModerator(method, path, body string) *http.Request {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	return req.WithContext(admin_middleware.ContextWithAdmin(req.Context(), admin_model.Admin{Username: "mod", IsAdmin: true}))
}

func TestEventModerationStatusCodes(t *testing.T) {
	cases := []struct {
		name, method, path, body string
		svcErr                   error
		want                     int
	}{
		{"backlog", http.MethodGet, "/admin/events/unofficial", "", nil, http.StatusOK},
		{"backlog invalid status", http.MethodGet, "/admin/events/unofficial?status=rejected", "", nil, http.StatusBadRequest},
		{"backlog invalid page", http.MethodGet, "/admin/events/unofficial?pageSize=x", "", nil, http.StatusBadRequest},
		{"backlog invalid filter", http.MethodGet, "/admin/events/unofficial", "", moderation_service.ErrInvalidFilter, http.StatusBadRequest},
		{"card", http.MethodGet, "/admin/events/5", "", nil, http.StatusOK},
		{"card invalid id", http.MethodGet, "/admin/events/x", "", nil, http.StatusBadRequest},
		{"card unknown", http.MethodGet, "/admin/events/5", "", moderation_service.ErrEventNotFound, http.StatusNotFound},
		{"card official", http.MethodGet, "/admin/events/5", "", moderation_service.ErrNotUnofficial, http.StatusUnprocessableEntity},
		{"approve", http.MethodPost, "/admin/events/5/approve", "", nil, http.StatusOK},
		{"approve R14 own event", http.MethodPost, "/admin/events/5/approve", "", moderation_service.ErrOwnEvent, http.StatusForbidden},
		{"approve withdrawn", http.MethodPost, "/admin/events/5/approve", "", moderation_service.ErrEventWithdrawn, http.StatusConflict},
		{"withdraw", http.MethodPost, "/admin/events/5/withdraw", `{"reason":"spam"}`, nil, http.StatusOK},
		{"withdraw without reason", http.MethodPost, "/admin/events/5/withdraw", `{}`, nil, http.StatusBadRequest},
		{"withdraw empty reason", http.MethodPost, "/admin/events/5/withdraw", `{"reason":" "}`, moderation_service.ErrInvalidReason, http.StatusBadRequest},
		{"withdraw R14 own event", http.MethodPost, "/admin/events/5/withdraw", `{"reason":"x"}`, moderation_service.ErrOwnEvent, http.StatusForbidden},
		{"withdraw R7 official event", http.MethodPost, "/admin/events/5/withdraw", `{"reason":"x"}`, moderation_service.ErrNotUnofficial, http.StatusUnprocessableEntity},
		{"withdraw twice", http.MethodPost, "/admin/events/5/withdraw", `{"reason":"x"}`, moderation_service.ErrEventWithdrawn, http.StatusConflict},
		{"backlog invalid flagged", http.MethodGet, "/admin/events/unofficial?flagged=yes", "", nil, http.StatusBadRequest},
		{"backlog invalid image-scanned", http.MethodGet, "/admin/events/unofficial?image-scanned=2", "", nil, http.StatusBadRequest},
		{"image scan", http.MethodPost, "/admin/events/5/image-scan", scanBody, nil, http.StatusOK},
		{"image scan invalid json", http.MethodPost, "/admin/events/5/image-scan", `{"predictions":`, nil, http.StatusBadRequest},
		{"image scan invalid scan", http.MethodPost, "/admin/events/5/image-scan", `{}`, moderation_service.ErrInvalidScan, http.StatusBadRequest},
		{"image scan R14 own event", http.MethodPost, "/admin/events/5/image-scan", scanBody, moderation_service.ErrOwnEvent, http.StatusForbidden},
		{"image scan image changed", http.MethodPost, "/admin/events/5/image-scan", scanBody, moderation_service.ErrImageChanged, http.StatusConflict},
		{"image scan official", http.MethodPost, "/admin/events/5/image-scan", scanBody, moderation_service.ErrNotUnofficial, http.StatusUnprocessableEntity},
		{"internal error", http.MethodPost, "/admin/events/5/approve", "", errors.New("db down"), http.StatusInternalServerError},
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

func TestBacklogFilters(t *testing.T) {
	cases := []struct {
		query      string
		wantStatus string
	}{
		{"", moderation_model.ReviewPending},
		{"?status=approved", moderation_model.ReviewApproved},
		{"?status=all", ""},
	}
	for _, c := range cases {
		svc := &fakeModeration{}
		rec := serve(NewAdminHandler(svc), asModerator(http.MethodGet, "/admin/events/unofficial"+c.query, ""))
		if rec.Code != http.StatusOK || svc.gotFilter.ReviewStatus != c.wantStatus {
			t.Fatalf("%q: status %d, filter %+v", c.query, rec.Code, svc.gotFilter)
		}
	}
	svc := &fakeModeration{}
	serve(NewAdminHandler(svc), asModerator(http.MethodGet, "/admin/events/unofficial?q=festa&pageNum=1&pageSize=5", ""))
	if svc.gotFilter.Query != "festa" || svc.gotFilter.PageNum != 1 || svc.gotFilter.PageSize != 5 {
		t.Fatalf("filter = %+v", svc.gotFilter)
	}
}

const scanBody = `{"image":"https://cdn/x.png","predictions":[{"class-name":"Porn","probability":0.9},{"class-name":"Neutral","probability":0.1}]}`

func TestPriorityListFilters(t *testing.T) {
	svc := &fakeModeration{}
	rec := serve(NewAdminHandler(svc), asModerator(http.MethodGet, "/admin/events/unofficial?status=all&flagged=true&image-scanned=false", ""))
	if rec.Code != http.StatusOK || !svc.gotFilter.OnlyFlagged || svc.gotFilter.ImageScanned == nil || *svc.gotFilter.ImageScanned {
		t.Fatalf("status %d, filter %+v", rec.Code, svc.gotFilter)
	}
	svc = &fakeModeration{}
	serve(NewAdminHandler(svc), asModerator(http.MethodGet, "/admin/events/unofficial", ""))
	if svc.gotFilter.OnlyFlagged || svc.gotFilter.ImageScanned != nil {
		t.Fatalf("default filter = %+v, want no alert filters", svc.gotFilter)
	}
}

func TestScanImagePassesTheModeratorAndTheScan(t *testing.T) {
	svc := &fakeModeration{}
	rec := serve(NewAdminHandler(svc), asModerator(http.MethodPost, "/admin/events/7/image-scan", scanBody))
	scan := svc.gotScan
	if rec.Code != http.StatusOK || svc.gotAdmin.Username != "mod" || svc.gotID != 7 || scan.Image != "https://cdn/x.png" ||
		len(scan.Predictions) != 2 || scan.Predictions[0].ClassName != "Porn" || scan.Predictions[0].Probability != 0.9 {
		t.Fatalf("status %d, admin %+v, id %d, scan %+v", rec.Code, svc.gotAdmin, svc.gotID, scan)
	}
}

func TestWithdrawPassesTheModeratorAndTheReason(t *testing.T) {
	svc := &fakeModeration{}
	rec := serve(NewAdminHandler(svc), asModerator(http.MethodPost, "/admin/events/7/withdraw", `{"reason":"imatge sexual"}`))
	if rec.Code != http.StatusOK || svc.gotAdmin.Username != "mod" || svc.gotID != 7 || svc.gotReason != "imatge sexual" {
		t.Fatalf("status %d, admin %+v, id %d, reason %q", rec.Code, svc.gotAdmin, svc.gotID, svc.gotReason)
	}
}

func TestModerationWithoutRequireAdminIsForbidden(t *testing.T) {
	rec := serve(NewAdminHandler(&fakeModeration{}), httptest.NewRequest(http.MethodPost, "/admin/events/7/approve", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
}
