package notification_model

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestConfigurable(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{name: AdminTypeName, want: false},
		{name: FriendRequestTypeName, want: false},
		{name: "Social", want: true},
		{name: "Recordatori", want: true},
		{name: "Recomanacio", want: true},
		{name: "Valoracio", want: true},
		{name: "Cancelacio", want: true},
		{name: "Nivell", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Configurable(tt.name); got != tt.want {
				t.Errorf("Configurable(%q) = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}

func TestDeriveAction(t *testing.T) {
	now := pgtype.Timestamp{Time: time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC), Valid: true}
	eventID := pgtype.Int4{Int32: 42, Valid: true}

	tests := []struct {
		name string
		n    Notification
		want string
	}{
		{
			name: "reminder by type",
			n: Notification{
				TypeName:   "Recordatori",
				Event:      eventID,
				EventTitle: "Concert de Jazz",
				Text:       "Concert de Jazz comença aviat. No hi faltis!",
			},
			want: ActionReminder,
		},
		{
			name: "rating reminder by type",
			n: Notification{
				TypeName:   "Valoracio",
				Event:      eventID,
				EventTitle: "Concert de Jazz",
				Text:       "No t'oblidis de valorar l'esdeveniment Concert de Jazz!",
			},
			want: ActionRatingReminder,
		},
		{
			name: "rating reminder accented type name",
			n:    Notification{TypeName: "Valoració"},
			want: ActionRatingReminder,
		},
		{
			name: "recommendation by type",
			n: Notification{
				TypeName:   "Recomanacio",
				Event:      eventID,
				EventTitle: "Fira del Llibre",
			},
			want: ActionRecommendation,
		},
		{
			name: "event cancelled by type",
			n: Notification{
				TypeName:   "Cancelacio",
				Event:      eventID,
				EventTitle: "Taller de Ceràmica",
				Text:       "Taller de Ceràmica s'ha cancel·lat.",
			},
			want: ActionEventCancelled,
		},
		{
			name: "event cancelled accented middle dot type name",
			n:    Notification{TypeName: "Cancel·lació"},
			want: ActionEventCancelled,
		},
		{
			name: "event withdrawn by cancellation type",
			n: Notification{
				TypeName:   "Cancelacio",
				Event:      eventID,
				EventTitle: "Taller de Ceràmica",
				Text:       "Taller de Ceràmica s'ha retirat.",
			},
			want: ActionEventWithdrawn,
		},
		{
			name: "keyword retirat in event title does not misclassify cancellation",
			n: Notification{
				TypeName:   "Cancelacio",
				Event:      eventID,
				EventTitle: "Art retirat",
				Text:       "Art retirat s'ha cancel·lat.",
			},
			want: ActionEventCancelled,
		},
		{
			name: "friend request by dedicated type",
			n: Notification{
				TypeName:       FriendRequestTypeName,
				FriendUsername: "anna",
				RequestDate:    now,
				Text:           "anna t'ha enviat una sol·licitud d'amistat.",
			},
			want: ActionFriendRequest,
		},
		{
			name: "level up by type",
			n: Notification{
				TypeName: "Nivell",
				Text:     `Has assolit el nivell "Explorador/a". Enhorabona!`,
			},
			want: ActionLevelUp,
		},
		{
			name: "moderation by Administracio type",
			n: Notification{
				TypeName:   AdminTypeName,
				Event:      eventID,
				EventTitle: "Taller de Ceràmica",
				Text:       "El teu esdeveniment Taller de Ceràmica s'ha retirat per moderació. Motiu: Contingut inapropiat",
			},
			want: ActionModeration,
		},
		{
			name: "moderation by accented Administració type",
			n: Notification{
				TypeName: "Administració",
				Text:     "Avís de moderació",
			},
			want: ActionModeration,
		},
		{
			name: "social friend accepted",
			n: Notification{
				TypeName:       "Social",
				FriendUsername: "anna",
				RequestDate:    now,
				Text:           "anna ha acceptat la teva sol·licitud d'amistat",
			},
			want: ActionFriendAccepted,
		},
		{
			name: "social friend rejected",
			n: Notification{
				TypeName:       "Social",
				FriendUsername: "anna",
				RequestDate:    now,
				Text:           "anna ha rebutjat la teva sol·licitud d'amistat",
			},
			want: ActionFriendRejected,
		},
		{
			name: "social friend removed",
			n: Notification{
				TypeName:       "Social",
				FriendUsername: "anna",
				Text:           "anna ha eliminat la seva amistat amb tu",
			},
			want: ActionFriendRemoved,
		},
		{
			name: "social friend signup",
			n: Notification{
				TypeName:       "Social",
				FriendUsername: "anna",
				Event:          eventID,
				EventTitle:     "Concert d'Estiu",
				Text:           "anna s'ha apuntat a Concert d'Estiu",
			},
			want: ActionFriendSignup,
		},
		{
			name: "social friend unenroll",
			n: Notification{
				TypeName:       "Social",
				FriendUsername: "anna",
				Event:          eventID,
				EventTitle:     "Concert d'Estiu",
				Text:           "anna s'ha desapuntat de Concert d'Estiu",
			},
			want: ActionFriendUnenroll,
		},
		{
			name: "social unmapped text returns empty action",
			n: Notification{
				TypeName:       "Social",
				FriendUsername: "anna",
				Event:          eventID,
				EventTitle:     "Caminada nocturna",
				Text:           "anna ha publicat Caminada nocturna",
			},
			want: "",
		},
		{
			name: "social pending friend request by text",
			n: Notification{
				TypeName:       "Social",
				FriendUsername: "anna",
				RequestDate:    now,
				Text:           "anna t'ha enviat una sol·licitud d'amistat",
			},
			want: ActionFriendRequest,
		},
		{
			name: "social pending friend request by request date fallback",
			n: Notification{
				TypeName:       "Social",
				FriendUsername: "anna",
				RequestDate:    now,
				Text:           " ",
			},
			want: ActionFriendRequest,
		},
		{
			name: "keyword in friend username does not misclassify signup",
			n: Notification{
				TypeName:       "Social",
				FriendUsername: "acceptat_user",
				Event:          eventID,
				EventTitle:     "Concert",
				Text:           "acceptat_user s'ha apuntat a Concert",
			},
			want: ActionFriendSignup,
		},
		{
			name: "keyword in event title does not misclassify signup",
			n: Notification{
				TypeName:       "Social",
				FriendUsername: "joan",
				Event:          eventID,
				EventTitle:     "Teatre rebutjat i eliminat",
				Text:           "joan s'ha apuntat a Teatre rebutjat i eliminat",
			},
			want: ActionFriendSignup,
		},
		{
			name: "empty or unknown type returns empty action",
			n: Notification{
				TypeName: "",
				Text:     "Test notification",
			},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DeriveAction(tt.n); got != tt.want {
				t.Errorf("DeriveAction() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNotificationJSONSerialization(t *testing.T) {
	t.Run("includes structured kebab-case fields when populated", func(t *testing.T) {
		n := Notification{
			ID:             7,
			Type:           1,
			TypeName:       "Social",
			Action:         ActionFriendSignup,
			FriendUsername: "maria",
			FriendName:     "Maria Vila",
			Event:          pgtype.Int4{Int32: 12, Valid: true},
			EventTitle:     "Concert de Jazz",
			Read:           false,
			Text:           "maria s'ha apuntat a Concert de Jazz",
		}

		raw, err := json.Marshal(n)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}

		checks := map[string]string{
			"type-name":       "Social",
			"action":          ActionFriendSignup,
			"friend-username": "maria",
			"friend-name":     "Maria Vila",
			"event-title":     "Concert de Jazz",
			"text":            "maria s'ha apuntat a Concert de Jazz",
		}
		for key, want := range checks {
			if got, ok := m[key]; !ok || got != want {
				t.Errorf("json[%q] = %v (present=%v), want %q", key, got, ok, want)
			}
		}
	})

	t.Run("omits empty optional structured fields", func(t *testing.T) {
		n := Notification{
			ID:   8,
			Type: 2,
			Text: "Avis antic",
		}
		raw, err := json.Marshal(n)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		for _, omitted := range []string{"type-name", "action", "friend-username", "friend-name", "event-title"} {
			if _, exists := m[omitted]; exists {
				t.Errorf("expected %q to be omitted when empty, got %v", omitted, m[omitted])
			}
		}
	})
}

func TestDeriveActionIgnoresKeywordsInRenamedTitles(t *testing.T) {
	cases := []struct {
		name string
		n    Notification
		want string
	}{
		{
			name: "cancelled event whose old title contains retirat",
			n:    Notification{TypeName: "Cancelacio", Text: "Concert retirat del mercat s'ha cancel·lat.", EventTitle: "Concert nou"},
			want: ActionEventCancelled,
		},
		{
			name: "withdrawn event",
			n:    Notification{TypeName: "Cancelacio", Text: "Concert s'ha retirat.", EventTitle: "Concert"},
			want: ActionEventWithdrawn,
		},
		{
			name: "signup to an event whose old title contains acceptat i eliminat",
			n:    Notification{TypeName: "Social", Text: "anna s'ha apuntat a Festa acceptat eliminat", FriendUsername: "anna", EventTitle: "Festa"},
			want: ActionFriendSignup,
		},
	}
	for _, tc := range cases {
		if got := DeriveAction(tc.n); got != tc.want {
			t.Errorf("%s: DeriveAction = %q, want %q", tc.name, got, tc.want)
		}
	}
}
