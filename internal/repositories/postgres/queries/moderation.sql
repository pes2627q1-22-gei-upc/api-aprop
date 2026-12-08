-- Moderation of the unofficial events from the admin webapp (US #335, #43).

-- name: ListUnofficialEventsForReview :many
-- Unofficial events with their creator, number of pending reports and automatic alerts. Filters are optional:
-- review_status, a pattern (already escaped for LIKE) on the title or the creator username or email, one event (id),
-- only_flagged (text or image alert, highest risk first), image_scanned and creator. The Pending backlog goes oldest first; the
-- other lists, newest first.
SELECT e.ID, e.Title, COALESCE(e.Description, '')::text AS description, COALESCE(e.Images, '')::text AS images,
       COALESCE(e.Place, '')::text AS place, COALESCE(e.Municipality, '')::text AS municipality,
       COALESCE(e.Address, '')::text AS address, e.StartDate, e.EndDate,
       ue.DateCreated, ue.State::text AS state, ue.ReviewStatus, ue.ReviewedAt,
       ue.ReviewedBy, rv.Username AS reviewer_username, rv.Name AS reviewer_name, rv.ProfilePicture AS reviewer_picture,
       ue.Creator, c.Username AS creator_username, c.Name AS creator_name, c.ProfilePicture AS creator_picture,
       c.Email AS creator_email, cs.Name AS creator_account_state,
       (SELECT COUNT(*) FROM Reports r WHERE r.ReportedEvent = ue.ID AND r.State = 'Pending')::integer AS pending_reports,
       ue.TextWarning, ue.TextWarningReason, ue.TextRiskScore, ue.TextCheckedAt,
       ue.ImageScanned, ue.ImageWarning, ue.ImageWarningLabel, ue.ImageRiskScore, ue.ImageScannedAt,
       ue.WithdrawnByDeactivation
FROM UnofficialEvents ue
JOIN Events e ON e.ID = ue.ID
JOIN Users c ON c.ID = ue.Creator
JOIN AccountStates cs ON cs.ID = c.AccountState
LEFT JOIN Users rv ON rv.ID = ue.ReviewedBy
WHERE (sqlc.narg(id)::integer IS NULL OR ue.ID = sqlc.narg(id)::integer)
  AND (sqlc.narg(review_status)::varchar IS NULL OR ue.ReviewStatus = sqlc.narg(review_status)::varchar)
  AND (sqlc.narg(pattern)::varchar IS NULL
       OR e.Title ILIKE '%' || sqlc.narg(pattern)::varchar || '%' ESCAPE '\'
       OR c.Username ILIKE '%' || sqlc.narg(pattern)::varchar || '%' ESCAPE '\'
       OR c.Email ILIKE '%' || sqlc.narg(pattern)::varchar || '%' ESCAPE '\')
  AND (NOT sqlc.arg(only_flagged)::boolean OR ue.TextWarning OR ue.ImageWarning)
  AND (sqlc.narg(image_scanned)::boolean IS NULL OR ue.ImageScanned = sqlc.narg(image_scanned)::boolean)
  AND (sqlc.narg(creator)::uuid IS NULL OR ue.Creator = sqlc.narg(creator)::uuid)
ORDER BY CASE WHEN sqlc.arg(only_flagged)::boolean
              THEN GREATEST(COALESCE(ue.TextRiskScore, 0), COALESCE(ue.ImageRiskScore, 0)) END DESC,
         CASE WHEN ue.ReviewStatus = 'Pending' THEN ue.DateCreated END ASC,
         ue.DateCreated DESC, ue.ID DESC
LIMIT sqlc.arg(page_size)::int OFFSET sqlc.arg(page_offset)::int;

-- name: CountUnofficialEventsForReview :one
-- Number of events that ListUnofficialEventsForReview finds with the same filters, without pagination.
SELECT COUNT(*)
FROM UnofficialEvents ue
JOIN Events e ON e.ID = ue.ID
JOIN Users c ON c.ID = ue.Creator
WHERE (sqlc.narg(review_status)::varchar IS NULL OR ue.ReviewStatus = sqlc.narg(review_status)::varchar)
  AND (sqlc.narg(pattern)::varchar IS NULL
       OR e.Title ILIKE '%' || sqlc.narg(pattern)::varchar || '%' ESCAPE '\'
       OR c.Username ILIKE '%' || sqlc.narg(pattern)::varchar || '%' ESCAPE '\'
       OR c.Email ILIKE '%' || sqlc.narg(pattern)::varchar || '%' ESCAPE '\')
  AND (NOT sqlc.arg(only_flagged)::boolean OR ue.TextWarning OR ue.ImageWarning)
  AND (sqlc.narg(image_scanned)::boolean IS NULL OR ue.ImageScanned = sqlc.narg(image_scanned)::boolean)
  AND (sqlc.narg(creator)::uuid IS NULL OR ue.Creator = sqlc.narg(creator)::uuid);

-- name: CountPendingReviews :one
-- Size of the backlog: unofficial events not reviewed yet.
SELECT COUNT(*) FROM UnofficialEvents WHERE ReviewStatus = 'Pending';

-- name: LockUnofficialEventForReview :one
-- Creator, state and review status of an unofficial event, locked until the end of the transaction.
SELECT Creator, State::text AS state, ReviewStatus
FROM UnofficialEvents
WHERE ID = sqlc.arg(id)::integer
FOR UPDATE;

-- name: ApproveUnofficialEvent :exec
UPDATE UnofficialEvents
SET ReviewStatus = 'Approved', ReviewedBy = sqlc.arg(admin)::uuid, ReviewedAt = now()
WHERE ID = sqlc.arg(id)::integer;

-- name: WithdrawUnofficialEvent :exec
-- Retirat (R7): the event leaves the lists of the app and the backlog.
UPDATE UnofficialEvents
SET State = 'Withdrawn', ReviewStatus = 'Withdrawn', ReviewedBy = sqlc.arg(admin)::uuid, ReviewedAt = now()
WHERE ID = sqlc.arg(id)::integer;

-- name: CreateExOfficioEventReport :one
-- DenúnciaEsdeveniment created already Accepted when a moderator withdraws an event without a previous report (R7, R15).
INSERT INTO Reports (Type, Reporter, ReportedEvent, Reason, State, ResolvedBy, DateResolved, Resolution, ExOfficio)
VALUES ('Event', sqlc.arg(admin)::uuid, sqlc.arg(event_id)::integer, sqlc.arg(reason)::varchar, 'Accepted',
        sqlc.arg(admin)::uuid, now(), sqlc.arg(resolution)::varchar, true)
RETURNING ID;

-- name: AcceptPendingEventReports :execrows
-- The pending reports about a withdrawn event are accepted by the same moderator (R15).
UPDATE Reports
SET State = 'Accepted', ResolvedBy = sqlc.arg(admin)::uuid, DateResolved = now(), Resolution = sqlc.arg(resolution)::varchar
WHERE Type = 'Event' AND ReportedEvent = sqlc.arg(event_id)::integer AND State = 'Pending';

-- name: CreateWithdrawalNotifications :execrows
-- Notifies once every user signed up to the withdrawn event, except its creator, like a cancellation.
WITH nottype AS (SELECT id FROM notificationtypes WHERE name = 'Cancelacio')
INSERT INTO notifications (userid, notificationdate, type, event, text)
SELECT su.userid, now(), nt.id, e.id, CONCAT(e.title, ' s''ha retirat.')
FROM (SELECT DISTINCT userid FROM signup WHERE event = sqlc.arg(event_id)::integer) su
JOIN events e ON e.id = sqlc.arg(event_id)::integer
JOIN unofficialevents ue ON ue.id = e.id
JOIN users u ON su.userid = u.id
JOIN settings s ON s.id = u.settings
CROSS JOIN nottype nt
WHERE su.userid <> ue.creator
  AND EXISTS (SELECT 1 FROM allowednotifications WHERE settings = s.id AND notificationtype = nt.id);

-- name: CreateWithdrawalCreatorNotification :exec
-- Tells the creator that a moderator withdrew the event and why. It is a moderation notice of type Administracio, which
-- is not in the notification settings: it is always sent.
INSERT INTO notifications (userid, notificationdate, type, event, text)
SELECT ue.creator, now(), nt.id, e.id,
       CONCAT('El teu esdeveniment ', e.title, ' s''ha retirat per moderació. Motiu: ', sqlc.arg(reason)::varchar)
FROM unofficialevents ue
JOIN events e ON e.id = ue.id
CROSS JOIN (SELECT id FROM notificationtypes WHERE name = 'Administracio') nt
WHERE ue.id = sqlc.arg(event_id)::integer;

-- name: ResetUnofficialEventReview :exec
-- An Approved event goes back to the backlog when its creator changes the title, the description or the image. A NULL
-- argument is not compared (e.g. only the image changes).
UPDATE UnofficialEvents ue
SET ReviewStatus = 'Pending', ReviewedBy = NULL, ReviewedAt = NULL
FROM Events e
WHERE ue.ID = e.ID AND ue.ID = sqlc.arg(id)::integer AND ue.ReviewStatus = 'Approved'
  AND ((sqlc.narg(title)::varchar IS NOT NULL AND e.Title IS DISTINCT FROM sqlc.narg(title)::varchar)
       OR (sqlc.arg(check_description)::boolean AND e.Description IS DISTINCT FROM sqlc.narg(description)::varchar)
       OR (sqlc.arg(check_images)::boolean AND e.Images IS DISTINCT FROM sqlc.narg(images)::varchar));

-- name: SetTextModeration :exec
-- Result of the automatic check of the title and the description (US #306).
UPDATE UnofficialEvents
SET TextWarning = sqlc.arg(warning)::boolean, TextWarningReason = sqlc.narg(reason)::varchar,
    TextRiskScore = sqlc.narg(score)::real, TextCheckedAt = now()
WHERE ID = sqlc.arg(id)::integer;

-- name: ListUncheckedTexts :many
-- Unofficial events whose text was never checked (created before the automatic check existed).
SELECT ue.ID, e.Title, COALESCE(e.Description, '')::text AS description
FROM UnofficialEvents ue
JOIN Events e ON e.ID = ue.ID
WHERE ue.TextCheckedAt IS NULL
ORDER BY ue.ID
LIMIT sqlc.arg(max_events)::int;

-- name: SetImageModeration :execrows
-- Result of the nsfwjs analysis that the admin webapp runs on the image (US #307). It is only stored if the event still
-- has the analysed image (no row changes if the creator replaced it in the meantime).
UPDATE UnofficialEvents ue
SET ImageScanned = true, ImageWarning = sqlc.arg(warning)::boolean, ImageWarningLabel = sqlc.narg(label)::varchar,
    ImageRiskScore = sqlc.narg(score)::real, ImageScannedAt = now(), ImageScannedBy = sqlc.arg(admin)::uuid
FROM Events e
WHERE ue.ID = e.ID AND ue.ID = sqlc.arg(id)::integer AND e.Images = sqlc.arg(image)::varchar;

-- name: ResetTextModeration :exec
-- A new title or description has to be checked again. The previous alert stays until the new check stores its result,
-- and the startup backfill (TextCheckedAt IS NULL) picks the event up if that check fails or is off.
UPDATE UnofficialEvents ue
SET TextCheckedAt = NULL
FROM Events e
WHERE ue.ID = e.ID AND ue.ID = sqlc.arg(id)::integer
  AND (e.Title IS DISTINCT FROM sqlc.arg(title)::varchar OR e.Description IS DISTINCT FROM sqlc.narg(description)::varchar);

-- name: ResetImageModeration :exec
-- A new image (different from the stored one) has to be scanned again.
UPDATE UnofficialEvents ue
SET ImageScanned = false, ImageWarning = false, ImageWarningLabel = NULL, ImageRiskScore = NULL,
    ImageScannedAt = NULL, ImageScannedBy = NULL
FROM Events e
WHERE ue.ID = e.ID AND ue.ID = sqlc.arg(id)::integer AND e.Images IS DISTINCT FROM sqlc.narg(images)::varchar;
