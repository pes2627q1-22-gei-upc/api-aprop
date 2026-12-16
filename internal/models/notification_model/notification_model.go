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
	EventSchedule    string           `json:"event-schedule,omitempty"`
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

// deriveCancellationAction tells a cancellation ("<title> s'ha cancel·lat.") from a moderator withdrawal
// ("<title> s'ha retirat."). It matches the fixed ending, so a title that contains "retirat" or was renamed
// since the notification was written cannot change the action.
func deriveCancellationAction(n Notification) string {
	if strings.HasSuffix(strings.ToLower(strings.TrimSpace(n.Text)), "s'ha retirat.") {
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

// deriveSocialAction matches the fixed phrase that follows the actor's username in the Social texts
// (user_service, CreateFriendSignupNotifications). Usernames have no spaces, so the phrase starts after the
// first space; matching it as a prefix keeps keywords inside event titles, even renamed ones, from changing the action.
func deriveSocialAction(n Notification) string {
	body := strings.ToLower(strings.TrimSpace(n.Text))
	if _, rest, ok := strings.Cut(body, " "); ok {
		body = rest
	}

	switch {
	case strings.HasPrefix(body, "ha acceptat la teva sol·licitud"):
		return ActionFriendAccepted
	case strings.HasPrefix(body, "ha rebutjat la teva sol·licitud"):
		return ActionFriendRejected
	case strings.HasPrefix(body, "ha eliminat la seva amistat"):
		return ActionFriendRemoved
	case strings.HasPrefix(body, "s'ha desapuntat de "):
		return ActionFriendUnenroll
	case strings.HasPrefix(body, "s'ha apuntat a "):
		return ActionFriendSignup
	case strings.HasPrefix(body, "t'ha enviat una sol·licitud"):
		return ActionFriendRequest
	case n.RequestDate.Valid && !n.Event.Valid:
		return ActionFriendRequest
	default:
		return ""
	}
}
