package notification_handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/clients/firebase_client"
	"api-aprop/internal/clients/translate_client"
	"api-aprop/internal/handlers/requester"
	"api-aprop/internal/middleware/auth_middleware"
	"api-aprop/internal/models/notification_model"
	"api-aprop/internal/models/user_model"
	"api-aprop/internal/repositories/translation_repository"
	"api-aprop/internal/services/notification_service"
	"api-aprop/internal/services/translation_service"
)

const (
	validUserID = "3f2504e0-4f89-11d3-9a0c-0305e82c3301"
	otherUserID = "9b2e6c1a-1d3f-4c5e-8a7b-6f0e2d4c8a19"
)

type fakeNotificationService struct {
	notifications map[int]notification_model.Notification

	getNotificationError       error
	getUserNotificationsError  error
	readNotificationError      error
	readUserNotificationsError error
	getNotificationTypesError  error
}

func (s *fakeNotificationService) GetNotifications() map[int]notification_model.Notification {
	return s.notifications
}

func (s *fakeNotificationService) GetNotification(id int) (notification_model.Notification, error) {
	return s.notifications[id], s.getNotificationError
}
func (s *fakeNotificationService) GetUserNotifications(id pgtype.UUID, params map[string]any) ([]notification_model.Notification, error) {
	notifs := []notification_model.Notification{}
	for _, n := range s.notifications {
		if n.UserID == id {
			notifs = append(notifs, n)
		}
	}
	slices.SortFunc(notifs, func(a notification_model.Notification, b notification_model.Notification) int { return a.ID - b.ID })
	return notifs, s.getUserNotificationsError
}
func (s *fakeNotificationService) CreateNotification(n notification_model.Notification) (int, error) {
	return 0, nil
}
func (s *fakeNotificationService) ReadNotification(id int) error {
	if s.notifications[id] != (notification_model.Notification{}) {
		tmp := s.notifications[id]
		tmp.Read = true
		s.notifications[id] = tmp
	}
	return s.readNotificationError
}
func (s *fakeNotificationService) ReadUserNotifications(id pgtype.UUID) error {
	for i, n := range s.notifications {
		if n.UserID == id {
			tmp := s.notifications[i]
			tmp.Read = true
			s.notifications[i] = tmp
		}
	}
	return s.readUserNotificationsError
}
func (s *fakeNotificationService) GetNotificationTypes() ([]notification_model.NotificationType, error) {
	return []notification_model.NotificationType{
		{ID: 1, Name: "Social"},
		{ID: 2, Name: "Recordatori"},
		{ID: 3, Name: "Recomanacio"},
	}, s.getNotificationTypesError
}
func (s *fakeNotificationService) CreateReminders() ([]int32, error)       { return []int32{}, nil }
func (s *fakeNotificationService) CreateRecommendations() ([]int32, error) { return []int32{}, nil }
func (s *fakeNotificationService) CreateRatingReminders() ([]int32, error) { return []int32{}, nil }

func newMux(s notification_service.Service) *http.ServeMux {
	h := NewNotificationHandler(s)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	return mux
}

func serve(s notification_service.Service, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	newMux(s).ServeHTTP(rec, req)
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

func TestGetNotification(t *testing.T) {
	notifications := make(map[int]notification_model.Notification)
	user1, _ := user_model.ParseID(validUserID)
	user2, _ := user_model.ParseID(otherUserID)
	notifications[1] = notification_model.Notification{ID: 1, UserID: user1, NotificationDate: pgtype.Timestamp{Time: time.Now(), Valid: true}, Friend: user2, Text: "user2 ha acceptat la teva sol·licitud d'amistat"}
	notifications[2] = notification_model.Notification{ID: 2, UserID: user1, NotificationDate: pgtype.Timestamp{Time: time.Now(), Valid: true}, Friend: user2, Event: pgtype.Int4{Int32: 1, Valid: true}, Text: "user2 s'ha apuntat a Esdeveniment 1"}

	tests := []struct {
		name              string
		service           fakeNotificationService
		request           string
		wantStatus        int
		wantError         string
		wantNotifications []notification_model.Notification
	}{
		{"success", fakeNotificationService{notifications: notifications}, "/notifications/1", 200, "", []notification_model.Notification{notifications[1]}},
		{"invalid notification id", fakeNotificationService{notifications: notifications}, "/notifications/abc", 400, "invalid notification id", []notification_model.Notification{}},
		{"notification not found", fakeNotificationService{notifications: notifications, getNotificationError: notification_service.ErrNotificationNotFound}, "/notifications/4", 404, "notification not found", []notification_model.Notification{}},
		{"success, user has notifications", fakeNotificationService{notifications: notifications}, fmt.Sprintf("/notifications/user/%s", validUserID), 200, "", []notification_model.Notification{notifications[1], notifications[2]}},
		{"success, user has no notifications", fakeNotificationService{notifications: notifications}, fmt.Sprintf("/notifications/user/%s", otherUserID), 200, "", []notification_model.Notification{}},
		{"invalid user id", fakeNotificationService{notifications: notifications}, "/notifications/user/abc", 400, "invalid user id", []notification_model.Notification{}},
		{"user not found", fakeNotificationService{notifications: notifications, getUserNotificationsError: notification_service.ErrUserNotFound}, fmt.Sprintf("/notifications/user/%s", validUserID), 404, "user not found", []notification_model.Notification{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := tt.service
			req := httptest.NewRequest(http.MethodGet, tt.request, nil)
			req.Header.Set(requester.UserIDHeader, validUserID)

			rec := serve(&s, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
			if tt.wantError != "" {
				if got := errorMessage(t, rec); got != tt.wantError {
					t.Errorf("error = %q, want %q", got, tt.wantError)
				}
				return
			}
			var notifs []notification_model.Notification
			if err := json.Unmarshal(rec.Body.Bytes(), &notifs); err != nil {
				var notif notification_model.Notification
				if err := json.Unmarshal(rec.Body.Bytes(), &notif); err != nil {
					t.Fatalf("decode body: %v", err)
				}
				notifs = []notification_model.Notification{notif}
			}
			if len(notifs) != len(tt.wantNotifications) {
				t.Fatalf("got %d notifications, want %d", len(notifs), len(tt.wantNotifications))
			}
			for i, n := range tt.wantNotifications {
				if notifs[i].ID != n.ID {
					t.Errorf("notification[%d].ID = %d, want %d", i, notifs[i].ID, n.ID)
				}
				if notifs[i].UserID != n.UserID {
					t.Errorf("notification[%d].UserID = %s, want %s", i, notifs[i].UserID, n.UserID)
				}
				if notifs[i].Text != n.Text {
					t.Errorf("notification[%d].Text = %s, want %s", i, notifs[i].Text, n.Text)
				}
			}
		})
	}
}

func createNotificationsForTest() map[int]notification_model.Notification {
	notifications := make(map[int]notification_model.Notification)
	user1, _ := user_model.ParseID(validUserID)
	user2, _ := user_model.ParseID(otherUserID)
	notifications[1] = notification_model.Notification{ID: 1, UserID: user1, NotificationDate: pgtype.Timestamp{Time: time.Now(), Valid: true}, Friend: user2, Text: "user2 ha acceptat la teva sol·licitud d'amistat", Read: false}
	notifications[2] = notification_model.Notification{ID: 2, UserID: user1, NotificationDate: pgtype.Timestamp{Time: time.Now(), Valid: true}, Friend: user2, Event: pgtype.Int4{Int32: 1, Valid: true}, Text: "user2 s'ha apuntat a Esdeveniment 1", Read: true}
	notifications[3] = notification_model.Notification{ID: 3, UserID: user1, NotificationDate: pgtype.Timestamp{Time: time.Now(), Valid: true}, Friend: user2, Text: "user2 ha eliminat la seva amistat amb tu", Read: false}
	return notifications
}

func TestReadNotification(t *testing.T) {
	tests := []struct {
		name       string
		service    fakeNotificationService
		request    string
		wantStatus int
		wantError  string
		wantRead   []int
	}{
		{"success", fakeNotificationService{notifications: createNotificationsForTest()}, "/notifications/1/read", 200, "", []int{1, 2}},
		{"invalid notification id", fakeNotificationService{notifications: createNotificationsForTest()}, "/notifications/abc/read", 400, "invalid notification id", []int{2}},
		{"notification not found", fakeNotificationService{notifications: createNotificationsForTest(), readNotificationError: notification_service.ErrNotificationNotFound}, "/notifications/5/read", 404, "notification not found", []int{2}},
		{"already read", fakeNotificationService{notifications: createNotificationsForTest()}, "/notifications/2/read", 200, "", []int{2}},
		{"user read success", fakeNotificationService{notifications: createNotificationsForTest()}, fmt.Sprintf("/notifications/user/%s/read", validUserID), 200, "", []int{1, 2, 3}},
		{"user read with no notifs", fakeNotificationService{notifications: createNotificationsForTest()}, fmt.Sprintf("/notifications/user/%s/read", otherUserID), 200, "", []int{2}},
		{"invalid user id", fakeNotificationService{notifications: createNotificationsForTest()}, "/notifications/user/abc/read", 400, "invalid user id", []int{2}},
		{"user not found", fakeNotificationService{notifications: createNotificationsForTest(), readUserNotificationsError: notification_service.ErrUserNotFound}, fmt.Sprintf("/notifications/user/%s/read", otherUserID), 404, "user not found", []int{2}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := tt.service
			req := httptest.NewRequest(http.MethodPost, tt.request, nil)
			req.Header.Set(requester.UserIDHeader, validUserID)

			rec := serve(&s, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
			if tt.wantError != "" {
				if got := errorMessage(t, rec); got != tt.wantError {
					t.Errorf("error = %q, want %q", got, tt.wantError)
				}
				return
			}
			notifs := s.GetNotifications()
			for i, n := range notifs {
				if n.Read && !slices.Contains(tt.wantRead, n.ID) {
					t.Errorf("notification[%d].Read = %t, want false", i, notifs[i].Read)
				} else if !n.Read && slices.Contains(tt.wantRead, n.ID) {
					t.Errorf("notification[%d].Read = %t, want true", i, notifs[i].Read)
				}
			}
		})
	}
}

func TestGetNotificationTypes(t *testing.T) {
	dberr := errors.New("databse error")

	tests := []struct {
		name       string
		service    fakeNotificationService
		request    string
		wantStatus int
		wantError  string
		wantTypes  []notification_model.NotificationType
	}{
		{"success", fakeNotificationService{}, "/notificationtypes", 200, "", []notification_model.NotificationType{
			{ID: 1, Name: "Social"},
			{ID: 2, Name: "Recordatori"},
			{ID: 3, Name: "Recomanacio"},
		}},
		{"database error", fakeNotificationService{getNotificationTypesError: dberr}, "/notificationtypes", 500, "internal server error", []notification_model.NotificationType{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := tt.service
			req := httptest.NewRequest(http.MethodGet, tt.request, nil)
			req.Header.Set(requester.UserIDHeader, validUserID)

			rec := serve(&s, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
			if tt.wantError != "" {
				if got := errorMessage(t, rec); got != tt.wantError {
					t.Errorf("error = %q, want %q", got, tt.wantError)
				}
				return
			}
			var notiftypes []notification_model.NotificationType
			if err := json.Unmarshal(rec.Body.Bytes(), &notiftypes); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if len(notiftypes) != len(tt.wantTypes) {
				t.Fatalf("got %d notification types, want %d", len(notiftypes), len(tt.wantTypes))
			}
			for i, n := range tt.wantTypes {
				if notiftypes[i] != n {
					t.Errorf("notificationtype[%d] = %+v, want %+v", i, notiftypes[i], n)
				}
			}
		})
	}
}

type fakeTranslationRepo struct {
	userLang string
	langErr  error
	cache    map[int]translation_repository.Translation
}

func (f *fakeTranslationRepo) GetTranslations(_ context.Context, _ string, ids []int) (map[int]translation_repository.Translation, error) {
	out := make(map[int]translation_repository.Translation)
	for _, id := range ids {
		if t, ok := f.cache[id]; ok {
			out[id] = t
		}
	}
	return out, nil
}

func (f *fakeTranslationRepo) SaveTranslation(_ context.Context, _ string, eventID int, tr translation_repository.Translation) error {
	if f.cache == nil {
		f.cache = make(map[int]translation_repository.Translation)
	}
	f.cache[eventID] = tr
	return nil
}

func (f *fakeTranslationRepo) GetUserLanguage(_ context.Context, _ string) (string, error) {
	return f.userLang, f.langErr
}

type fakeResolver struct {
	id string
}

func (r fakeResolver) ResolveUserID(_ context.Context, _ string) (string, error) {
	return r.id, nil
}

func TestNotificationStructuredFieldsAndLangTranslation(t *testing.T) {
	user1, _ := user_model.ParseID(validUserID)
	user2, _ := user_model.ParseID(otherUserID)
	now := pgtype.Timestamp{Time: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC), Valid: true}

	makeNotifs := func() map[int]notification_model.Notification {
		return map[int]notification_model.Notification{
			1: {
				ID:               1,
				UserID:           user1,
				NotificationDate: now,
				Friend:           user2,
				Event:            pgtype.Int4{Int32: 101, Valid: true},
				Type:             1,
				TypeName:         "Social",
				Action:           notification_model.ActionFriendSignup,
				FriendUsername:   "maria",
				FriendName:       "Maria Vila",
				EventTitle:       "Concert de Jazz",
				EventSchedule:    "Dissabte a les 20 h",
				Text:             "maria s'ha apuntat a Concert de Jazz",
			},
			2: {
				ID:               2,
				UserID:           user1,
				NotificationDate: now,
				Friend:           user2,
				Type:             1,
				TypeName:         "Social",
				Action:           notification_model.ActionFriendAccepted,
				FriendUsername:   "maria",
				FriendName:       "Maria Vila",
				Text:             "maria ha acceptat la teva sol·licitud d'amistat",
			},
			3: {
				ID:               3,
				UserID:           user1,
				NotificationDate: now,
				Event:            pgtype.Int4{Int32: 101, Valid: true},
				Type:             7,
				TypeName:         notification_model.AdminTypeName,
				Action:           notification_model.ActionModeration,
				EventTitle:       "Concert de Jazz",
				Text:             "El teu esdeveniment Concert de Jazz s'ha retirat per moderació. Motiu: Spam",
			},
			4: {
				ID:               4,
				UserID:           user1,
				NotificationDate: now,
				Type:             6,
				TypeName:         "Nivell",
				Action:           notification_model.ActionLevelUp,
				Text:             `Has assolit el nivell "Explorador/a". Enhorabona!`,
			},
		}
	}

	signedIn := func(target string) *http.Request {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		return req.WithContext(auth_middleware.ContextWithUser(req.Context(), firebase_client.User{UID: "firebase-uid-1"}))
	}

	t.Run("GET /notifications/{id}?lang=es translates event-title and event-schedule, writes the text in es and preserves structured fields", func(t *testing.T) {
		tr := translation_service.NewTranslationService(&fakeTranslationRepo{}, &translate_client.FakeClient{})
		mux := http.NewServeMux()
		NewNotificationHandler(&fakeNotificationService{notifications: makeNotifs()}).
			WithResolver(fakeResolver{id: validUserID}).
			WithTranslator(tr).
			RegisterRoutes(mux)

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, signedIn("/notifications/1?lang=es"))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
		}
		var got notification_model.Notification
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if got.TypeName != "Social" || got.Action != notification_model.ActionFriendSignup ||
			got.FriendUsername != "maria" || got.FriendName != "Maria Vila" ||
			got.EventTitle != "[es] Concert de Jazz" || got.EventSchedule != "[es] Dissabte a les 20 h" ||
			got.Text != "maria se ha apuntado a [es] Concert de Jazz" {
			t.Errorf("unexpected notification: %+v", got)
		}
	})

	t.Run("GET /notifications/{id}?lang=es translates Administracio text and event-title", func(t *testing.T) {
		tr := translation_service.NewTranslationService(&fakeTranslationRepo{}, &translate_client.FakeClient{})
		mux := http.NewServeMux()
		NewNotificationHandler(&fakeNotificationService{notifications: makeNotifs()}).
			WithResolver(fakeResolver{id: validUserID}).
			WithTranslator(tr).
			RegisterRoutes(mux)

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, signedIn("/notifications/3?lang=es"))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
		}
		var got notification_model.Notification
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if got.TypeName != notification_model.AdminTypeName ||
			got.Action != notification_model.ActionModeration ||
			got.EventTitle != "[es] Concert de Jazz" ||
			got.Text != "[es] El teu esdeveniment Concert de Jazz s'ha retirat per moderació. Motiu: Spam" {
			t.Errorf("unexpected moderation notification: %+v", got)
		}
	})

	t.Run("GET /notifications/user/{id}?lang=en translates event-title and writes the fixed texts in en", func(t *testing.T) {
		tr := translation_service.NewTranslationService(&fakeTranslationRepo{}, &translate_client.FakeClient{})
		mux := http.NewServeMux()
		NewNotificationHandler(&fakeNotificationService{notifications: makeNotifs()}).
			WithResolver(fakeResolver{id: validUserID}).
			WithTranslator(tr).
			RegisterRoutes(mux)

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, signedIn(fmt.Sprintf("/notifications/user/%s?lang=en", validUserID)))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
		}
		var got []notification_model.Notification
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if len(got) != 4 {
			t.Fatalf("got %d notifications, want 4", len(got))
		}
		if got[0].EventTitle != "[en] Concert de Jazz" || got[0].Action != notification_model.ActionFriendSignup {
			t.Errorf("got[0] = %+v", got[0])
		}
		if got[1].EventTitle != "" || got[1].Action != notification_model.ActionFriendAccepted ||
			got[1].Text != "maria accepted your friend request" {
			t.Errorf("got[1] = %+v", got[1])
		}
		if got[2].EventTitle != "[en] Concert de Jazz" ||
			got[2].Action != notification_model.ActionModeration ||
			got[2].Text != "[en] El teu esdeveniment Concert de Jazz s'ha retirat per moderació. Motiu: Spam" {
			t.Errorf("got[2] (Administracio) = %+v", got[2])
		}
		if got[3].Action != notification_model.ActionLevelUp ||
			got[3].Text != `You reached the "Explorador/a" level. Congratulations!` {
			t.Errorf("got[3] (Nivell) = %+v", got[3])
		}
	})

	t.Run("fallback to original event-title when translation service fails", func(t *testing.T) {
		tr := translation_service.NewTranslationService(&fakeTranslationRepo{}, &translate_client.FakeClient{Err: errors.New("upstream down")})
		mux := http.NewServeMux()
		NewNotificationHandler(&fakeNotificationService{notifications: makeNotifs()}).
			WithResolver(fakeResolver{id: validUserID}).
			WithTranslator(tr).
			RegisterRoutes(mux)

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, signedIn("/notifications/1?lang=en"))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		var got notification_model.Notification
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if got.EventTitle != "Concert de Jazz" {
			t.Errorf("EventTitle = %q, want original Catalan title", got.EventTitle)
		}
	})

	t.Run("user settings language applies when lang query param is omitted", func(t *testing.T) {
		tr := translation_service.NewTranslationService(&fakeTranslationRepo{userLang: "es"}, &translate_client.FakeClient{})
		mux := http.NewServeMux()
		NewNotificationHandler(&fakeNotificationService{notifications: makeNotifs()}).
			WithResolver(fakeResolver{id: validUserID}).
			WithTranslator(tr).
			RegisterRoutes(mux)

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, signedIn("/notifications/1"))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		var got notification_model.Notification
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if got.EventTitle != "[es] Concert de Jazz" {
			t.Errorf("EventTitle = %q, want %q", got.EventTitle, "[es] Concert de Jazz")
		}
	})

	t.Run("catalan lang keeps original event-title", func(t *testing.T) {
		client := &translate_client.FakeClient{}
		tr := translation_service.NewTranslationService(&fakeTranslationRepo{userLang: "en"}, client)
		mux := http.NewServeMux()
		NewNotificationHandler(&fakeNotificationService{notifications: makeNotifs()}).
			WithResolver(fakeResolver{id: validUserID}).
			WithTranslator(tr).
			RegisterRoutes(mux)

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, signedIn("/notifications/1?lang=ca"))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		var got notification_model.Notification
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if got.EventTitle != "Concert de Jazz" || client.Calls() != 0 {
			t.Errorf("EventTitle = %q, calls = %d", got.EventTitle, client.Calls())
		}
	})

	t.Run("invalid lang returns 400 on both GET endpoints", func(t *testing.T) {
		tr := translation_service.NewTranslationService(&fakeTranslationRepo{}, &translate_client.FakeClient{})
		mux := http.NewServeMux()
		NewNotificationHandler(&fakeNotificationService{notifications: makeNotifs()}).
			WithResolver(fakeResolver{id: validUserID}).
			WithTranslator(tr).
			RegisterRoutes(mux)

		for _, target := range []string{
			"/notifications/1?lang=fr",
			fmt.Sprintf("/notifications/user/%s?lang=fr", validUserID),
		} {
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, signedIn(target))
			if rec.Code != http.StatusBadRequest {
				t.Errorf("%s: status = %d, want 400", target, rec.Code)
			}
		}
	})
}
