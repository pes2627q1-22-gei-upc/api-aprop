package postgres

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/notification_model"
	"api-aprop/internal/repositories/postgres/sqlc"
)

func TestResolveAllowedNotificationType(t *testing.T) {
	const (
		socialID           int32 = 1
		recordatoriID      int32 = 3
		solicitudAmistatID int32 = 7
	)
	lookupErr := errors.New("lookup failed")

	lookupOK := func(name string) (int32, error) {
		switch name {
		case notificationTypeSocial:
			return socialID, nil
		case notification_model.FriendRequestTypeName:
			return solicitudAmistatID, nil
		default:
			return 0, lookupErr
		}
	}

	t.Run("SolicitudAmistat maps to Social preference", func(t *testing.T) {
		got, err := resolveAllowedNotificationType(solicitudAmistatID, lookupOK)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != socialID {
			t.Errorf("allowedType = %d, want Social (%d)", got, socialID)
		}
	})

	t.Run("other types keep their own id", func(t *testing.T) {
		for _, id := range []int32{socialID, recordatoriID} {
			got, err := resolveAllowedNotificationType(id, lookupOK)
			if err != nil {
				t.Fatalf("id %d: unexpected error: %v", id, err)
			}
			if got != id {
				t.Errorf("allowedType = %d, want %d", got, id)
			}
		}
	})

	t.Run("error looking up Social for SolicitudAmistat is returned", func(t *testing.T) {
		lookup := func(name string) (int32, error) {
			if name == notification_model.FriendRequestTypeName {
				return solicitudAmistatID, nil
			}
			return 0, lookupErr
		}
		_, err := resolveAllowedNotificationType(solicitudAmistatID, lookup)
		if !errors.Is(err, lookupErr) {
			t.Errorf("err = %v, want %v", err, lookupErr)
		}
	})
}

func TestNumNotificationTypesIncludesSolicitudAmistat(t *testing.T) {
	if NumNotificationTypes != 8 {
		t.Errorf("NumNotificationTypes = %d, want 8", NumNotificationTypes)
	}
}

func readQueryBlock(t *testing.T, filename, queryName string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("queries", filename))
	if err != nil {
		t.Fatalf("read queries/%s: %v", filename, err)
	}
	content := strings.ReplaceAll(string(b), "\r\n", "\n")
	marker := "-- name: " + queryName + " "
	start := strings.Index(content, marker)
	if start == -1 {
		t.Fatalf("query %q not found in queries/%s", queryName, filename)
	}
	rest := content[start+len(marker):]
	if next := strings.Index(rest, "\n-- name: "); next != -1 {
		rest = rest[:next]
	}
	return rest
}

func TestNotificationTypeQueriesKeepAllCanonicalTypes(t *testing.T) {
	restoreSQL := readQueryBlock(t, "notifications.sql", "RestoreNotificationTypes")
	removeSQL := readQueryBlock(t, "notifications.sql", "RemoveNotificationTypes")

	restoreRe := regexp.MustCompile(`\('([^']+)'\)`)
	removeRe := regexp.MustCompile(`name\s*!=\s*'([^']+)'`)

	var restored []string
	for _, m := range restoreRe.FindAllStringSubmatch(restoreSQL, -1) {
		restored = append(restored, m[1])
	}
	var kept []string
	for _, m := range removeRe.FindAllStringSubmatch(removeSQL, -1) {
		kept = append(kept, m[1])
	}

	if len(restored) != NumNotificationTypes {
		t.Fatalf("RestoreNotificationTypes defines %d types (%v), want NumNotificationTypes=%d", len(restored), restored, NumNotificationTypes)
	}
	if !slices.Contains(restored, "Valoracio") {
		t.Errorf("RestoreNotificationTypes must include 'Valoracio', got %v", restored)
	}
	slices.Sort(restored)
	slices.Sort(kept)
	if !slices.Equal(restored, kept) {
		t.Errorf("RemoveNotificationTypes preserves %v, but RestoreNotificationTypes defines %v", kept, restored)
	}
}

func TestCreateUserQueryEnablesAllNotificationTypes(t *testing.T) {
	createUserSQL := strings.ToLower(readQueryBlock(t, "auth.sql", "CreateUser"))
	for _, fragment := range []string{
		"insert into settings default values",
		"insert into allowednotifications",
		"from notificationtypes",
	} {
		if !strings.Contains(createUserSQL, fragment) {
			t.Errorf("CreateUser query missing %q; newly registered users must enable the configurable notification types (including Valoracio)", fragment)
		}
	}
}

func TestToNotificationMapsStructuredFieldsAndAction(t *testing.T) {
	userID := pgtype.UUID{Bytes: [16]byte{1, 2, 3, 4}, Valid: true}
	friendID := pgtype.UUID{Bytes: [16]byte{5, 6, 7, 8}, Valid: true}
	now := pgtype.Timestamp{Time: time.Date(2026, 12, 1, 18, 30, 0, 0, time.UTC), Valid: true}

	tests := []struct {
		name       string
		row        sqlc.GetNotificationRow
		wantAction string
	}{
		{
			name: "reminder with event title",
			row: sqlc.GetNotificationRow{
				ID:               1,
				Userid:           userID,
				Notificationdate: now,
				Event:            pgtype.Int4{Int32: 10, Valid: true},
				Type:             2,
				TypeName:         "Recordatori",
				EventTitle:       "Nit de Museus",
				Text:             "Nit de Museus comença aviat. No hi faltis!",
			},
			wantAction: notification_model.ActionReminder,
		},
		{
			name: "rating reminder",
			row: sqlc.GetNotificationRow{
				ID:               2,
				Userid:           userID,
				Notificationdate: now,
				Event:            pgtype.Int4{Int32: 11, Valid: true},
				Type:             4,
				TypeName:         "Valoracio",
				EventTitle:       "Concert de Jazz",
				Text:             "No t'oblidis de valorar l'esdeveniment Concert de Jazz!",
			},
			wantAction: notification_model.ActionRatingReminder,
		},
		{
			name: "recommendation",
			row: sqlc.GetNotificationRow{
				ID:               3,
				Userid:           userID,
				Notificationdate: now,
				Event:            pgtype.Int4{Int32: 12, Valid: true},
				Type:             3,
				TypeName:         "Recomanacio",
				EventTitle:       "Exposició Dalí",
				Text:             "Et recomanem Exposició Dalí",
			},
			wantAction: notification_model.ActionRecommendation,
		},
		{
			name: "cancellation",
			row: sqlc.GetNotificationRow{
				ID:               4,
				Userid:           userID,
				Notificationdate: now,
				Event:            pgtype.Int4{Int32: 13, Valid: true},
				Type:             5,
				TypeName:         "Cancelacio",
				EventTitle:       "Ruta modernista",
				Text:             "Ruta modernista s'ha cancel·lat.",
			},
			wantAction: notification_model.ActionEventCancelled,
		},
		{
			name: "social friend signup",
			row: sqlc.GetNotificationRow{
				ID:               5,
				Userid:           userID,
				Notificationdate: now,
				Friend:           friendID,
				Event:            pgtype.Int4{Int32: 14, Valid: true},
				Type:             1,
				TypeName:         "Social",
				FriendUsername:   "paula",
				FriendName:       "Paula Soler",
				EventTitle:       "Cinema a la fresca",
				Text:             "paula s'ha apuntat a Cinema a la fresca",
			},
			wantAction: notification_model.ActionFriendSignup,
		},
		{
			name: "social friend unenroll",
			row: sqlc.GetNotificationRow{
				ID:               6,
				Userid:           userID,
				Notificationdate: now,
				Friend:           friendID,
				Event:            pgtype.Int4{Int32: 14, Valid: true},
				Type:             1,
				TypeName:         "Social",
				FriendUsername:   "paula",
				FriendName:       "Paula Soler",
				EventTitle:       "Cinema a la fresca",
				Text:             "paula s'ha desapuntat de Cinema a la fresca",
			},
			wantAction: notification_model.ActionFriendUnenroll,
		},
		{
			name: "social friend accepted",
			row: sqlc.GetNotificationRow{
				ID:               7,
				Userid:           userID,
				Notificationdate: now,
				Friend:           friendID,
				Requestdate:      now,
				Type:             1,
				TypeName:         "Social",
				FriendUsername:   "paula",
				FriendName:       "Paula Soler",
				Text:             "paula ha acceptat la teva sol·licitud d'amistat",
			},
			wantAction: notification_model.ActionFriendAccepted,
		},
		{
			name: "social friend rejected",
			row: sqlc.GetNotificationRow{
				ID:               8,
				Userid:           userID,
				Notificationdate: now,
				Friend:           friendID,
				Requestdate:      now,
				Type:             1,
				TypeName:         "Social",
				FriendUsername:   "paula",
				FriendName:       "Paula Soler",
				Text:             "paula ha rebutjat la teva sol·licitud d'amistat",
			},
			wantAction: notification_model.ActionFriendRejected,
		},
		{
			name: "social friend removed",
			row: sqlc.GetNotificationRow{
				ID:               9,
				Userid:           userID,
				Notificationdate: now,
				Friend:           friendID,
				Type:             1,
				TypeName:         "Social",
				FriendUsername:   "paula",
				FriendName:       "Paula Soler",
				Text:             "paula ha eliminat la seva amistat amb tu",
			},
			wantAction: notification_model.ActionFriendRemoved,
		},
		{
			name: "event withdrawn notification",
			row: sqlc.GetNotificationRow{
				ID:               10,
				Userid:           userID,
				Notificationdate: now,
				Event:            pgtype.Int4{Int32: 15, Valid: true},
				Type:             5,
				TypeName:         "Cancelacio",
				EventTitle:       "Trobada fotogràfica",
				Text:             "Trobada fotogràfica s'ha retirat.",
			},
			wantAction: notification_model.ActionEventWithdrawn,
		},
		{
			name: "friend request type",
			row: sqlc.GetNotificationRow{
				ID:               11,
				Userid:           userID,
				Notificationdate: now,
				Friend:           friendID,
				Requestdate:      now,
				Type:             8,
				TypeName:         notification_model.FriendRequestTypeName,
				FriendUsername:   "paula",
				FriendName:       "Paula Soler",
				Text:             "paula t'ha enviat una sol·licitud d'amistat.",
			},
			wantAction: notification_model.ActionFriendRequest,
		},
		{
			name: "level up type",
			row: sqlc.GetNotificationRow{
				ID:               12,
				Userid:           userID,
				Notificationdate: now,
				Type:             6,
				TypeName:         "Nivell",
				Text:             `Has assolit el nivell "Aventurer/a cultural". Enhorabona!`,
			},
			wantAction: notification_model.ActionLevelUp,
		},
		{
			name: "moderation withdrawal notice to creator",
			row: sqlc.GetNotificationRow{
				ID:               13,
				Userid:           userID,
				Notificationdate: now,
				Event:            pgtype.Int4{Int32: 15, Valid: true},
				Type:             7,
				TypeName:         notification_model.AdminTypeName,
				EventTitle:       "Trobada fotogràfica",
				Text:             "El teu esdeveniment Trobada fotogràfica s'ha retirat per moderació. Motiu: Contingut duplicat",
			},
			wantAction: notification_model.ActionModeration,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toNotification(tt.row)
			if got.ID != int(tt.row.ID) {
				t.Errorf("ID = %d, want %d", got.ID, tt.row.ID)
			}
			if got.TypeName != tt.row.TypeName {
				t.Errorf("TypeName = %q, want %q", got.TypeName, tt.row.TypeName)
			}
			if got.FriendUsername != tt.row.FriendUsername {
				t.Errorf("FriendUsername = %q, want %q", got.FriendUsername, tt.row.FriendUsername)
			}
			if got.FriendName != tt.row.FriendName {
				t.Errorf("FriendName = %q, want %q", got.FriendName, tt.row.FriendName)
			}
			if got.EventTitle != tt.row.EventTitle {
				t.Errorf("EventTitle = %q, want %q", got.EventTitle, tt.row.EventTitle)
			}
			if got.Action != tt.wantAction {
				t.Errorf("Action = %q, want %q", got.Action, tt.wantAction)
			}
			if got.Text != tt.row.Text {
				t.Errorf("Text = %q, want %q", got.Text, tt.row.Text)
			}
		})
	}
}
