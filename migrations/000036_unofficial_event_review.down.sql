DELETE FROM Notifications WHERE Type = (SELECT ID FROM NotificationTypes WHERE Name = 'Administracio');
DELETE FROM AllowedNotifications WHERE NotificationType = (SELECT ID FROM NotificationTypes WHERE Name = 'Administracio');
DELETE FROM NotificationTypes WHERE Name = 'Administracio';
DROP INDEX IF EXISTS unofficialevents_reviewstatus_idx;
ALTER TABLE UnofficialEvents DROP COLUMN IF EXISTS ReviewedAt;
ALTER TABLE UnofficialEvents DROP COLUMN IF EXISTS ReviewedBy;
ALTER TABLE UnofficialEvents DROP COLUMN IF EXISTS ReviewStatus;
