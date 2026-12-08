-- Notification type for incoming friend requests (Taiga #353).
-- Inserted here because NotificationRepository rebuilds the types when their
-- count does not match NumNotificationTypes, which fails once notifications reference them.
INSERT INTO NotificationTypes (Name) VALUES ('SolicitudAmistat') ON CONFLICT (Name) DO NOTHING;
DELETE FROM AllowedNotifications WHERE NotificationType = (SELECT ID FROM NotificationTypes WHERE Name = 'SolicitudAmistat');
