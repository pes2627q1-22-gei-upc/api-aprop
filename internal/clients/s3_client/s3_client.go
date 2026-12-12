package s3_client

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
	"os"
    "path/filepath"
	"bytes"
	"encoding/json"
	"path"
)

var generic_images = map[string]string{
	"talaia:categories/pluja_estels": "pluja_estels.jpg",
	"talaia:categories/fase_llunar": "fase_llunar.jpg",
	"talaia:categories/eclipsi_solar": "eclipsi_sol.jpg",
	"talaia:categories/eclipsi_llunar": "eclipsi_lluna.jpg",
	"talaia:categories/conjuncio": "conjunció2.jpg",
	"talaia:categories/superlluna": "superlluna.jpg",
}

const s3_generic_image_prefix = "talaia-images/"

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

func (c *S3Client) GetGenericImageURL(ctx context.Context, category string) (string, error) {
    key := fmt.Sprintf("%s%s", s3_generic_image_prefix, generic_images[category])

    exists, err := c.ObjectExists(ctx, c.config.EventImageBucket, key)
    if err != nil {
        return "", err
    }

    if !exists {
		filePath := filepath.Join("internal", "clients", "s3_client", "talaia_images", generic_images[category])
		file, err := os.Open(filePath)
        if err != nil {
            return "", fmt.Errorf("opening generic image: %w", err)
        }
        defer file.Close()
        err = c.uploadObject(ctx, c.config.EventImageBucket, key, "image/jpeg", file)
		if err!=nil{
			return "", fmt.Errorf("uploading generic image: %w", err)
		}
    }

    return c.publicURL(c.config.EventImageBucket, key), nil
}

func (c *S3Client) ObjectExists(
    ctx context.Context,
    bucket string,
    key string,
) (bool, error) {
    prefix := path.Dir(key)
    filename := path.Base(key)

    body, err := json.Marshal(map[string]interface{}{
        "prefix": prefix + "/",
        "limit":  100,
    })
    if err != nil {
        return false, err
    }

    req, err := c.storageRequest(
        ctx,
        http.MethodPost,
        "/object/list/"+bucket,
        bytes.NewReader(body),
    )
    if err != nil {
        return false, err
    }

    req.Header.Set("Content-Type", "application/json")

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return false, err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return false, fmt.Errorf(
            "list objects: status %d: %s",
            resp.StatusCode,
            readSnippet(resp.Body),
        )
    }

    var objects []struct {
        Name string `json:"name"`
    }

    if err := json.NewDecoder(resp.Body).Decode(&objects); err != nil {
        return false, err
    }

    for _, object := range objects {
        if object.Name == filename {
            return true, nil
        }
    }

    return false, nil
}