package s3_client

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// S3Config configures the Supabase Storage buckets. Without SupabaseURL or SecretKey nothing can be uploaded:
// avatar and event image uploads fail with ErrStorageNotConfigured.
type S3Config struct {
	SupabaseURL  string        // Project URL, e.g. https://<ref>.supabase.co
	SecretKey    string        // Supabase secret key (sb_secret_...) or legacy service_role key; never sent to clients
	AvatarBucket string        // Private bucket of the profile pictures, "avatars" by default (#247)
	AvatarURLTTL time.Duration // Lifetime of the signed avatar URLs, DefaultAvatarURLTTL by default
	// EventImageBucket is the public bucket of the event posters, DefaultEventImageBucket by default (#360).
	EventImageBucket string
}

type S3Client struct {
	httpClient *http.Client
	config     S3Config
	now        func() time.Time

	mu         sync.Mutex
	signedURLs map[string]signedURL // cache of signed avatar URLs by object path
}

var _ Client = (*S3Client)(nil)

func NewS3Client(httpClient *http.Client, config S3Config) *S3Client {
	if config.AvatarBucket == "" {
		config.AvatarBucket = "avatars"
	}
	if config.EventImageBucket == "" {
		config.EventImageBucket = DefaultEventImageBucket
	}
	if config.AvatarURLTTL <= 0 {
		config.AvatarURLTTL = DefaultAvatarURLTTL
	}
	config.SupabaseURL = strings.TrimRight(config.SupabaseURL, "/")
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	return &S3Client{
		httpClient: httpClient,
		config:     config,
		now:        time.Now,
		signedURLs: map[string]signedURL{},
	}
}

// uploadObject uploads reader to bucket/path with the Supabase Storage API. It never overwrites an object.
func (c *S3Client) uploadObject(ctx context.Context, bucket, path, contentType string, reader io.Reader) error {
	req, err := c.storageRequest(ctx, http.MethodPost, "/object/"+bucket+"/"+path, reader)
	if err != nil {
		return fmt.Errorf("create upload request: %w", err)
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("x-upsert", "false")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUploadFailed, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%w: storage responded with status %d: %s", ErrUploadFailed, resp.StatusCode, readSnippet(resp.Body))
	}
	return nil
}

// imageExtension returns the file extension of an accepted image type. The extension comes from the content type,
// not from the file name sent by the client.
func imageExtension(contentType string) (string, bool) {
	switch contentType {
	case "image/jpeg":
		return ".jpg", true
	case "image/png":
		return ".png", true
	case "image/webp":
		return ".webp", true
	default:
		return "", false
	}
}
