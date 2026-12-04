package user_handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"api-aprop/internal/handlers/user_handler"
	"api-aprop/internal/models/xp_model"
	"api-aprop/internal/services/xp_service"
)

type fakeXPService struct {
	page      xp_model.Page
	err       error
	userID    string
	pageNum   int
	pageSize  int
	listCalls int
}

func (f *fakeXPService) AwardXP(context.Context, string, string, int) (bool, error) {
	return false, nil
}
func (f *fakeXPService) GetUserXP(context.Context, string) (xp_model.Summary, error) {
	return xp_model.Summary{}, nil
}
func (f *fakeXPService) ListXPGains(_ context.Context, userID string, pageNum, pageSize int) (xp_model.Page, error) {
	f.listCalls++
	f.userID, f.pageNum, f.pageSize = userID, pageNum, pageSize
	return f.page, f.err
}

func TestListXPHistory(t *testing.T) {
	date := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name       string
		url        string
		userID     string
		err        error
		wantStatus int
		wantPage   int
		wantSize   int
		wantCalls  int
	}{
		{name: "default pagination", url: "/users/me/xp-history", userID: aliceID, wantStatus: http.StatusOK, wantSize: xp_service.DefaultPageSize, wantCalls: 1},
		{name: "custom pagination", url: "/users/me/xp-history?pageNum=2&pageSize=10", userID: aliceID, wantStatus: http.StatusOK, wantPage: 2, wantSize: 10, wantCalls: 1},
		{name: "max page size boundary", url: "/users/me/xp-history?pageSize=100", userID: aliceID, wantStatus: http.StatusOK, wantSize: xp_service.MaxPageSize, wantCalls: 1},
		{name: "invalid page syntax", url: "/users/me/xp-history?pageNum=x", userID: aliceID, wantStatus: http.StatusBadRequest},
		{name: "negative page", url: "/users/me/xp-history?pageNum=-1", userID: aliceID, wantStatus: http.StatusBadRequest},
		{name: "invalid size syntax", url: "/users/me/xp-history?pageSize=x", userID: aliceID, wantStatus: http.StatusBadRequest},
		{name: "zero size", url: "/users/me/xp-history?pageSize=0", userID: aliceID, wantStatus: http.StatusBadRequest},
		{name: "size over max", url: "/users/me/xp-history?pageSize=101", userID: aliceID, wantStatus: http.StatusBadRequest},
		{name: "no identity", url: "/users/me/xp-history", wantStatus: http.StatusUnauthorized},
		{name: "service invalid pagination", url: "/users/me/xp-history?pageNum=2147483647&pageSize=2", userID: aliceID, err: xp_service.ErrInvalidPagination, wantStatus: http.StatusBadRequest, wantPage: 2147483647, wantSize: 2, wantCalls: 1},
		{name: "service failure", url: "/users/me/xp-history", userID: aliceID, err: errors.New("database unavailable"), wantStatus: http.StatusInternalServerError, wantSize: xp_service.DefaultPageSize, wantCalls: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &fakeXPService{page: xp_model.Page{
				Gains:   []xp_model.Gain{{ID: 1, Action: xp_service.PublicActionInterestTest, Points: 10, Date: date}},
				PageNum: tt.wantPage, PageSize: tt.wantSize, Total: 1,
			}, err: tt.err}
			mux := http.NewServeMux()
			user_handler.NewUserHandler(&fakeUserService{}, fakeResolver{}).WithXPService(service).RegisterRoutes(mux)
			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			if tt.userID != "" {
				req.Header.Set("X-User-ID", tt.userID)
			}
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, req)
			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", w.Code, tt.wantStatus, w.Body.String())
			}
			if service.listCalls != tt.wantCalls {
				t.Fatalf("service calls = %d, want %d", service.listCalls, tt.wantCalls)
			}
			if tt.wantCalls == 0 {
				return
			}
			if service.userID != aliceID || service.pageNum != tt.wantPage || service.pageSize != tt.wantSize {
				t.Errorf("service args = (%q, %d, %d), want (%q, %d, %d)", service.userID, service.pageNum, service.pageSize, aliceID, tt.wantPage, tt.wantSize)
			}
			if tt.wantStatus != http.StatusOK {
				return
			}
			var body map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			for _, key := range []string{"items", "total", "page-num", "page-size"} {
				if _, ok := body[key]; !ok {
					t.Errorf("response missing %q: %s", key, w.Body.String())
				}
			}
			items, _ := body["items"].([]any)
			item, _ := items[0].(map[string]any)
			if item["action"] != xp_service.PublicActionInterestTest || item["points"] != float64(10) || item["earned-at"] != date.Format(time.RFC3339) {
				t.Errorf("unexpected item: %v", item)
			}
			if _, exists := item["id"]; exists {
				t.Errorf("history item unexpectedly exposes database id: %v", item)
			}
		})
	}
}

type fakeXPRepo struct {
	gains []xp_model.Gain
}

func (f *fakeXPRepo) Award(context.Context, string, string, int, time.Time) (bool, error) {
	return false, nil
}
func (f *fakeXPRepo) GetSummary(context.Context, string) (xp_model.Summary, error) {
	return xp_model.Summary{}, nil
}
func (f *fakeXPRepo) List(context.Context, string, int, int) ([]xp_model.Gain, int, error) {
	return f.gains, len(f.gains), nil
}

func TestListXPHistoryMapsStoredActions(t *testing.T) {
	date := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	svc := xp_service.New(&fakeXPRepo{gains: []xp_model.Gain{
		{ID: 1, Action: "interest_test_completed", Points: 10, Date: date},
		{ID: 2, Action: "attendance_confirmed", Points: 20, Date: date},
		{ID: 3, Action: "event_rated:7", Points: 20, Date: date},
		{ID: 4, Action: "event_created", Points: 30, Date: date},
		{ID: 5, Action: "unknown:99", Points: 5, Date: date},
	}})
	mux := http.NewServeMux()
	user_handler.NewUserHandler(&fakeUserService{}, fakeResolver{}).WithXPService(svc).RegisterRoutes(mux)
	req := httptest.NewRequest(http.MethodGet, "/users/me/xp-history", nil)
	req.Header.Set("X-User-ID", aliceID)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", w.Code, w.Body.String())
	}
	var body struct {
		Items []struct {
			Action string `json:"action"`
		} `json:"items"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	want := []string{"interest-test", "attendance", "rating", "event-creation", "other"}
	if len(body.Items) != len(want) {
		t.Fatalf("got %d items, want %d", len(body.Items), len(want))
	}
	for i, wAction := range want {
		if body.Items[i].Action != wAction {
			t.Errorf("items[%d].action = %q, want %q", i, body.Items[i].Action, wAction)
		}
	}
}
