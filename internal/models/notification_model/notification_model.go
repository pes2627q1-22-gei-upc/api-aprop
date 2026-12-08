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

// AdminTypeName is the notification type of the moderation notices (NotificationTypes.Name, DP-057). It is not
// configurable: GET /notificationtypes and the settings leave it out, and its notifications are always sent.
const AdminTypeName = "Administracio"

type NotificationType struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}
