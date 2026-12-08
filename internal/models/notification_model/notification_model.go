package notification_model

import (
	"github.com/jackc/pgx/v5/pgtype"
)

type Notification struct {
	ID               int              `json:"id"`
	UserID           pgtype.UUID      `json:"user-id"`
	NotificationDate pgtype.Timestamp `json:"notification-date"`
	Friend           pgtype.UUID      `json:"friend-id"`
	RequestDate      pgtype.Timestamp `json:"request-date"`
	Event            pgtype.Int4      `json:"event"`
	Type             int              `json:"type"`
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
