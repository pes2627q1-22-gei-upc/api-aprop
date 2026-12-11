package s3_client

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestUploadEventImage(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		wantExt     string
	}{
		{name: "jpeg", contentType: "image/jpeg", wantExt: ".jpg"},
		{name: "png", contentType: "image/png", wantExt: ".png"},
		{name: "webp", contentType: "image/webp", wantExt: ".webp"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, c := newFakeStorage(t)

			// the extension comes from the content type, not from the file name sent by the client
			url, err := c.UploadEventImage(context.Background(), 12, "cartell.weird ext", tt.contentType, strings.NewReader("image-data"))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			path := "events/12/poster-1700000000123" + tt.wantExt
			if want := c.config.SupabaseURL + "/storage/v1/object/public/event-images/" + path; url != want {
				t.Errorf("url = %q, want %q", url, want)
			}
			reqs := f.all()
			if len(reqs) != 1 {
				t.Fatalf("requests = %d, want 1", len(reqs))
			}
			r := reqs[0]
			if r.method != http.MethodPost || r.path != "/storage/v1/object/event-images/"+path {
				t.Errorf("request = %s %s", r.method, r.path)
			}
			if r.apikey != testSecret || r.authorization != "" {
				t.Errorf("apikey = %q, authorization = %q; want the secret key only in apikey", r.apikey, r.authorization)
			}
			if r.contentType != tt.contentType || r.upsert != "false" || string(r.body) != "image-data" {
				t.Errorf("content-type = %q, x-upsert = %q, body = %q", r.contentType, r.upsert, r.body)
			}
		})
	}
}

func TestUploadEventImage_CustomBucket(t *testing.T) {
	f, base := newFakeStorage(t)
	c := NewS3Client(base.httpClient, S3Config{SupabaseURL: base.config.SupabaseURL, SecretKey: testSecret, EventImageBucket: "posters"})
	c.now = func() time.Time { return time.UnixMilli(5) }

	url, err := c.UploadEventImage(context.Background(), 3, "", "image/png", strings.NewReader("x"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if want := base.config.SupabaseURL + "/storage/v1/object/public/posters/events/3/poster-5.png"; url != want {
		t.Errorf("url = %q, want %q", url, want)
	}
	if reqs := f.all(); len(reqs) != 1 || reqs[0].path != "/storage/v1/object/posters/events/3/poster-5.png" {
		t.Errorf("requests = %+v", reqs)
	}
}

func TestUploadEventImage_Errors(t *testing.T) {
	t.Run("invalid content type", func(t *testing.T) {
		f, c := newFakeStorage(t)
		if _, err := c.UploadEventImage(context.Background(), 12, "bad.pdf", "application/pdf", strings.NewReader("x")); !errors.Is(err, ErrInvalidContentType) {
			t.Fatalf("err = %v, want ErrInvalidContentType", err)
		}
		if len(f.all()) != 0 {
			t.Error("request sent for an invalid content type")
		}
	})
	t.Run("not configured uploads nothing and returns no url", func(t *testing.T) {
		url, err := NewS3Client(nil, S3Config{}).UploadEventImage(context.Background(), 12, "a.png", "image/png", strings.NewReader("x"))
		if !errors.Is(err, ErrStorageNotConfigured) || url != "" {
			t.Fatalf("url = %q, err = %v; want no url and ErrStorageNotConfigured", url, err)
		}
	})
	t.Run("invalid event id", func(t *testing.T) {
		f, c := newFakeStorage(t)
		if _, err := c.UploadEventImage(context.Background(), 0, "a.png", "image/png", strings.NewReader("x")); !errors.Is(err, ErrUploadFailed) {
			t.Fatalf("err = %v, want ErrUploadFailed", err)
		}
		if len(f.all()) != 0 {
			t.Error("request sent for an invalid event id")
		}
	})
	t.Run("storage error", func(t *testing.T) {
		f, c := newFakeStorage(t)
		f.status = http.StatusNotFound // e.g. the bucket does not exist
		url, err := c.UploadEventImage(context.Background(), 12, "a.png", "image/png", strings.NewReader("x"))
		if !errors.Is(err, ErrUploadFailed) || url != "" {
			t.Fatalf("url = %q, err = %v; want no url and ErrUploadFailed", url, err)
		}
	})
}
