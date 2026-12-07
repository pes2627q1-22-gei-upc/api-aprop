package postgres

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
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
