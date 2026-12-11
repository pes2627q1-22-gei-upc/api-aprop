package s3_client

import (
	"context"
	"fmt"
	"io"
)

// DefaultEventImageBucket is the public Supabase Storage bucket of the event posters (#360). Migration 000044 creates
// it on Supabase.
// TODO(DP-064): public bucket, the posters of every event (also withdrawn ones) can be read by anyone with the URL.
const DefaultEventImageBucket = "event-images"

// UploadEventImage uploads the poster of eventID to the public bucket and returns its public URL, the value to
// store in Events.Images. Until #360 this method uploaded nothing without S3_ENDPOINT and returned the URL of an
// object that did not exist.
func (c *S3Client) UploadEventImage(ctx context.Context, eventID int, _ string, contentType string, reader io.Reader) (string, error) {
	ext, ok := imageExtension(contentType)
	if !ok {
		return "", ErrInvalidContentType
	}
	if eventID <= 0 {
		return "", fmt.Errorf("%w: invalid event id %d", ErrUploadFailed, eventID)
	}
	if !c.storageConfigured() {
		return "", ErrStorageNotConfigured
	}

	path := fmt.Sprintf("events/%d/poster-%d%s", eventID, c.now().UnixMilli(), ext)
	if err := c.uploadObject(ctx, c.config.EventImageBucket, path, contentType, reader); err != nil {
		return "", err
	}
	return c.publicURL(c.config.EventImageBucket, path), nil
}

// publicURL is the URL of an object of a public bucket. Public objects are read without any key.
func (c *S3Client) publicURL(bucket, path string) string {
	return c.config.SupabaseURL + "/storage/v1/object/public/" + bucket + "/" + path
}
