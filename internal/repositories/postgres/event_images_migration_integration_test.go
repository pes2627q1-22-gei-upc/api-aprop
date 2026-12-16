package postgres

import (
	"context"
	"io/fs"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"api-aprop/migrations"
)

// Migration 000044 (#360): it clears the URLs of event posters that were never uploaded, resets their image scan
// and, on Supabase (schema storage), creates the public bucket event-images. newIntegrationDB already applied it
// on a database without the storage schema; here it is applied again, which must be harmless.
func TestEventImagesBucketMigration_Integration(t *testing.T) {
	pool := newIntegrationDB(t)
	ctx := context.Background()
	up, err := fs.ReadFile(migrations.EmbedFS, "000044_event_images_bucket.up.sql")
	if err != nil {
		t.Fatal(err)
	}

	creator := createTestUser(t, pool, "creadora")
	fakeID := createTestEvent(t, pool, "Cartell inventat", creator)
	uploadedID := createTestEvent(t, pool, "Cartell pujat", creator)
	officialID := createTestEvent(t, pool, "Oficial", pgtype.UUID{})
	const (
		fakeURL     = "https://media.s3.eu-west-1.amazonaws.com/events/1/poster-1700000000.jpg"
		uploadedURL = "https://ref.supabase.co/storage/v1/object/public/event-images/events/2/poster-1.jpg"
		officialURL = "https://agenda.cultura.gencat.cat/content/dam/agenda/articles/2026/cartell.jpg"
	)
	for id, images := range map[int]string{fakeID: fakeURL, uploadedID: uploadedURL, officialID: officialURL} {
		if _, err := pool.Exec(ctx, "UPDATE Events SET Images = $2 WHERE ID = $1", id, images); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []int{fakeID, uploadedID} {
		if _, err := pool.Exec(ctx, `UPDATE UnofficialEvents SET ImageScanned = true, ImageWarning = true,
			ImageWarningLabel = 'Porn', ImageRiskScore = 0.9, ImageScannedAt = now() WHERE ID = $1`, id); err != nil {
			t.Fatal(err)
		}
	}

	// Without the storage schema (local PostgreSQL) only the URLs are cleared
	if _, err := pool.Exec(ctx, string(up)); err != nil {
		t.Fatalf("apply 000044 without the storage schema: %v", err)
	}
	wantImages := map[int]*string{fakeID: nil, uploadedID: ptr(uploadedURL), officialID: ptr(officialURL)}
	for id, want := range wantImages {
		var got *string
		if err := pool.QueryRow(ctx, "SELECT Images FROM Events WHERE ID = $1", id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if (got == nil) != (want == nil) || (got != nil && *got != *want) {
			t.Errorf("event %d: Images = %v, want %v", id, deref(got), deref(want))
		}
	}
	for id, wantScanned := range map[int]bool{fakeID: false, uploadedID: true} {
		var scanned, warning bool
		var label *string
		if err := pool.QueryRow(ctx, "SELECT ImageScanned, ImageWarning, ImageWarningLabel FROM UnofficialEvents WHERE ID = $1", id).
			Scan(&scanned, &warning, &label); err != nil {
			t.Fatal(err)
		}
		if scanned != wantScanned || warning != wantScanned || (label == nil) == wantScanned {
			t.Errorf("event %d: ImageScanned = %v, ImageWarning = %v, label = %v; want the scan kept = %v", id, scanned, warning, deref(label), wantScanned)
		}
	}

	// With a storage schema like the one of Supabase the public bucket is created once
	if _, err := pool.Exec(ctx, `CREATE SCHEMA storage;
		CREATE TABLE storage.buckets (id text PRIMARY KEY, name text NOT NULL, public boolean DEFAULT false,
			file_size_limit bigint, allowed_mime_types text[])`); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := pool.Exec(ctx, string(up)); err != nil {
			t.Fatalf("apply 000044 with the storage schema: %v", err)
		}
	}
	var name string
	var public bool
	var limit int64
	var mimes []string
	if err := pool.QueryRow(ctx, "SELECT name, public, file_size_limit, allowed_mime_types FROM storage.buckets WHERE id = 'event-images'").
		Scan(&name, &public, &limit, &mimes); err != nil {
		t.Fatalf("bucket event-images: %v", err)
	}
	if name != "event-images" || !public || limit != 5<<20 || len(mimes) != 3 {
		t.Errorf("bucket = %q public=%v limit=%d mimes=%v", name, public, limit, mimes)
	}

	// Without the columns of the limits (an old storage schema) the server keeps starting
	if _, err := pool.Exec(ctx, `DROP TABLE storage.buckets;
		CREATE TABLE storage.buckets (id text PRIMARY KEY, name text NOT NULL, public boolean DEFAULT false)`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(up)); err != nil {
		t.Fatalf("apply 000044 with an old storage schema: %v", err)
	}
}

func ptr(s string) *string { return &s }

func deref(s *string) string {
	if s == nil {
		return "<nil>"
	}
	return *s
}
