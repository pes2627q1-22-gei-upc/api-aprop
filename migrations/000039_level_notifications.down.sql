delete from notifications where type=(select id from notificationtypes where name='Nivell');
delete from allowednotifications where notificationtype=(select id from notificationtypes where name='Nivell');
delete from notificationtypes where name='Nivell';