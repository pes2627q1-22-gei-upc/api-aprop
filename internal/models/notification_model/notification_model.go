package notification_model

import (
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

// Canonical machine-readable notification actions exposed to clients so they do not
// have to parse localized Catalan notification texts.
const (
	ActionReminder       = "reminder"
	ActionRatingReminder = "rating-reminder"
	ActionRecommendation = "recommendation"
	ActionEventCancelled = "event-cancelled"
	ActionEventWithdrawn = "event-withdrawn"
	ActionFriendRequest  = "friend-request"
	ActionFriendAccepted = "friend-accepted"
	ActionFriendRejected = "friend-rejected"
	ActionFriendRemoved  = "friend-removed"
	ActionFriendSignup   = "friend-signup"
	ActionFriendUnenroll = "friend-unenroll"
	ActionLevelUp        = "level-up"
	ActionModeration     = "moderation"
)

type Notification struct {
	ID               int              `json:"id"`
	UserID           pgtype.UUID      `json:"user-id"`
	NotificationDate pgtype.Timestamp `json:"notification-date"`
	Friend           pgtype.UUID      `json:"friend-id"`
	RequestDate      pgtype.Timestamp `json:"request-date"`
	Event            pgtype.Int4      `json:"event"`
	Type             int              `json:"type"`
	TypeName         string           `json:"type-name,omitempty"`
	Action           string           `json:"action,omitempty"`
	FriendUsername   string           `json:"friend-username,omitempty"`
	FriendName       string           `json:"friend-name,omitempty"`
	EventTitle       string           `json:"event-title,omitempty"`
	Read             bool             `json:"read"`
	Text             string           `json:"text"`
}

const (
	// AdminTypeName is the notification type of the moderation notices (NotificationTypes.Name, DP-057). It is not
	// configurable: GET /notificationtypes and the settings leave it out, and its notifications are always sent.
	AdminTypeName = "Administracio"

	// FriendRequestTypeName is the notification type for incoming friend requests (Taiga #353). It is not
	// configurable on its own: GET /notificationtypes and the settings leave it out, and it follows Social.
	FriendRequestTypeName = "SolicitudAmistat"
)

// Configurable reports whether a notification type (NotificationTypes.Name) can be configured in AllowedNotifications.
func Configurable(name string) bool {
	return name != AdminTypeName && name != FriendRequestTypeName
}

type NotificationType struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// DeriveAction returns the canonical action subtype for a notification based on its
// type name, structured relations, and existing Catalan text patterns.
func DeriveAction(n Notification) string {
	switch normalizeTypeName(n.TypeName) {
	case "recordatori":
		return ActionReminder
	case "valoracio":
		return ActionRatingReminder
	case "recomanacio":
		return ActionRecommendation
	case "cancelacio", "cancellacio":
		return deriveCancellationAction(n)
	case "solicitudamistat", "sollicitudamistat":
		return ActionFriendRequest
	case "social":
		return deriveSocialAction(n)
	case "nivell":
		return ActionLevelUp
	case "administracio":
		return ActionModeration
	default:
		return ""
	}
}

func deriveCancellationAction(n Notification) string {
	body := strings.ToLower(strings.TrimSpace(n.Text))
	if prefix := strings.ToLower(strings.TrimSpace(n.EventTitle)); prefix != "" {
		if strings.HasPrefix(body, prefix) {
			body = strings.TrimSpace(strings.TrimPrefix(body, prefix))
		}
	}
	if containsAny(body, "retirat") {
		return ActionEventWithdrawn
	}
	return ActionEventCancelled
}

func normalizeTypeName(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	replacer := strings.NewReplacer(
		"·", "",
		"à", "a",
		"á", "a",
		"è", "e",
		"é", "e",
		"í", "i",
		"ï", "i",
		"ò", "o",
		"ó", "o",
		"ú", "u",
		"ü", "u",
	)
	return replacer.Replace(s)
}

func deriveSocialAction(n Notification) string {
	body := strings.ToLower(strings.TrimSpace(n.Text))
	// Strip known actor username prefix and event title suffix so keywords inside
	// usernames or event titles cannot misclassify the notification action.
	if prefix := strings.ToLower(strings.TrimSpace(n.FriendUsername)); prefix != "" {
		if strings.HasPrefix(body, prefix+" ") {
			body = strings.TrimSpace(strings.TrimPrefix(body, prefix+" "))
		}
	}
	if suffix := strings.ToLower(strings.TrimSpace(n.EventTitle)); suffix != "" {
		if strings.HasSuffix(body, suffix) {
			body = strings.TrimSpace(strings.TrimSuffix(body, suffix))
		}
	}

	switch {
	case containsAny(body, "acceptat"):
		return ActionFriendAccepted
	case containsAny(body, "rebutjat", "denegat"):
		return ActionFriendRejected
	case containsAny(body, "eliminat", "deixat de ser"):
		return ActionFriendRemoved
	case containsAny(body, "desapuntat", "donat de baixa"):
		return ActionFriendUnenroll
	case containsAny(body, "apuntat", "inscrit"):
		return ActionFriendSignup
	case containsAny(body, "sol·licitud", "solicitud", "vol ser"):
		return ActionFriendRequest
	case n.RequestDate.Valid && !n.Event.Valid:
		return ActionFriendRequest
	default:
		return ""
	}
}

func containsAny(s string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(s, needle) {
			return true
		}
	}
	return false
}
