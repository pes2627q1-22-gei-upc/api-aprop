-- Enable rating reminder notifications ('Valoracio') for all existing accounts (Taiga #354).
INSERT INTO NotificationTypes (Name)
VALUES ('Valoracio')
ON CONFLICT (Name) DO NOTHING;

INSERT INTO AllowedNotifications (Settings, NotificationType)
SELECT s.ID, nt.ID
FROM Settings s
JOIN NotificationTypes nt ON nt.Name = 'Valoracio'
ON CONFLICT (Settings, NotificationType) DO NOTHING;
