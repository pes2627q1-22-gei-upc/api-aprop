-- name: CreateSignUp :execrows
-- Inserts a sign up row if the (UserID, Event) pair does not already exist.
INSERT INTO SignUp (UserID, Event)
SELECT sqlc.arg(user_id)::uuid, sqlc.arg(event_id)::integer
WHERE NOT EXISTS (
    SELECT 1 FROM SignUp
    WHERE UserID = sqlc.arg(user_id)::uuid AND Event = sqlc.arg(event_id)::integer
);

-- name: DeleteSignUp :execrows
-- Deletes the user's sign up for the event.
DELETE FROM SignUp
WHERE UserID = sqlc.arg(user_id)::uuid AND Event = sqlc.arg(event_id)::integer;

-- name: CountEventSignUps :one
SELECT COUNT(DISTINCT UserID)::bigint
FROM SignUp
WHERE Event = sqlc.arg(event_id)::integer;

-- name: IsUserSignedUp :one
SELECT EXISTS (
    SELECT 1 FROM SignUp
    WHERE UserID = sqlc.arg(user_id)::uuid AND Event = sqlc.arg(event_id)::integer
)::boolean;

-- name: ListUserSignedUpEvents :many
-- Events the user is signed up to that overlap the optional [from_date, to_date] range.
-- EXISTS returns each event once even if SignUp contains duplicated rows.
SELECT e.id, e.title, e.subtitle, e.description, e.schedule, e.tickets, e.url, e.ticketsurl,
e.free, e.permanent, e.modality, e.relatedurls, e.urlnames, e.images, e.videos, e.email, e.phone,
e.activityurl, e.startdate, e.enddate, e.place, e.latitude, e.longitude, e.postalcode, e.municipality,
e.region, e.address, oe.code, ue.creator, ue.state, ue.datecreated, e.rating,
cu.name AS creator_name, cu.username AS creator_username, cu.rating AS creator_reliability, c.name as category
FROM Events e join eventcategories ec on e.id=ec.event left join categories c on c.id=ec.category
left join officialevents oe on e.id=oe.id left join unofficialevents ue on e.id=ue.id
left join users cu on cu.id = ue.creator
WHERE EXISTS (
    SELECT 1 FROM SignUp s
    WHERE s.Event = e.id AND s.UserID = sqlc.arg(user_id)::uuid
)
AND (sqlc.narg(from_date)::timestamptz IS NULL OR e.EndDate >= sqlc.narg(from_date))
AND (sqlc.narg(to_date)::timestamptz IS NULL OR e.StartDate < (sqlc.narg(to_date)::timestamptz + INTERVAL '1 day'))
ORDER BY e.StartDate ASC, e.id ASC;

-- name: ListUserAttendedEvents :many
-- Events the user is signed up to that overlap the optional [from_date, to_date] range.
-- EXISTS returns each event once even if SignUp contains duplicated rows.
SELECT e.id, e.title, e.subtitle, e.description, e.schedule, e.tickets, e.url, e.ticketsurl,
e.free, e.permanent, e.modality, e.relatedurls, e.urlnames, e.images, e.videos, e.email, e.phone,
e.activityurl, e.startdate, e.enddate, e.place, e.latitude, e.longitude, e.postalcode, e.municipality,
e.region, e.address, oe.code, ue.creator, ue.state, ue.datecreated, e.rating,
cu.name AS creator_name, cu.username AS creator_username, cu.rating AS creator_reliability, c.name as category
FROM Events e join eventcategories ec on e.id=ec.event left join categories c on ec.category=c.id
left join officialevents oe on e.id=oe.id left join unofficialevents ue on e.id=ue.id
left join users cu on cu.id = ue.creator
WHERE EXISTS (
    SELECT 1 FROM SignUp s
    WHERE s.Event = e.id AND s.UserID = sqlc.arg(user_id)::uuid AND s.attendance=true
)
AND (sqlc.narg(from_date)::timestamptz IS NULL OR COALESCE(e.EndDate, CASE WHEN e.Permanent THEN 'infinity'::timestamptz ELSE e.StartDate END) >= sqlc.narg(from_date))
AND (sqlc.narg(to_date)::timestamptz IS NULL OR (e.StartDate IS NULL AND e.Permanent) OR e.StartDate < (sqlc.narg(to_date)::timestamptz + INTERVAL '1 day'))
ORDER BY e.StartDate ASC NULLS LAST, e.id ASC;

-- name: SetSignUpAttendance :execrows
-- Sets the attendance (NULL = unknown) of the user's sign up for the event.
UPDATE SignUp
SET Attendance = sqlc.narg(attendance)::boolean
WHERE UserID = sqlc.arg(user_id)::uuid AND Event = sqlc.arg(event_id)::integer;

-- name: GetAttendance :one
SELECT attendance from signup where userid = $1 and event = $2;

-- name: ListPendingGoogleExport :many
-- Agenda events with at least one sign-up row not yet exported to Google Calendar.
-- EXISTS returns each event once even if SignUp contains duplicated rows.
SELECT
    e.id, e.title, e.subtitle, e.description, e.schedule, e.url, e.tickets, e.ticketsurl,
    e.free, e.permanent, e.modality, e.images, e.videos, e.email, e.place, e.latitude,
    e.longitude, e.postalcode, e.municipality, e.region, e.address, e.phone, e.activityurl,
    e.startdate, e.enddate, e.relatedurls, e.urlnames
FROM Events e
WHERE EXISTS (
    SELECT 1 FROM SignUp s
    WHERE s.Event = e.id
      AND s.UserID = sqlc.arg(user_id)::uuid
      AND s.ExportedGoogle = false
)
ORDER BY e.StartDate ASC NULLS LAST, e.id ASC;

-- name: CountExportedGoogleEvents :one
-- Distinct agenda events whose every sign-up row is already exported.
SELECT COUNT(*)::bigint FROM (
    SELECT s.Event
    FROM SignUp s
    WHERE s.UserID = sqlc.arg(user_id)::uuid
    GROUP BY s.Event
    HAVING bool_and(s.ExportedGoogle)
) exported;

-- name: MarkSignUpExportedGoogle :execrows
-- Marks every sign-up row of the user for the event as exported (exportadaGoogle).
UPDATE SignUp
SET ExportedGoogle = true
WHERE UserID = sqlc.arg(user_id)::uuid
  AND Event = sqlc.arg(event_id)::integer
  AND ExportedGoogle = false;
