-- TODO(DP-058): automatic alerts of illicit content in the unofficial events (US #306 and #307, Taiga #328 and #330).
-- Text: the backend checks the title and the description when the event is created or edited (TextCheckedAt is NULL
-- until then). Image: the admin webapp runs nsfwjs in the browser and stores the result with
-- POST /admin/events/{id}/image-scan. A new image clears the result so it is scanned again.
ALTER TABLE UnofficialEvents ADD COLUMN IF NOT EXISTS TextWarning Boolean NOT NULL DEFAULT false;
ALTER TABLE UnofficialEvents ADD COLUMN IF NOT EXISTS TextWarningReason Varchar;
ALTER TABLE UnofficialEvents ADD COLUMN IF NOT EXISTS TextRiskScore Real CHECK (TextRiskScore BETWEEN 0 AND 1);
ALTER TABLE UnofficialEvents ADD COLUMN IF NOT EXISTS TextCheckedAt Timestamp;
ALTER TABLE UnofficialEvents ADD COLUMN IF NOT EXISTS ImageScanned Boolean NOT NULL DEFAULT false;
ALTER TABLE UnofficialEvents ADD COLUMN IF NOT EXISTS ImageWarning Boolean NOT NULL DEFAULT false;
ALTER TABLE UnofficialEvents ADD COLUMN IF NOT EXISTS ImageWarningLabel Varchar;
ALTER TABLE UnofficialEvents ADD COLUMN IF NOT EXISTS ImageRiskScore Real CHECK (ImageRiskScore BETWEEN 0 AND 1);
ALTER TABLE UnofficialEvents ADD COLUMN IF NOT EXISTS ImageScannedAt Timestamp;
ALTER TABLE UnofficialEvents ADD COLUMN IF NOT EXISTS ImageScannedBy UUID REFERENCES Users(ID) ON DELETE SET NULL;
-- Priority list of the admin webapp: events with an alert
CREATE INDEX IF NOT EXISTS unofficialevents_flagged_idx ON UnofficialEvents (ReviewStatus) WHERE TextWarning OR ImageWarning;
