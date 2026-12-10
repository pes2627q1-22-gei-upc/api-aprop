DELETE FROM AllowedNotifications
WHERE NotificationType = (SELECT ID FROM NotificationTypes WHERE Name = 'Valoracio');
