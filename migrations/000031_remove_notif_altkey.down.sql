alter table notifications drop constraint if exists alt_key;
alter table notifications add constraint alt_key unique(userid, notificationdate);