package user_handler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"api-aprop/internal/models/user_model"
	"api-aprop/internal/services/user_service"
)

func TestSetActiveBadge_Success(t *testing.T) {
	t.Run("select unlocked level", func(t *testing.T) {
		svc := &fakeUserService{}
		req := httptest.NewRequest(http.MethodPut, "/users/me/active-badge", bytes.NewBufferString(`{"level": 3}`))
		req.Header.Set("X-User-ID", aliceID)
		w := httptest.NewRecorder()

		setupMux(svc).ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body: %s)", w.Code, w.Body.String())
		}
		if svc.activeBadgeCalls != 1 || svc.gotRequester != aliceID || svc.gotBadgeLevel == nil || *svc.gotBadgeLevel != 3 {
			t.Fatalf("service got calls=%d requester=%q level=%v", svc.activeBadgeCalls, svc.gotRequester, svc.gotBadgeLevel)
		}
		var body map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		val, exists := body["active-badge"]
		if !exists || val != float64(3) {
			t.Errorf("body = %v, want active-badge = 3", body)
		}
	})

	t.Run("clear active badge with null", func(t *testing.T) {
		svc := &fakeUserService{}
		req := httptest.NewRequest(http.MethodPut, "/users/me/active-badge", bytes.NewBufferString(`{"level": null}`))
		req.Header.Set("X-User-ID", aliceID)
		w := httptest.NewRecorder()

		setupMux(svc).ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body: %s)", w.Code, w.Body.String())
		}
		if svc.activeBadgeCalls != 1 || svc.gotRequester != aliceID || svc.gotBadgeLevel != nil {
			t.Fatalf("service got calls=%d requester=%q level=%v", svc.activeBadgeCalls, svc.gotRequester, svc.gotBadgeLevel)
		}
		var body map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		val, exists := body["active-badge"]
		if !exists || val != nil {
			t.Errorf("body = %v, want explicit active-badge = null", body)
		}
	})
}

func TestSetActiveBadge_StatusCodes(t *testing.T) {
	tests := []struct {
		name       string
		header     string
		body       string
		svcErr     error
		wantStatus int
		wantCalls  int
	}{
		{"unauthenticated", "", `{"level": 1}`, nil, http.StatusUnauthorized, 0},
		{"invalid json", aliceID, `{bad`, nil, http.StatusBadRequest, 0},
		{"null body", aliceID, `null`, nil, http.StatusBadRequest, 0},
		{"missing level field", aliceID, `{}`, nil, http.StatusBadRequest, 0},
		{"wrong key name", aliceID, `{"badge": 2}`, nil, http.StatusBadRequest, 0},
		{"string level", aliceID, `{"level": "3"}`, nil, http.StatusBadRequest, 0},
		{"float level", aliceID, `{"level": 2.5}`, nil, http.StatusBadRequest, 0},
		{"level out of range", aliceID, `{"level": 6}`, fmt.Errorf("%w: level must be between 1 and 5", user_service.ErrInvalidInput), http.StatusBadRequest, 1},
		{"level locked", aliceID, `{"level": 4}`, user_service.ErrBadgeLocked, http.StatusForbidden, 1},
		{"user not found", aliceID, `{"level": 1}`, user_service.ErrUserNotFound, http.StatusNotFound, 1},
		{"internal error", aliceID, `{"level": 1}`, errors.New("db down"), http.StatusInternalServerError, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeUserService{activeBadgeErr: tt.svcErr}
			req := httptest.NewRequest(http.MethodPut, "/users/me/active-badge", bytes.NewBufferString(tt.body))
			if tt.header != "" {
				req.Header.Set("X-User-ID", tt.header)
			}
			w := httptest.NewRecorder()

			setupMux(svc).ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body: %s)", w.Code, tt.wantStatus, w.Body.String())
			}
			if svc.activeBadgeCalls != tt.wantCalls {
				t.Errorf("service calls = %d, want %d", svc.activeBadgeCalls, tt.wantCalls)
			}
		})
	}
}

func TestProfileEndpoints_ActiveBadgeJSON(t *testing.T) {
	lvl3 := 3
	otherID := "22222222-2222-2222-2222-222222222222"
	svc := &fakeUserService{
		profiles: map[string]user_model.UserProfile{
			aliceID: {ID: testID(1), Username: "alice", Name: "Alice", ActiveBadge: &lvl3},
			otherID: {ID: testID(2), Username: "bob", Name: "Bob", ActiveBadge: nil},
		},
	}

	t.Run("GET /users/me returns active-badge integer", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/users/me", nil)
		req.Header.Set("X-User-ID", aliceID)
		w := httptest.NewRecorder()
		setupMux(svc).ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("status = %d (%s)", w.Code, w.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if val, exists := body["active-badge"]; !exists || val != float64(3) {
			t.Errorf("active-badge = %v (exists=%v), want 3", val, exists)
		}
	})

	t.Run("GET /users/{id} returns active-badge integer", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/users/"+aliceID, nil)
		w := httptest.NewRecorder()
		setupMux(svc).ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("status = %d (%s)", w.Code, w.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if val, exists := body["active-badge"]; !exists || val != float64(3) {
			t.Errorf("active-badge = %v (exists=%v), want 3", val, exists)
		}
	})

	t.Run("GET /users/{id} returns explicit null when unset", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/users/"+otherID, nil)
		w := httptest.NewRecorder()
		setupMux(svc).ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("status = %d (%s)", w.Code, w.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if val, exists := body["active-badge"]; !exists || val != nil {
			t.Errorf("active-badge = %v (exists=%v), want explicit null", val, exists)
		}
	})
}
