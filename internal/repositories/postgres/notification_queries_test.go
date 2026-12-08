package postgres

import (
	"os"
	"strings"
	"testing"
)

func TestNotificationsSchemaAllowsSeveralRemindersPerUser(t *testing.T) {
	schema := stripSQLComments(readTestFile(t, "../../../supabase/schemas/public/tables/notifications.sql"))
	lower := strings.ToLower(schema)

	for _, forbidden := range []string{
		"alt_key",
		"primary key (userid, notificationdate)",
		"unique (userid, notificationdate)",
		"unique(userid, notificationdate)",
		"notifications_check",
		"friend_userid_requestdate",
	} {
		if strings.Contains(lower, forbidden) {
			t.Errorf("schema still declares %q; obsolete or blocking constraint", forbidden)
		}
	}
	if !strings.Contains(lower, "primary key (id)") {
		t.Error("schema primary key is not (id); migration 000006 made id the primary key")
	}

	up := strings.ToLower(readTestFile(t, "../../../migrations/000031_remove_notif_altkey.up.sql"))
	if !strings.Contains(up, "drop constraint if exists alt_key") {
		t.Error("000031 up migration no longer drops alt_key")
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

func stripSQLComments(sqlText string) string {
	var b strings.Builder
	for _, line := range strings.Split(sqlText, "\n") {
		if i := strings.Index(line, "--"); i >= 0 {
			line = line[:i]
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return b.String()
}
