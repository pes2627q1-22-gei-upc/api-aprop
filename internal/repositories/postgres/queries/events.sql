-- name: CreateEvent :one
INSERT INTO events (
    title, subtitle, description, schedule, url, tickets, ticketsurl, free, permanent, modality,
    relatedurls, urlnames, images, videos, email, place, latitude, longitude, postalcode, municipality,
    region, address, phone, activityurl, startdate, enddate
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
    $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $26
)
RETURNING *;

-- name: UpdateEvent :one
UPDATE events SET
    title = $2, subtitle = $3, description = $4, schedule = $5, url = $6, tickets = $7,
    ticketsurl = $8, free = $9, permanent = $10, modality = $11, relatedurls = $12, urlnames = $13,
    images = $14, videos = $15, email = $16, place = $17, latitude = $18, longitude = $19, postalcode = $20,
    municipality = $21, region = $22, address = $23, phone = $24, activityurl = $25, startdate = $26, enddate = $27
WHERE id = $1
RETURNING *;

-- name: EventExists :one
SELECT EXISTS (SELECT 1 FROM events WHERE id = $1);

-- name: GetEvent :many
SELECT e.id, e.title, e.subtitle, e.description, e.schedule, e.tickets, e.url, e.ticketsurl,
e.free, e.permanent, e.modality, e.relatedurls, e.urlnames, e.images, e.videos, e.email, e.phone,
e.activityurl, e.startdate, e.enddate, e.place, e.latitude, e.longitude, e.postalcode, e.municipality,
e.region, e.address, oe.code, ue.creator, ue.state, ue.datecreated, e.rating,
cu.name AS creator_name, cu.username AS creator_username, cu.rating AS creator_reliability, c.name as category FROM events e left join officialevents oe on e.id=oe.id left join unofficialevents ue on e.id=ue.id
left join users cu on cu.id = ue.creator
left join eventcategories ec on e.id = ec.event left join categories c on ec.category = c.id
WHERE e.id = $1;

-- name: ListEvents :many
WITH filtered AS (
    SELECT e.id, e.enddate,
    ROW_NUMBER() OVER (
        PARTITION BY oe.code, CASE WHEN oe.code IS NOT NULL AND oe.code > 0 THEN 0 ELSE e.id END
        ORDER BY e.enddate ASC NULLS LAST, e.id ASC
    ) AS rn
    FROM events e left join officialevents oe on e.id=oe.id left join unofficialevents ue on e.id=ue.id
    WHERE (ue.id is null or ue.state = 'Active'::unofficialeventstate)
    and (@category::int = 0 or exists (select 1 from eventcategories ec where ec.event=e.id and ec.category = @category::int))   -- category filter
    and (@region::text = '' or e.region = @region::text)    -- region filter
    and (@startbefore::timestamptz is null or (e.startdate is null and e.permanent) or e.startdate <= @startbefore::timestamptz)   -- start-before filter
    and (@startafter::timestamptz is null or (e.startdate is null and e.permanent) or e.startdate >= @startafter::timestamptz)   -- start-after filter
    and (@endbefore::timestamptz is null or e.enddate <= @endbefore::timestamptz)   -- end-before filter
    and ((@endafter::timestamptz is null and (e.enddate is null or e.enddate > now())) or e.enddate >= @endafter::timestamptz)   -- end-after filter
    and (sqlc.narg('permanent')::boolean is null or e.permanent = sqlc.narg('permanent')::boolean)  -- permanent filter
    and (sqlc.narg('free')::boolean is null or e.free = sqlc.narg('free')::boolean) -- free filter
    and (sqlc.narg('official')::boolean is null or sqlc.narg('official')::boolean = true and oe.id is not null or sqlc.narg('official')::boolean = false and oe.id is null)   -- official filter
    and (sqlc.narg('modality')::modalitytype is null or e.modality = sqlc.narg('modality')::modalitytype)
),
paged AS (
    SELECT id, enddate
    FROM filtered
    WHERE rn = 1
    ORDER BY enddate ASC NULLS LAST, id ASC
    LIMIT $1 OFFSET $2
)
SELECT e.id, e.title, e.subtitle, e.description, e.schedule, e.tickets, e.url, e.ticketsurl,
e.free, e.permanent, e.modality, e.relatedurls, e.urlnames, e.images, e.videos, e.email, e.phone,
e.activityurl, e.startdate, e.enddate, e.place, e.latitude, e.longitude, e.postalcode, e.municipality,
e.region, e.address, oe.code, ue.creator, ue.state, ue.datecreated, e.rating,
cu.name AS creator_name, cu.username AS creator_username, cu.rating AS creator_reliability, c.name as category
FROM paged p
JOIN events e ON e.id = p.id
LEFT JOIN officialevents oe ON e.id = oe.id
LEFT JOIN unofficialevents ue ON e.id = ue.id
LEFT JOIN users cu ON cu.id = ue.creator
LEFT JOIN eventcategories ec ON e.id = ec.event
LEFT JOIN categories c ON ec.category = c.id
ORDER BY p.enddate ASC NULLS LAST, p.id ASC;

-- name: GetPopularEvents :many
WITH popular_base AS (
    SELECT e.id, e.enddate, oe.code, COUNT(DISTINCT s.userid)::bigint AS num_signups
    FROM events e
    LEFT JOIN officialevents oe ON e.id = oe.id
    LEFT JOIN unofficialevents ue ON e.id = ue.id
    LEFT JOIN signup s ON s.event = e.id
    WHERE (ue.id IS NULL OR ue.state = 'Active'::unofficialeventstate)
      AND (e.enddate IS NULL OR e.enddate > now())
      AND (
          cardinality(sqlc.arg(exclude_ids)::int[]) = 0
          OR (
              NOT (e.id = ANY(sqlc.arg(exclude_ids)::int[]))
              AND (
                  oe.code IS NULL OR oe.code <= 0
                  OR NOT EXISTS (
                      SELECT 1 FROM officialevents oe_ex
                      WHERE oe_ex.code = oe.code AND oe_ex.id = ANY(sqlc.arg(exclude_ids)::int[])
                  )
              )
          )
      )
    GROUP BY e.id, e.enddate, oe.code
),
deduped AS (
    SELECT id, enddate, num_signups,
    ROW_NUMBER() OVER (
        PARTITION BY code, CASE WHEN code IS NOT NULL AND code > 0 THEN 0 ELSE id END
        ORDER BY num_signups DESC, enddate ASC NULLS LAST, id ASC
    ) AS rn
    FROM popular_base
),
paged AS (
    SELECT id, enddate, num_signups
    FROM deduped
    WHERE rn = 1
    ORDER BY num_signups DESC, enddate ASC NULLS LAST, id ASC
    LIMIT $1 OFFSET $2
)
SELECT e.id, e.title, e.subtitle, e.description, e.schedule, e.tickets, e.url, e.ticketsurl,
e.free, e.permanent, e.modality, e.relatedurls, e.urlnames, e.images, e.videos, e.email, e.phone,
e.activityurl, e.startdate, e.enddate, e.place, e.latitude, e.longitude, e.postalcode, e.municipality,
e.region, e.address, oe.code, ue.creator, ue.state, ue.datecreated, e.rating,
cu.name AS creator_name, cu.username AS creator_username, cu.rating AS creator_reliability, p.num_signups, c.name as category
FROM paged p
JOIN events e ON e.id = p.id
LEFT JOIN officialevents oe ON e.id = oe.id
LEFT JOIN unofficialevents ue ON e.id = ue.id
LEFT JOIN users cu ON cu.id = ue.creator
LEFT JOIN eventcategories ec ON e.id = ec.event
LEFT JOIN categories c ON ec.category = c.id
ORDER BY p.num_signups DESC, p.enddate ASC NULLS LAST, p.id ASC;

-- name: CreateOfficialEvent :one
INSERT INTO OfficialEvents(id, code) VALUES ($1, $2) RETURNING ID;

-- name: FindOfficialEventByCodeAndLocation :one
SELECT e.id
FROM events e
JOIN officialevents oe ON oe.id = e.id
WHERE oe.code = sqlc.arg(code)::bigint
  AND COALESCE(e.place, '') = COALESCE(sqlc.narg(place)::text, '')
  AND COALESCE(e.municipality, '') = COALESCE(sqlc.narg(municipality)::text, '')
ORDER BY e.id ASC
LIMIT 1;

-- name: EqualEventExists :one
SELECT id FROM events WHERE title IS NOT DISTINCT FROM $1 
and subtitle IS NOT DISTINCT FROM $2
and description IS NOT DISTINCT FROM $3
and schedule IS NOT DISTINCT FROM $4
and url IS NOT DISTINCT FROM $5
and tickets IS NOT DISTINCT FROM $6
and ticketsurl IS NOT DISTINCT FROM $7
and free IS NOT DISTINCT FROM $8
and permanent IS NOT DISTINCT FROM $9
and modality IS NOT DISTINCT FROM $10
and relatedurls IS NOT DISTINCT FROM $11
and urlnames IS NOT DISTINCT FROM $12
and images IS NOT DISTINCT FROM $13
and videos IS NOT DISTINCT FROM $14
and email IS NOT DISTINCT FROM $15
and place IS NOT DISTINCT FROM $16
and latitude IS NOT DISTINCT FROM $17
and longitude IS NOT DISTINCT FROM $18
and postalcode IS NOT DISTINCT FROM $19
and municipality IS NOT DISTINCT FROM $20
and region IS NOT DISTINCT FROM $21
and address IS NOT DISTINCT FROM $22
and phone IS NOT DISTINCT FROM $23
and activityurl IS NOT DISTINCT FROM $24
and startdate IS NOT DISTINCT FROM $25
and enddate IS NOT DISTINCT FROM $26 LIMIT 1;

-- name: RemoveExistingEventCategories :exec
DELETE FROM eventcategories WHERE event = $1;

-- name: CategoryExists :one
SELECT EXISTS (SELECT 1 FROM categories WHERE name=$1);

-- name: GetCategoryID :one
SELECT id FROM categories WHERE name=$1;

-- name: NewCategory :one
INSERT INTO categories(name) VALUES ($1) RETURNING id;

-- name: AddEventCategory :exec
INSERT INTO eventcategories(event, category) VALUES ($1, $2);

-- name: GetCategories :many
SELECT * from categories;

-- name: GetCategory :one
SELECT * from categories where id = $1;


-- name: CreateUnofficialEvent :one
INSERT INTO UnofficialEvents (id, creator, datecreated)
VALUES ($1, $2, $3)
RETURNING id;

-- name: UpdateEventImage :exec
UPDATE events SET images = $2 WHERE id = $1;

-- Deleting an event: the tables that reference events have no ON DELETE CASCADE,
-- so the dependent rows are deleted first (in one transaction, see EventRepository.Delete).

-- name: DeleteEventSignUps :exec
DELETE FROM signup WHERE event = $1;

-- name: DeleteEventRatings :exec
DELETE FROM eventratings WHERE event = $1;

-- name: DeleteEventUserRatings :exec
DELETE FROM userratings WHERE event = $1;

-- name: DeleteEventMessages :exec
DELETE FROM EventMessages WHERE Event = $1;

-- name: DeleteEventNotifications :exec
DELETE FROM notifications WHERE event = @event::int;

-- name: DeleteEventPreferenceTestChoices :exec
DELETE FROM preferencetestchoices WHERE event = $1;

-- name: DeleteEventChatbotRecommendations :exec
DELETE FROM chatbotrecommendations WHERE event = $1;

-- name: DeleteUnofficialEvent :exec
DELETE FROM unofficialevents WHERE id = $1;

-- name: DeleteEvent :execrows
DELETE FROM events WHERE id = $1;

-- name: CancelUnofficialEvent :execrows
-- Marks the unofficial event as Cancelled; no rows if it does not exist or is no longer Active.
UPDATE UnofficialEvents SET State = 'Cancelled' WHERE ID = $1 AND State = 'Active';

-- name: GetUnofficialEventState :one
-- State of an unofficial event; no rows if the event is official or does not exist.
SELECT State::text AS state FROM UnofficialEvents WHERE ID = $1;

-- name: GetEventRatings :many
SELECT Rating, RatingDate from EventRatings where event=$1;

-- name: UpsertAstronomicalEvent :one
WITH existing AS MATERIALIZED (
    SELECT ae.eventid
    FROM astronomicalevents ae
    WHERE ae.astronomicalid = sqlc.arg(astronomical_id)
),

updated_event AS (
    UPDATE events
    SET
        title = sqlc.arg(title),
        description = sqlc.arg(description),
        startdate = sqlc.arg(start_date),
        enddate = sqlc.arg(end_date),
        schedule = sqlc.arg(schedule),
        place = sqlc.arg(place),
        latitude = sqlc.arg(latitude),
        longitude = sqlc.arg(longitude)
    WHERE id = (SELECT eventid FROM existing)
    RETURNING id
),

new_event AS (
    INSERT INTO events (
        title, description, startdate, enddate,
        schedule, place, latitude, longitude
    )
    SELECT
        sqlc.arg(title),
        sqlc.arg(description),
        sqlc.arg(start_date),
        sqlc.arg(end_date),
        sqlc.arg(schedule),
        sqlc.arg(place),
        sqlc.arg(latitude),
        sqlc.arg(longitude)
    WHERE NOT EXISTS (SELECT 1 FROM existing)
    RETURNING id
),

new_astronomical_event AS (
    INSERT INTO astronomicalevents (astronomicalid, eventid)
    SELECT sqlc.arg(astronomical_id), id
    FROM new_event
),

new_official_event AS (
    INSERT INTO officialevents (id)
    SELECT id FROM new_event
)

SELECT COALESCE(
    (SELECT id FROM new_event), (SELECT id FROM updated_event),
    0
);
