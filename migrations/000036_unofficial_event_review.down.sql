DROP INDEX IF EXISTS unofficialevents_reviewstatus_idx;
ALTER TABLE UnofficialEvents DROP COLUMN IF EXISTS ReviewedAt;
ALTER TABLE UnofficialEvents DROP COLUMN IF EXISTS ReviewedBy;
ALTER TABLE UnofficialEvents DROP COLUMN IF EXISTS ReviewStatus;
