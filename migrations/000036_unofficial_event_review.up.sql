-- TODO(DP-057): review of the unofficial events by the moderators (US #335 and #43, Taiga #336 and #176).
-- ReviewStatus: Pending (backlog of the admin webapp), Approved (reviewed, out of the backlog) or Withdrawn (Retirat by a
-- moderator; State is Withdrawn too). ReviewedBy and ReviewedAt keep who reviewed it and when. When the creator changes
-- the title, the description or the image of an Approved event, it goes back to Pending.
ALTER TABLE UnofficialEvents ADD COLUMN IF NOT EXISTS ReviewStatus Varchar NOT NULL DEFAULT 'Pending'
    CHECK (ReviewStatus IN ('Pending', 'Approved', 'Withdrawn'));
ALTER TABLE UnofficialEvents ADD COLUMN IF NOT EXISTS ReviewedBy UUID REFERENCES Users(ID) ON DELETE SET NULL;
ALTER TABLE UnofficialEvents ADD COLUMN IF NOT EXISTS ReviewedAt Timestamp;
-- The existing events were never reviewed: they start Pending, except the ones already withdrawn
UPDATE UnofficialEvents SET ReviewStatus = 'Withdrawn' WHERE State = 'Withdrawn' AND ReviewStatus <> 'Withdrawn';
CREATE INDEX IF NOT EXISTS unofficialevents_reviewstatus_idx ON UnofficialEvents (ReviewStatus, DateCreated);
-- NotificacióEsdeveniment.tipus Administració (DP-057): moderation notices to the creator of an event. It is not in the
-- notification settings, so it cannot be turned off. NotificationRepository expects NumNotificationTypes types.
INSERT INTO NotificationTypes (Name) VALUES ('Administracio') ON CONFLICT (Name) DO NOTHING;
