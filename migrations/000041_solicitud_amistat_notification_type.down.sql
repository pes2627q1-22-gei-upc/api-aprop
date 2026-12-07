DELETE FROM Notifications WHERE Type = (SELECT ID FROM NotificationTypes WHERE Name = 'SolicitudAmistat');
DELETE FROM NotificationTypes WHERE Name = 'SolicitudAmistat';
