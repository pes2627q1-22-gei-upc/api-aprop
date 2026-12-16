package postgres

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/internal/models/push_model"
	"api-aprop/internal/repositories/postgres/sqlc"
)

// Taiga #395: the inbox and the push outbox return the fields a notification is written from in the language of the
// user: the event schedule, and for the push also the language, the event title and the friend username.
func TestNotificationQueriesReturnTheFieldsToLocalize(t *testing.T) {
	pool := newIntegrationDB(t)
	ctx := context.Background()
	q := sqlc.New(pool)
	if err := q.RestoreNotificationTypes(ctx); err != nil {
		t.Fatalf("restore notification types: %v", err)
	}

	recipient := createTestUser(t, pool, "anna")
	friend := createTestUser(t, pool, "pau")
	if _, err := pool.Exec(ctx, "UPDATE Settings s SET Language = 'es' FROM Users u WHERE u.Settings = s.ID AND u.ID = $1", recipient); err != nil {
		t.Fatalf("set language: %v", err)
	}
	eventID := createTestEvent(t, pool, "Concert de Jazz", pgtype.UUID{})
	if _, err := pool.Exec(ctx, "UPDATE Events SET Schedule = 'Dissabte, de 18 a 20 h' WHERE ID = $1", eventID); err != nil {
		t.Fatalf("set schedule: %v", err)
	}

	var reminderID, requestID int
	if err := pool.QueryRow(ctx, `INSERT INTO Notifications (UserID, NotificationDate, Type, Event, Text)
		VALUES ($1, now(), (SELECT ID FROM NotificationTypes WHERE Name = 'Recordatori'), $2, 'Concert de Jazz comença aviat. No hi faltis!')
		RETURNING ID`, recipient, eventID).Scan(&reminderID); err != nil {
		t.Fatalf("insert reminder: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO Notifications (UserID, NotificationDate, Type, Friend, RequestDate, Text)
		VALUES ($1, now(), (SELECT ID FROM NotificationTypes WHERE Name = 'SolicitudAmistat'), $2, now(), 'pau t''ha enviat una sol·licitud d''amistat.')
		RETURNING ID`, recipient, friend).Scan(&requestID); err != nil {
		t.Fatalf("insert friend request: %v", err)
	}

	rows, err := q.GetUserNotifications(ctx, sqlc.GetUserNotificationsParams{Userid: recipient})
	if err != nil {
		t.Fatalf("get user notifications: %v", err)
	}
	schedules := map[int32]string{}
	for _, row := range rows {
		schedules[row.ID] = row.EventSchedule
	}
	if schedules[int32(reminderID)] != "Dissabte, de 18 a 20 h" || schedules[int32(requestID)] != "" {
		t.Errorf("event schedules = %v", schedules)
	}
	one, err := q.GetNotification(ctx, int32(reminderID))
	if err != nil || one.EventSchedule != "Dissabte, de 18 a 20 h" || one.EventTitle != "Concert de Jazz" {
		t.Errorf("get notification = %+v, %v", one, err)
	}

	claimed := map[int]push_model.PendingPush{}
	_, err = NewPushRepository(pool).ProcessPending(ctx, 10, func(_ context.Context, batch []push_model.PendingPush) ([]int, error) {
		for _, p := range batch {
			claimed[p.ID] = p
		}
		return nil, nil
	})
	if err != nil {
		t.Fatalf("process pending: %v", err)
	}
	reminder, request := claimed[reminderID], claimed[requestID]
	if reminder.Language != "es" || reminder.EventTitle != "Concert de Jazz" || reminder.EventSchedule != "Dissabte, de 18 a 20 h" ||
		reminder.Type != "Recordatori" || reminder.FriendRequest {
		t.Errorf("reminder push = %+v", reminder)
	}
	if request.Language != "es" || request.FriendUsername != "pau" || !request.FriendRequest || request.EventTitle != "" {
		t.Errorf("friend request push = %+v", request)
	}
}
