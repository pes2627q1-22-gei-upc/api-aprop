package report_handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"api-aprop/internal/handlers/requester"
	"api-aprop/internal/models/report_model"
	"api-aprop/internal/services/report_service"
)

const userID = "3f2504e0-4f89-11d3-9a0c-0305e82c3301"

type fakeService struct {
	err       error
	gotFilter report_model.Filter
	gotID     int
	calls     int
}

func (f *fakeService) ReportUser(_ context.Context, _, _, _ string) (report_model.Report, error) {
	f.calls++
	return report_model.Report{ID: 1, Type: report_model.TypeUser, State: report_model.StatePending}, f.err
}

func (f *fakeService) ReportEvent(_ context.Context, _ string, eventID int, _ string) (report_model.Report, error) {
	f.calls++
	f.gotID = eventID
	return report_model.Report{ID: 2, Type: report_model.TypeEvent, State: report_model.StatePending}, f.err
}

func (f *fakeService) ListReports(_ context.Context, filter report_model.Filter) (report_model.Page, error) {
	f.calls++
	f.gotFilter = filter
	return report_model.Page{Reports: []report_model.Report{}}, f.err
}

func (f *fakeService) GetReport(_ context.Context, id int) (report_model.Report, error) {
	f.calls++
	f.gotID = id
	return report_model.Report{ID: id}, f.err
}

func do(svc *fakeService, method, path, body string) *httptest.ResponseRecorder {
	h := NewReportHandler(svc, nil)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	h.AdminRoutes().RegisterRoutes(mux)
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set(requester.UserIDHeader, userID)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestReportStatusCodes(t *testing.T) {
	const userBody = `{"user-id":"7c9e6679-7425-40de-944b-e07fc1f90ae7","reason":"insults"}`
	const eventBody = `{"event-id":12,"reason":"contingut il·lícit"}`
	cases := []struct {
		name, method, path, body string
		svcErr                   error
		want                     int
	}{
		{"report user", http.MethodPost, "/reports/users", userBody, nil, http.StatusCreated},
		{"report event", http.MethodPost, "/reports/events", eventBody, nil, http.StatusCreated},
		{"missing reason", http.MethodPost, "/reports/users", `{"user-id":"x"}`, nil, http.StatusBadRequest},
		{"missing event", http.MethodPost, "/reports/events", `{"reason":"x"}`, nil, http.StatusBadRequest},
		{"malformed json", http.MethodPost, "/reports/events", `{`, nil, http.StatusBadRequest},
		{"R14 self report", http.MethodPost, "/reports/users", userBody, report_service.ErrSelfReport, http.StatusBadRequest},
		{"R14 own event", http.MethodPost, "/reports/events", eventBody, report_service.ErrOwnEvent, http.StatusBadRequest},
		{"invalid reason", http.MethodPost, "/reports/users", userBody, report_service.ErrInvalidReason, http.StatusBadRequest},
		{"unknown user", http.MethodPost, "/reports/users", userBody, report_service.ErrUserNotFound, http.StatusNotFound},
		{"unknown event", http.MethodPost, "/reports/events", eventBody, report_service.ErrEventNotFound, http.StatusNotFound},
		{"official event", http.MethodPost, "/reports/events", eventBody, report_service.ErrNotReportable, http.StatusUnprocessableEntity},
		{"pending duplicate", http.MethodPost, "/reports/events", eventBody, report_service.ErrAlreadyReported, http.StatusConflict},
		{"internal error", http.MethodPost, "/reports/users", userBody, errors.New("db down"), http.StatusInternalServerError},
		{"list", http.MethodGet, "/admin/reports", "", nil, http.StatusOK},
		{"list invalid state", http.MethodGet, "/admin/reports?state=closed", "", nil, http.StatusBadRequest},
		{"list invalid type", http.MethodGet, "/admin/reports?type=chat", "", nil, http.StatusBadRequest},
		{"list invalid user", http.MethodGet, "/admin/reports?user-id=bob", "", nil, http.StatusBadRequest},
		{"list invalid page", http.MethodGet, "/admin/reports?pageNum=x", "", nil, http.StatusBadRequest},
		{"list invalid filter", http.MethodGet, "/admin/reports", "", report_service.ErrInvalidFilter, http.StatusBadRequest},
		{"get", http.MethodGet, "/admin/reports/5", "", nil, http.StatusOK},
		{"get invalid id", http.MethodGet, "/admin/reports/x", "", nil, http.StatusBadRequest},
		{"get unknown", http.MethodGet, "/admin/reports/5", "", report_service.ErrReportNotFound, http.StatusNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := do(&fakeService{err: c.svcErr}, c.method, c.path, c.body)
			if rec.Code != c.want {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, c.want, rec.Body.String())
			}
		})
	}
}

func TestListReportsParsesTheFilters(t *testing.T) {
	svc := &fakeService{}
	rec := do(svc, http.MethodGet, "/admin/reports?state=pending&type=event&event-id=12&user-id=7c9e6679-7425-40de-944b-e07fc1f90ae7&pageNum=2&pageSize=10", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	f := svc.gotFilter
	if f.State != report_model.StatePending || f.Type != report_model.TypeEvent || f.EventID != 12 || f.PageNum != 2 || f.PageSize != 10 || !f.InvolvedUser.Valid {
		t.Fatalf("filter = %+v", f)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["reports"] == nil {
		t.Fatalf("body = %s", rec.Body.String())
	}
}
