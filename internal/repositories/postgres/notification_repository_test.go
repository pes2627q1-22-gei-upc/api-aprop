package postgres

import (
	"errors"
	"testing"

	"api-aprop/internal/models/notification_model"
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
