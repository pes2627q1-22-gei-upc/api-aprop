-- name: GetNotification :one
SELECT
    n.notificationdate,
    n.requestdate,
    n.event,
    n.type,
    n.id,
    n.read,
    n.userid,
    n.friend,
    n.text,
    n.pushedat,
    COALESCE(nt.name, '')::varchar AS type_name,
    COALESCE(fu.username, '')::varchar AS friend_username,
    COALESCE(fu.name, '')::varchar AS friend_name,
    COALESCE(e.title, '')::varchar AS event_title,
    COALESCE(e.schedule, '')::varchar AS event_schedule
FROM notifications n
LEFT JOIN notificationtypes nt ON nt.id = n.type
LEFT JOIN users fu ON fu.id = n.friend
LEFT JOIN events e ON e.id = n.event
WHERE n.id = $1;

-- name: GetUserNotifications :many
SELECT
    n.notificationdate,
    n.requestdate,
    n.event,
    n.type,
    n.id,
    n.read,
    n.userid,
    n.friend,
    n.text,
    n.pushedat,
    COALESCE(nt.name, '')::varchar AS type_name,
    COALESCE(fu.username, '')::varchar AS friend_username,
    COALESCE(fu.name, '')::varchar AS friend_name,
    COALESCE(e.title, '')::varchar AS event_title,
    COALESCE(e.schedule, '')::varchar AS event_schedule
FROM notifications n
LEFT JOIN notificationtypes nt ON nt.id = n.type
LEFT JOIN users fu ON fu.id = n.friend
LEFT JOIN events e ON e.id = n.event
WHERE n.userid = $1
  AND (sqlc.arg(filtertype)::integer = 0 OR n.type = sqlc.arg(filtertype)::integer)
ORDER BY n.notificationdate DESC;

-- name: CreateNotification :one
INSERT INTO notifications (userid, notificationdate, friend, requestdate, event, type, text) VALUES ($1, now(), $2, $3, $4, $5, $6) RETURNING id;

-- name: ReadNotification :exec
UPDATE notifications SET read = true where id = $1;

-- name: ReadUserNotifications :exec
UPDATE notifications SET read = true where userid = $1;

-- name: GetNotificationTypes :many
SELECT * FROM notificationtypes;

-- name: GetNotificationTypeByName :one
SELECT id FROM notificationtypes where name = $1;

-- name: RemoveNotificationTypes :exec
DELETE FROM notificationtypes where name!='Social' and name!='Recomanacio' and name!='Recordatori' and name!='Cancelacio' and name!='Valoracio' and name!='Nivell' and name!='Administracio' and name!='SolicitudAmistat';

-- name: RestoreNotificationTypes :exec
INSERT INTO notificationtypes (name) values
    ('Social'),
    ('Recomanacio'),
    ('Recordatori'),
    ('Valoracio'),
    ('Cancelacio'),
    ('Nivell'),
    ('Administracio'),
    ('SolicitudAmistat') on conflict do nothing;

-- name: CreateReminders :many
WITH nottype AS (SELECT id from notificationtypes where name='Recordatori')
INSERT INTO notifications (userid, notificationdate, type, event, text)
SELECT su.userid, now(), nt.id, e.id, CONCAT(e.title, ' comença aviat. No hi faltis!')
from signup su join events e on e.id=su.event join users u on u.id=su.userid join settings st on st.id=u.settings cross join nottype nt
left join notifications n on (n.event=e.id and n.userid=su.userid and n.type=nt.id)
where n.id is null and exists(select * from allowednotifications where settings=st.id and notificationtype=nt.id)
and e.startdate IS NOT NULL and e.startdate - now() > '0 seconds'::interval and e.startdate - now() < st.notificationbefore
returning id;

-- name: CreateRatingReminders :many
WITH nottype AS (SELECT id from notificationtypes where name='Valoracio')
INSERT INTO notifications (userid, notificationdate, type, event, text)
SELECT su.userid, now(), nt.id, e.id, CONCAT('No t''oblidis de valorar l''esdeveniment ', e.title, '!')
from signup su join events e on e.id=su.event join users u on u.id=su.userid join settings st on st.id=u.settings cross join nottype nt
left join notifications n on (n.event=e.id and n.userid=su.userid and n.type=nt.id)
where n.id is null and exists(select * from allowednotifications where settings=st.id and notificationtype=nt.id)
and su.attendance and ((not exists(select * from eventratings er where er.event=e.id and er.userid=su.userid))
or (exists(select * from unofficialevents ue where ue.id=e.id) and not exists(select * from unofficialevents ue join userratings ur on ue.id=ur.event where ue.id=e.id and ur.rater=su.userid))) returning id;

-- name: CreateRecommendationNotifications :many
WITH nottype AS (SELECT id from notificationtypes where name='Recomanacio'),
candidates AS (
    SELECT u.id AS userid, nt.id AS notiftype, e.id AS eventid, e.title AS eventtitle, PRODUCT(up.weight) + 0.5 * COALESCE(SUM(cs.category_signs) / NULLIF(ts.total_signs, 0), 0) as score
    FROM nottype nt cross join users u join settings st on u.settings=st.id join allowednotifications an on an.settings=st.id and an.notificationtype=nt.id -- Only users with recommendations allowed
    join events e on e.permanent or (e.enddate > now() and ((e.startdate > now() and e.startdate - st.notificationbefore < now()) or e.enddate - st.notificationbefore < now()))    -- Only active events, either permanent or ending/starting soon
    join eventcategories ec on ec.event=e.id join userpreferences up on up.userid=u.id and up.category=ec.category -- Get categories and weights
    cross join lateral (select count(*) as total_signs from signup su where su.userid=u.id) ts   -- Get total signups
    cross join lateral (select count(*) as category_signs from signup su join eventcategories sec on su.event=sec.event where su.userid=u.id and sec.category=ec.category) cs   -- Get signups for that category
    left join unofficialevents ue on ue.id=e.id
    WHERE (ue.id is null OR ue.State='Active')  -- Exclude cancelled/withdrawn events
    AND not exists(select * from notifications n where n.userid=u.id and n.event=e.id and n.type=nt.id)   -- Only users who have not been notified
    AND not exists(select * from signup su where su.userid=u.id and su.event=e.id) -- Only events the user is not signed up to
    GROUP BY u.id, e.id, nt.id, ts.total_signs
    HAVING PRODUCT(up.weight) + 0.5 * COALESCE(SUM(cs.category_signs) / NULLIF(ts.total_signs, 0), 0) > (sqlc.arg(thresh)::real * (select AVG(up2.weight) from userpreferences up2 where up2.userid=u.id))    -- Filter only the events with high weight. Values both interest test and signups
),
partitions AS (
    SELECT *, ROW_NUMBER() OVER (
        PARTITION BY userid
        ORDER BY score DESC
    ) as rownum from candidates
)
INSERT INTO notifications (userid, notificationdate, type, event, text)
SELECT userid, now(), notiftype, eventid, CONCAT(eventtitle, ' et pot interessar, fes-li una ullada!')
FROM partitions
WHERE rownum<=5
RETURNING id;

-- name: CreateFriendSignupNotifications :many
WITH nottype AS (SELECT id from notificationtypes where name='Social')
INSERT INTO notifications (userid, notificationdate, type, event, friend, text)
SELECT f.user2, now(), nt.id, @event::integer, @userid::uuid,
CONCAT((select username from users where id = @userid::uuid), ' s''ha ', @signuptext::varchar, ' ', (select title from events where id = @event::integer))
FROM friendships f join users u on f.user1=u.id join settings s on u.settings=s.id join users u2 on f.user2=u2.id join settings s2 on s2.id=u2.settings cross join nottype nt
WHERE exists(select * from allowednotifications where settings=s2.id and notificationtype=nt.id)
and f.user1 = @userid::uuid and s.showplans
RETURNING id;

-- name: CreateCancellationNotifications :execrows
-- Notifies once every user signed up to the cancelled event, except its creator (NotificacióEsdeveniment Cancel·lació).
WITH nottype as (SELECT id FROM notificationtypes WHERE name = 'Cancelacio')
INSERT INTO notifications (userid, notificationdate, type, event, text)
SELECT su.userid, now(), nt.id, e.id, CONCAT(e.title, ' s''ha cancel·lat.')
FROM (SELECT DISTINCT userid FROM signup WHERE event = sqlc.arg(event_id)::integer) su
JOIN events e ON e.id = sqlc.arg(event_id)::integer
JOIN unofficialevents ue ON ue.id = e.id
JOIN users u on su.userid = u.id
JOIN settings s on s.id = u.settings
CROSS JOIN nottype nt
WHERE su.userid <> ue.creator and exists(select * from allowednotifications where settings=s.id and notificationtype=nt.id);
