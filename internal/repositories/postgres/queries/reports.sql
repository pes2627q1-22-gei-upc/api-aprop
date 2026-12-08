-- name: CreateUserReport :one
-- DenúnciaUsuari made by a user (US #41). It starts Pending.
INSERT INTO Reports (Type, Reporter, ReportedUser, Reason)
VALUES ('User', sqlc.arg(reporter)::uuid, sqlc.arg(reported_user)::uuid, sqlc.arg(reason)::varchar)
RETURNING ID;

-- name: CreateEventReport :one
-- DenúnciaEsdeveniment made by a user about an unofficial event (US #41). It starts Pending.
INSERT INTO Reports (Type, Reporter, ReportedEvent, Reason)
VALUES ('Event', sqlc.arg(reporter)::uuid, sqlc.arg(reported_event)::integer, sqlc.arg(reason)::varchar)
RETURNING ID;

-- name: GetReportableEvent :one
-- Whether the event is unofficial (only those can be reported), its creator and its state.
SELECT e.ID, (ue.ID IS NOT NULL)::boolean AS is_unofficial, ue.Creator, COALESCE(ue.State::text, '')::text AS state
FROM Events e
LEFT JOIN UnofficialEvents ue ON ue.ID = e.ID
WHERE e.ID = sqlc.arg(id)::integer;

-- name: UserExists :one
SELECT EXISTS (SELECT 1 FROM Users WHERE ID = sqlc.arg(id)::uuid)::boolean;

-- name: ListReports :many
-- Reports with the users and the event they involve, newest first (US #44). Every filter is optional:
-- involved_user matches the reports against the user and against the events the user created.
SELECT r.ID, r.Type, r.State, r.Reason, r.DateCreated, r.ExOfficio, r.DateResolved, r.Resolution,
       r.Reporter, rep.Username AS reporter_username, rep.Name AS reporter_name, rep.ProfilePicture AS reporter_picture,
       r.ReportedUser, ru.Username AS reported_username, ru.Name AS reported_name,
       ru.ProfilePicture AS reported_picture, rus.Name AS reported_account_state,
       r.ReportedEvent, e.Title AS event_title, e.Description AS event_description, e.Images AS event_images,
       e.StartDate AS event_start_date, COALESCE(ue.State::text, '')::text AS event_state,
       ue.Creator AS event_creator, c.Username AS creator_username, c.Name AS creator_name,
       c.ProfilePicture AS creator_picture,
       r.ResolvedBy, adm.Username AS resolver_username, adm.Name AS resolver_name, adm.ProfilePicture AS resolver_picture
FROM Reports r
LEFT JOIN Users rep ON rep.ID = r.Reporter
LEFT JOIN Users ru ON ru.ID = r.ReportedUser
LEFT JOIN AccountStates rus ON rus.ID = ru.AccountState
LEFT JOIN UnofficialEvents ue ON ue.ID = r.ReportedEvent
LEFT JOIN Events e ON e.ID = r.ReportedEvent
LEFT JOIN Users c ON c.ID = ue.Creator
LEFT JOIN Users adm ON adm.ID = r.ResolvedBy
WHERE (sqlc.narg(id)::integer IS NULL OR r.ID = sqlc.narg(id)::integer)
  AND (sqlc.narg(state)::varchar IS NULL OR r.State = sqlc.narg(state)::varchar)
  AND (sqlc.narg(type)::varchar IS NULL OR r.Type = sqlc.narg(type)::varchar)
  AND (sqlc.narg(event_id)::integer IS NULL OR r.ReportedEvent = sqlc.narg(event_id)::integer)
  AND (sqlc.narg(involved_user)::uuid IS NULL
       OR r.ReportedUser = sqlc.narg(involved_user)::uuid OR ue.Creator = sqlc.narg(involved_user)::uuid)
ORDER BY r.DateCreated DESC, r.ID DESC
LIMIT sqlc.arg(page_size)::int OFFSET sqlc.arg(page_offset)::int;

-- name: CountReports :one
-- Number of reports that ListReports finds with the same filters, without pagination.
SELECT COUNT(*)
FROM Reports r
LEFT JOIN UnofficialEvents ue ON ue.ID = r.ReportedEvent
WHERE (sqlc.narg(state)::varchar IS NULL OR r.State = sqlc.narg(state)::varchar)
  AND (sqlc.narg(type)::varchar IS NULL OR r.Type = sqlc.narg(type)::varchar)
  AND (sqlc.narg(event_id)::integer IS NULL OR r.ReportedEvent = sqlc.narg(event_id)::integer)
  AND (sqlc.narg(involved_user)::uuid IS NULL
       OR r.ReportedUser = sqlc.narg(involved_user)::uuid OR ue.Creator = sqlc.narg(involved_user)::uuid);
