package agenda_handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"api-aprop/internal/clients/firebase_client"
	"api-aprop/internal/clients/google_calendar_client"
	"api-aprop/internal/middleware/auth_middleware"
	"api-aprop/internal/models/signup_model"
	"api-aprop/internal/services/auth_service"
	"api-aprop/internal/services/calendar_export_service"
)

const validUserID = "3f2504e0-4f89-11d3-9a0c-0305e82c3301"

type fakeExport struct {
	result   signup_model.GoogleExport
	err      error
	calls    int
	gotUser  string
	gotToken string
}

func (f *fakeExport) ExportToGoogle(_ context.Context, userID, accessToken string) (signup_model.GoogleExport, error) {
	f.calls++
	f.gotUser = userID
	f.gotToken = accessToken
	return f.result, f.err
}

type fakeResolver struct {
	id  string
	err error
}

func (f fakeResolver) ResolveUserID(context.Context, string) (string, error) { return f.id, f.err }

func withUser(req *http.Request) *http.Request {
	return req.WithContext(auth_middleware.ContextWithUser(req.Context(), firebase_client.User{UID: "Vw3kU1pZ8rQ2hXyT6mN9aB4cD7e1"}))
}

func serve(t *testing.T, service calendar_export_service.Service, resolver fakeResolver, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	NewAgendaHandler(service, resolver).RegisterRoutes(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func errorMessage(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error body %q: %v", rec.Body.String(), err)
	}
	return body.Error
}

func TestExportGoogle(t *testing.T) {
	service := &fakeExport{result: signup_model.GoogleExport{Exported: 2, Skipped: 1}}
	req := withUser(httptest.NewRequest(http.MethodPost, "/users/me/agenda/export-google", strings.NewReader(`{"access-token":"ya29.token"}`)))
	rec := serve(t, service, fakeResolver{id: validUserID}, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var got signup_model.GoogleExport
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Exported != 2 || got.Skipped != 1 {
		t.Fatalf("body = %+v", got)
	}
	if service.calls != 1 || service.gotUser != validUserID || service.gotToken != "ya29.token" {
		t.Fatalf("service user = %s token = %s calls = %d", service.gotUser, service.gotToken, service.calls)
	}
}

func TestExportGoogleBadRequest(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "empty object", body: `{}`},
		{name: "empty token", body: `{"access-token":""}`},
		{name: "blank token", body: `{"access-token":"   "}`},
		{name: "invalid json", body: `{`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &fakeExport{}
			req := withUser(httptest.NewRequest(http.MethodPost, "/users/me/agenda/export-google", strings.NewReader(tt.body)))
			rec := serve(t, service, fakeResolver{id: validUserID}, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
			}
			if service.calls != 0 {
				t.Fatalf("service calls = %d", service.calls)
			}
		})
	}
}

func TestExportGoogleOversizedBody(t *testing.T) {
	body := `{"access-token":"` + strings.Repeat("a", 5000) + `"}`
	req := withUser(httptest.NewRequest(http.MethodPost, "/users/me/agenda/export-google", strings.NewReader(body)))
	service := &fakeExport{}
	rec := serve(t, service, fakeResolver{id: validUserID}, req)
	if rec.Code != http.StatusBadRequest || errorMessage(t, rec) != "invalid request body" {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if service.calls != 0 {
		t.Fatalf("service calls = %d", service.calls)
	}
}

func TestExportGoogleUnauthenticated(t *testing.T) {
	service := &fakeExport{}
	req := httptest.NewRequest(http.MethodPost, "/users/me/agenda/export-google", strings.NewReader(`{"access-token":"ya29.token"}`))
	rec := serve(t, service, fakeResolver{id: validUserID}, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	if service.calls != 0 {
		t.Fatalf("service calls = %d", service.calls)
	}
}

func TestExportGoogleUserNotRegistered(t *testing.T) {
	req := withUser(httptest.NewRequest(http.MethodPost, "/users/me/agenda/export-google", strings.NewReader(`{"access-token":"ya29.token"}`)))
	rec := serve(t, &fakeExport{}, fakeResolver{err: auth_service.ErrUserNotRegistered}, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", rec.Code)
	}
	if errorMessage(t, rec) != "user not registered" {
		t.Fatalf("error = %s", errorMessage(t, rec))
	}
}

func TestExportGoogleBadGateway(t *testing.T) {
	service := &fakeExport{err: calendar_export_service.ErrGoogleCalendar}
	req := withUser(httptest.NewRequest(http.MethodPost, "/users/me/agenda/export-google", strings.NewReader(`{"access-token":"ya29.token"}`)))
	rec := serve(t, service, fakeResolver{id: validUserID}, req)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	if errorMessage(t, rec) != "google calendar export failed" {
		t.Fatalf("error = %s", errorMessage(t, rec))
	}
}

func TestExportGoogleRejectedToken(t *testing.T) {
	service := &fakeExport{err: google_calendar_client.ErrUnauthorized}
	req := withUser(httptest.NewRequest(http.MethodPost, "/users/me/agenda/export-google", strings.NewReader(`{"access-token":"ya29.token"}`)))
	rec := serve(t, service, fakeResolver{id: validUserID}, req)
	if rec.Code != http.StatusUnauthorized || errorMessage(t, rec) != "google token rejected" {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestExportGoogleInternalError(t *testing.T) {
	service := &fakeExport{err: errors.New("db down")}
	req := withUser(httptest.NewRequest(http.MethodPost, "/users/me/agenda/export-google", strings.NewReader(`{"access-token":"ya29.token"}`)))
	rec := serve(t, service, fakeResolver{id: validUserID}, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
}
