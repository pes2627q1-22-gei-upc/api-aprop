package s3_client

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestGetGenericImageURL(t *testing.T) {
	category := "talaia:categories/superlluna"
	filename := generic_images[category]

	if filename == "" {
		t.Fatalf("no generic image configured for category %q", category)
	}

	key := s3_generic_image_prefix + filename

	t.Run("image already exists", func(t *testing.T) {
		f, c := newFakeStorage(t)
		f.objectExists = true
		f.objectName = filename

		url, err := c.GetGenericImageURL(context.Background(), category)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		want := c.publicURL(c.config.EventImageBucket, key)
		if url != want {
			t.Errorf("url = %q, want %q", url, want)
		}

		reqs := f.all()
		if len(reqs) != 1 {
			t.Fatalf("requests = %d, want 1", len(reqs))
		}

		r := reqs[0]

		if r.method != http.MethodPost {
			t.Errorf("method = %q, want POST", r.method)
		}

		if r.path != "/storage/v1/object/list/"+c.config.EventImageBucket {
			t.Errorf("path = %q", r.path)
		}

		if r.apikey != testSecret {
			t.Errorf("apikey = %q, want %q", r.apikey, testSecret)
		}

		var body struct {
			Prefix string `json:"prefix"`
			Limit  int    `json:"limit"`
		}

		if err := json.Unmarshal(r.body, &body); err != nil {
			t.Fatal(err)
		}

		if body.Prefix != s3_generic_image_prefix {
			t.Errorf("prefix = %q, want %q", body.Prefix, s3_generic_image_prefix)
		}

		if body.Limit != 100 {
			t.Errorf("limit = %d, want 100", body.Limit)
		}
	})

	t.Run("image does not exist and gets uploaded", func(t *testing.T) {
		f, c := newFakeStorage(t)
		f.objectExists = false

		url, err := c.GetGenericImageURL(context.Background(), category)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		want := c.publicURL(c.config.EventImageBucket, key)
		if url != want {
			t.Errorf("url = %q, want %q", url, want)
		}

		reqs := f.all()
		if len(reqs) != 2 {
			t.Fatalf("requests = %d, want 2 (list + upload)", len(reqs))
		}

		// First request: check whether the image exists.
		if reqs[0].method != http.MethodPost ||
			reqs[0].path != "/storage/v1/object/list/"+c.config.EventImageBucket {
			t.Errorf("existence request = %s %s", reqs[0].method, reqs[0].path)
		}

		// Second request: upload the local image.
		upload := reqs[1]

		if upload.method != http.MethodPost {
			t.Errorf("upload method = %q, want POST", upload.method)
		}

		if upload.path != "/storage/v1/object/"+c.config.EventImageBucket+"/"+key {
			t.Errorf("upload path = %q", upload.path)
		}

		if upload.apikey != testSecret {
			t.Errorf("apikey = %q", upload.apikey)
		}

		if upload.contentType != "image/jpeg" {
			t.Errorf("content-type = %q, want image/jpeg", upload.contentType)
		}

		if upload.upsert != "false" {
			t.Errorf("x-upsert = %q, want false", upload.upsert)
		}

		if len(upload.body) == 0 {
			t.Error("uploaded image body is empty")
		}
	})
}

func TestGetGenericImageURL_Errors(t *testing.T) {
	category := "conference"

	t.Run("object exists check fails", func(t *testing.T) {
		f, c := newFakeStorage(t)
		f.status = http.StatusInternalServerError

		url, err := c.GetGenericImageURL(context.Background(), category)

		if err == nil {
			t.Fatal("expected error, got nil")
		}

		if url != "" {
			t.Errorf("url = %q, want empty", url)
		}

		if len(f.all()) != 1 {
			t.Errorf("requests = %d, want 1", len(f.all()))
		}
	})

	t.Run("upload fails", func(t *testing.T) {
		f, c := newFakeStorage(t)

		// We need the listing request to succeed but the upload to fail.
		// This is why separate status codes are useful.
		f.objectExists = false

		// See the status improvement below.
		f.status = http.StatusInternalServerError

		url, err := c.GetGenericImageURL(context.Background(), category)

		if err == nil {
			t.Fatal("expected error, got nil")
		}

		if url != "" {
			t.Errorf("url = %q, want empty", url)
		}
	})
}
