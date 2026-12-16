-- #360: event posters now live in the public Supabase Storage bucket event-images. Until now, without S3_ENDPOINT,
-- POST /events/{id}/image uploaded nothing and stored the URL of a nonexistent object
-- (https://<bucket>.s3.<region>.amazonaws.com/events/...).

-- 1. Create the bucket on Supabase. Local PostgreSQL has no storage schema, and without privileges on storage.buckets
--    the migration must not stop the server: in both cases the bucket is created by hand (Storage > New bucket).
--    The limits match POST /events/{id}/image (5 MB, JPEG/PNG/WebP).
--    TODO(DP-064): created with the default name; a different S3_EVENT_IMAGE_BUCKET has to be created by hand.
DO $$
BEGIN
    IF to_regclass('storage.buckets') IS NOT NULL THEN
        BEGIN
            INSERT INTO storage.buckets (id, name, public, file_size_limit, allowed_mime_types)
            VALUES ('event-images', 'event-images', true, 5242880, ARRAY['image/jpeg', 'image/png', 'image/webp'])
            ON CONFLICT (id) DO NOTHING;
        EXCEPTION WHEN insufficient_privilege OR undefined_column THEN
            RAISE NOTICE 'bucket event-images not created (%): create it in Supabase Storage', SQLERRM;
        END;
    END IF;
END $$;

-- 2. Clear the URLs of posters that were never uploaded, and their image scan result (migration 000037).
UPDATE UnofficialEvents ue
SET ImageScanned = false, ImageWarning = false, ImageWarningLabel = NULL, ImageRiskScore = NULL,
    ImageScannedAt = NULL, ImageScannedBy = NULL
FROM Events e
WHERE ue.ID = e.ID AND e.Images ~ '^https://[^/]+\.s3\.[^/]+\.amazonaws\.com/events/';

UPDATE Events SET Images = NULL
WHERE Images ~ '^https://[^/]+\.s3\.[^/]+\.amazonaws\.com/events/';
