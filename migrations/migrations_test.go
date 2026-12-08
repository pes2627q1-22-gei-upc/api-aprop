package migrations_test

import (
	"io/fs"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"api-aprop/migrations"
	"api-aprop/supabase"
)

var (
	upFileRe       = regexp.MustCompile(`^(\d{6})_(.+)\.up\.sql$`)
	downFileRe     = regexp.MustCompile(`^(\d{6})_(.+)\.down\.sql$`)
	supabaseFileRe = regexp.MustCompile(`^\d{8}(\d{6})_(.+?)(?:\.up)?\.sql$`)
)

// TestMigrationsInSyncWithSupabase guards against drift between migrations/
// (embedded by golang-migrate and read by sqlc) and supabase/migrations/
// (applied by Supabase CLI).
func TestMigrationsInSyncWithSupabase(t *testing.T) {
	migEntries, err := fs.ReadDir(migrations.EmbedFS, ".")
	if err != nil {
		t.Fatalf("read migrations.EmbedFS: %v", err)
	}

	upFiles := make(map[int]string)
	downFiles := make(map[int]string)

	for _, entry := range migEntries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		if m := upFileRe.FindStringSubmatch(entry.Name()); m != nil {
			seq, _ := strconv.Atoi(m[1])
			if prev, exists := upFiles[seq]; exists {
				t.Fatalf("duplicate migration sequence %06d: %s and %s", seq, prev, entry.Name())
			}
			upFiles[seq] = entry.Name()
			continue
		}
		if m := downFileRe.FindStringSubmatch(entry.Name()); m != nil {
			seq, _ := strconv.Atoi(m[1])
			if prev, exists := downFiles[seq]; exists {
				t.Fatalf("duplicate down migration sequence %06d: %s and %s", seq, prev, entry.Name())
			}
			downFiles[seq] = entry.Name()
			continue
		}
		t.Errorf("unexpected migration filename in migrations/: %s", entry.Name())
	}

	if len(upFiles) == 0 {
		t.Fatal("no migrations found in migrations/")
	}

	// Sequence gaps are valid: parallel feature branches can reserve a migration
	// number before their changes are merged. Require matching up/down files instead.
	for seq := range upFiles {
		if _, ok := downFiles[seq]; !ok {
			t.Errorf("missing down migration for sequence %06d in migrations/", seq)
		}
	}
	for seq, name := range downFiles {
		if _, ok := upFiles[seq]; !ok {
			t.Errorf("down migration %s has no matching up migration", name)
		}
	}

	supaEntries, err := fs.ReadDir(supabase.MigrationsFS, "migrations")
	if err != nil {
		t.Fatalf("read supabase.MigrationsFS: %v", err)
	}

	supaFiles := make(map[int]string)
	for _, entry := range supaEntries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		m := supabaseFileRe.FindStringSubmatch(entry.Name())
		if m == nil {
			t.Errorf("supabase migration filename %q must follow YYYYMMDD0000XX_<name>.sql format", entry.Name())
			continue
		}
		seq, _ := strconv.Atoi(m[1])
		if prev, exists := supaFiles[seq]; exists {
			t.Fatalf("duplicate supabase migration sequence %06d: %s and %s", seq, prev, entry.Name())
		}
		supaFiles[seq] = entry.Name()
	}

	for seq, upName := range upFiles {
		supaName, ok := supaFiles[seq]
		if !ok {
			t.Errorf("migration %s has no matching file in supabase/migrations/ (expected YYYYMMDD%06d_*.sql)", upName, seq)
			continue
		}

		upBytes, err := fs.ReadFile(migrations.EmbedFS, upName)
		if err != nil {
			t.Fatalf("read migrations/%s: %v", upName, err)
		}
		supaBytes, err := fs.ReadFile(supabase.MigrationsFS, "migrations/"+supaName)
		if err != nil {
			t.Fatalf("read supabase/migrations/%s: %v", supaName, err)
		}

		if normalizeSQL(string(upBytes)) != normalizeSQL(string(supaBytes)) {
			t.Errorf("SQL mismatch between migrations/%s and supabase/migrations/%s", upName, supaName)
		}
	}

	for seq, supaName := range supaFiles {
		if _, ok := upFiles[seq]; !ok {
			t.Errorf("supabase/migrations/%s has no matching migrations/%06d_*.up.sql", supaName, seq)
		}
	}
}

func TestXPGainDedupeIndexes(t *testing.T) {
	b, err := fs.ReadFile(migrations.EmbedFS, "000029_xp_gains.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	sql := string(b)
	for _, index := range []string{
		"ON xp_gains (userid, action, date) WHERE entity_id IS NULL",
		"ON xp_gains (userid, action, entity_id) WHERE entity_id IS NOT NULL",
		"ON xp_gains (userid, action) WHERE action = 'interest_test_completed' AND entity_id IS NULL",
	} {
		if !strings.Contains(sql, index) {
			t.Errorf("XP deduplication index definition missing: %s", index)
		}
	}
}

func TestValoracioMigrationBackfillsAllowedNotifications(t *testing.T) {
	b, err := fs.ReadFile(migrations.EmbedFS, "000043_enable_valoracio_notifications.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	sql := strings.ToLower(string(b))
	for _, fragment := range []string{
		"insert into notificationtypes (name)",
		"'valoracio'",
		"on conflict (name) do nothing",
		"insert into allowednotifications (settings, notificationtype)",
		"from settings",
		"join notificationtypes",
		"on conflict (settings, notificationtype) do nothing",
	} {
		if !strings.Contains(sql, fragment) {
			t.Errorf("000043_enable_valoracio_notifications.up.sql missing expected SQL fragment: %s", fragment)
		}
	}
}

func normalizeSQL(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.TrimSpace(s)
}

// firstIdempotentMigration is the first migration that must be safe to re-run:
// older ones were written before this rule and are already applied everywhere.
const firstIdempotentMigration = 20

// notIdempotentSQL matches DDL that fails when run twice. A migration can be
// applied but not recorded (crash, manual apply), so re-running must be harmless.
var notIdempotentSQL = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bcreate\s+table\s+(?:(?:unlogged|temporary|temp)\s+)?(?:public\.)?"?\w+`),
	regexp.MustCompile(`(?i)\bcreate\s+(?:unique\s+)?index\s+(?:concurrently\s+)?"?\w+`),
	regexp.MustCompile(`(?i)\badd\s+column\s+"?\w+`),
	regexp.MustCompile(`(?i)\bdrop\s+(?:table|column|index|type|constraint)\s+"?\w+`),
}

// TestNewMigrationsAreIdempotent rejects DDL without IF [NOT] EXISTS in
// migrations from firstIdempotentMigration on.
func TestNewMigrationsAreIdempotent(t *testing.T) {
	entries, err := fs.ReadDir(migrations.EmbedFS, ".")
	if err != nil {
		t.Fatalf("read migrations.EmbedFS: %v", err)
	}
	guard := regexp.MustCompile(`(?i)\bif\s+(?:not\s+)?exists\b`)
	for _, entry := range entries {
		m := upFileRe.FindStringSubmatch(entry.Name())
		if m == nil {
			continue
		}
		if seq, _ := strconv.Atoi(m[1]); seq < firstIdempotentMigration {
			continue
		}
		b, err := fs.ReadFile(migrations.EmbedFS, entry.Name())
		if err != nil {
			t.Fatalf("read %s: %v", entry.Name(), err)
		}
		for i, line := range strings.Split(string(b), "\n") {
			for _, re := range notIdempotentSQL {
				if re.MatchString(line) && !guard.MatchString(line) {
					t.Errorf("%s:%d is not idempotent (use IF [NOT] EXISTS): %s", entry.Name(), i+1, strings.TrimSpace(line))
				}
			}
		}
	}
}
