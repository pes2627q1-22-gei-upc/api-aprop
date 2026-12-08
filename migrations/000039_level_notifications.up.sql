insert into notificationtypes (name) values ('Nivell') on conflict do nothing;
with nottype as (select id from notificationtypes where name='Nivell')
insert into allowednotifications select s.id, nt.id from settings s cross join nottype nt on conflict do nothing;